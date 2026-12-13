package email

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/smtp"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
)

type smtpEngine struct {
	Cfg *config.Config
}

func (s *smtpEngine) SendVerificationEmail(ctx context.Context, req dto.SendVerificationEmailRequest) error {
	if err := ctx.Err(); err != nil {
		return errkit.AddFuncName(err, "email.(*smtpEngine).SendVerificationEmail")
	}

	link := fmt.Sprintf("%s?token=%s", s.Cfg.GetEmailVerificationURL(), req.Token)

	from := s.Cfg.GetEmailFrom()
	addr := fmt.Sprintf("%s:%d", s.Cfg.GetEmailSMTPHost(), s.Cfg.GetEmailSMTPPort())

	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", req.To),
		fmt.Sprintf("Message-ID: <%s>", messageID(req)),
		"Subject: Verify your email address",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"utf-8\"",
	}

	body := fmt.Sprintf(
		"Hi %s,\r\n\r\nConfirm your email address by opening this link:\r\n\r\n%s\r\n\r\nIf you did not sign up, you can ignore this message.\r\n",
		req.Name, link,
	)

	message := strings.Join(headers, "\r\n") + "\r\n\r\n" + body

	err := smtp.SendMail(addr, nil, from, []string{req.To}, []byte(message))
	if err != nil {
		err = errkit.SetCode(err, 502)
		return errkit.AddFuncName(err, "email.(*smtpEngine).SendVerificationEmail")
	}

	return nil
}

// messageID derives a stable Message-ID from the recipient and token, so a
// redelivered verification event resends with the same ID and providers that
// dedupe on Message-ID drop the copy instead of delivering twice.
func messageID(req dto.SendVerificationEmailRequest) string {
	sum := sha256.Sum256([]byte(req.To + "\x00" + req.Token))
	return hex.EncodeToString(sum[:]) + "@verify"
}
