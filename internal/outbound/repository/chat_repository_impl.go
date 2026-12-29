package repository

import (
	"context"
	"errors"
	"math"
	"net/http"

	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/constant/column"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Create stores the message. When the sender used the ClientMessageID before, chat
// becomes the message from that time.
func (r *ChatRepositoryImpl) Create(ctx context.Context, db *gorm.DB, chat *entity.Chat) error {
	result := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(chat)
	if result.Error != nil {
		err := result.Error
		if isForeignKeyViolation(err) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).Create")
	}
	if result.RowsAffected == 0 {
		if _, err := r.FindByClientMessageID(ctx, db, chat, chat.SenderID, chat.ClientMessageID); err != nil {
			return errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).Create")
		}
	}
	return nil
}

// FindByClientMessageID replaces chat with the message that the sender stored with
// this id. It returns false, and does not change chat, when there is none.
func (r *ChatRepositoryImpl) FindByClientMessageID(ctx context.Context, db *gorm.DB, chat *entity.Chat, senderID int64, clientMessageID string) (bool, error) {
	stored := entity.ChatList{}
	err := db.WithContext(ctx).
		Where(column.SenderID.Eq(senderID)).
		Where(column.ClientMessageID.Eq(clientMessageID)).
		Limit(1).
		Find(&stored).Error
	if err != nil {
		return false, errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).FindByClientMessageID")
	}
	if len(stored) == 0 {
		return false, nil
	}
	*chat = stored[0]
	return true, nil
}

// FindByIDOfUser finds a message that the user sent or received.
func (r *ChatRepositoryImpl) FindByIDOfUser(ctx context.Context, db *gorm.DB, chat *entity.Chat, id int64, userID int64) error {
	err := db.WithContext(ctx).
		Where(column.ID.Eq(id)).
		Where(db.Where(column.SenderID.Eq(userID)).Or(column.RecipientID.Eq(userID))).
		Take(chat).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = errkit.SetCode(err, http.StatusNotFound)
		}
		return errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).FindByIDOfUser")
	}
	return nil
}

// CanWrite tells whether the sender may write to the recipient: the recipient has a
// shop, the two users have a chat already, or they share an order.
func (r *ChatRepositoryImpl) CanWrite(ctx context.Context, db *gorm.DB, senderID int64, recipientID int64) (bool, error) {
	const q = `
select exists (select 1 from products where seller_id = @recipient and status = 'active' and deleted_at is null)
    or exists (select 1 from chats where sender_id = @recipient and recipient_id = @sender)
    or exists (select 1 from chats where sender_id = @sender and recipient_id = @recipient)
    or exists (select 1 from orders where seller_id = @sender and user_id = @recipient)
    or exists (select 1 from orders where seller_id = @recipient and user_id = @sender)`
	var ok bool
	err := db.WithContext(ctx).Raw(q, map[string]any{"sender": senderID, "recipient": recipientID}).Scan(&ok).Error
	if err != nil {
		return false, errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).CanWrite")
	}
	return ok, nil
}

// FindThread returns the messages between two users, newest first. A beforeID of 0
// starts at the newest message.
func (r *ChatRepositoryImpl) FindThread(ctx context.Context, db *gorm.DB, chatList *entity.ChatList, userID int64, peerID int64, beforeID int64, limit int) error {
	const q = `
select * from (
    (select * from chats where sender_id = @user and recipient_id = @peer and id < @before order by id desc limit @limit)
    union all
    (select * from chats where sender_id = @peer and recipient_id = @user and id < @before order by id desc limit @limit)
) t
order by id desc
limit @limit`
	if beforeID == 0 {
		beforeID = math.MaxInt64
	}
	err := db.WithContext(ctx).Raw(q, map[string]any{"user": userID, "peer": peerID, "before": beforeID, "limit": limit}).Scan(chatList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).FindThread")
	}
	return nil
}

// ListConversations returns the last message with every peer of the user, newest first.
func (r *ChatRepositoryImpl) ListConversations(ctx context.Context, db *gorm.DB, conversationList *entity.ConversationList, userID int64, beforeID int64, limit int) error {
	const q = `
select c.*, t.unread_count
from chats c
join (
    select max(id) as last_id,
           count(*) filter (where recipient_id = @user and read_at is null) as unread_count
    from chats
    where sender_id = @user or recipient_id = @user
    group by case when sender_id = @user then recipient_id else sender_id end
    having max(id) < @before
    order by last_id desc
    limit @limit
) t on t.last_id = c.id
order by c.id desc`
	if beforeID == 0 {
		beforeID = math.MaxInt64
	}
	err := db.WithContext(ctx).Raw(q, map[string]any{"user": userID, "before": beforeID, "limit": limit}).Scan(conversationList).Error
	if err != nil {
		return errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).ListConversations")
	}
	return nil
}

// MarkThreadRead reports whether a message was unread until now.
func (r *ChatRepositoryImpl) MarkThreadRead(ctx context.Context, db *gorm.DB, userID int64, peerID int64, upToID int64) (bool, error) {
	res := db.WithContext(ctx).Model(&entity.Chat{}).
		Where(column.RecipientID.Eq(userID)).
		Where(column.SenderID.Eq(peerID)).
		Where(column.ID.Lte(upToID)).
		Where(column.ReadAt.IsNull()).
		Update(column.ReadAt.Str(), gorm.Expr("now()"))
	if res.Error != nil {
		return false, errkit.AddFuncName(res.Error, "repository.(*ChatRepositoryImpl).MarkThreadRead")
	}
	return res.RowsAffected > 0, nil
}

func (r *ChatRepositoryImpl) CountUnread(ctx context.Context, db *gorm.DB, userID int64) (int64, error) {
	var count int64
	err := db.WithContext(ctx).Model(&entity.Chat{}).
		Where(column.RecipientID.Eq(userID)).
		Where(column.ReadAt.IsNull()).
		Count(&count).Error
	if err != nil {
		return 0, errkit.AddFuncName(err, "repository.(*ChatRepositoryImpl).CountUnread")
	}
	return count, nil
}
