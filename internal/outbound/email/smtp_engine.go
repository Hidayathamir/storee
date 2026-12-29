package email

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

type smtpEngine struct {
	Cfg *config.Config
}

func (s *smtpEngine) SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error {
	link := fmt.Sprintf("%s?token=%s", s.Cfg.GetEmailVerificationURL(), req.Token)
	body := fmt.Sprintf(
		"Hi %s,\r\n\r\nConfirm your email address by opening this link:\r\n\r\n%s\r\n\r\nIf you did not sign up, you can ignore this message.\r\n",
		req.Name, link,
	)
	if err := s.send(ctx, req.To, "Verify your email address", messageID(req.To, req.Token)+"@verify", body); err != nil {
		return errkit.AddFuncName(err, "email.(*smtpEngine).SendVerificationEmail")
	}
	return nil
}

func (s *smtpEngine) SendPasswordResetEmail(ctx context.Context, req dto.SendPasswordResetEmailRequest) error {
	// The reason the token follows a # is because a browser does not send that part to any server, so no log gets it.
	link := fmt.Sprintf("%s#token=%s", s.Cfg.GetEmailPasswordResetURL(), req.Token)
	body := fmt.Sprintf(
		"Hi %s,\r\n\r\nChoose a new password for the username %s by opening this link:\r\n\r\n%s\r\n\r\nThe link works for one hour. If you did not ask for it, you can ignore this message.\r\n",
		req.Name, req.Username, link,
	)
	if err := s.send(ctx, req.To, "Reset your password", messageID(req.To, req.Token)+"@reset", body); err != nil {
		return errkit.AddFuncName(err, "email.(*smtpEngine).SendPasswordResetEmail")
	}
	return nil
}

func (s *smtpEngine) send(ctx context.Context, to, subject, id, body string) error {
	if err := ctx.Err(); err != nil {
		return errkit.AddFuncName(err, "email.(*smtpEngine).send")
	}

	from := s.Cfg.GetEmailFrom()
	addr := fmt.Sprintf("%s:%d", s.Cfg.GetEmailSMTPHost(), s.Cfg.GetEmailSMTPPort())
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Message-ID: <%s>", id),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"utf-8\"",
	}
	message := strings.Join(headers, "\r\n") + "\r\n\r\n" + body

	err := sendMail(ctx, s.Cfg.GetEmailSMTPHost(), addr, s.auth(), from, to, []byte(message))
	if err != nil {
		err = errkit.SetCode(err, 502)
		return errkit.AddFuncName(err, "email.(*smtpEngine).send")
	}
	return nil
}

// auth returns nil without a user name, as for a local mail catcher. PlainAuth
// refuses to send the password over a connection without TLS.
func (s *smtpEngine) auth() smtp.Auth {
	username := s.Cfg.GetEmailSMTPUsername()
	if username == "" {
		return nil
	}
	return smtp.PlainAuth("", username, s.Cfg.GetEmailSMTPPassword(), s.Cfg.GetEmailSMTPHost())
}

// sendTimeout bounds one whole SMTP conversation.
const sendTimeout = 10 * time.Second

// sendMail does the same steps as smtp.SendMail, but it cannot wait forever for
// a mail server that stops answering.
func sendMail(ctx context.Context, host, addr string, auth smtp.Auth, from, to string, message []byte) error {
	// The reason a stop signal does not cut a started send is because an unclear result makes the redelivered event send the email again.
	deadline := time.Now().Add(sendTimeout)
	if callerDeadline, ok := ctx.Deadline(); ok && callerDeadline.Before(deadline) {
		deadline = callerDeadline
	}
	ctx, cancel := context.WithDeadline(context.WithoutCancel(ctx), deadline)
	defer cancel()

	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	defer func() { _ = conn.Close() }()

	err = conn.SetDeadline(deadline)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	if ok, _ := client.Extension("STARTTLS"); ok {
		err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		if err != nil {
			return errkit.AddFuncName(err, "email.sendMail")
		}
	}
	if auth != nil {
		err = client.Auth(auth)
		if err != nil {
			return errkit.AddFuncName(err, "email.sendMail")
		}
	}
	err = client.Mail(from)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	err = client.Rcpt(to)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	body, err := client.Data()
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	_, err = body.Write(message)
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	err = body.Close()
	if err != nil {
		return errkit.AddFuncName(err, "email.sendMail")
	}
	// The reason a failed goodbye is ignored is because the server already accepted the message, so an error would send it twice.
	_ = client.Quit()
	return nil
}

// messageID derives a stable Message-ID from the recipient and token, so a
// redelivered event resends with the same ID and providers that
// dedupe on Message-ID drop the copy instead of delivering twice.
func messageID(to, token string) string {
	sum := sha256.Sum256([]byte(to + "\x00" + token))
	return hex.EncodeToString(sum[:])
}
