package dto

type AddReturnPhotoRequest struct {
	OrderID int64  `json:"-" validate:"required"`
	UserID  int64  `json:"-" validate:"required"`
	Data    []byte `json:"-" validate:"required"`
}

type AddReturnPhotoResponse struct {
	ID int64 `json:"id"`
}

type GetReturnPhotoRequest struct {
	Actor   Actor `json:"-"`
	OrderID int64 `json:"-" validate:"required"`
	ID      int64 `json:"-" validate:"required"`
}

// PhotoResponse is a private photo that the API sends itself.
type PhotoResponse struct {
	Data        []byte
	ContentType string
}
