package chatusecase

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

// reportedChats is the number of messages before a report that an admin sees.
const reportedChats = 50

// Create reports the messages of a peer. The peer must have a message in the last ones.
func (u *ChatReportUsecaseImpl) Create(ctx context.Context, req dto.CreateChatReportRequest) (dto.ChatReportResponse, error) {
	req.Note = strings.TrimSpace(req.Note)
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatReportResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Create")
	}
	chats := entity.ChatList{}
	err = u.ChatRepository.FindThread(ctx, u.DB, &chats, req.UserID, req.PeerID, 0, reportedChats)
	if err != nil {
		return dto.ChatReportResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Create")
	}
	if !slices.ContainsFunc(chats, func(chat entity.Chat) bool { return chat.SenderID == req.PeerID && req.PeerID != req.UserID }) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("no message to report"), http.StatusBadRequest), "this user did not write to you")
		return dto.ChatReportResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Create")
	}
	report := entity.ChatReport{ReporterID: req.UserID, ReportedID: req.PeerID, LastChatID: chats[0].ID, Reason: req.Reason, Note: req.Note}
	err = u.ChatReportRepository.Create(ctx, u.DB, &report)
	if err != nil {
		return dto.ChatReportResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Create")
	}
	res, err := u.responses(ctx, report)
	if err != nil {
		return dto.ChatReportResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Create")
	}
	return res[0], nil
}

func (u *ChatReportUsecaseImpl) List(ctx context.Context, req dto.ListChatReportsRequest) (dto.ListChatReportsResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListChatReportsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).List")
	}
	limit := listLimit(req.Limit)
	reports := entity.ChatReportList{}
	err = u.ChatReportRepository.FindPage(ctx, u.DB, &reports, req.AdminID, req.Resolved, req.BeforeID, limit+1)
	if err != nil {
		return dto.ListChatReportsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).List")
	}
	hasMore := len(reports) > limit
	if hasMore {
		reports = reports[:limit]
	}
	items, err := u.responses(ctx, reports...)
	if err != nil {
		return dto.ListChatReportsResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).List")
	}
	return dto.ListChatReportsResponse{Items: items, HasMore: hasMore}, nil
}

// Get returns the report and the messages that the admin may see.
func (u *ChatReportUsecaseImpl) Get(ctx context.Context, req dto.ChatReportRequest) (dto.ChatReportDetailResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatReportDetailResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Get")
	}
	report, chats, err := u.evidence(ctx, req.ID, req.AdminID)
	if err != nil {
		return dto.ChatReportDetailResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Get")
	}
	reports, err := u.responses(ctx, report)
	if err != nil {
		return dto.ChatReportDetailResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Get")
	}
	cards, err := productCards(ctx, u.DB, u.ProductRepository, chats...)
	if err != nil {
		return dto.ChatReportDetailResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Get")
	}
	res := dto.ChatReportDetailResponse{Report: reports[0], Chats: make([]dto.ChatResponse, 0, len(chats))}
	for _, chat := range chats {
		res.Chats = append(res.Chats, chatResponse(chat, cards))
	}
	return res, nil
}

// GetPhoto returns a photo of the messages that belong to the report.
func (u *ChatReportUsecaseImpl) GetPhoto(ctx context.Context, req dto.GetChatReportPhotoRequest) (dto.ChatPhotoResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).GetPhoto")
	}
	_, chats, err := u.evidence(ctx, req.ID, req.AdminID)
	if err != nil {
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).GetPhoto")
	}
	i := slices.IndexFunc(chats, func(chat entity.Chat) bool { return chat.ID == req.ChatID && chat.PhotoKey != nil })
	if i < 0 {
		err := errkit.SetCode(errors.New("the report has no such photo"), http.StatusNotFound)
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).GetPhoto")
	}
	data, err := u.ChatStorage.DownloadPhoto(ctx, *chats[i].PhotoKey)
	if err != nil {
		return dto.ChatPhotoResponse{}, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).GetPhoto")
	}
	return dto.ChatPhotoResponse{Data: data, ContentType: http.DetectContentType(data)}, nil
}

func (u *ChatReportUsecaseImpl) Resolve(ctx context.Context, req dto.ChatReportRequest) error {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Resolve")
	}
	report := entity.ChatReport{}
	err = u.ChatReportRepository.FindByID(ctx, u.DB, &report, req.ID, req.AdminID)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Resolve")
	}
	err = u.ChatReportRepository.Resolve(ctx, u.DB, req.ID, req.AdminID)
	if err != nil {
		return errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).Resolve")
	}
	return nil
}

func (u *ChatReportUsecaseImpl) evidence(ctx context.Context, id int64, adminID int64) (entity.ChatReport, entity.ChatList, error) {
	report := entity.ChatReport{}
	err := u.ChatReportRepository.FindByID(ctx, u.DB, &report, id, adminID)
	if err != nil {
		return entity.ChatReport{}, nil, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).evidence")
	}
	chats := entity.ChatList{}
	err = u.ChatRepository.FindThread(ctx, u.DB, &chats, report.ReporterID, report.ReportedID, report.LastChatID+1, reportedChats)
	if err != nil {
		return entity.ChatReport{}, nil, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).evidence")
	}
	return report, chats, nil
}

func (u *ChatReportUsecaseImpl) responses(ctx context.Context, reports ...entity.ChatReport) ([]dto.ChatReportResponse, error) {
	res := make([]dto.ChatReportResponse, len(reports))
	if len(reports) == 0 {
		return res, nil
	}
	ids := make([]int64, 0, 2*len(reports))
	for _, report := range reports {
		ids = append(ids, report.ReporterID, report.ReportedID)
	}
	users := entity.UserList{}
	err := u.UserRepository.FindByIDs(ctx, u.DB, &users, ids)
	if err != nil {
		return nil, errkit.AddFuncName(err, "chatusecase.(*ChatReportUsecaseImpl).responses")
	}
	userByID := make(map[int64]entity.User, len(users))
	for _, user := range users {
		userByID[user.ID] = user
	}
	for i, report := range reports {
		converter.EntityChatReportToDtoChatReportResponse(report, userByID[report.ReporterID], userByID[report.ReportedID], &res[i])
	}
	return res, nil
}
