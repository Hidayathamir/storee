package dependency_injection

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/usecase/addressusecase"
	"github.com/Hidayathamir/storee/internal/usecase/cartusecase"
	"github.com/Hidayathamir/storee/internal/usecase/categoryusecase"
	"github.com/Hidayathamir/storee/internal/usecase/idempotencyusecase"
	"github.com/Hidayathamir/storee/internal/usecase/orderusecase"
	"github.com/Hidayathamir/storee/internal/usecase/paymentusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productreviewusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productusecase"
	"github.com/Hidayathamir/storee/internal/usecase/productvariantusecase"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/Hidayathamir/storee/internal/usecase/userusecase"
	"gorm.io/gorm"
)

type Usecases struct {
	UserUsecase           userusecase.UserUsecase
	AddressUsecase        addressusecase.AddressUsecase
	CategoryUsecase       categoryusecase.CategoryUsecase
	ProductUsecase        productusecase.ProductUsecase
	ProductVariantUsecase productvariantusecase.ProductVariantUsecase
	CartUsecase           cartusecase.CartUsecase
	OrderUsecase          orderusecase.OrderUsecase
	PaymentUsecase        paymentusecase.PaymentUsecase
	ShipmentUsecase       shipmentusecase.ShipmentUsecase
	ProductReviewUsecase  productreviewusecase.ProductReviewUsecase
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
) *Usecases {
	var idempotencyUsecase idempotencyusecase.IdempotencyUsecase
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecase(cfg, db, repositories.IdempotencyRepository)
	idempotencyUsecase = idempotencyusecase.NewIdempotencyUsecaseMwLogger(idempotencyUsecase)

	var userUsecase userusecase.UserUsecase
	userUsecase = userusecase.NewUserUsecase(cfg, db, repositories.UserRepository, messagings.EmailProducer, emails.Sender, caches.UserCache)
	userUsecase = userusecase.NewUserUsecaseMwLogger(userUsecase)

	var addressUsecase addressusecase.AddressUsecase
	addressUsecase = addressusecase.NewAddressUsecase(cfg, db, repositories.AddressRepository)
	addressUsecase = addressusecase.NewAddressUsecaseMwLogger(addressUsecase)

	var categoryUsecase categoryusecase.CategoryUsecase
	categoryUsecase = categoryusecase.NewCategoryUsecase(cfg, db, repositories.CategoryRepository)
	categoryUsecase = categoryusecase.NewCategoryUsecaseMwLogger(categoryUsecase)

	var productUsecase productusecase.ProductUsecase
	productUsecase = productusecase.NewProductUsecase(cfg, db, repositories.ProductRepository, repositories.CategoryRepository, repositories.ProductVariantRepository, repositories.ProductReviewRepository, storages.S3Client)
	productUsecase = productusecase.NewProductUsecaseMwLogger(productUsecase)

	var productVariantUsecase productvariantusecase.ProductVariantUsecase
	productVariantUsecase = productvariantusecase.NewProductVariantUsecase(cfg, db, repositories.ProductVariantRepository, repositories.ProductRepository)
	productVariantUsecase = productvariantusecase.NewProductVariantUsecaseMwLogger(productVariantUsecase)

	var cartUsecase cartusecase.CartUsecase
	cartUsecase = cartusecase.NewCartUsecase(cfg, db, repositories.CartRepository, repositories.ProductVariantRepository)
	cartUsecase = cartusecase.NewCartUsecaseMwLogger(cartUsecase)

	var orderUsecase orderusecase.OrderUsecase
	orderUsecase = orderusecase.NewOrderUsecase(cfg, db, repositories.OrderRepository, repositories.CartRepository, repositories.AddressRepository, repositories.ProductVariantRepository, repositories.ProductRepository)
	orderUsecase = orderusecase.NewOrderUsecaseMwLogger(orderUsecase)

	var paymentUsecase paymentusecase.PaymentUsecase
	paymentUsecase = paymentusecase.NewPaymentUsecase(cfg, db, repositories.PaymentRepository, repositories.OrderRepository, repositories.IdempotencyRepository)
	paymentUsecase = paymentusecase.NewPaymentUsecaseMwLogger(paymentUsecase)

	var shipmentUsecase shipmentusecase.ShipmentUsecase
	shipmentUsecase = shipmentusecase.NewShipmentUsecase(cfg, db, repositories.ShipmentRepository, repositories.OrderRepository)
	shipmentUsecase = shipmentusecase.NewShipmentUsecaseMwLogger(shipmentUsecase)

	var productReviewUsecase productreviewusecase.ProductReviewUsecase
	productReviewUsecase = productreviewusecase.NewProductReviewUsecase(cfg, db, repositories.ProductReviewRepository, repositories.ProductRepository)
	productReviewUsecase = productreviewusecase.NewProductReviewUsecaseMwLogger(productReviewUsecase)

	return &Usecases{
		UserUsecase:           userUsecase,
		AddressUsecase:        addressUsecase,
		CategoryUsecase:       categoryUsecase,
		ProductUsecase:        productUsecase,
		ProductVariantUsecase: productVariantUsecase,
		CartUsecase:           cartUsecase,
		OrderUsecase:          orderUsecase,
		PaymentUsecase:        paymentUsecase,
		ShipmentUsecase:       shipmentUsecase,
		ProductReviewUsecase:  productReviewUsecase,
		IdempotencyUsecase:    idempotencyUsecase,
	}
}
