package http

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/middleware"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/pkg/ctx/ctxuserauth"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	Cfg     *config.Config
	Usecase userusecase.UserUsecase
}

func NewUserController(cfg *config.Config, usecase userusecase.UserUsecase) *UserController {
	return &UserController{
		Cfg:     cfg,
		Usecase: usecase,
	}
}

// accessTokenCookieMaxAge returns the cookie lifetime from config, defaulting to one hour.
// The reason a missing config falls back instead of panicking is because controllers must still answer login in tests and partial wiring.
func accessTokenCookieMaxAge(cfg *config.Config) int {
	if cfg == nil {
		return 3600
	}
	if seconds := cfg.GetAuthJWTExpireSeconds(); seconds > 0 {
		return seconds
	}
	return 3600
}

// The reason Secure is on unless env is explicitly development is because an unset or empty env in production must fail secure.
func cookieSecure(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	env := strings.ToLower(strings.TrimSpace(cfg.GetAppEnv()))
	return env != "development"
}

// setAccessTokenCookie mirrors the JWT into an httpOnly cookie.
// The reason Secure follows IsDevelopment is because local http dev would drop a Secure cookie while production needs it.
func setAccessTokenCookie(ctx *fiber.Ctx, cfg *config.Config, token string) {
	if token == "" {
		return
	}
	ctx.Cookie(&fiber.Cookie{
		Name:     middleware.AccessTokenCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   accessTokenCookieMaxAge(cfg),
		Secure:   cookieSecure(cfg),
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

func clearAccessTokenCookie(ctx *fiber.Ctx, cfg *config.Config) {
	ctx.Cookie(&fiber.Cookie{
		Name:     middleware.AccessTokenCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Secure:   cookieSecure(cfg),
		HTTPOnly: true,
		SameSite: "Lax",
	})
}

// Register godoc
//
//	@Summary		Register user
//	@Description	Register a new user account
//	@Tags			users
//	@Param			request	body		dto.RegisterUserRequest	true	"Register User Request"
//	@Success		200		{object}	response.WebResponse[dto.UserResponse]
//	@Router			/api/users [post]
func (c *UserController) Register(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.RegisterUserRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Register")
	}

	res, err := c.Usecase.Create(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Register")
	}

	// The reason register also logs in is because the client expects an authenticated session right after signup, cookie included.
	if loginRes, loginErr := c.Usecase.Login(ctx.UserContext(), dto.LoginUserRequest{Username: req.Username, Password: req.Password}); loginErr == nil {
		setAccessTokenCookie(ctx, c.Cfg, loginRes.Token)
	} else {
		// The reason a failed auto-login is logged but not fatal is because the account exists; the client can retry login explicitly.
		logkit.Logger.WithContext(ctx.UserContext()).WithError(loginErr).Warn("register auto-login failed")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Login godoc
//
//	@Summary		Login user
//	@Description	Authenticate a user and return access token
//	@Tags			users
//	@Param			request	body		dto.LoginUserRequest	true	"Login User Request"
//	@Success		200		{object}	response.WebResponse[dto.UserLoginResponse]
//	@Router			/api/users/_login [post]
func (c *UserController) Login(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.LoginUserRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Login")
	}

	res, err := c.Usecase.Login(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Login")
	}

	setAccessTokenCookie(ctx, c.Cfg, res.Token)

	return response.Data(ctx, http.StatusOK, res)
}

// Logout godoc
//
//	@Summary		Log out user
//	@Description	Revoke the current access token and clear the auth cookie
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[string]
//	@Router			/api/users/_logout [post]
func (c *UserController) Logout(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.LogoutUserRequest{}
	if userAuth != nil {
		req.ID = userAuth.ID
	}

	if req.ID != 0 {
		if err := c.Usecase.Logout(ctx.UserContext(), req); err != nil {
			logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
			return errkit.AddFuncName(err, "http.(*UserController).Logout")
		}
	}

	clearAccessTokenCookie(ctx, c.Cfg)

	return response.Data(ctx, http.StatusOK, "ok")
}

// ResendVerification godoc
//
//	@Summary	Request another email verification link
//	@Tags		users
//	@Param		request	body		dto.ResendVerificationRequest	true	"Email address"
//	@Success	202		{object}	response.WebResponse[string]
//	@Router		/api/users/_resend_verification [post]
func (c *UserController) ResendVerification(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()
	var req dto.ResendVerificationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), "http.(*UserController).ResendVerification")
	}
	if err := c.Usecase.ResendVerification(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, "http.(*UserController).ResendVerification")
	}
	return response.Data(ctx, http.StatusAccepted, "ok")
}

// ForgotPassword godoc
//
//	@Summary	Send a link to choose a new password
//	@Tags		users
//	@Param		request	body		dto.ForgotPasswordRequest	true	"Email address"
//	@Success	202		{object}	response.WebResponse[string]
//	@Router		/api/users/_forgot_password [post]
func (c *UserController) ForgotPassword(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()
	var req dto.ForgotPasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), "http.(*UserController).ForgotPassword")
	}
	if err := c.Usecase.ForgotPassword(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, "http.(*UserController).ForgotPassword")
	}
	return response.Data(ctx, http.StatusAccepted, "ok")
}

// ResetPassword godoc
//
//	@Summary	Choose a new password with the emailed token
//	@Tags		users
//	@Param		request	body		dto.ResetPasswordRequest	true	"Token and new password"
//	@Success	200		{object}	response.WebResponse[string]
//	@Router		/api/users/_reset_password [post]
func (c *UserController) ResetPassword(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()
	var req dto.ResetPasswordRequest
	if err := ctx.BodyParser(&req); err != nil {
		return errkit.AddFuncName(errkit.SetCode(err, http.StatusBadRequest), "http.(*UserController).ResetPassword")
	}
	if err := c.Usecase.ResetPassword(ctx.UserContext(), req); err != nil {
		return errkit.AddFuncName(err, "http.(*UserController).ResetPassword")
	}
	return response.Data(ctx, http.StatusOK, "ok")
}

// VerifyEmail godoc
//
//	@Summary		Verify email
//	@Description	Confirm a user's email address using the token from the verification email
//	@Tags			users
//	@Param			token	query		string	true	"Verification token"
//	@Success		200		{object}	response.WebResponse[string]
//	@Router			/api/users/_verify_email [get]
func (c *UserController) VerifyEmail(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	req := dto.VerifyEmailRequest{
		Token: ctx.Query("token"),
	}

	err := c.Usecase.VerifyEmail(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).VerifyEmail")
	}

	return response.Data(ctx, http.StatusOK, "ok")
}

// Current godoc
//
//	@Summary		Get current user
//	@Description	Get profile of the currently authenticated user
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Success		200	{object}	response.WebResponse[dto.UserResponse]
//	@Router			/api/users/_current [get]
func (c *UserController) Current(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.GetUserRequest{
		ID: userAuth.ID,
	}

	res, err := c.Usecase.Current(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Current")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetPublic godoc
//
//	@Summary		Get public user profile
//	@Description	Get public profile of a user by ID; email and password are never returned
//	@Tags			users
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	response.WebResponse[dto.SellerProfile]
//	@Router			/api/users/{id} [get]
func (c *UserController) GetPublic(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).GetPublic")
	}

	res, err := c.Usecase.GetPublic(ctx.UserContext(), dto.GetUserRequest{ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).GetPublic")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// GetShop godoc
//
//	@Summary		Get public shop page
//	@Description	Name, description, rating, and number of products and followers of a shop; a banned shop has only its name
//	@Tags			users
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	response.WebResponse[dto.ShopResponse]
//	@Router			/api/users/{id}/shop [get]
func (c *UserController) GetShop(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).GetShop")
	}

	res, err := c.Usecase.GetShop(ctx.UserContext(), dto.GetUserRequest{ID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).GetShop")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Update godoc
//
//	@Summary		Update user
//	@Description	Update profile of the current authenticated user
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Param			request	body		dto.UpdateUserRequest	true	"Update User Request"
//	@Success		200		{object}	response.WebResponse[dto.UserResponse]
//	@Router			/api/users/_current [patch]
func (c *UserController) Update(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	req := dto.UpdateUserRequest{}
	err := ctx.BodyParser(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Update")
	}

	req.ID = userAuth.ID
	res, err := c.Usecase.Update(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Update")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// UploadAvatar godoc
//
//	@Summary		Upload avatar
//	@Description	Upload one image file (multipart field: file) as the current user's avatar
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Accept			multipart/form-data
//	@Param			file	formData	file	true	"Avatar image file"
//	@Success		200		{object}	response.WebResponse[dto.UserResponse]
//	@Router			/api/users/_current/avatar [post]
func (c *UserController) UploadAvatar(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	userAuth := ctxuserauth.Get(ctx.UserContext())

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).UploadAvatar")
	}

	file, err := fileHeader.Open()
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).UploadAvatar")
	}
	defer func() { _ = file.Close() }()

	data, readErr := io.ReadAll(file)
	if readErr != nil {
		readErr = errkit.SetCode(readErr, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(readErr).Error()
		return errkit.AddFuncName(readErr, "http.(*UserController).UploadAvatar")
	}
	contentType := http.DetectContentType(data)
	body := io.Reader(bytes.NewReader(data))

	req := dto.UploadAvatarRequest{
		UserID:      userAuth.ID,
		Filename:    fileHeader.Filename,
		ContentType: contentType,
		Size:        fileHeader.Size,
		Body:        body,
	}

	res, err := c.Usecase.UploadAvatar(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).UploadAvatar")
	}

	return response.Data(ctx, http.StatusOK, res)
}

// Ban godoc
//
//	@Summary		Ban a user
//	@Description	Sign the user out, refuse the next login with the reason, and hide the products of the user. Paid orders of the shop that are not shipped are cancelled and refunded. Admins only; an admin cannot be banned.
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Param			id		path		int					true	"User ID"
//	@Param			request	body		dto.BanUserRequest	true	"Ban User Request"
//	@Success		200		{object}	response.WebResponse[bool]
//	@Router			/api/users/{id}/ban [put]
func (c *UserController) Ban(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Ban")
	}
	req := dto.BanUserRequest{}
	if err := ctx.BodyParser(&req); err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Ban")
	}
	req.AdminID, req.UserID = ctxuserauth.Get(ctx.UserContext()).ID, id
	err = c.Usecase.Ban(ctx.UserContext(), req)
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Ban")
	}

	return response.Data(ctx, http.StatusOK, true)
}

// Unban godoc
//
//	@Summary		Remove the ban of a user
//	@Description	Let the user log in again and show the hidden products. Cancelled orders stay cancelled. Admins only.
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Param			id	path		int	true	"User ID"
//	@Success		200	{object}	response.WebResponse[bool]
//	@Router			/api/users/{id}/ban [delete]
func (c *UserController) Unban(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Unban")
	}
	err = c.Usecase.Unban(ctx.UserContext(), dto.UnbanUserRequest{UserID: id})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).Unban")
	}

	return response.Data(ctx, http.StatusOK, true)
}

// ListBanned godoc
//
//	@Summary		List banned users
//	@Description	List the banned users with the reasons. Admins only.
//	@Tags			users
//	@Security		SimpleApiKeyAuth
//	@Param			before_id	query		int	false	"Id of the last user of the previous page"
//	@Param			limit		query		int	false	"Limit"
//	@Success		200			{object}	response.WebResponse[dto.ListBannedUsersResponse]
//	@Router			/api/users/_banned [get]
func (c *UserController) ListBanned(ctx *fiber.Ctx) error {
	span := telemetry.StartController(ctx)
	defer span.End()

	res, err := c.Usecase.ListBanned(ctx.UserContext(), dto.ListBannedUsersRequest{BeforeID: int64(ctx.QueryInt("before_id", 0)), Limit: ctx.QueryInt("limit", 0)})
	if err != nil {
		logkit.Logger.WithContext(ctx.UserContext()).WithError(err).Error()
		return errkit.AddFuncName(err, "http.(*UserController).ListBanned")
	}

	return response.Data(ctx, http.StatusOK, res)
}
