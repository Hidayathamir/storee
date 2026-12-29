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
	res.ProductID = chat.ProductID
	res.HasPhoto = chat.PhotoKey != nil
	res.ReadAt = chat.ReadAt
	res.CreatedAt = chat.CreatedAt
}

func EntityProductToDtoChatProduct(product entity.Product, res *dto.ChatProduct) {
	res.ID = product.ID
	res.Name = product.Name
	res.Price = product.MinPrice
	if len(product.Images) > 0 {
		res.ImageURL = product.Images[0].ImageURL
	}
}

func EntityUserToDtoChatPeer(user entity.User, res *dto.ChatPeer) {
	res.ID = user.ID
	res.Username = user.Username
	res.Name = user.Name
	res.AvatarURL = user.AvatarURL
}

func EntityChatReportToDtoChatReportResponse(report entity.ChatReport, reporter entity.User, reported entity.User, res *dto.ChatReportResponse) {
	res.ID = report.ID
	EntityUserToDtoChatPeer(reporter, &res.Reporter)
	res.Reporter.ID = report.ReporterID
	EntityUserToDtoChatPeer(reported, &res.Reported)
	res.Reported.ID = report.ReportedID
	res.ReportedBanned = reported.BannedAt != nil
	res.Reason = report.Reason
	res.Note = report.Note
	res.ResolvedAt = report.ResolvedAt
	res.CreatedAt = report.CreatedAt
}
