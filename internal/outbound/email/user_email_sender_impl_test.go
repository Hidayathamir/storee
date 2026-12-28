package email_test

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/outbound/email"
)

// fakeSMTP accepts one message and returns its raw content.
func fakeSMTP(t *testing.T) (host string, port int, message func() string) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	received := make(chan string, 16)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go handleSMTP(conn, received)
		}
	}()

	addr := listener.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port, func() string { return <-received }
}

func handleSMTP(conn net.Conn, received chan<- string) {
	defer func() { _ = conn.Close() }()

	r := bufio.NewReader(conn)
	write := func(line string) {
		_, _ = conn.Write([]byte(line + "\r\n"))
	}
	write("220 localhost SMTP")

	var body strings.Builder
	inData := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if inData {
			if line == "." {
				received <- body.String()
				write("250 OK")
				inData = false
				continue
			}
			body.WriteString(line + "\r\n")
			continue
		}
		switch {
		case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
			write("250 localhost")
		case strings.HasPrefix(line, "MAIL FROM:"):
			write("250 OK")
		case strings.HasPrefix(line, "RCPT TO:"):
			write("250 OK")
		case line == "DATA":
			write("354 End data with <CR><LF>.<CR><LF>")
			inData = true
		case line == "QUIT":
			write("221 Bye")
			return
		default:
			write("250 OK")
		}
	}
}

func TestSenderImpl_SendVerificationEmail_SetsStableMessageID(t *testing.T) {
	host, port, message := fakeSMTP(t)

	cfg := config.NewConfig()
	cfg.Set(config.EmailSMTPHost, host)
	cfg.Set(config.EmailSMTPPort, port)
	cfg.Set(config.EmailFrom, "no-reply@example.com")
	cfg.Set(config.EmailVerificationURL, "https://example.com/verify")

	sender := email.NewUserEmailSender(cfg)
	req := dto.SendVerificationEmailRequest{To: "user@example.com", Name: "User", Token: "tok-123"}

	require.NoError(t, sender.SendVerificationEmail(context.Background(), req))
	first := message()
	assert.Contains(t, first, "Message-ID: <")

	// The reason a redelivery must carry the same ID is because the
	// provider can then drop the duplicate.
	require.NoError(t, sender.SendVerificationEmail(context.Background(), req))
	second := message()

	firstID := messageIDOf(t, first)
	secondID := messageIDOf(t, second)
	assert.Equal(t, firstID, secondID)
	assert.NotEmpty(t, firstID)
}

func TestSenderImpl_SendVerificationEmail_DifferentTokenGetsDifferentMessageID(t *testing.T) {
	host, port, message := fakeSMTP(t)

	cfg := config.NewConfig()
	cfg.Set(config.EmailSMTPHost, host)
	cfg.Set(config.EmailSMTPPort, port)
	cfg.Set(config.EmailFrom, "no-reply@example.com")
	cfg.Set(config.EmailVerificationURL, "https://example.com/verify")

	sender := email.NewUserEmailSender(cfg)

	require.NoError(t, sender.SendVerificationEmail(context.Background(), dto.SendVerificationEmailRequest{To: "user@example.com", Name: "User", Token: "tok-a"}))
	firstID := messageIDOf(t, message())

	require.NoError(t, sender.SendVerificationEmail(context.Background(), dto.SendVerificationEmailRequest{To: "user@example.com", Name: "User", Token: "tok-b"}))
	secondID := messageIDOf(t, message())

	assert.NotEqual(t, firstID, secondID)
}

func messageIDOf(t *testing.T, raw string) string {
	t.Helper()
	for _, line := range strings.Split(raw, "\r\n") {
		if strings.HasPrefix(line, "Message-ID: ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "Message-ID: "))
		}
	}
	t.Fatal("Message-ID header missing")
	return ""
}

func TestStalledMailServerDoesNotBlock(t *testing.T) {
	for name, greet := range map[string]bool{"silent": false, "stops after greeting": true} {
		t.Run(name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)
			t.Cleanup(func() { _ = listener.Close() })
			go func() {
				for {
					conn, err := listener.Accept()
					if err != nil {
						return
					}
					if greet {
						_, _ = conn.Write([]byte("220 localhost SMTP\r\n"))
					}
				}
			}()
			addr := listener.Addr().(*net.TCPAddr)
			cfg := config.NewConfig()
			cfg.Set(config.EmailSMTPHost, addr.IP.String())
			cfg.Set(config.EmailSMTPPort, addr.Port)
			ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
			defer cancel()
			started := time.Now()
			err = email.NewUserEmailSender(cfg).SendVerificationEmail(ctx, dto.SendVerificationEmailRequest{To: "a@example.com", Name: "A", Token: "t"})
			require.Error(t, err)
			require.Less(t, time.Since(started), 2*time.Second)
		})
	}
}

// TestUnclearSendIsRepeatedWithTheSameMessageID covers a mail server that
// accepts the message but disappears before it confirms. The retry must happen,
// and the equal Message-ID lets the provider drop the copy.
func TestUnclearSendIsRepeatedWithTheSameMessageID(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	received := make(chan string, 2)
	go func() {
		for attempt := 0; ; attempt++ {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			if attempt > 0 {
				handleSMTP(conn, received)
				continue
			}
			r := bufio.NewReader(conn)
			_, _ = conn.Write([]byte("220 localhost SMTP\r\n"))
			var body strings.Builder
			for inData := false; ; {
				line, err := r.ReadString('\n')
				if err != nil || (inData && line == ".\r\n") {
					break
				}
				if inData {
					body.WriteString(line)
					continue
				}
				inData = strings.HasPrefix(line, "DATA")
				if inData {
					_, _ = conn.Write([]byte("354 go ahead\r\n"))
				} else {
					_, _ = conn.Write([]byte("250 ok\r\n"))
				}
			}
			received <- body.String()
			_ = conn.Close()
		}
	}()
	addr := listener.Addr().(*net.TCPAddr)
	cfg := config.NewConfig()
	cfg.Set(config.EmailSMTPHost, addr.IP.String())
	cfg.Set(config.EmailSMTPPort, addr.Port)
	sender := email.NewUserEmailSender(cfg)
	req := dto.SendVerificationEmailRequest{To: "a@example.com", Name: "A", Token: "t"}
	id := func(message string) string {
		for _, line := range strings.Split(message, "\n") {
			if strings.HasPrefix(line, "Message-ID:") {
				return strings.TrimSpace(line)
			}
		}
		return ""
	}
	require.Error(t, sender.SendVerificationEmail(context.Background(), req), "an unconfirmed send must not count as delivered")
	first := id(<-received)
	require.NoError(t, sender.SendVerificationEmail(context.Background(), req))
	require.NotEmpty(t, first)
	require.Equal(t, first, id(<-received))
}
