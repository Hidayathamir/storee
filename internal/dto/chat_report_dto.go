package dto

import "time"

// CreateChatReportRequest reports the messages of a peer to the admins.
type CreateChatReportRequest struct {
	UserID int64  `json:"-"      validate:"required"`
	PeerID int64  `json:"-"      validate:"required,min=1"`
	Reason string `json:"reason" validate:"required,oneof=spam fraud abuse other"`
	Note   string `json:"note"   validate:"max=1000"`
}

// ListChatReportsRequest lists open or resolved reports, newest first. BeforeID is the
// id of the last report of the previous page.
type ListChatReportsRequest struct {
	AdminID  int64 `json:"-"         validate:"required"`
	Resolved bool  `json:"resolved"`
	BeforeID int64 `json:"before_id" validate:"min=0"`
	Limit    int   `json:"limit"     validate:"min=0"`
}

type ChatReportRequest struct {
	AdminID int64 `json:"-" validate:"required"`
	ID      int64 `json:"-" validate:"required,min=1"`
}

type GetChatReportPhotoRequest struct {
	AdminID int64 `json:"-" validate:"required"`
	ID      int64 `json:"-" validate:"required,min=1"`
	ChatID  int64 `json:"-" validate:"required,min=1"`
}

type ChatReportResponse struct {
	ID             int64      `json:"id"`
	Reporter       ChatPeer   `json:"reporter"`
	Reported       ChatPeer   `json:"reported"`
	ReportedBanned bool       `json:"reported_banned"`
	Reason         string     `json:"reason"`
	Note           string     `json:"note"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type ListChatReportsResponse struct {
	Items   []ChatReportResponse `json:"items"`
	HasMore bool                 `json:"has_more"`
}

// ChatReportDetailResponse has the last messages before the report, newest first.
type ChatReportDetailResponse struct {
	Report ChatReportResponse `json:"report"`
	Chats  []ChatResponse     `json:"chats"`
}
