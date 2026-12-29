package chatusecase_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/chatusecase"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const adminID = int64(1)

func newChatReportUsecase(t *testing.T) (*chatusecase.ChatReportUsecaseImpl, *mock.ChatReportRepositoryMock, *mock.ChatRepositoryMock) {
	t.Helper()
	chatUsecase, chats := newChatUsecase(t)
	chats.FindThreadFunc = func(ctx context.Context, db *gorm.DB, chatList *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error {
		*chatList = entity.ChatList{
			{ID: 30, SenderID: buyerID, RecipientID: sellerID, Content: "stop"},
			{ID: 20, SenderID: sellerID, RecipientID: buyerID, PhotoKey: new("9/photo")},
		}
		return nil
	}
	reports := &mock.ChatReportRepositoryMock{
		CreateFunc: func(ctx context.Context, db *gorm.DB, report *entity.ChatReport) error {
			report.ID = 3
			return nil
		},
		FindByIDFunc: func(ctx context.Context, db *gorm.DB, report *entity.ChatReport, id int64, viewerID int64) error {
			if id != 3 || viewerID != adminID {
				return errkit.SetCode(gorm.ErrRecordNotFound, http.StatusNotFound)
			}
			*report = entity.ChatReport{ID: 3, ReporterID: buyerID, ReportedID: sellerID, LastChatID: 30, Reason: "spam"}
			return nil
		},
		ResolveFunc: func(ctx context.Context, db *gorm.DB, id int64, viewerID int64) error { return nil },
	}
	return chatusecase.NewChatReportUsecase(nil, nil, reports, chats, chatUsecase.UserRepository, chatUsecase.ProductRepository, chatUsecase.ChatStorage), reports, chats
}

func TestChatReportUsecaseImpl_Create(t *testing.T) {
	usecase, reports, chats := newChatReportUsecase(t)
	ctx := context.Background()
	req := dto.CreateChatReportRequest{UserID: buyerID, PeerID: sellerID, Reason: "spam", Note: " again "}
	res, err := usecase.Create(ctx, req)
	require.NoError(t, err)
	require.Equal(t, []int64{3, buyerID, sellerID}, []int64{res.ID, res.Reporter.ID, res.Reported.ID})
	require.Equal(t, int64(30), reports.CreateCalls()[0].Report.LastChatID)
	require.Equal(t, "again", res.Note)

	req.Reason = "boring"
	_, err = usecase.Create(ctx, req)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode)

	req.Reason = "other"
	chats.FindThreadFunc = func(ctx context.Context, db *gorm.DB, chatList *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error {
		*chatList = entity.ChatList{{ID: 30, SenderID: buyerID, RecipientID: sellerID}}
		return nil
	}
	_, err = usecase.Create(ctx, req)
	require.Equal(t, http.StatusBadRequest, errkit.GetHTTPError(err).HTTPCode, "the peer did not write")
	require.Len(t, reports.CreateCalls(), 1)
}

func TestChatReportUsecaseImpl_List(t *testing.T) {
	usecase, reports, _ := newChatReportUsecase(t)
	reports.FindPageFunc = func(ctx context.Context, db *gorm.DB, reportList *entity.ChatReportList, viewerID int64, resolved bool, beforeID int64, limit int) error {
		require.Equal(t, []any{adminID, true, int64(9), 2}, []any{viewerID, resolved, beforeID, limit})
		*reportList = entity.ChatReportList{{ID: 5, ReporterID: buyerID, ReportedID: sellerID}, {ID: 4, ReporterID: buyerID, ReportedID: sellerID}}
		return nil
	}
	res, err := usecase.List(context.Background(), dto.ListChatReportsRequest{AdminID: adminID, Resolved: true, BeforeID: 9, Limit: 1})
	require.NoError(t, err)
	require.True(t, res.HasMore)
	require.Len(t, res.Items, 1)
	require.Equal(t, "Shop", res.Items[0].Reported.Name)
}

func TestChatReportUsecaseImpl_Evidence(t *testing.T) {
	usecase, reports, chats := newChatReportUsecase(t)
	ctx := context.Background()
	res, err := usecase.Get(ctx, dto.ChatReportRequest{AdminID: adminID, ID: 3})
	require.NoError(t, err)
	require.Len(t, res.Chats, 2)
	require.True(t, res.Chats[1].HasPhoto)
	call := chats.FindThreadCalls()[0]
	require.Equal(t, []int64{buyerID, sellerID, 31, 50}, []int64{call.UserID, call.PeerID, call.BeforeID, int64(call.Limit)}, "no message after the report")

	photo, err := usecase.GetPhoto(ctx, dto.GetChatReportPhotoRequest{AdminID: adminID, ID: 3, ChatID: 20})
	require.NoError(t, err)
	require.Equal(t, "image/png", photo.ContentType)
	for _, chatID := range []int64{30, 99} {
		_, err = usecase.GetPhoto(ctx, dto.GetChatReportPhotoRequest{AdminID: adminID, ID: 3, ChatID: chatID})
		require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(err).HTTPCode)
	}

	require.NoError(t, usecase.Resolve(ctx, dto.ChatReportRequest{AdminID: adminID, ID: 3}))
	for _, req := range []dto.ChatReportRequest{{AdminID: adminID, ID: 4}, {AdminID: sellerID, ID: 3}} {
		require.Equal(t, http.StatusNotFound, errkit.GetHTTPError(usecase.Resolve(ctx, req)).HTTPCode)
	}
	require.Len(t, reports.ResolveCalls(), 1)
}
