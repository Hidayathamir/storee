package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func DtoRegisterUserRequestToEntityUser(req dto.RegisterUserRequest, user *entity.User, password string) {
	user.Username = req.Username
	user.Name = req.Name
	user.Password = password
	user.Email = req.Email
}

func DtoUpdateUserRequestToEntityUser(req dto.UpdateUserRequest, user *entity.User, password string) {
	if req.Name != "" {
		user.Name = req.Name
	}

	if password != "" {
		user.Password = password
	}

	if req.AvatarURL != nil {
		user.AvatarURL = *req.AvatarURL
	}

	if req.Bio != nil {
		user.Bio = *req.Bio
	}
}

func EntityUserToDtoUserResponse(user entity.User, res *dto.UserResponse) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
	res.Bio = user.Bio
	res.IsAdmin = user.IsAdmin
	res.Email = user.Email
	res.EmailVerifiedAt = user.EmailVerifiedAt
	res.CreatedAt = user.CreatedAt
	res.UpdatedAt = user.UpdatedAt
}

func DtoUserAuthToDtoUserResponse(userAuth dto.UserAuth, res *dto.UserResponse) {
	res.ID = userAuth.ID
	res.Username = userAuth.Username
	res.Name = userAuth.Name
	res.AvatarURL = userAuth.AvatarURL
	res.Bio = userAuth.Bio
	res.IsAdmin = userAuth.IsAdmin
	res.Email = userAuth.Email
	res.EmailVerifiedAt = userAuth.EmailVerifiedAt
	res.CreatedAt = userAuth.CreatedAt
	res.UpdatedAt = userAuth.UpdatedAt
}

func EntityUserToDtoUserLoginResponse(user entity.User, res *dto.UserLoginResponse) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
	res.IsAdmin = user.IsAdmin
	res.CreatedAt = user.CreatedAt
	res.UpdatedAt = user.UpdatedAt
}

func EntityUserToDtoUserAuth(user entity.User, userAuth *dto.UserAuth) {
	userAuth.ID = user.ID
	userAuth.Username = user.Username
	userAuth.Name = user.Name
	userAuth.AvatarURL = user.AvatarURL
	userAuth.Bio = user.Bio
	userAuth.IsAdmin = user.IsAdmin
	userAuth.Email = user.Email
	userAuth.EmailVerifiedAt = user.EmailVerifiedAt
	userAuth.TokenVersion = user.TokenVersion
	userAuth.CreatedAt = user.CreatedAt
	userAuth.UpdatedAt = user.UpdatedAt
	userAuth.DeletedAt = user.DeletedAt
}

func EntityUserToDtoBannedUserResponse(user entity.User, res *dto.BannedUserResponse) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
	res.Reason = user.BanReason
	res.BannedAt = user.BannedAt
}
