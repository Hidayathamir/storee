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
}

func newShipmentUsecase(t *testing.T) shipmentFakes {
	t.Helper()

	gormDB, sqlMockDB := newFakeDB(t)
	shipmentRepo := &mock.ShipmentRepositoryMock{}
	orderRepo := &mock.OrderRepositoryMock{}
	orderRepo.FindItemsByOrderIDFunc = func(_ context.Context, _ *gorm.DB, itemList *entity.OrderItemList, _ int64) error {
		*itemList = entity.OrderItemList{{SellerID: new(int64(7))}, {SellerID: nil}}
		return nil
	}

	f := shipmentFakes{Shipment: shipmentRepo, Order: orderRepo, DB: sqlMockDB, Events: &[]dto.OrderStatusEvent{}}
	producer := &mock.OrderStatusProducerMock{}
	producer.SendOrderStatusFunc = func(ctx context.Context, db *gorm.DB, event *dto.OrderStatusEvent) error {
		*f.Events = append(*f.Events, *event)
		return nil
	}

	u := &shipmentusecase.ShipmentUsecaseImpl{
		Config:              config.NewConfig(),
		DB:                  gormDB,
		ShipmentRepository:  shipmentRepo,
		OrderRepository:     orderRepo,
		OrderStatusProducer: producer,
	}
	f.Usecase = u

	return f
}

func stubBeginCommit(f shipmentFakes) {
	f.DB.ExpectBegin()
	f.DB.ExpectCommit()
}
