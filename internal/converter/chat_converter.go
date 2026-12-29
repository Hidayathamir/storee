package converter

import (
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
)

func EntityChatToDtoChatResponse(chat entity.Chat, res *dto.ChatResponse) {
	res.ID = chat.ID
	res.SenderID = chat.SenderID
	res.RecipientID = chat.RecipientID
	res.Content = chat.Content
	res.ReadAt = chat.ReadAt
	res.CreatedAt = chat.CreatedAt
}

func EntityUserToDtoChatPeer(user entity.User, res *dto.ChatPeer) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
}
