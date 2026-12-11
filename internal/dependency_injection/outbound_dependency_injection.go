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
	UserCache cache.UserCache
}

func SetupCaches(redisClient *redis.Client) *Caches {
	var userCache cache.UserCache
	userCache = cache.NewUserCache(redisClient)
	userCache = cache.NewUserCacheMwLogger(userCache)

	return &Caches{
		UserCache: userCache,
	}
}

type Messagings struct {
	EmailProducer       messaging.EmailProducer
	OrderStatusProducer messaging.OrderStatusProducer
}

func SetupMessagings(cfg *config.Config, repositories *Repositories) *Messagings {
	var emailProducer messaging.EmailProducer
	emailProducer = messaging.NewEmailProducer(cfg, repositories.OutboxRepository)
	emailProducer = messaging.NewEmailProducerMwLogger(emailProducer)

	var orderStatusProducer messaging.OrderStatusProducer
	orderStatusProducer = messaging.NewOrderStatusProducer(cfg, repositories.OutboxRepository)
	orderStatusProducer = messaging.NewOrderStatusProducerMwLogger(orderStatusProducer)

	return &Messagings{
		EmailProducer:       emailProducer,
		OrderStatusProducer: orderStatusProducer,
	}
}

type Repositories struct {
	UserRepository           repository.UserRepository
	AddressRepository        repository.AddressRepository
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
	SellerFollowRepository   repository.SellerFollowRepository
	NotificationRepository   repository.NotificationRepository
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
	var wishlistRepository repository.WishlistRepository
	wishlistRepository = repository.NewWishlistRepository(cfg)
	wishlistRepository = repository.NewWishlistRepositoryMwLogger(wishlistRepository)
	var sellerFollowRepository repository.SellerFollowRepository
	sellerFollowRepository = repository.NewSellerFollowRepository(cfg)
	sellerFollowRepository = repository.NewSellerFollowRepositoryMwLogger(sellerFollowRepository)
	var notificationRepository repository.NotificationRepository
	notificationRepository = repository.NewNotificationRepository(cfg)
	notificationRepository = repository.NewNotificationRepositoryMwLogger(notificationRepository)

	var outboxRepository repository.OutboxRepository
	outboxRepository = repository.NewOutboxRepository(cfg)
	outboxRepository = repository.NewOutboxRepositoryMwLogger(outboxRepository)

	var idempotencyRepository repository.IdempotencyRepository
	idempotencyRepository = repository.NewIdempotencyRepository(cfg)
	idempotencyRepository = repository.NewIdempotencyRepositoryMwLogger(idempotencyRepository)

	return &Repositories{
		UserRepository:           userRepository,
		AddressRepository:        addressRepository,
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
		SellerFollowRepository:   sellerFollowRepository,
		NotificationRepository:   notificationRepository,
		OutboxRepository:         outboxRepository,
		IdempotencyRepository:    idempotencyRepository,
	}
}

type Storages struct {
	S3Client storage.S3Client
}

func SetupStorages(cfg *config.Config, awsS3Client *s3.Client) *Storages {
	var s3Client storage.S3Client
	s3Client = storage.NewS3Client(cfg, awsS3Client)
	s3Client = storage.NewS3ClientMwLogger(s3Client)

	return &Storages{
		S3Client: s3Client,
	}
}

type Emails struct {
	Sender email.Sender
}

func SetupEmails(cfg *config.Config) *Emails {
	var sender email.Sender
	sender = email.NewSender(cfg)
	sender = email.NewSenderMwLogger(sender)

	return &Emails{
		Sender: sender,
	}
}

type Searches struct {
	ProductIndexer search.ProductIndexer
}

func SetupSearches(cfg *config.Config, elasticClient *elasticsearch.Client) *Searches {
	var productIndexer search.ProductIndexer
	productIndexer = search.NewProductIndexer(cfg, elasticClient)
	productIndexer = search.NewProductIndexerMwLogger(productIndexer)

	return &Searches{
		ProductIndexer: productIndexer,
	}
}
