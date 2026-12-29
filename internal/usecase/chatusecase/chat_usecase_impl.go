package chatusecase

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

const (
	defaultListLimit = 30
	maxListLimit     = 100
)

func (u *ChatUsecaseImpl) Send(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error) {
	req.Content = strings.TrimSpace(req.Content)
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	if req.RecipientID == req.UserID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cannot write to yourself"), http.StatusBadRequest), "you cannot write to yourself")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}

	recipient := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &recipient, req.RecipientID); err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	ok, err := u.ChatRepository.CanWrite(ctx, u.DB, req.UserID, req.RecipientID)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	if !ok {
		err := errkit.SetMessage(errkit.SetCode(errors.New("recipient is not a shop or a customer"), http.StatusForbidden), "you can write only to a shop or to your customers")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}

	chat := entity.Chat{SenderID: req.UserID, RecipientID: req.RecipientID, Content: req.Content, ClientMessageID: req.ClientMessageID}
	if err := u.ChatRepository.Create(ctx, u.DB, &chat); err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	if chat.RecipientID != req.RecipientID || chat.Content != req.Content {
		err := errkit.SetMessage(errkit.SetCode(errors.New("client message id already used"), http.StatusConflict), "client_message_id was used for another message")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}

	res := dto.ChatResponse{}
	converter.EntityChatToDtoChatResponse(chat, &res)
	return res, nil
}

func (u *ChatUsecaseImpl) ListConversations(ctx context.Context, req dto.ListConversationsRequest) (dto.ListConversationsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListConversationsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).ListConversations")
	}
	limit := listLimit(req.Limit)
	conversations := entity.ConversationList{}
	if err := u.ChatRepository.ListConversations(ctx, u.DB, &conversations, req.UserID, req.BeforeID, limit+1); err != nil {
		return dto.ListConversationsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).ListConversations")
	}
	res := dto.ListConversationsResponse{Items: make([]dto.ConversationResponse, 0, len(conversations)), HasMore: len(conversations) > limit}
	if res.HasMore {
		conversations = conversations[:limit]
	}
	if len(conversations) == 0 {
		return res, nil
	}

	peerIDs := make([]int64, 0, len(conversations))
	for _, conversation := range conversations {
		peerIDs = append(peerIDs, conversation.PeerID(req.UserID))
	}
	users := entity.UserList{}
	if err := u.UserRepository.FindByIDs(ctx, u.DB, &users, peerIDs); err != nil {
		return dto.ListConversationsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).ListConversations")
	}
	userByID := make(map[int64]entity.User, len(users))
	for _, user := range users {
		userByID[user.ID] = user
	}
	for i, conversation := range conversations {
		item := dto.ConversationResponse{UnreadCount: conversation.UnreadCount}
		converter.EntityUserToDtoChatPeer(userByID[peerIDs[i]], &item.Peer)
		item.Peer.ID = peerIDs[i]
		converter.EntityChatToDtoChatResponse(conversation.Chat, &item.LastChat)
		res.Items = append(res.Items, item)
	}
	return res, nil
}

func (u *ChatUsecaseImpl) GetThread(ctx context.Context, req dto.GetThreadRequest) (dto.ThreadResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	peer := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &peer, req.PeerID); err != nil {
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	limit := listLimit(req.Limit)
	chats := entity.ChatList{}
	if err := u.ChatRepository.FindThread(ctx, u.DB, &chats, req.UserID, req.PeerID, req.BeforeID, limit+1); err != nil {
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	res := dto.ThreadResponse{Items: make([]dto.ChatResponse, 0, len(chats)), HasMore: len(chats) > limit}
	if res.HasMore {
		chats = chats[:limit]
	}
	converter.EntityUserToDtoChatPeer(peer, &res.Peer)
	for _, chat := range chats {
		item := dto.ChatResponse{}
		converter.EntityChatToDtoChatResponse(chat, &item)
		res.Items = append(res.Items, item)
	}
	return res, nil
}

func (u *ChatUsecaseImpl) MarkRead(ctx context.Context, req dto.MarkChatReadRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).MarkRead")
	}
	if err := u.ChatRepository.MarkThreadRead(ctx, u.DB, req.UserID, req.PeerID, req.UpToID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).MarkRead")
	}
	return nil
}

func (u *ChatUsecaseImpl) UnreadCount(ctx context.Context, req dto.GetUnreadCountRequest) (dto.UnreadCountResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.UnreadCountResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).UnreadCount")
	}
	count, err := u.ChatRepository.CountUnread(ctx, u.DB, req.UserID)
	if err != nil {
		return dto.UnreadCountResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).UnreadCount")
	}
	return dto.UnreadCountResponse{UnreadCount: count}, nil
}

func listLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	return min(limit, maxListLimit)
}
