package repository

import (
	"context"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/retrykit"
	"github.com/Hidayathamir/storee/pkg/telemetry"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

var _ ChatRepository = &ChatRepositoryMwLogger{}

// ChatRepositoryMwLogger logs only ids and counts, because messages are private.
type ChatRepositoryMwLogger struct {
	Next ChatRepository
}

func NewChatRepositoryMwLogger(next ChatRepository) *ChatRepositoryMwLogger {
	return &ChatRepositoryMwLogger{
		Next: next,
	}
}

func (r *ChatRepositoryMwLogger) Create(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.Create(ctx, db, chat)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      chat.ID,
		"user_id": chat.SenderID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatRepositoryMwLogger) FindByClientMessageID(ctx context.Context, db *gorm.DB, chat *entity.Chat, senderID int64, clientMessageID string) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.FindByClientMessageID(ctx, db, chat, senderID, clientMessageID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      chat.ID,
		"user_id": senderID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (r *ChatRepositoryMwLogger) FindByIDOfUser(ctx context.Context, db *gorm.DB, chat *entity.Chat, id int64, userID int64) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindByIDOfUser(ctx, db, chat, id, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"id":      id,
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatRepositoryMwLogger) CanWrite(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.CanWrite(ctx, db, senderID, recipientID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": senderID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}

func (r *ChatRepositoryMwLogger) FindThread(ctx context.Context, db *gorm.DB, chatList *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.FindThread(ctx, db, chatList, userID, peerID, beforeID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"count":   len(*chatList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatRepositoryMwLogger) ListConversations(ctx context.Context, db *gorm.DB, conversationList *entity.ConversationList, userID int64, beforeID int64, limit int) error {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	err := retrykit.DBRetry(ctx, func() error {
		return r.Next.ListConversations(ctx, db, conversationList, userID, beforeID, limit)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"count":   len(*conversationList),
	}
	logkit.LogMw(ctx, fields, err)
	return err
}

func (r *ChatRepositoryMwLogger) MarkThreadRead(ctx context.Context, db *gorm.DB, userID int64, peerID int64, upToID int64) (bool, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	changed, err := retrykit.DBRetryWithData(ctx, func() (bool, error) {
		return r.Next.MarkThreadRead(ctx, db, userID, peerID, upToID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
		"changed": changed,
	}
	logkit.LogMw(ctx, fields, err)
	return changed, err
}

func (r *ChatRepositoryMwLogger) CountUnread(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	ctx, span := telemetry.Start(ctx)
	defer span.End()

	res, err := retrykit.DBRetryWithData(ctx, func() (int64, error) {
		return r.Next.CountUnread(ctx, db, userID)
	})
	telemetry.RecordError(span, err)
	fields := logrus.Fields{
		"user_id": userID,
	}
	logkit.LogMw(ctx, fields, err)
	return res, err
}
