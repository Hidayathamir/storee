package dto

import "time"

type ChatResponse struct {
	ID          int64      `json:"id"`
	SenderID    int64      `json:"sender_id"`
	RecipientID int64      `json:"recipient_id"`
	Content     string     `json:"content"`
	ReadAt      *time.Time `json:"read_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ChatPeer is the other user of a conversation.
type ChatPeer struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// SendChatRequest sends a message. A request with a ClientMessageID that the sender
// used before returns the stored message.
type SendChatRequest struct {
	UserID          int64  `json:"-"                 validate:"required"`
	RecipientID     int64  `json:"recipient_id"      validate:"required,min=1"`
	Content         string `json:"content"           validate:"required,max=2000"`
	ClientMessageID string `json:"client_message_id" validate:"required,max=64"`
}

// ListConversationsRequest lists the conversations of a user, newest first. BeforeID
// is the id of the last message of the previous page.
type ListConversationsRequest struct {
	UserID   int64 `json:"-"         validate:"required"`
	BeforeID int64 `json:"before_id" validate:"min=0"`
	Limit    int   `json:"limit"     validate:"min=0"`
}

type ConversationResponse struct {
	Peer        ChatPeer     `json:"peer"`
	LastChat    ChatResponse `json:"last_chat"`
	UnreadCount int64        `json:"unread_count"`
}

type ListConversationsResponse struct {
	Items   []ConversationResponse `json:"items"`
	HasMore bool                   `json:"has_more"`
}

// GetThreadRequest lists the messages with one peer, newest first.
type GetThreadRequest struct {
	UserID   int64 `json:"-"         validate:"required"`
	PeerID   int64 `json:"-"         validate:"required,min=1"`
	BeforeID int64 `json:"before_id" validate:"min=0"`
	Limit    int   `json:"limit"     validate:"min=0"`
}

type ThreadResponse struct {
	Peer    ChatPeer       `json:"peer"`
	Items   []ChatResponse `json:"items"`
	HasMore bool           `json:"has_more"`
}

// MarkChatReadRequest marks the messages of a peer as read, up to the last one that
// the user saw.
type MarkChatReadRequest struct {
	UserID int64 `json:"-"        validate:"required"`
	PeerID int64 `json:"-"        validate:"required,min=1"`
	UpToID int64 `json:"up_to_id" validate:"required,min=1"`
}
