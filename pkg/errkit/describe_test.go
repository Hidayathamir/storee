package errkit_test

import (
	"errors"
	"testing"

	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

func TestDescribeKeepsTheCauseAndDropsTheMessage(t *testing.T) {
	err := error(&pgconn.PgError{Code: "23505", Message: "canary", Detail: "Key (email)=(canary@example.com)"})
	err = errkit.AddFuncName(err, "repository.(*UserRepositoryImpl).Create")
	err = errkit.AddFuncName(errkit.SetCode(err, 409), "userusecase.(*UserUsecaseImpl).Create")
	text := string(errkit.Describe(err))
	require.Contains(t, text, "SQLSTATE 23505")
	require.Contains(t, text, "*pgconn.PgError")
	require.Contains(t, text, "userusecase.(*UserUsecaseImpl).Create")
	require.Contains(t, text, "repository.(*UserRepositoryImpl).Create")
	require.NotContains(t, text, "canary")

	require.Empty(t, errkit.Describe(nil))
	require.Equal(t, errkit.SafeText("operation failed (*errors.errorString)"), errkit.Describe(errors.New("canary:: canary.example")))
}
