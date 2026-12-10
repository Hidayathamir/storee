package userusecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const verificationTokenTTL = 24 * time.Hour

// registerConflictMessage is deliberately blind to which unique constraint
// collided: a caller that can tell "username taken" from "email taken" from a
// plain success turns registration into a free account-existence oracle.
const registerConflictMessage = "registration conflict"

func (u *UserUsecaseImpl) Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	password, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	token, err := generateVerificationToken()
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	user := entity.User{}
	converter.DtoRegisterUserRequestToEntityUser(req, &user, string(password))
	expiresAt := time.Now().Add(verificationTokenTTL)
	user.VerificationToken = token
	user.VerificationTokenExpiresAt = &expiresAt

	// The user row and its verification event commit together, so registration
	// never succeeds without an email on the way, and vice versa.
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		err := u.UserRepository.Create(ctx, tx, &user)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
		}

		event := dto.EmailVerificationEvent{
			UserID: user.ID,
			Email:  user.Email,
			Name:   user.Name,
			Token:  user.VerificationToken,
		}
		err = u.EmailProducer.SendVerificationEmail(ctx, tx, &event)
		if err != nil {
			return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			err = newRegisterConflictError()
		}
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)

	return res, nil
}

// generateVerificationToken returns a 32-byte random token, hex encoded. The
// value is unguessable and short enough to travel in a URL.
func generateVerificationToken() (string, error) {
	buf := make([]byte, 32)
	_, err := rand.Read(buf)
	if err != nil {
		return "", errkit.AddFuncName(err, "userusecase.generateVerificationToken")
	}
	return hex.EncodeToString(buf), nil
}

// newRegisterConflictError builds the single conflict response used for both a
// taken username and a taken email. It carries neither the driver message nor
// the constraint name, so the two cases are indistinguishable to the caller.
func newRegisterConflictError() error {
	return errkit.WrapE(
		errors.New(registerConflictMessage),
		&errkit.HTTPError{HTTPCode: http.StatusConflict, Message: registerConflictMessage},
	)
}
