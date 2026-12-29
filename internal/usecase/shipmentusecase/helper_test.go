package shipmentusecase_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/mock"
	"github.com/Hidayathamir/storee/internal/usecase/shipmentusecase"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newFakeDB(t *testing.T) (gormDB *gorm.DB, sqlMockDB sqlmock.Sqlmock) {
	t.Helper()

	var sqlDB *sql.DB
	var err error

	sqlDB, sqlMockDB, err = sqlmock.New()
	require.NoError(t, err)

	gormDB, err = gorm.Open(postgres.New(postgres.Config{Conn: sqlDB, PreferSimpleProtocol: true}), &gorm.Config{})
	require.NoError(t, err)

	return gormDB, sqlMockDB
}

type shipmentFakes struct {
	Usecase  *shipmentusecase.ShipmentUsecaseImpl
	Shipment *mock.ShipmentRepositoryMock
	Order    *mock.OrderRepositoryMock
	DB       sqlmock.Sqlmock
	Events   *[]dto.OrderStatusEvent
	Sold     *[][2]int64
}

func newShipmentUsecase(t *testing.T) shipmentFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	shipmentRepo := &mock.ShipmentRepositoryMock{}
	shipmentRepo.AddEventFunc = func(context.Context, *gorm.DB, *entity.ShipmentEvent) error { return nil }
	shipmentRepo.FindEventsFunc = func(context.Context, *gorm.DB, *entity.ShipmentEventList, int64) error { return nil }
	orderRepo := &mock.OrderRepositoryMock{}
	orderRepo.FindItemsByOrderIDFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.OrderItemList, _ int64) error {
		*itemList = entity.OrderItemList{{SellerID: new(int64(7)), ProductID: 5, Quantity: 2}, {SellerID: nil, ProductID: 4, Quantity: 1}, {SellerID: new(int64(7)), ProductID: 5, Quantity: 3}}
		return nil
	}

	f := shipmentFakes{Shipment: shipmentRepo, Order: orderRepo, DB: sqlMockDB, Events: &[]dto.OrderStatusEvent{}, Sold: &[][2]int64{}}
	producer := &mock.OrderStatusProducerMock{}
	producer.SendOrderStatusFunc = func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
		*f.Events = append(*f.Events, *event)
		return nil
	}

	productRepo := &mock.ProductRepositoryMock{AddSoldFunc: func(_ context.Context, _ *gorm.DB, productID int64, quantity int64) error {
		*f.Sold = append(*f.Sold, [2]int64{productID, quantity})
		return nil
	}}
	changed := &mock.ProductChangedProducerMock{SendProductChangedFunc: func(context.Context, *gorm.DB, *dto.ProductChangedEvent) error { return nil }}

	u := &shipmentusecase.ShipmentUsecaseImpl{
		ProductRepository:      productRepo,
		ProductChangedProducer: changed,
		Config:                 config.NewConfig(),
		DB:                     gormDB,
		ShipmentRepository:     shipmentRepo,
		OrderRepository:        orderRepo,
		OrderStatusProducer:    producer,
	}
	f.Usecase = u

	return f
}

func stubBeginCommit(f shipmentFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
