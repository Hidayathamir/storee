package e2etest

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/stretchr/testify/require"
)

var resetTokenRe = regexp.MustCompile(`/auth/reset-password#token=(\S+)`)

// resetMails returns the text of every password reset email to one address.
func resetMails(t *testing.T, to string) []string {
	t.Helper()
	read := func(path string, target any) {
		res, err := http.Get(mailpitAPIURL + path)
		require.NoError(t, err)
		defer func() { _ = res.Body.Close() }()
		require.NoError(t, json.NewDecoder(res.Body).Decode(target))
	}
	list := struct {
		Messages []struct {
			ID      string
			Subject string
			To      []struct{ Address string }
		} `json:"messages"`
	}{}
	read("/messages", &list)
	texts := []string{}
	for _, m := range list.Messages {
		if m.Subject == "Reset your password" && len(m.To) == 1 && m.To[0].Address == to {
			mail := struct{ Text string }{}
			read("/message/"+m.ID, &mail)
			texts = append(texts, mail.Text)
		}
	}
	return texts
}

// TestPasswordReset goes from the request to the email and to the new password.
func TestPasswordReset(t *testing.T) {
	ClearAll()
	registerUser(t, "forgetful", "secret123456", "Forgetful User")
	session := loginUser(t, "forgetful", "secret123456")
	const email = "forgetful@example.com"
	forgot := func(address string) {
		requireStatus(t, http.StatusAccepted, "", http.MethodPost, "/api/users/_forgot_password", dto.ForgotPasswordRequest{Email: address})
	}
	reset := func(want int, token, password string) {
		requireStatus(t, want, "", http.MethodPost, "/api/users/_reset_password", dto.ResetPasswordRequest{Token: token, Password: password})
	}

	before := len(resetMails(t, email))
	forgot("nobody@example.com")
	forgot(strings.ToUpper(email))
	forgot(email)
	waitForCondition(t, "the reset email", func() bool { return len(resetMails(t, email)) > before })
	time.Sleep(2 * time.Second)
	mails := resetMails(t, email)
	require.Len(t, mails, before+1, "one email per minute")
	require.Empty(t, resetMails(t, "nobody@example.com"))
	require.Contains(t, mails[0], "username forgetful")
	match := resetTokenRe.FindStringSubmatch(mails[0])
	require.Len(t, match, 2, mails[0])

	reset(http.StatusBadRequest, match[1]+"x", "new-secret-123456")
	reset(http.StatusBadRequest, match[1], "short")
	reset(http.StatusOK, match[1], "new-secret-123456")
	reset(http.StatusBadRequest, match[1], "other-secret-123456")

	requireStatus(t, http.StatusUnauthorized, session, http.MethodGet, "/api/users/_current", nil)
	requireStatus(t, http.StatusUnauthorized, "", http.MethodPost, "/api/users/_login", dto.LoginUserRequest{Username: "forgetful", Password: "secret123456"})
	loginUser(t, "forgetful", "new-secret-123456")
}
