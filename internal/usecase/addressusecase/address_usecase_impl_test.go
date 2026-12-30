package addressusecase_test

import (
	"context"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func validCreateAddressRequest() dto.CreateAddressRequest {
	return dto.CreateAddressRequest{
		UserID:        1,
		RecipientName: "Alice",
		Phone:         "081234567890",
		Label:         "home",
		Province:      "DKI Jakarta",
		City:          "Jakarta Selatan",
		District:      "Kebayoran Baru",
		PostalCode:    "12180",
		Detail:        "Jl. Sudirman No. 1",
	}
}

func TestAddressUsecaseImpl_Create_Success(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := validCreateAddressRequest()

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		address.ID = 7
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Create(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(7), res.ID)
	require.Equal(t, int64(1), res.UserID)
	require.Equal(t, "Alice", res.RecipientName)
	require.Equal(t, "home", res.Label)
	require.False(t, res.IsDefault)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Create_Fail_BadPhone(t *testing.T) {
	for _, phone := range []string{"", "abc", "0812", "0812-3456-7890", "08123456789012345"} {
		u, _, _ := newAddressUsecase(t)
		req := validCreateAddressRequest()
		req.Phone = phone
		_, err := u.Create(context.Background(), req)
		require.ErrorContains(t, err, "Phone", phone)
	}
}

func TestAddressUsecaseImpl_Create_DefaultLabel(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := validCreateAddressRequest()
	req.Label = ""

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		address.ID = 7
		require.Equal(t, "home", address.Label)
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Create(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, "home", res.Label)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Create_AsDefault_ClearsPrevious(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := validCreateAddressRequest()
	req.IsDefault = true

	cleared := false
	repo.ClearDefaultFunc = func(ctx context.Context, db *gorm.DB, userID int64) error {
		cleared = true
		require.Equal(t, int64(1), userID)
		return nil
	}

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		address.ID = 8
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Create(context.Background(), req)

	require.NoError(t, err)
	require.True(t, cleared)
	require.True(t, res.IsDefault)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Create_Fail_ValidateStruct(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := validCreateAddressRequest()
	req.RecipientName = ""
	req.Label = "castle"

	createCalled := false
	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		createCalled = true
		return nil
	}

	res, err := u.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.AddressResponse{}, res)
	require.False(t, createCalled)
	_ = sqlMockDB
}

func TestAddressUsecaseImpl_Create_Fail_Repository(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := validCreateAddressRequest()

	repo.CreateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		return assert.AnError
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectRollback()

	res, err := u.Create(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.AddressResponse{}, res)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Update_Success(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := dto.UpdateAddressRequest{
		ID:            3,
		UserID:        1,
		RecipientName: "Alice Updated",
		Phone:         "081200000000",
		Label:         "office",
		Province:      "Jawa Barat",
		City:          "Bandung",
		District:      "Coblong",
		PostalCode:    "40132",
		Detail:        "Jl. Dago No. 2",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		require.Equal(t, int64(3), id)
		require.Equal(t, int64(1), userID)
		address.ID = id
		address.UserID = userID
		address.Label = "home"
		return nil
	}

	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		require.Equal(t, "Alice Updated", address.RecipientName)
		require.Equal(t, "office", address.Label)
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Update(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(3), res.ID)
	require.Equal(t, "Alice Updated", res.RecipientName)
	require.Equal(t, "office", res.Label)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Update_AsDefault_ClearsPrevious(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	isDefault := true
	req := dto.UpdateAddressRequest{
		ID:            3,
		UserID:        1,
		RecipientName: "Alice",
		Phone:         "081234567890",
		Label:         "home",
		Province:      "DKI Jakarta",
		City:          "Jakarta Selatan",
		District:      "Kebayoran Baru",
		PostalCode:    "12180",
		Detail:        "Jl. Sudirman No. 1",
		IsDefault:     &isDefault,
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		address.ID = id
		address.UserID = userID
		return nil
	}

	cleared := false
	repo.ClearDefaultFunc = func(ctx context.Context, db *gorm.DB, userID int64) error {
		cleared = true
		return nil
	}

	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.Update(context.Background(), req)

	require.NoError(t, err)
	require.True(t, cleared)
	require.True(t, res.IsDefault)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_Update_Fail_NotFound(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.UpdateAddressRequest{
		ID:            99,
		UserID:        1,
		RecipientName: "Alice",
		Phone:         "081234567890",
		Label:         "home",
		Province:      "DKI Jakarta",
		City:          "Jakarta Selatan",
		District:      "Kebayoran Baru",
		PostalCode:    "12180",
		Detail:        "Jl. Sudirman No. 1",
	}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		return assert.AnError
	}

	res, err := u.Update(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.AddressResponse{}, res)
}

func TestAddressUsecaseImpl_Delete_Success(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.DeleteAddressRequest{ID: 5, UserID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		address.ID = id
		address.UserID = userID
		address.IsDefault = true
		return nil
	}

	deleted := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		deleted = true
		require.Equal(t, int64(5), address.ID)
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.NoError(t, err)
	require.True(t, deleted)
}

func TestAddressUsecaseImpl_Delete_Fail_NotFound(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.DeleteAddressRequest{ID: 99, UserID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		return assert.AnError
	}

	deleteCalled := false
	repo.DeleteFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		deleteCalled = true
		return nil
	}

	err := u.Delete(context.Background(), req)

	require.Error(t, err)
	require.False(t, deleteCalled)
}

func TestAddressUsecaseImpl_GetByID_Success(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.GetAddressRequest{ID: 4, UserID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		address.ID = id
		address.UserID = userID
		address.RecipientName = "Alice"
		address.Label = "home"
		return nil
	}

	res, err := u.GetByID(context.Background(), req)

	require.NoError(t, err)
	require.Equal(t, int64(4), res.ID)
	require.Equal(t, "Alice", res.RecipientName)
}

func TestAddressUsecaseImpl_List_Success(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.ListAddressesRequest{UserID: 1}

	repo.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, addressList *entity.AddressList, userID int64) error {
		*addressList = entity.AddressList{
			{ID: 2, UserID: 1, RecipientName: "Alice", Label: "home", IsDefault: true},
			{ID: 1, UserID: 1, RecipientName: "Alice", Label: "office"},
		}
		return nil
	}

	res, err := u.List(context.Background(), req)

	require.NoError(t, err)
	require.Len(t, res, 2)
	require.Equal(t, int64(2), res[0].ID)
	require.True(t, res[0].IsDefault)
	require.Equal(t, int64(1), res[1].ID)
}

func TestAddressUsecaseImpl_List_Empty(t *testing.T) {
	u, repo, _ := newAddressUsecase(t)

	req := dto.ListAddressesRequest{UserID: 1}

	repo.FindByUserIDFunc = func(ctx context.Context, db *gorm.DB, addressList *entity.AddressList, userID int64) error {
		return nil
	}

	res, err := u.List(context.Background(), req)

	require.NoError(t, err)
	require.Empty(t, res)
	require.NotNil(t, res)
}

func TestAddressUsecaseImpl_SetDefault_Success(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := dto.SetDefaultAddressRequest{ID: 9, UserID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		address.ID = id
		address.UserID = userID
		address.Label = "office"
		return nil
	}

	cleared := false
	repo.ClearDefaultFunc = func(ctx context.Context, db *gorm.DB, userID int64) error {
		cleared = true
		require.Equal(t, int64(1), userID)
		return nil
	}

	updated := false
	repo.UpdateFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address) error {
		updated = true
		require.True(t, address.IsDefault)
		require.Equal(t, int64(9), address.ID)
		return nil
	}

	sqlMockDB.ExpectBegin()
	sqlMockDB.ExpectCommit()

	res, err := u.SetDefault(context.Background(), req)

	require.NoError(t, err)
	require.True(t, cleared)
	require.True(t, updated)
	require.True(t, res.IsDefault)
	require.Equal(t, int64(9), res.ID)
	require.NoError(t, sqlMockDB.ExpectationsWereMet())
}

func TestAddressUsecaseImpl_SetDefault_Fail_NotFound(t *testing.T) {
	u, repo, sqlMockDB := newAddressUsecase(t)

	req := dto.SetDefaultAddressRequest{ID: 99, UserID: 1}

	repo.FindByIDFunc = func(ctx context.Context, db *gorm.DB, address *entity.Address, id int64, userID int64) error {
		return assert.AnError
	}

	clearCalled := false
	repo.ClearDefaultFunc = func(ctx context.Context, db *gorm.DB, userID int64) error {
		clearCalled = true
		return nil
	}

	res, err := u.SetDefault(context.Background(), req)

	require.Error(t, err)
	require.Equal(t, dto.AddressResponse{}, res)
	require.False(t, clearCalled)
	_ = sqlMockDB
}
