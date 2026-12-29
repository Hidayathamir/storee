package dto

import "time"

// ChatResponse is one message. Product is null when the message has no ProductID, or
// when the product is not for sale any more. A message with HasPhoto has no Content; get
// the photo at /api/chats/photos/{id}. The list of conversations does not fill it.
type ChatResponse struct {
	ID          int64        `json:"id"`
	SenderID    int64        `json:"sender_id"`
	RecipientID int64        `json:"recipient_id"`
	Content     string       `json:"content"`
	ProductID   *int64       `json:"product_id"`
	Product     *ChatProduct `json:"product"`
	HasPhoto    bool         `json:"has_photo"`
	ReadAt      *time.Time   `json:"read_at"`
	CreatedAt   time.Time    `json:"created_at"`
}

// ChatProduct is the product card of a message. Price is the lowest price of its
// variants.
type ChatProduct struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ImageURL string `json:"image_url"`
	Price    *int64 `json:"price"`
}

// ChatPeer is the other user of a conversation.
type ChatPeer struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

// SendChatRequest sends a message. A request with a ClientMessageID that the sender
// used before returns the stored message. ProductID attaches an active product of one
// of the two users.
type SendChatRequest struct {
	UserID          int64  `json:"-"                 validate:"required"`
	RecipientID     int64  `json:"recipient_id"      validate:"required,min=1"`
	Content         string `json:"content"           validate:"required,max=2000"`
	ClientMessageID string `json:"client_message_id" validate:"required,max=64"`
	ProductID       *int64 `json:"product_id"        validate:"omitempty,min=1"`
}

// SendChatPhotoRequest sends a photo as its own message. ClientMessageID works as in
// SendChatRequest.
type SendChatPhotoRequest struct {
	UserID          int64  `json:"-" validate:"required"`
	RecipientID     int64  `json:"-" validate:"required,min=1"`
	ClientMessageID string `json:"-" validate:"required,max=64"`
	Data            []byte `json:"-" validate:"required"`
}

type GetChatPhotoRequest struct {
	UserID int64 `json:"-" validate:"required"`
	ID     int64 `json:"-" validate:"required,min=1"`
}

type ChatPhotoResponse struct {
	Data        []byte
	ContentType string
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

// ThreadResponse has Blocked when the current user blocked the peer.
type ThreadResponse struct {
	Peer    ChatPeer       `json:"peer"`
	Blocked bool           `json:"blocked"`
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

// BlockChatRequest blocks or unblocks a peer.
type BlockChatRequest struct {
	UserID int64 `json:"-" validate:"required"`
	PeerID int64 `json:"-" validate:"required,min=1"`
}
