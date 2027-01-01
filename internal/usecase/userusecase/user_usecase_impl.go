package userusecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/constant/s3key"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const verificationTokenTTL = 24 * time.Hour

const maxAvatarBytes = 10 << 20

// registerConflictMessage is deliberately blind to which unique constraint
// collided: a caller that can tell "username taken" from "email taken" from a
// plain success turns registration into a free account-existence oracle.
const registerConflictMessage = "registration conflict"

// usernamePattern applies to new users only, so an older account can still log in.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._]{3,30}$`)

func (u *UserUsecaseImpl) Create(ctx context.Context, req dto.RegisterUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}
	if !usernamePattern.MatchString(req.Username) {
		const message = "use 3 to 30 letters, digits, dots or underscores for the username"
		err = errkit.SetMessage(errkit.SetCode(errors.New(message), http.StatusBadRequest), message)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	password, err := hashPassword(req.Password)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	token, err := generateVerificationToken()
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Create")
	}

	user := entity.User{}
	converter.DtoRegisterUserRequestToEntityUser(req, &user, string(password))
	sentAt := time.Now()
	expiresAt := sentAt.Add(verificationTokenTTL)
	user.VerificationSentAt = &sentAt
	user.VerificationToken = token
	user.VerificationTokenExpiresAt = &expiresAt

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
	if err := u.fillIsSeller(ctx, user.ID, "userusecase.(*UserUsecaseImpl).Create", &res.IsSeller); err != nil {
		return dto.UserResponse{}, err
	}

	return res, nil
}

// hashPassword rejects a password over the 72 bytes that bcrypt can use. The
// length check on the request counts characters, not bytes.
func hashPassword(password string) ([]byte, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "password must be at most 72 bytes")
	}
	if err != nil {
		return nil, errkit.AddFuncName(err, "userusecase.hashPassword")
	}
	return hash, nil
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

func (u *UserUsecaseImpl) Current(ctx context.Context, req dto.GetUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	cachedUserAuth, err := u.UserCache.Get(ctx, req.ID)
	if err == nil && cachedUserAuth != nil {
		res := dto.UserResponse{}
		converter.DtoUserAuthToDtoUserResponse(*cachedUserAuth, &res)
		if err := u.fillIsSeller(ctx, req.ID, "userusecase.(*UserUsecaseImpl).Current", &res.IsSeller); err != nil {
			return dto.UserResponse{}, err
		}
		return res, nil
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Current")
	}

	userAuth := dto.UserAuth{}
	converter.EntityUserToDtoUserAuth(user, &userAuth)

	err = u.UserCache.Set(ctx, &userAuth)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)
	if err := u.fillIsSeller(ctx, req.ID, "userusecase.(*UserUsecaseImpl).Current", &res.IsSeller); err != nil {
		return dto.UserResponse{}, err
	}

	return res, nil
}

func (u *UserUsecaseImpl) GetPublic(ctx context.Context, req dto.GetUserRequest) (dto.SellerProfile, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.SellerProfile{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetPublic")
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.SellerProfile{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).GetPublic")
	}

	return dto.SellerProfile{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		AvatarURL: user.AvatarURL,
		Banned:    user.BannedAt != nil,
	}, nil
}

// fillIsSeller sets isSeller from a product count; the reason a nil repository
// keeps false is because partial wiring and older tests must not panic on auth reads.
func (u *UserUsecaseImpl) fillIsSeller(ctx context.Context, userID int64, caller string, isSeller *bool) error {
	if u.ProductRepository == nil {
		*isSeller = false
		return nil
	}
	total, err := u.ProductRepository.CountBySellerID(ctx, u.DB, userID)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	*isSeller = total > 0
	return nil
}

type accessTokenClaims struct {
	Ver int64 `json:"ver"`
	jwt.RegisteredClaims
}

func (u *UserUsecaseImpl) signAccessToken(_ context.Context, user entity.User) (string, error) {
	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	expireSeconds := u.Config.GetAuthJWTExpireSeconds()
	if expireSeconds <= 0 {
		err := fmt.Errorf("jwt expire seconds must be greater than zero")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	issuer := strings.TrimSpace(u.Config.GetAuthJWTIssuer())
	if issuer == "" {
		err := fmt.Errorf("jwt issuer is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}
	now := time.Now()
	claims := accessTokenClaims{
		Ver: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(user.ID, 10),
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(expireSeconds) * time.Second)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return "", errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).signAccessToken")
	}

	return tokenString, nil
}

func (u *UserUsecaseImpl) parseAccessToken(_ context.Context, tokenString string) (int64, int64, error) {
	if tokenString == "" {
		err := fmt.Errorf("token is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	secret := u.Config.GetAuthJWTSecret()
	if secret == "" {
		err := fmt.Errorf("jwt secret is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	claims := &accessTokenClaims{}
	issuer := strings.TrimSpace(u.Config.GetAuthJWTIssuer())
	if issuer == "" {
		err := fmt.Errorf("jwt issuer is not configured")
		err = errkit.SetCode(err, http.StatusInternalServerError)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if !token.Valid {
		err := fmt.Errorf("token is invalid")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	if claims.Subject == "" {
		err := fmt.Errorf("token subject is empty")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		err := fmt.Errorf("token subject is invalid")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return 0, 0, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).parseAccessToken")
	}

	return userID, claims.Ver, nil
}

// dummyPasswordHash is compared against when the username does not exist, so a
// miss costs the same as a wrong password. Without it, response time reveals
// which usernames are registered.
var dummyPasswordHash = func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("timing-equalizer-not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return hash
}()

func (u *UserUsecaseImpl) Login(ctx context.Context, req dto.LoginUserRequest) (dto.UserLoginResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	user := entity.User{}
	err = u.UserRepository.FindByUsername(ctx, u.DB, &user, req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(req.Password))
			err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
			return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
		}
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	err = user.ValidatePassword(req.Password)
	if err != nil {
		err = errkit.SetMessage(errkit.SetCode(errors.New("invalid credentials"), http.StatusUnauthorized), "invalid credentials")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	if user.BannedAt != nil {
		err = errkit.SetMessage(errkit.SetCode(errors.New("user is banned"), http.StatusForbidden), "Your account is banned: "+user.BanReason)
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	if u.Config.GetAuthEnforceEmailVerification() && !user.IsEmailVerified() {
		err := errors.New("email is not verified")
		err = errkit.SetMessage(errkit.SetCode(err, http.StatusForbidden), "email is not verified")
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	token, err := u.signAccessToken(ctx, user)
	if err != nil {
		return dto.UserLoginResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Login")
	}

	res := dto.UserLoginResponse{}
	converter.EntityUserToDtoUserLoginResponse(user, &res)
	res.Token = token
	if err := u.fillIsSeller(ctx, user.ID, "userusecase.(*UserUsecaseImpl).Login", &res.IsSeller); err != nil {
		return dto.UserLoginResponse{}, err
	}

	return res, nil
}

// SendEmailVerification is the Kafka consumer entry point for the
// email.verification topic. It maps the event to a sender request; the actual
// provider call lives behind the outbound email.UserEmailSender interface.
func (u *UserUsecaseImpl) SendEmailVerification(ctx context.Context, req dto.EmailVerificationEvent) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		// The reason this is permanent is because the same invalid event fails again on every retry.
		err = errkit.WrapNonRetryable(errkit.SetCode(err, http.StatusBadRequest))
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).SendEmailVerification")
	}

	sendReq := dto.SendVerificationEmailRequest{}
	converter.DtoEmailVerificationEventToDtoSendVerificationEmailRequest(req, &sendReq)

	err = u.EmailSender.SendVerificationEmail(ctx, sendReq)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).SendEmailVerification")
	}

	return nil
}

// Logout revokes outstanding access tokens by bumping the token version.
// The reason revocation reuses TokenVersion is because Verify already rejects stale versions, so no new denylist is needed.
// The reason logout revokes on every device is because the version is per-user; clearing one device's cookie cannot selectively revoke one JWT copy.
func (u *UserUsecaseImpl) Logout(ctx context.Context, req dto.LogoutUserRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Logout")
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Logout")
	}

	expected := user.TokenVersion
	user.TokenVersion++
	user.ExpectedTokenVersion = &expected
	user.UpdateFields = []string{column.TokenVersion.Str()}

	err = u.UserRepository.Update(ctx, u.DB, &user)
	// The reason a conflict is a success is because the version already moved, so the tokens from before are revoked.
	if err != nil && errkit.GetHTTPError(err).HTTPCode != http.StatusConflict {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Logout")
	}

	err = u.UserCache.Delete(ctx, req.ID)
	logkit.LogIfErr(err)

	return nil
}

func (u *UserUsecaseImpl) Update(ctx context.Context, req dto.UpdateUserRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	if req.AvatarURL != nil && *req.AvatarURL != "" {
		parsed, parseErr := url.Parse(*req.AvatarURL)
		if parseErr != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			err := errors.New("avatar_url must be an absolute http(s) URL")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "avatar_url must be an absolute http(s) URL")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
	}

	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, req.ID)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	var password string
	fields := make([]string, 0, 5)
	if req.Name != "" {
		fields = append(fields, column.Name.Str())
	}
	if req.AvatarURL != nil {
		fields = append(fields, column.AvatarURL.Str())
	}
	if req.Bio != nil {
		fields = append(fields, column.Bio.Str())
	}
	if req.Password != "" {
		if req.CurrentPassword == "" {
			err := errors.New("current password is required to change password")
			err = errkit.SetMessage(errkit.SetCode(err, http.StatusBadRequest), "current password is required")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		if err := user.ValidatePassword(req.CurrentPassword); err != nil {
			err = errkit.SetMessage(errkit.SetCode(errors.New("invalid current password"), http.StatusUnauthorized), "invalid current password")
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}

		hashedPassword, err := hashPassword(req.Password)
		if err != nil {
			return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
		}
		password = string(hashedPassword)
		expected := user.TokenVersion
		user.ExpectedTokenVersion = &expected
		user.TokenVersion++
		fields = append(fields, column.Password.Str(), column.TokenVersion.Str())
	}

	converter.DtoUpdateUserRequestToEntityUser(req, &user, password)
	user.UpdateFields = fields

	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Update")
	}

	err = u.UserCache.Delete(ctx, req.ID)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)
	if err := u.fillIsSeller(ctx, req.ID, "userusecase.(*UserUsecaseImpl).Update", &res.IsSeller); err != nil {
		return dto.UserResponse{}, err
	}

	return res, nil
}

// UploadAvatar stores one image for the caller and persists its URL as the
// profile avatar. The previous object is left in place.
func (u *UserUsecaseImpl) UploadAvatar(ctx context.Context, req dto.UploadAvatarRequest) (dto.UserResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	if req.Size <= 0 || req.Size > maxAvatarBytes {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image size out of range"), http.StatusBadRequest), "image size out of range")
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	// The reason the content type must start with image/ is because the
	// sniffed type is the only guard against storing arbitrary uploads.
	if !strings.HasPrefix(strings.ToLower(req.ContentType), "image/") {
		err = errkit.SetMessage(errkit.SetCode(errors.New("image content type required"), http.StatusBadRequest), "image content type required")
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	user := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &user, req.UserID); err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	filename := req.Filename
	if filename == "" {
		filename = "avatar"
	}

	key := s3key.File("avatars/"+strconv.FormatInt(req.UserID, 10), filename)
	url, err := u.AvatarStorage.UploadFile(ctx, dto.S3UploadFileRequest{Key: key, Body: req.Body})
	if err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	user.AvatarURL = url
	user.UpdateFields = []string{column.AvatarURL.Str()}
	if err := u.UserRepository.Update(ctx, u.DB, &user); err != nil {
		return dto.UserResponse{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).UploadAvatar")
	}

	err = u.UserCache.Delete(ctx, req.UserID)
	logkit.LogIfErr(err)

	res := dto.UserResponse{}
	converter.EntityUserToDtoUserResponse(user, &res)
	if err := u.fillIsSeller(ctx, req.UserID, "userusecase.(*UserUsecaseImpl).UploadAvatar", &res.IsSeller); err != nil {
		return dto.UserResponse{}, err
	}

	return res, nil
}

func (u *UserUsecaseImpl) Verify(ctx context.Context, req dto.VerifyUserRequest) (dto.UserAuth, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userID, tokenVersion, err := u.parseAccessToken(ctx, req.Token)
	if err != nil {
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	userAuth := dto.UserAuth{}
	_, cacheErr := u.UserCache.Get(ctx, userID)
	if cacheErr != nil {
		err := errors.New("authorization cache unavailable")
		err = errkit.SetCode(err, http.StatusServiceUnavailable)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	user := entity.User{}
	err = u.UserRepository.FindByID(ctx, u.DB, &user, userID)
	if err != nil {
		if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
			err = errkit.SetCode(errors.New("user no longer exists"), http.StatusUnauthorized)
		}
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	converter.EntityUserToDtoUserAuth(user, &userAuth)

	if userAuth.DeletedAt.Valid {
		err := errors.New("user is deleted")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	if userAuth.TokenVersion != tokenVersion {
		err := errors.New("token has been revoked")
		err = errkit.SetCode(err, http.StatusUnauthorized)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}

	if u.Config.GetAuthEnforceEmailVerification() && !user.IsEmailVerified() {
		err := errors.New("email is not verified")
		err = errkit.SetMessage(errkit.SetCode(err, http.StatusForbidden), "email is not verified")
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	if err := u.UserCache.Set(ctx, &userAuth); err != nil {
		err = errkit.SetCode(err, http.StatusServiceUnavailable)
		return dto.UserAuth{}, errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).Verify")
	}
	return userAuth, nil
}

func (u *UserUsecaseImpl) ResendVerification(ctx context.Context, req dto.ResendVerificationRequest) error {
	const site = "userusecase.(*UserUsecaseImpl).ResendVerification"
	if err := validatorkit.Validate.Struct(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), site)
	}
	if !u.Config.GetKafkaProducerEnabled() {
		return errkit.AddFuncName(errkit.SetCode(errors.New("email delivery disabled"), http.StatusServiceUnavailable), site)
	}
	err := u.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user entity.User
		err := u.UserRepository.FindByEmailForUpdate(ctx, tx, &user, req.Email)
		if err != nil {
			if errkit.GetHTTPError(err).HTTPCode == http.StatusNotFound {
				return nil
			}
			return errkit.AddFuncName(err, site)
		}
		now := time.Now()
		if user.IsEmailVerified() || (user.VerificationSentAt != nil && user.VerificationSentAt.After(now.Add(-time.Minute))) {
			return nil
		}
		user.VerificationSentAt = &now
		user.UpdateFields = []string{column.VerificationSentAt.Str()}
		// The reason we reuse a valid link is because an anonymous caller could repeatedly invalidate the recipient's email.
		if user.VerificationToken == "" || user.VerificationTokenExpiresAt == nil || !user.VerificationTokenExpiresAt.After(now) {
			token, err := generateVerificationToken()
			if err != nil {
				return errkit.AddFuncName(err, site)
			}
			expires := now.Add(verificationTokenTTL)
			user.VerificationToken = token
			user.VerificationTokenExpiresAt = &expires
			user.UpdateFields = append(user.UpdateFields, column.VerificationToken.Str(), column.VerificationTokenExpiresAt.Str())
		}
		if err := u.UserRepository.Update(ctx, tx, &user); err != nil {
			return errkit.AddFuncName(err, site)
		}
		event := dto.EmailVerificationEvent{UserID: user.ID, Email: user.Email, Name: user.Name, Token: user.VerificationToken}
		if err := u.EmailProducer.SendVerificationEmail(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, site)
		}
		return nil
	})
	if err != nil {
		return errkit.AddFuncName(err, site)
	}
	return nil
}

func (u *UserUsecaseImpl) VerifyEmail(ctx context.Context, req dto.VerifyEmailRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	user := entity.User{}
	err = u.UserRepository.FindByVerificationToken(ctx, u.DB, &user, req.Token)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	if user.IsEmailVerified() {
		return nil
	}

	if user.VerificationTokenExpiresAt == nil || user.VerificationTokenExpiresAt.Before(time.Now()) {
		err := errors.New("verification link is expired or invalid")
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	now := time.Now()
	user.EmailVerifiedAt = &now
	user.ExpectedVerificationToken = &req.Token
	user.UpdateFields = []string{column.EmailVerifiedAt.Str()}
	err = u.UserRepository.Update(ctx, u.DB, &user)
	if err != nil {
		return errkit.AddFuncName(err, "userusecase.(*UserUsecaseImpl).VerifyEmail")
	}

	err = u.UserCache.Delete(ctx, user.ID)
	logkit.LogIfErr(err)

	return nil
}
