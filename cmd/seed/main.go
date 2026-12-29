package main

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/outbound/repository"
	"github.com/Hidayathamir/storee/internal/outbound/search"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/internal/usecase/productsearchusecase"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/seed"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()
	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	// The reason seed builds only the product search chain is because the SQL
	// files own all rows; the chain exists solely to index them afterwards.
	var productRepository repository.ProductRepository
	productRepository = repository.NewProductRepository(cfg)
	productRepository = repository.NewProductRepositoryMwLogger(productRepository)

	var productReviewRepository repository.ProductReviewRepository
	productReviewRepository = repository.NewProductReviewRepository(cfg)
	productReviewRepository = repository.NewProductReviewRepositoryMwLogger(productReviewRepository)

	elasticClient := provider.NewElasticsearchClient(cfg)
	var productSearcher search.ProductSearcher
	productSearcher = search.NewProductSearcher(cfg, elasticClient)
	productSearcher = search.NewProductSearcherMwLogger(productSearcher)

	productSearchUsecase := productsearchusecase.NewProductSearchUsecase(cfg, db, productRepository, productReviewRepository, repository.NewProductViewRepositoryMwLogger(repository.NewProductViewRepository(cfg)), repository.NewFlashSaleRepositoryMwLogger(repository.NewFlashSaleRepository(cfg)), productSearcher)

	seed.Seed(cfg, db, productSearchUsecase)
}
