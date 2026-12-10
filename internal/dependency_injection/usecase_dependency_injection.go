package dependency_injection

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/usecase/chatusecase"
	"github.com/Hidayathamir/storee/internal/usecase/hashtagusecase"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/internal/usecase/imageusecase"
	"github.com/Hidayathamir/storee/internal/usecase/notifusecase"
	"github.com/Hidayathamir/storee/internal/usecase/repostusecase"
	"github.com/Hidayathamir/storee/internal/usecase/savedusecase"
	"github.com/Hidayathamir/storee/internal/usecase/storyusecase"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"gorm.io/gorm"
)

type Usecases struct {
	UserUsecase        userusecase.UserUsecase
	ImageUsecase       imageusecase.ImageUsecase
	NotifUsecase       notifusecase.NotifUsecase
	IdempotencyUsecase idempotencyusecase.IdempotencyUsecase
	ChatUsecase        chatusecase.ChatUsecase
	StoryUsecase       storyusecase.StoryUsecase
	SavedUsecase       savedusecase.SavedUsecase
	RepostUsecase      repostusecase.RepostUsecase
	HashtagUsecase     hashtagusecase.HashtagUsecase
}

func SetupUsecases(
	cfg *config.Config,
	db *gorm.DB,
	caches *Caches,
	messagings *Messagings,
	repositories *Repositories,
	searches *Searches,
	storages *Storages,
	emails *Emails,
) *Usecases {
	var idempotencyUsecase idempotencyusecase.IdempotencyUsecase
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecase(cfg, db, repositories.IdempotencyRepository)
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecaseMwLogger(idempotencyUsecase)

	var notifUsecase notifusecase.NotifUsecase
	notifUsecase = notifusecase.NewNotifUsecase(cfg, db, repositories.NotificationRepository, repositories.UserRepository, caches.NotificationPublisher)
	notifUsecase = notifusecase.NewNotifUsecaseMwLogger(notifUsecase)

	var userUsecase userusecase.UserUsecase
	userUsecase = userusecase.NewUserUsecase(cfg, db, repositories.UserRepository, repositories.UserStatRepository, repositories.FollowRepository, messagings.UserProducer, messagings.NotifProducer, messagings.EmailProducer, storages.S3Client, emails.Sender, caches.UserCache, notifUsecase)
	userUsecase = userusecase.NewUserUsecaseMwLogger(userUsecase)

	var hashtagUsecase hashtagusecase.HashtagUsecase
	hashtagUsecase = hashtagusecase.NewHashtagUsecase(cfg, db, repositories.HashtagRepository)
	hashtagUsecase = hashtagusecase.NewHashtagUsecaseMwLogger(hashtagUsecase)

	var imageUsecase imageusecase.ImageUsecase
	imageUsecase = imageusecase.NewImageUsecase(cfg, db, repositories.ImageRepository, repositories.ImageTagRepository, repositories.LikeRepository, repositories.CommentRepository, repositories.CommentLikeRepository, repositories.FollowRepository, repositories.UserRepository, repositories.RepostRepository, messagings.ImageProducer, messagings.NotifProducer, storages.S3Client, searches.ImageSearch, notifUsecase, hashtagUsecase)
	imageUsecase = imageusecase.NewImageUsecaseMwLogger(imageUsecase)

	var chatUsecase chatusecase.ChatUsecase
	chatUsecase = chatusecase.NewChatUsecase(cfg, db, repositories.ChatRepository, repositories.UserRepository, caches.NotificationPublisher)
	chatUsecase = chatusecase.NewChatUsecaseMwLogger(chatUsecase)

	var storyUsecase storyusecase.StoryUsecase
	storyUsecase = storyusecase.NewStoryUsecase(cfg, db, repositories.StoryRepository, repositories.StoryViewRepository, repositories.UserRepository, storages.S3Client)
	storyUsecase = storyusecase.NewStoryUsecaseMwLogger(storyUsecase)

	var savedUsecase savedusecase.SavedUsecase
	savedUsecase = savedusecase.NewSavedUsecase(cfg, db, repositories.SavedRepository, repositories.ImageRepository)
	savedUsecase = savedusecase.NewSavedUsecaseMwLogger(savedUsecase)

	var repostUsecase repostusecase.RepostUsecase
	repostUsecase = repostusecase.NewRepostUsecase(cfg, db, repositories.RepostRepository, repositories.ImageRepository, repositories.UserRepository)
	repostUsecase = repostusecase.NewRepostUsecaseMwLogger(repostUsecase)

	return &Usecases{
		UserUsecase:        userUsecase,
		ImageUsecase:       imageUsecase,
		NotifUsecase:       notifUsecase,
		IdempotencyUsecase: idempotencyUsecase,
		ChatUsecase:        chatUsecase,
		StoryUsecase:       storyUsecase,
		SavedUsecase:       savedUsecase,
		RepostUsecase:      repostUsecase,
		HashtagUsecase:     hashtagUsecase,
	}
}
