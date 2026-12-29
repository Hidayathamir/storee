package chatusecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 30
	maxListLimit     = 100
	maxPhotoBytes    = 10 << 20
)

var photoTypes = []string{"image/jpeg", "image/png", "image/webp", "image/gif"}

func (u *ChatUsecaseImpl) Send(ctx context.Context, req dto.SendChatRequest) (dto.ChatResponse, error) {
	req.Content = strings.TrimSpace(req.Content)
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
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
		u.publishChanged(ctx, chat.RecipientID, chat.SenderID)
	}
	if chat.RecipientID != req.RecipientID || chat.Content != req.Content || !sameID(chat.ProductID, req.ProductID) || chat.PhotoKey != nil {
		err := errkit.SetMessage(errkit.SetCode(errors.New("client message id already used"), http.StatusConflict), "client_message_id was used for another message")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}

	cards, err := productCards(ctx, u.DB, u.ProductRepository, chat)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Send")
	}
	return chatResponse(chat, cards), nil
}

// SendPhoto stores a photo as its own message.
func (u *ChatUsecaseImpl) SendPhoto(ctx context.Context, req dto.SendChatPhotoRequest) (dto.ChatResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
	}
	if len(req.Data) > maxPhotoBytes || !slices.Contains(photoTypes, http.DetectContentType(req.Data)) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("not an allowed photo"), http.StatusBadRequest), "send a JPEG, PNG, WebP or GIF photo of up to 10 MB")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
	}

	// The reason the key comes from the client id and the photo is because a repeated request then replaces its own file, and never the file of another photo.
	key := fmt.Sprintf("%d/%x", req.UserID, sha256.Sum256(append([]byte(req.ClientMessageID+"\n"), req.Data...)))
	chat := entity.Chat{SenderID: req.UserID, RecipientID: req.RecipientID, ClientMessageID: req.ClientMessageID, PhotoKey: &key}
	repeated, err := u.ChatRepository.FindByClientMessageID(ctx, u.DB, &chat, req.UserID, req.ClientMessageID)
	if err != nil {
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
	}
	if !repeated {
		if err := u.checkNew(ctx, chat); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
		}
		if err := u.ChatStorage.UploadPhoto(ctx, key, req.Data); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
		}
		// The reason the block is checked again is because the recipient can block the sender during a slow upload.
		if err := u.checkBlock(ctx, chat); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
		}
		if err := u.ChatRepository.Create(ctx, u.DB, &chat); err != nil {
			return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
		}
		u.publishChanged(ctx, chat.RecipientID, chat.SenderID)
	}
	if chat.RecipientID != req.RecipientID || chat.PhotoKey == nil || *chat.PhotoKey != key {
		err := errkit.SetMessage(errkit.SetCode(errors.New("client message id already used"), http.StatusConflict), "client_message_id was used for another message")
		return dto.ChatResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).SendPhoto")
	}
	return chatResponse(chat, nil), nil
}

// GetPhoto returns the photo of a message that the user sent or received.
func (u *ChatUsecaseImpl) GetPhoto(ctx context.Context, req dto.GetChatPhotoRequest) (dto.ChatPhotoResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetPhoto")
	}
	chat := entity.Chat{}
	if err := u.ChatRepository.FindByIDOfUser(ctx, u.DB, &chat, req.ID, req.UserID); err != nil {
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetPhoto")
	}
	if chat.PhotoKey == nil {
		err := errkit.SetCode(errors.New("message has no photo"), http.StatusNotFound)
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetPhoto")
	}
	data, err := u.ChatStorage.DownloadPhoto(ctx, *chat.PhotoKey)
	if err != nil {
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetPhoto")
	}
	return dto.ChatPhotoResponse{Data: data, ContentType: http.DetectContentType(data)}, nil
}

// checkNew refuses a message to a user that the sender may not write to, and a
// product that is not for sale by one of the two users.
func (u *ChatUsecaseImpl) checkNew(ctx context.Context, chat entity.Chat) error {
	if chat.RecipientID == chat.SenderID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cannot write to yourself"), http.StatusBadRequest), "you cannot write to yourself")
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	recipient := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &recipient, chat.RecipientID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	if err := u.checkBlock(ctx, chat); err != nil {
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
	cards, err := productCards(ctx, u.DB, u.ProductRepository, chat)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	if chat.ProductID != nil && cards[*chat.ProductID] == nil {
		err := errkit.SetMessage(errkit.SetCode(errors.New("product is not for sale in this chat"), http.StatusNotFound), "product not found")
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkNew")
	}
	return nil
}

func (u *ChatUsecaseImpl) checkBlock(ctx context.Context, chat entity.Chat) error {
	blocks := entity.ChatBlockList{}
	if err := u.ChatBlockRepository.FindBetween(ctx, u.DB, &blocks, chat.SenderID, chat.RecipientID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkBlock")
	}
	if len(blocks) > 0 {
		message := "this user does not get messages from you"
		if blockedBy(blocks, chat.SenderID) {
			message = "you blocked this user"
		}
		err := errkit.SetMessage(errkit.SetCode(errors.New("chat is blocked"), http.StatusForbidden), message)
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).checkBlock")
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
	blocks := entity.ChatBlockList{}
	if err := u.ChatBlockRepository.FindBetween(ctx, u.DB, &blocks, req.UserID, req.PeerID); err != nil {
		return dto.ThreadResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).GetThread")
	}
	res.Blocked = blockedBy(blocks, req.UserID)
	cards, err := productCards(ctx, u.DB, u.ProductRepository, chats...)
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
	changed, err := u.ChatRepository.MarkThreadRead(ctx, u.DB, req.UserID, req.PeerID, req.UpToID)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).MarkRead")
	}
	if changed {
		u.publishChanged(ctx, req.PeerID, req.UserID)
	}
	return nil
}

// publishChanged tells the open pages of the users to load their chats again.
func (u *ChatUsecaseImpl) publishChanged(ctx context.Context, userIDs ...int64) {
	// The reason the error is only logged is because the message is stored already, and the pages also ask for changes by themselves.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	if err := u.ChatPublisher.PublishChanged(ctx, userIDs); err != nil {
		logkit.Logger.WithContext(ctx).WithError(err).Warn("could not publish a chat change")
	}
}

// Block stops the messages between the user and the peer, in both directions.
func (u *ChatUsecaseImpl) Block(ctx context.Context, req dto.BlockChatRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Block")
	}
	if req.PeerID == req.UserID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("cannot block yourself"), http.StatusBadRequest), "you cannot block yourself")
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Block")
	}
	peer := entity.User{}
	if err := u.UserRepository.FindByID(ctx, u.DB, &peer, req.PeerID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Block")
	}
	if err := u.ChatBlockRepository.Create(ctx, u.DB, &entity.ChatBlock{BlockerID: req.UserID, BlockedID: req.PeerID}); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Block")
	}
	return nil
}

// Unblock removes only the block of the user, not a block of the peer.
func (u *ChatUsecaseImpl) Unblock(ctx context.Context, req dto.BlockChatRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Unblock")
	}
	if err := u.ChatBlockRepository.Delete(ctx, u.DB, req.UserID, req.PeerID); err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatUsecaseImpl).Unblock")
	}
	return nil
}

func blockedBy(blocks entity.ChatBlockList, userID int64) bool {
	return slices.ContainsFunc(blocks, func(block entity.ChatBlock) bool { return block.BlockerID == userID })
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
func productCards(ctx context.Context, db *gorm.DB, repo repository.ProductRepository, chats ...entity.Chat) (map[int64]*dto.ChatProduct, error) {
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
	if err := repo.FindByIDs(ctx, db, &products, ids); err != nil {
		return nil, errkit.AddFuncName(err, "chatusecase.productCards")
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
