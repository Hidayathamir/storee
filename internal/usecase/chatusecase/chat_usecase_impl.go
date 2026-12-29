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

	// The reason a repeated message skips the checks is because the shop or the product can be gone since the first request.
	chat := entity.Chat{SenderID: req.UserID, RecipientID: req.RecipientID, Content: req.Content, ClientMessageID: req.ClientMessageID, ProductID: req.ProductID}
	repeated, err := u.ChatRepository.FindByClientMessageID(ctx, u.DB, &chat, req.UserID, req.ClientMessageID)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	if !repeated {
		if err := u.checkNew(ctx, chat); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
		}
		if err := u.ChatRepository.Create(ctx, u.DB, &chat); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
		}
	}
	if chat.RecipientID != req.RecipientID || chat.Content != req.Content || !sameID(chat.ProductID, req.ProductID) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("client message id already used"), http.StatusConflict), "client_message_id was used for another message")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}

	cards, err := u.productCards(ctx, chat)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	return chatResponse(chat, cards), nil
}

// checkNew refuses a message to a user that the sender may not write to, and a
// product that is not for sale by one of the two users.
func (u *ChatUsecaseImpl) checkNew(ctx context.Context, chat entity.Chat) error {
	recipient := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &recipient, chat.RecipientID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	ok, err := u.ChatRepository.CanWrite(ctx, u.DB, chat.SenderID, chat.RecipientID)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	if !ok {
		err := errkit.SetMessage(errkit.SetCode(errors.New("recipient is not a shop or a customer"), http.StatusForbidden), "you can write only to a shop or to your customers")
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	cards, err := u.productCards(ctx, chat)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	if chat.ProductID != nil && cards[*chat.ProductID] == nil {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product is not for sale in this chat"), http.StatusNotFound), "product not found")
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	return nil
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
	cards, err := u.productCards(ctx, chats...)
	if err != nil {
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	converter.EntityUserToDtoChatPeer(peer, &res.Peer)
	for _, chat := range chats {
		res.Items = append(res.Items, chatResponse(chat, cards))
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

// productCards returns the products of the messages by id. It leaves out a product
// that is not active, or that belongs to neither the sender nor the recipient.
func (u *ChatUsecaseImpl) productCards(ctx context.Context, chats ...entity.Chat) (map[int64]*dto.ChatProduct, error) {
	chatByProductID := map[int64]entity.Chat{}
	ids := []int64{}
	for _, chat := range chats {
		if chat.ProductID == nil {
			continue
		}
		if _, ok := chatByProductID[*chat.ProductID]; !ok {
			ids = append(ids, *chat.ProductID)
		}
		chatByProductID[*chat.ProductID] = chat
	}
	cards := map[int64]*dto.ChatProduct{}
	if len(ids) == 0 {
		return cards, nil
	}
	products := entity.ProductList{}
	if err := u.ProductRepository.FindByIDs(ctx, u.DB, &products, ids); err != nil {
		return nil, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).productCards")
	}
	for _, product := range products {
		chat := chatByProductID[product.ID]
		if product.Status != entity.ProductStatusActive || (!sameID(product.SellerID, &chat.SenderID) && !sameID(product.SellerID, &chat.RecipientID)) {
			continue
		}
		card := dto.ChatProduct{}
		converter.EntityProductToDtoChatProduct(product, &card)
		cards[product.ID] = &card
	}
	return cards, nil
}

func chatResponse(chat entity.Chat, cards map[int64]*dto.ChatProduct) dto.ChatResponse {
	res := dto.ChatResponse{}
	converter.EntityChatToDtoChatResponse(chat, &res)
	if chat.ProductID != nil {
		res.Product = cards[*chat.ProductID]
	}
	return res
}

func sameID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func listLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	return min(limit, maxListLimit)
}
