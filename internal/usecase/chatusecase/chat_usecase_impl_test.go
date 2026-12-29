package chatusecase_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/chatusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const (
	buyerID  = int64(7)
	sellerID = int64(9)

	lampID     = int64(1)
	draftID    = int64(2)
	strangeID  = int64(3)
	platformID = int64(4)

	png = "\x89PNG\r\n\x1a\n"
)

func newChatUsecase(t *testing.T) (*chatusecase.ChatUsecaseImpl, *mock.ChatRepositoryMock) {
	t.Helper()
	chats := &mock.ChatRepositoryMock{
		CanWriteFunc: func(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
			return true, nil
		},
		FindByClientMessageIDFunc: func(ctx context.Context, db *gorm.DB, chat *entity.Chat, senderID int64, clientMessageID string) (bool, error) {
			return false, nil
		},
		CreateFunc: func(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
			chat.ID = 1
			return nil
		},
	}
	users := &mock.UserRepositoryMock{
		FindByIDFunc: func(ctx context.Context, db *gorm.DB, user *entity.User, id int64) error {
			if id != buyerID && id != sellerID {
				return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
			}
			*user = entity.User{ID: id, Username: "shop", Name: "Shop"}
			return nil
		},
		FindByIDsFunc: func(ctx context.Context, db *gorm.DB, userList *entity.UserList, ids []int64) error {
			for _, id := range ids {
				*userList = append(*userList, entity.User{ID: id, Name: "Shop"})
			}
			return nil
		},
	}
	seller, other, price := sellerID, int64(99), int64(5000)
	products := &mock.ProductRepositoryMock{
		FindByIDsFunc: func(ctx context.Context, db *gorm.DB, productList *entity.ProductList, ids []int64) error {
			all := entity.ProductList{
				{ID: lampID, SellerID: &seller, Status: entity.ProductStatusActive, Name: "Lamp", MinPrice: &price, Images: []entity.ProductImage{{ImageURL: "lamp.jpg"}, {ImageURL: "back.jpg"}}},
				{ID: draftID, SellerID: &seller, Status: entity.ProductStatusDraft},
				{ID: strangeID, SellerID: &other, Status: entity.ProductStatusActive},
				{ID: platformID, Status: entity.ProductStatusActive},
			}
			for _, product := range all {
				if slices.Contains(ids, product.ID) {
					*productList = append(*productList, product)
				}
			}
			return nil
		},
	}
	return chatusecase.NewChatUsecase(config.NewConfig(), nil, chats, users, products, &mock.ChatStorageMock{
		UploadPhotoFunc:   func(ctx context.Context, key string, data []byte) error { return nil },
		DownloadPhotoFunc: func(ctx context.Context, key string) ([]byte, error) { return []byte(png), nil },
	}, &mock.ChatBlockRepositoryMock{
		FindBetweenFunc: func(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error {
			return nil
		},
	}, &mock.ChatPublisherMock{
		PublishChangedFunc: func(ctx context.Context, userIDs []int64) error { return nil },
	}), chats
}

func published(usecase *chatusecase.ChatUsecaseImpl) [][]int64 {
	all := [][]int64{}
	for _, call := range usecase.ChatPublisher.(*mock.ChatPublisherMock).PublishChangedCalls() {
		all = append(all, call.UserIDs)
	}
	return all
}

func TestChatUsecaseImpl_PublishesChanges(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	both := []int64{sellerID, buyerID}
	_, err := usecase.Send(context.Background(), sendRequest())
	require.NoError(t, err)
	require.Equal(t, [][]int64{both}, published(usecase))

	_, err = usecase.SendPhoto(context.Background(), dto.SendChatPhotoRequest{UserID: buyerID, RecipientID: sellerID, ClientMessageID: "p", Data: []byte(png)})
	require.NoError(t, err)
	require.Equal(t, [][]int64{both, both}, published(usecase))

	unread := true
	chats.MarkThreadReadFunc = func(context.Context, *gorm.DB, int64, int64, int64) (bool, error) { return unread, nil }
	read := dto.MarkChatReadRequest{UserID: buyerID, PeerID: sellerID, UpToID: 30}
	require.NoError(t, usecase.MarkRead(context.Background(), read))
	require.Equal(t, [][]int64{both, both, both}, published(usecase))
	unread = false
	require.NoError(t, usecase.MarkRead(context.Background(), read))
	require.Len(t, published(usecase), 3, "nothing changed")

	bad := sendRequest()
	bad.Content = ""
	_, err = usecase.Send(context.Background(), bad)
	require.Error(t, err)
	require.Len(t, published(usecase), 3)
}

func TestChatUsecaseImpl_Send_WorksWithoutTheSignal(t *testing.T) {
	usecase, _ := newChatUsecase(t)
	usecase.ChatPublisher.(*mock.ChatPublisherMock).PublishChangedFunc = func(ctx context.Context, _ []int64) error {
		_, hasLimit := ctx.Deadline()
		require.True(t, hasLimit)
		return errors.New("redis is down")
	}
	_, err := usecase.Send(context.Background(), sendRequest())
	require.NoError(t, err)
}

func sendRequest() dto.SendChatRequest {
	return dto.SendChatRequest{UserID: buyerID, RecipientID: sellerID, Content: "  Is it in stock? ", ClientMessageID: "a"}
}

func TestChatUsecaseImpl_Send(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	res, err := usecase.Send(context.Background(), sendRequest())
	require.NoError(t, err)
	require.Equal(t, "Is it in stock?", res.Content)
	require.Equal(t, sellerID, res.RecipientID)
	require.Len(t, chats.CreateCalls(), 1)
}

func TestChatUsecaseImpl_Send_Refused(t *testing.T) {
	tests := map[string]struct {
		change func(req *dto.SendChatRequest, chats *mock.ChatRepositoryMock)
		code   int
	}{
		"blank":        {func(req *dto.SendChatRequest, _ *mock.ChatRepositoryMock) { req.Content = "  " }, http.StatusBadRequest},
		"too long":     {func(req *dto.SendChatRequest, _ *mock.ChatRepositoryMock) { req.Content = strings.Repeat("a", 2001) }, http.StatusBadRequest},
		"no client id": {func(req *dto.SendChatRequest, _ *mock.ChatRepositoryMock) { req.ClientMessageID = "" }, http.StatusBadRequest},
		"yourself":     {func(req *dto.SendChatRequest, _ *mock.ChatRepositoryMock) { req.RecipientID = buyerID }, http.StatusBadRequest},
		"unknown user": {func(req *dto.SendChatRequest, _ *mock.ChatRepositoryMock) { req.RecipientID = 404 }, http.StatusNotFound},
		"not a shop": {func(_ *dto.SendChatRequest, chats *mock.ChatRepositoryMock) {
			chats.CanWriteFunc = func(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
				return false, nil
			}
		}, http.StatusForbidden},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			usecase, chats := newChatUsecase(t)
			req := sendRequest()
			tt.change(&req, chats)
			_, err := usecase.Send(context.Background(), req)
			require.Equal(t, tt.code, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, chats.CreateCalls())
		})
	}
}

func TestChatUsecaseImpl_Send_ClientMessageIDOfAnotherMessage(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	chats.CreateFunc = func(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
		*chat = entity.Chat{ID: 5, SenderID: buyerID, RecipientID: sellerID, Content: "other"}
		return nil
	}
	_, err := usecase.Send(context.Background(), sendRequest())
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
}

func TestChatUsecaseImpl_Send_Product(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	price := int64(5000)
	req := sendRequest()
	req.ProductID = new(lampID)
	res, err := usecase.Send(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, lampID, *chats.CreateCalls()[0].Chat.ProductID)
	require.Equal(t, &dto.ChatProduct{ID: lampID, Name: "Lamp", ImageURL: "lamp.jpg", Price: &price}, res.Product)

	for _, id := range []int64{draftID, strangeID, platformID, 404} {
		req.ProductID = &id
		_, err := usecase.Send(context.Background(), req)
		require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode, "product %d", id)
	}
	require.Len(t, chats.CreateCalls(), 1)

	chats.CreateFunc = func(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
		chat.ProductID = nil
		return nil
	}
	req.ProductID = new(lampID)
	_, err = usecase.Send(context.Background(), req)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode, "the stored message has no product")
}

func TestChatUsecaseImpl_Send_RepeatedAfterTheShopClosed(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	req := sendRequest()
	req.ProductID = new(draftID)
	chats.FindByClientMessageIDFunc = func(ctx context.Context, db *gorm.DB, chat *entity.Chat, senderID int64, clientMessageID string) (bool, error) {
		*chat = entity.Chat{ID: 5, SenderID: buyerID, RecipientID: sellerID, Content: "Is it in stock?", ProductID: new(draftID)}
		return true, nil
	}
	chats.CanWriteFunc = func(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
		return false, nil
	}
	res, err := usecase.Send(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, int64(5), res.ID)
	require.Empty(t, chats.CreateCalls())
}

func photoRequest() dto.SendChatPhotoRequest {
	return dto.SendChatPhotoRequest{UserID: buyerID, RecipientID: sellerID, ClientMessageID: "a", Data: []byte(png)}
}

func TestChatUsecaseImpl_SendPhoto(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	res, err := usecase.SendPhoto(context.Background(), photoRequest())
	require.NoError(t, err)
	require.True(t, res.HasPhoto)
	require.Empty(t, res.Content)
	uploads := usecase.ChatStorage.(*mock.ChatStorageMock).UploadPhotoCalls()
	require.Len(t, uploads, 1)
	require.Equal(t, *chats.CreateCalls()[0].Chat.PhotoKey, uploads[0].Key)
	require.Equal(t, []byte(png), uploads[0].Data)
}

func TestChatUsecaseImpl_SendPhoto_Refused(t *testing.T) {
	stored := func(chat entity.Chat) func(*dto.SendChatPhotoRequest, *mock.ChatRepositoryMock) {
		return func(_ *dto.SendChatPhotoRequest, chats *mock.ChatRepositoryMock) {
			chats.FindByClientMessageIDFunc = func(ctx context.Context, db *gorm.DB, found *entity.Chat, senderID int64, clientMessageID string) (bool, error) {
				*found = chat
				return true, nil
			}
		}
	}
	tests := map[string]struct {
		change func(req *dto.SendChatPhotoRequest, chats *mock.ChatRepositoryMock)
		code   int
	}{
		"empty":       {func(req *dto.SendChatPhotoRequest, _ *mock.ChatRepositoryMock) { req.Data = nil }, http.StatusBadRequest},
		"not a photo": {func(req *dto.SendChatPhotoRequest, _ *mock.ChatRepositoryMock) { req.Data = []byte("<html>") }, http.StatusBadRequest},
		"too big": {func(req *dto.SendChatPhotoRequest, _ *mock.ChatRepositoryMock) {
			req.Data = append(req.Data, make([]byte, 10<<20)...)
		}, http.StatusBadRequest},
		"no client id": {func(req *dto.SendChatPhotoRequest, _ *mock.ChatRepositoryMock) { req.ClientMessageID = "" }, http.StatusBadRequest},
		"yourself":     {func(req *dto.SendChatPhotoRequest, _ *mock.ChatRepositoryMock) { req.RecipientID = buyerID }, http.StatusBadRequest},
		"not a shop": {func(_ *dto.SendChatPhotoRequest, chats *mock.ChatRepositoryMock) {
			chats.CanWriteFunc = func(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
				return false, nil
			}
		}, http.StatusForbidden},
		"id of a text":       {stored(entity.Chat{RecipientID: sellerID, Content: "hi"}), http.StatusConflict},
		"id of another chat": {stored(entity.Chat{RecipientID: 99, PhotoKey: new("k")}), http.StatusConflict},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			usecase, chats := newChatUsecase(t)
			req := photoRequest()
			tt.change(&req, chats)
			_, err := usecase.SendPhoto(context.Background(), req)
			require.Equal(t, tt.code, errkit.GetHTTPError(err).HTTPCode)
			require.Empty(t, chats.CreateCalls())
			require.Empty(t, usecase.ChatStorage.(*mock.ChatStorageMock).UploadPhotoCalls())
		})
	}
}

func TestChatUsecaseImpl_SendPhoto_BlockedDuringTheUpload(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	photos := usecase.ChatStorage.(*mock.ChatStorageMock)
	usecase.ChatBlockRepository.(*mock.ChatBlockRepositoryMock).FindBetweenFunc = func(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error {
		if len(photos.UploadPhotoCalls()) > 0 {
			*blockList = entity.ChatBlockList{{BlockerID: sellerID, BlockedID: buyerID}}
		}
		return nil
	}
	_, err := usecase.SendPhoto(context.Background(), photoRequest())
	require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
	require.Len(t, photos.UploadPhotoCalls(), 1)
	require.Empty(t, chats.CreateCalls())
}

func TestChatUsecaseImpl_SendPhoto_SameIDWithAnotherPhoto(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	first, err := usecase.SendPhoto(context.Background(), photoRequest())
	require.NoError(t, err)
	stored := *chats.CreateCalls()[0].Chat
	chats.CreateFunc = func(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
		*chat = stored
		return nil
	}
	again, err := usecase.SendPhoto(context.Background(), photoRequest())
	require.NoError(t, err)
	require.Equal(t, first.ID, again.ID)

	other := photoRequest()
	other.Data = []byte(png + "other")
	_, err = usecase.SendPhoto(context.Background(), other)
	require.Equal(t, http.StatusConflict, errkit.GetHTTPError(err).HTTPCode)
	uploads := usecase.ChatStorage.(*mock.ChatStorageMock).UploadPhotoCalls()
	require.Equal(t, uploads[0].Key, uploads[1].Key)
	require.NotEqual(t, uploads[0].Key, uploads[2].Key, "the first photo stays")
}

func TestChatUsecaseImpl_SendPhoto_NoMessageWithoutTheFile(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	boom := errors.New("boom")
	usecase.ChatStorage = &mock.ChatStorageMock{UploadPhotoFunc: func(context.Context, string, []byte) error { return boom }}
	_, err := usecase.SendPhoto(context.Background(), photoRequest())
	require.ErrorIs(t, err, boom)
	require.Empty(t, chats.CreateCalls())
}

func TestChatUsecaseImpl_GetPhoto(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	chat := entity.Chat{ID: 5, PhotoKey: new("7/abc")}
	chats.FindByIDOfUserFunc = func(ctx context.Context, db *gorm.DB, found *entity.Chat, id int64, userID int64) error {
		require.Equal(t, []int64{5, buyerID}, []int64{id, userID})
		*found = chat
		return nil
	}
	req := dto.GetChatPhotoRequest{UserID: buyerID, ID: 5}
	res, err := usecase.GetPhoto(context.Background(), req)
	require.NoError(t, err)
	require.Equal(t, "image/png", res.ContentType)
	require.Equal(t, "7/abc", usecase.ChatStorage.(*mock.ChatStorageMock).DownloadPhotoCalls()[0].Key)

	chat.PhotoKey = nil
	_, err = usecase.GetPhoto(context.Background(), req)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestChatUsecaseImpl_ListConversations(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	chats.ListConversationsFunc = func(ctx context.Context, db *gorm.DB, list *entity.ConversationList, userID int64, beforeID int64, limit int) error {
		require.Equal(t, 3, limit)
		*list = entity.ConversationList{
			{Chat: entity.Chat{ID: 30, SenderID: sellerID, RecipientID: buyerID}, UnreadCount: 2},
			{Chat: entity.Chat{ID: 20, SenderID: buyerID, RecipientID: 11}},
			{Chat: entity.Chat{ID: 10, SenderID: buyerID, RecipientID: 12}},
		}
		return nil
	}
	res, err := usecase.ListConversations(context.Background(), dto.ListConversationsRequest{UserID: buyerID, Limit: 2})
	require.NoError(t, err)
	require.True(t, res.HasMore)
	require.Len(t, res.Items, 2)
	require.Equal(t, sellerID, res.Items[0].Peer.ID)
	require.Equal(t, int64(2), res.Items[0].UnreadCount)
	require.Equal(t, int64(11), res.Items[1].Peer.ID)
}

func TestChatUsecaseImpl_GetThread(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	chats.FindThreadFunc = func(ctx context.Context, db *gorm.DB, list *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error {
		require.Equal(t, 31, limit)
		*list = entity.ChatList{
			{ID: 3, SenderID: buyerID, RecipientID: sellerID, ProductID: new(draftID)},
			{ID: 2, SenderID: sellerID, RecipientID: buyerID, ProductID: new(lampID)},
			{ID: 1, SenderID: buyerID, RecipientID: sellerID},
		}
		return nil
	}
	res, err := usecase.GetThread(context.Background(), dto.GetThreadRequest{UserID: buyerID, PeerID: sellerID})
	require.NoError(t, err)
	require.False(t, res.HasMore)
	require.Len(t, res.Items, 3)
	require.Equal(t, draftID, *res.Items[0].ProductID)
	require.Nil(t, res.Items[0].Product, "a product that is not for sale any more")
	require.Equal(t, "Lamp", res.Items[1].Product.Name)
	require.Nil(t, res.Items[2].Product)
	require.Equal(t, "Shop", res.Peer.Name)

	_, err = usecase.GetThread(context.Background(), dto.GetThreadRequest{UserID: buyerID, PeerID: 404})
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
}

func TestChatUsecaseImpl_MarkReadAndUnreadCount(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	chats.MarkThreadReadFunc = func(ctx context.Context, db *gorm.DB, userID int64, peerID int64, upToID int64) (bool, error) {
		require.Equal(t, []int64{buyerID, sellerID, 30}, []int64{userID, peerID, upToID})
		return true, nil
	}
	chats.CountUnreadFunc = func(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
		return 4, nil
	}
	require.NoError(t, usecase.MarkRead(context.Background(), dto.MarkChatReadRequest{UserID: buyerID, PeerID: sellerID, UpToID: 30}))
	require.Error(t, usecase.MarkRead(context.Background(), dto.MarkChatReadRequest{UserID: buyerID, PeerID: sellerID}))
	res, err := usecase.UnreadCount(context.Background(), dto.GetUnreadCountRequest{UserID: buyerID})
	require.NoError(t, err)
	require.Equal(t, int64(4), res.UnreadCount)
}

func TestChatUsecaseImpl_RepositoryErrors(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	boom := errors.New("boom")
	chats.ListConversationsFunc = func(context.Context, *gorm.DB, *entity.ConversationList, int64, int64, int) error { return boom }
	chats.FindThreadFunc = func(context.Context, *gorm.DB, *entity.ChatList, int64, int64, int64, int) error { return boom }
	chats.MarkThreadReadFunc = func(context.Context, *gorm.DB, int64, int64, int64) (bool, error) { return false, boom }
	chats.CountUnreadFunc = func(context.Context, *gorm.DB, int64) (int64, error) { return 0, boom }
	ctx := context.Background()

	_, err := usecase.ListConversations(ctx, dto.ListConversationsRequest{UserID: buyerID})
	require.ErrorIs(t, err, boom)
	_, err = usecase.GetThread(ctx, dto.GetThreadRequest{UserID: buyerID, PeerID: sellerID})
	require.ErrorIs(t, err, boom)
	require.ErrorIs(t, usecase.MarkRead(ctx, dto.MarkChatReadRequest{UserID: buyerID, PeerID: sellerID, UpToID: 1}), boom)
	_, err = usecase.UnreadCount(ctx, dto.GetUnreadCountRequest{UserID: buyerID})
	require.ErrorIs(t, err, boom)
}

func TestChatUsecaseMwLogger_DoesNotLogTheMessage(t *testing.T) {
	out := &bytes.Buffer{}
	oldOut, oldLevel := logkit.Logger.Out, logkit.Logger.GetLevel()
	logkit.Logger.SetOutput(out)
	logkit.Logger.SetLevel(logrus.DebugLevel)
	defer func() {
		logkit.Logger.SetOutput(oldOut)
		logkit.Logger.SetLevel(oldLevel)
	}()

	usecase, _ := newChatUsecase(t)
	_, err := chatusecase.NewChatUsecaseMwLogger(usecase).Send(context.Background(), sendRequest())
	require.NoError(t, err)
	require.Contains(t, out.String(), "ChatUsecaseMwLogger")
	require.NotContains(t, out.String(), "in stock")
}

func TestChatUsecaseImpl_Block(t *testing.T) {
	usecase, chats := newChatUsecase(t)
	blocks := usecase.ChatBlockRepository.(*mock.ChatBlockRepositoryMock)
	blocks.CreateFunc = func(ctx context.Context, db *gorm.DB, block *entity.ChatBlock) error {
		require.Equal(t, entity.ChatBlock{BlockerID: buyerID, BlockedID: sellerID}, *block)
		return nil
	}
	blocks.DeleteFunc = func(ctx context.Context, db *gorm.DB, blockerID int64, blockedID int64) error {
		require.Equal(t, []int64{buyerID, sellerID}, []int64{blockerID, blockedID})
		return nil
	}
	ctx := context.Background()
	req := dto.BlockChatRequest{UserID: buyerID, PeerID: sellerID}
	require.NoError(t, usecase.Block(ctx, req))
	require.NoError(t, usecase.Unblock(ctx, req))
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(usecase.Block(ctx, dto.BlockChatRequest{UserID: buyerID, PeerID: buyerID})).HTTPCode)
	require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(usecase.Block(ctx, dto.BlockChatRequest{UserID: buyerID, PeerID: 404})).HTTPCode)
	require.Len(t, blocks.CreateCalls(), 1)

	chats.FindThreadFunc = func(context.Context, *gorm.DB, *entity.ChatList, int64, int64, int64, int) error { return nil }
	for blocker, message := range map[int64]string{buyerID: "you blocked this user", sellerID: "this user does not get messages from you"} {
		blocks.FindBetweenFunc = func(ctx context.Context, db *gorm.DB, blockList *entity.ChatBlockList, userID int64, peerID int64) error {
			*blockList = entity.ChatBlockList{{BlockerID: blocker, BlockedID: buyerID + sellerID - blocker}}
			return nil
		}
		_, err := usecase.Send(ctx, sendRequest())
		require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
		require.Equal(t, message, errkit.GetHTTPError(err).Message)
		_, err = usecase.SendPhoto(ctx, photoRequest())
		require.Equal(t, http.StatusForbidden, errkit.GetHTTPError(err).HTTPCode)
		thread, err := usecase.GetThread(ctx, dto.GetThreadRequest{UserID: buyerID, PeerID: sellerID})
		require.NoError(t, err)
		require.Equal(t, blocker == buyerID, thread.Blocked, "the peer's block is not shown")
	}
	require.Empty(t, chats.CreateCalls())
}
