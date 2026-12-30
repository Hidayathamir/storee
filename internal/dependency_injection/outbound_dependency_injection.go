package dependency_injection

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/cache"
	"github.com/Hidayathamir/storee/internal/outbound/email"
	"github.com/Hidayathamir/storee/internal/outbound/messaging"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/search"
	"github.com/Hidayathamir/storee/internal/outbound/storage"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/redis/go-redis/v9"
)

type Caches struct {
	UserCache             cache.UserCache
	ChatPublisher         cache.ChatPublisher
	NotificationPublisher cache.NotificationPublisher
}

func SetupCaches(redisClient *redis.Client) *Caches {
	var userCache cache.UserCache
	userCache = cache.NewUserCache(redisClient)
	userCache = cache.NewUserCacheMwLogger(userCache)

	var chatPublisher cache.ChatPublisher
	chatPublisher = cache.NewChatPublisher(redisClient)
	chatPublisher = cache.NewChatPublisherMwLogger(chatPublisher)

	var notificationPublisher cache.NotificationPublisher
	notificationPublisher = cache.NewNotificationPublisher(redisClient)
	notificationPublisher = cache.NewNotificationPublisherMwLogger(notificationPublisher)

	return &Caches{
		UserCache:             userCache,
		ChatPublisher:         chatPublisher,
		NotificationPublisher: notificationPublisher,
	}
}

type Messagings struct {
	EmailProducer          messaging.EmailProducer
	OrderStatusProducer    messaging.OrderStatusProducer
	ProductChangedProducer messaging.ProductChangedProducer
}

func SetupMessagings(cfg *config.Config, repositories *Repositories) *Messagings {
	var emailProducer messaging.EmailProducer
	emailProducer = messaging.NewEmailProducer(cfg, repositories.OutboxRepository)
	emailProducer = messaging.NewEmailProducerMwLogger(emailProducer)

	var orderStatusProducer messaging.OrderStatusProducer
	orderStatusProducer = messaging.NewOrderStatusProducer(cfg, repositories.OutboxRepository)
	orderStatusProducer = messaging.NewOrderStatusProducerMwLogger(orderStatusProducer)

	var productChangedProducer messaging.ProductChangedProducer
	productChangedProducer = messaging.NewProductChangedProducer(cfg, repositories.OutboxRepository)
	productChangedProducer = messaging.NewProductChangedProducerMwLogger(productChangedProducer)

	return &Messagings{
		EmailProducer:          emailProducer,
		OrderStatusProducer:    orderStatusProducer,
		ProductChangedProducer: productChangedProducer,
	}
}

type Repositories struct {
	UserRepository           repository.UserRepository
	AddressRepository        repository.AddressRepository
	PayoutRepository         repository.PayoutRepository
	ReturnPhotoRepository    repository.ReturnPhotoRepository
	CategoryRepository       repository.CategoryRepository
	ProductRepository        repository.ProductRepository
	ProductVariantRepository repository.ProductVariantRepository
	CartRepository           repository.CartRepository
	OrderRepository          repository.OrderRepository
	PaymentRepository        repository.PaymentRepository
	ShipmentRepository       repository.ShipmentRepository
	ProductReviewRepository  repository.ProductReviewRepository
	VoucherRepository        repository.VoucherRepository
	FlashSaleRepository      repository.FlashSaleRepository
	WishlistRepository       repository.WishlistRepository
	BundleDealRepository     repository.BundleDealRepository
	ProductReportRepository  repository.ProductReportRepository
	ProductViewRepository    repository.ProductViewRepository
	SellerFollowRepository   repository.SellerFollowRepository
	NotificationRepository   repository.NotificationRepository
	ChatRepository           repository.ChatRepository
	ChatBlockRepository      repository.ChatBlockRepository
	ChatReportRepository     repository.ChatReportRepository
	OutboxRepository         repository.OutboxRepository
	IdempotencyRepository    repository.IdempotencyRepository
}

func SetupRepositories(cfg *config.Config) *Repositories {
	var userRepository repository.UserRepository
	userRepository = repository.NewUserRepository(cfg)
	userRepository = repository.NewUserRepositoryMwLogger(userRepository)

	var addressRepository repository.AddressRepository
	addressRepository = repository.NewAddressRepository(cfg)
	addressRepository = repository.NewAddressRepositoryMwLogger(addressRepository)
	var payoutRepository repository.PayoutRepository
	payoutRepository = repository.NewPayoutRepository(cfg)
	payoutRepository = repository.NewPayoutRepositoryMwLogger(payoutRepository)

	var returnPhotoRepository repository.ReturnPhotoRepository
	returnPhotoRepository = repository.NewReturnPhotoRepository(cfg)
	returnPhotoRepository = repository.NewReturnPhotoRepositoryMwLogger(returnPhotoRepository)

	var categoryRepository repository.CategoryRepository
	categoryRepository = repository.NewCategoryRepository(cfg)
	categoryRepository = repository.NewCategoryRepositoryMwLogger(categoryRepository)

	var productRepository repository.ProductRepository
	productRepository = repository.NewProductRepository(cfg)
	productRepository = repository.NewProductRepositoryMwLogger(productRepository)

	var productVariantRepository repository.ProductVariantRepository
	productVariantRepository = repository.NewProductVariantRepository(cfg)
	productVariantRepository = repository.NewProductVariantRepositoryMwLogger(productVariantRepository)

	var cartRepository repository.CartRepository
	cartRepository = repository.NewCartRepository(cfg)
	cartRepository = repository.NewCartRepositoryMwLogger(cartRepository)
	var orderRepository repository.OrderRepository
	orderRepository = repository.NewOrderRepository(cfg)
	orderRepository = repository.NewOrderRepositoryMwLogger(orderRepository)
	var paymentRepository repository.PaymentRepository
	paymentRepository = repository.NewPaymentRepository(cfg)
	paymentRepository = repository.NewPaymentRepositoryMwLogger(paymentRepository)
	var shipmentRepository repository.ShipmentRepository
	shipmentRepository = repository.NewShipmentRepository(cfg)
	shipmentRepository = repository.NewShipmentRepositoryMwLogger(shipmentRepository)
	var productReviewRepository repository.ProductReviewRepository
	productReviewRepository = repository.NewProductReviewRepository(cfg)
	productReviewRepository = repository.NewProductReviewRepositoryMwLogger(productReviewRepository)
	var voucherRepository repository.VoucherRepository
	voucherRepository = repository.NewVoucherRepository(cfg)
	voucherRepository = repository.NewVoucherRepositoryMwLogger(voucherRepository)
	var flashSaleRepository repository.FlashSaleRepository
	flashSaleRepository = repository.NewFlashSaleRepository(cfg)
	flashSaleRepository = repository.NewFlashSaleRepositoryMwLogger(flashSaleRepository)
	var productViewRepository repository.ProductViewRepository
	productViewRepository = repository.NewProductViewRepository(cfg)
	productViewRepository = repository.NewProductViewRepositoryMwLogger(productViewRepository)
	var productReportRepository repository.ProductReportRepository
	productReportRepository = repository.NewProductReportRepository(cfg)
	productReportRepository = repository.NewProductReportRepositoryMwLogger(productReportRepository)
	var bundleDealRepository repository.BundleDealRepository
	bundleDealRepository = repository.NewBundleDealRepository(cfg)
	bundleDealRepository = repository.NewBundleDealRepositoryMwLogger(bundleDealRepository)
	var wishlistRepository repository.WishlistRepository
	wishlistRepository = repository.NewWishlistRepository(cfg)
	wishlistRepository = repository.NewWishlistRepositoryMwLogger(wishlistRepository)
	var sellerFollowRepository repository.SellerFollowRepository
	sellerFollowRepository = repository.NewSellerFollowRepository(cfg)
	sellerFollowRepository = repository.NewSellerFollowRepositoryMwLogger(sellerFollowRepository)
	var notificationRepository repository.NotificationRepository
	notificationRepository = repository.NewNotificationRepository(cfg)
	notificationRepository = repository.NewNotificationRepositoryMwLogger(notificationRepository)

	var chatRepository repository.ChatRepository
	chatRepository = repository.NewChatRepository(cfg)
	chatRepository = repository.NewChatRepositoryMwLogger(chatRepository)

	var chatBlockRepository repository.ChatBlockRepository
	chatBlockRepository = repository.NewChatBlockRepository(cfg)
	chatBlockRepository = repository.NewChatBlockRepositoryMwLogger(chatBlockRepository)

	var chatReportRepository repository.ChatReportRepository
	chatReportRepository = repository.NewChatReportRepository(cfg)
	chatReportRepository = repository.NewChatReportRepositoryMwLogger(chatReportRepository)

	var outboxRepository repository.OutboxRepository
	outboxRepository = repository.NewOutboxRepository(cfg)
	outboxRepository = repository.NewOutboxRepositoryMwLogger(outboxRepository)

	var idempotencyRepository repository.IdempotencyRepository
	idempotencyRepository = repository.NewIdempotencyRepository(cfg)
	idempotencyRepository = repository.NewIdempotencyRepositoryMwLogger(idempotencyRepository)

	return &Repositories{
		UserRepository:           userRepository,
		AddressRepository:        addressRepository,
		PayoutRepository:         payoutRepository,
		ReturnPhotoRepository:    returnPhotoRepository,
		CategoryRepository:       categoryRepository,
		ProductRepository:        productRepository,
		ProductVariantRepository: productVariantRepository,
		CartRepository:           cartRepository,
		OrderRepository:          orderRepository,
		PaymentRepository:        paymentRepository,
		ShipmentRepository:       shipmentRepository,
		ProductReviewRepository:  productReviewRepository,
		VoucherRepository:        voucherRepository,
		FlashSaleRepository:      flashSaleRepository,
		WishlistRepository:       wishlistRepository,
		BundleDealRepository:     bundleDealRepository,
		ProductReportRepository:  productReportRepository,
		ProductViewRepository:    productViewRepository,
		SellerFollowRepository:   sellerFollowRepository,
		NotificationRepository:   notificationRepository,
		ChatRepository:           chatRepository,
		ChatBlockRepository:      chatBlockRepository,
		ChatReportRepository:     chatReportRepository,
		OutboxRepository:         outboxRepository,
		IdempotencyRepository:    idempotencyRepository,
	}
}

type Storages struct {
	ProductStorage storage.ProductStorage
	AvatarStorage  storage.AvatarStorage
	ChatStorage    storage.ChatStorage
	ReturnStorage  storage.ReturnStorage
	ReviewStorage  storage.ReviewStorage
}

func SetupStorages(cfg *config.Config, awsS3Client *s3.Client) *Storages {
	var productStorage storage.ProductStorage
	productStorage = storage.NewProductStorage(cfg, awsS3Client)
	productStorage = storage.NewProductStorageMwLogger(productStorage)

	var avatarStorage storage.AvatarStorage
	avatarStorage = storage.NewAvatarStorage(cfg, awsS3Client)
	avatarStorage = storage.NewAvatarStorageMwLogger(avatarStorage)

	var chatStorage storage.ChatStorage
	chatStorage = storage.NewChatStorage(cfg, awsS3Client)
	chatStorage = storage.NewChatStorageMwLogger(chatStorage)

	var returnStorage storage.ReturnStorage
	returnStorage = storage.NewReturnStorage(cfg, awsS3Client)
	returnStorage = storage.NewReturnStorageMwLogger(returnStorage)

	var reviewStorage storage.ReviewStorage
	reviewStorage = storage.NewReviewStorage(cfg, awsS3Client)
	reviewStorage = storage.NewReviewStorageMwLogger(reviewStorage)

	return &Storages{
		ProductStorage: productStorage,
		AvatarStorage:  avatarStorage,
		ChatStorage:    chatStorage,
		ReturnStorage:  returnStorage,
		ReviewStorage:  reviewStorage,
	}
}

type Emails struct {
	UserEmailSender email.UserEmailSender
}

func SetupEmails(cfg *config.Config) *Emails {
	var userEmailSender email.UserEmailSender
	userEmailSender = email.NewUserEmailSender(cfg)
	userEmailSender = email.NewUserEmailSenderMwLogger(userEmailSender)

	return &Emails{
		UserEmailSender: userEmailSender,
	}
}

type Searches struct {
	ProductSearcher search.ProductSearcher
}

func SetupSearches(cfg *config.Config, elasticClient *elasticsearch.Client) *Searches {
	var productSearcher search.ProductSearcher
	productSearcher = search.NewProductSearcher(cfg, elasticClient)
	productSearcher = search.NewProductSearcherMwLogger(productSearcher)

	return &Searches{
		ProductSearcher: productSearcher,
	}
}
