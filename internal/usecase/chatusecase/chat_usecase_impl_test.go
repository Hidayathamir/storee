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
	return chatusecase.NewChatUsecase(config.NewConfig(), nil, chats, users, products), chats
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
	chats.MarkThreadReadFunc = func(ctx context.Context, db *gorm.DB, userID int64, peerID int64, upToID int64) error {
		require.Equal(t, []int64{buyerID, sellerID, 30}, []int64{userID, peerID, upToID})
		return nil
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
	chats.MarkThreadReadFunc = func(context.Context, *gorm.DB, int64, int64, int64) error { return boom }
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
