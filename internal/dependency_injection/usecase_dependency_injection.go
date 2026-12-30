package dependency_injection

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/usecase/addressusecase"
	"github.com/Hidayathamir/storee/internal/usecase/bundledealusecase"
	"github.com/Hidayathamir/storee/internal/usecase/cartusecase"
	"github.com/Hidayathamir/storee/internal/usecase/categoryusecase"
	"github.com/Hidayathamir/storee/internal/usecase/chatusecase"
	"github.com/Hidayathamir/storee/internal/usecase/flashsaleusecase"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/internal/usecase/notificationusecase"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/internal/usecase/paymentusecase"
	"github.com/Hidayathamir/storee/internal/usecase/payoutusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productreportusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productreviewusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/Hidayathamir/storee/internal/usecase/returnphotousecase"
	"github.com/Hidayathamir/storee/internal/usecase/sellerfollowusecase"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"github.com/Hidayathamir/storee/internal/usecase/voucherusecase"
	"github.com/Hidayathamir/storee/internal/usecase/wishlistusecase"
	"gorm.io/gorm"
)

type Usecases struct {
	UserUsecase           userusecase.UserUsecase
	AddressUsecase        addressusecase.AddressUsecase
	PayoutUsecase         payoutusecase.PayoutUsecase
	CategoryUsecase       categoryusecase.CategoryUsecase
	ProductUsecase        productusecase.ProductUsecase
	ProductVariantUsecase productvariantusecase.ProductVariantUsecase
	CartUsecase           cartusecase.CartUsecase
	OrderUsecase          orderusecase.OrderUsecase
	PaymentUsecase        paymentusecase.PaymentUsecase
	ShipmentUsecase       shipmentusecase.ShipmentUsecase
	ReturnPhotoUsecase    returnphotousecase.ReturnPhotoUsecase
	ProductReviewUsecase  productreviewusecase.ProductReviewUsecase
	ProductSearchUsecase  productsearchusecase.ProductSearchUsecase
	VoucherUsecase        voucherusecase.VoucherUsecase
	FlashSaleUsecase      flashsaleusecase.FlashSaleUsecase
	WishlistUsecase       wishlistusecase.WishlistUsecase
	BundleDealUsecase     bundledealusecase.BundleDealUsecase
	ProductReportUsecase  productreportusecase.ProductReportUsecase
	SellerFollowUsecase   sellerfollowusecase.SellerFollowUsecase
	NotificationUsecase   notificationusecase.NotificationUsecase
	ChatUsecase           chatusecase.ChatUsecase
	ChatReportUsecase     chatusecase.ChatReportUsecase
	IdempotencyUsecase    idempotencyusecase.IdempotencyUsecase
}

func SetupUsecases(
	cfg *config.Config,
	db *gorm.DB,
	caches *Caches,
	messagings *Messagings,
	repositories *Repositories,
	storages *Storages,
	emails *Emails,
	searches *Searches,
) *Usecases {
	var idempotencyUsecase idempotencyusecase.IdempotencyUsecase
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecase(cfg, db, repositories.IdempotencyRepository)
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecaseMwLogger(idempotencyUsecase)

	var userUsecase userusecase.UserUsecase
	userUsecase = userusecase.NewUserUsecase(cfg, db, repositories.UserRepository, repositories.ProductRepository, messagings.EmailProducer, messagings.ProductChangedProducer, emails.UserEmailSender, caches.UserCache, storages.AvatarStorage)
	userUsecase = userusecase.NewUserUsecaseMwLogger(userUsecase)

	var addressUsecase addressusecase.AddressUsecase
	addressUsecase = addressusecase.NewAddressUsecase(cfg, db, repositories.AddressRepository)
	addressUsecase = addressusecase.NewAddressUsecaseMwLogger(addressUsecase)

	var payoutUsecase payoutusecase.PayoutUsecase
	payoutUsecase = payoutusecase.NewPayoutUsecase(cfg, db, repositories.PayoutRepository, repositories.OrderRepository, repositories.UserRepository)
	payoutUsecase = payoutusecase.NewPayoutUsecaseMwLogger(payoutUsecase)

	var categoryUsecase categoryusecase.CategoryUsecase
	categoryUsecase = categoryusecase.NewCategoryUsecase(cfg, db, repositories.CategoryRepository)
	categoryUsecase = categoryusecase.NewCategoryUsecaseMwLogger(categoryUsecase)

	var productUsecase productusecase.ProductUsecase
	productUsecase = productusecase.NewProductUsecase(cfg, db, repositories.ProductRepository, repositories.CategoryRepository, repositories.ProductVariantRepository, repositories.ProductReviewRepository, repositories.FlashSaleRepository, storages.ProductStorage, messagings.ProductChangedProducer)
	productUsecase = productusecase.NewProductUsecaseMwLogger(productUsecase)

	var productVariantUsecase productvariantusecase.ProductVariantUsecase
	productVariantUsecase = productvariantusecase.NewProductVariantUsecase(cfg, db, repositories.ProductVariantRepository, repositories.ProductRepository, repositories.FlashSaleRepository, messagings.ProductChangedProducer)
	productVariantUsecase = productvariantusecase.NewProductVariantUsecaseMwLogger(productVariantUsecase)

	var cartUsecase cartusecase.CartUsecase
	cartUsecase = cartusecase.NewCartUsecase(cfg, db, repositories.CartRepository, repositories.ProductVariantRepository, repositories.FlashSaleRepository, repositories.BundleDealRepository, repositories.VoucherRepository, repositories.AddressRepository)
	cartUsecase = cartusecase.NewCartUsecaseMwLogger(cartUsecase)

	var voucherUsecase voucherusecase.VoucherUsecase
	voucherUsecase = voucherusecase.NewVoucherUsecase(cfg, db, repositories.VoucherRepository)
	voucherUsecase = voucherusecase.NewVoucherUsecaseMwLogger(voucherUsecase)

	var flashSaleUsecase flashsaleusecase.FlashSaleUsecase
	flashSaleUsecase = flashsaleusecase.NewFlashSaleUsecase(cfg, db, repositories.FlashSaleRepository, repositories.ProductVariantRepository, repositories.ProductRepository)
	flashSaleUsecase = flashsaleusecase.NewFlashSaleUsecaseMwLogger(flashSaleUsecase)

	var orderUsecase orderusecase.OrderUsecase
	orderUsecase = orderusecase.NewOrderUsecase(cfg, db, repositories.OrderRepository, repositories.CartRepository, repositories.AddressRepository, repositories.ProductVariantRepository, repositories.ProductRepository, repositories.VoucherRepository, repositories.FlashSaleRepository, repositories.BundleDealRepository, repositories.PaymentRepository, messagings.OrderStatusProducer, messagings.ProductChangedProducer)
	orderUsecase = orderusecase.NewOrderUsecaseMwLogger(orderUsecase)

	var paymentUsecase paymentusecase.PaymentUsecase
	paymentUsecase = paymentusecase.NewPaymentUsecase(cfg, db, repositories.PaymentRepository, repositories.OrderRepository, repositories.IdempotencyRepository, messagings.OrderStatusProducer)
	paymentUsecase = paymentusecase.NewPaymentUsecaseMwLogger(paymentUsecase)

	var shipmentUsecase shipmentusecase.ShipmentUsecase
	shipmentUsecase = shipmentusecase.NewShipmentUsecase(cfg, db, repositories.ShipmentRepository, repositories.OrderRepository, repositories.ProductRepository, messagings.OrderStatusProducer, messagings.ProductChangedProducer)
	shipmentUsecase = shipmentusecase.NewShipmentUsecaseMwLogger(shipmentUsecase)

	var returnPhotoUsecase returnphotousecase.ReturnPhotoUsecase
	returnPhotoUsecase = returnphotousecase.NewReturnPhotoUsecase(cfg, db, repositories.ReturnPhotoRepository, repositories.OrderRepository, storages.ReturnStorage)
	returnPhotoUsecase = returnphotousecase.NewReturnPhotoUsecaseMwLogger(returnPhotoUsecase)

	var notificationUsecase notificationusecase.NotificationUsecase
	notificationUsecase = notificationusecase.NewNotificationUsecase(cfg, db, repositories.NotificationRepository, caches.NotificationPublisher)
	notificationUsecase = notificationusecase.NewNotificationUsecaseMwLogger(notificationUsecase)

	var productReviewUsecase productreviewusecase.ProductReviewUsecase
	productReviewUsecase = productreviewusecase.NewProductReviewUsecase(cfg, db, repositories.ProductReviewRepository, repositories.ProductRepository, repositories.UserRepository, storages.ReviewStorage, messagings.ProductChangedProducer, notificationUsecase)
	productReviewUsecase = productreviewusecase.NewProductReviewUsecaseMwLogger(productReviewUsecase)

	var productSearchUsecase productsearchusecase.ProductSearchUsecase
	productSearchUsecase = productsearchusecase.NewProductSearchUsecase(cfg, db, repositories.ProductRepository, repositories.ProductReviewRepository, repositories.ProductViewRepository, repositories.FlashSaleRepository, searches.ProductSearcher)
	productSearchUsecase = productsearchusecase.NewProductSearchUsecaseMwLogger(productSearchUsecase)

	var productReportUsecase productreportusecase.ProductReportUsecase
	productReportUsecase = productreportusecase.NewProductReportUsecase(cfg, db, repositories.ProductReportRepository, repositories.ProductRepository, messagings.ProductChangedProducer, notificationUsecase)
	productReportUsecase = productreportusecase.NewProductReportUsecaseMwLogger(productReportUsecase)

	var bundleDealUsecase bundledealusecase.BundleDealUsecase
	bundleDealUsecase = bundledealusecase.NewBundleDealUsecase(cfg, db, repositories.BundleDealRepository, repositories.ProductRepository, repositories.FlashSaleRepository)
	bundleDealUsecase = bundledealusecase.NewBundleDealUsecaseMwLogger(bundleDealUsecase)

	var wishlistUsecase wishlistusecase.WishlistUsecase
	wishlistUsecase = wishlistusecase.NewWishlistUsecase(cfg, db, repositories.WishlistRepository, repositories.ProductRepository, repositories.FlashSaleRepository)
	wishlistUsecase = wishlistusecase.NewWishlistUsecaseMwLogger(wishlistUsecase)

	var sellerFollowUsecase sellerfollowusecase.SellerFollowUsecase
	sellerFollowUsecase = sellerfollowusecase.NewSellerFollowUsecase(cfg, db, repositories.SellerFollowRepository, repositories.UserRepository)
	sellerFollowUsecase = sellerfollowusecase.NewSellerFollowUsecaseMwLogger(sellerFollowUsecase)

	var chatUsecase chatusecase.ChatUsecase
	chatUsecase = chatusecase.NewChatUsecase(cfg, db, repositories.ChatRepository, repositories.UserRepository, repositories.ProductRepository, storages.ChatStorage, repositories.ChatBlockRepository, caches.ChatPublisher)
	chatUsecase = chatusecase.NewChatUsecaseMwLogger(chatUsecase)

	var chatReportUsecase chatusecase.ChatReportUsecase
	chatReportUsecase = chatusecase.NewChatReportUsecase(cfg, db, repositories.ChatReportRepository, repositories.ChatRepository, repositories.UserRepository, repositories.ProductRepository, storages.ChatStorage)
	chatReportUsecase = chatusecase.NewChatReportUsecaseMwLogger(chatReportUsecase)

	return &Usecases{
		UserUsecase:           userUsecase,
		AddressUsecase:        addressUsecase,
		PayoutUsecase:         payoutUsecase,
		CategoryUsecase:       categoryUsecase,
		ProductUsecase:        productUsecase,
		ProductVariantUsecase: productVariantUsecase,
		CartUsecase:           cartUsecase,
		OrderUsecase:          orderUsecase,
		PaymentUsecase:        paymentUsecase,
		ShipmentUsecase:       shipmentUsecase,
		ReturnPhotoUsecase:    returnPhotoUsecase,
		ProductReviewUsecase:  productReviewUsecase,
		ProductSearchUsecase:  productSearchUsecase,
		VoucherUsecase:        voucherUsecase,
		FlashSaleUsecase:      flashSaleUsecase,
		WishlistUsecase:       wishlistUsecase,
		BundleDealUsecase:     bundleDealUsecase,
		ProductReportUsecase:  productReportUsecase,
		SellerFollowUsecase:   sellerFollowUsecase,
		NotificationUsecase:   notificationUsecase,
		ChatUsecase:           chatUsecase,
		ChatReportUsecase:     chatReportUsecase,
		IdempotencyUsecase:    idempotencyUsecase,
	}
}
