package e2etest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/stretchr/testify/require"
)

const (
	defaultUsername     = "khannedy"
	defaultUserPassword = "rahasia12345"
	defaultUserName     = "Eko Khannedy"
)

func registerDefaultUser(t *testing.T) {
	t.Helper()

	registerUser(t, defaultUsername, defaultUserPassword, defaultUserName)
}

// registerUser performs an HTTP request to register a new user.
func registerUser(t *testing.T, username, password, name string) {
	t.Helper()

	// Prepare registration request body
	requestBody := dto.RegisterUserRequest{
		Username: username,
		Password: password,
		Name:     name,
		Email:    username + "@example.com",
	}

	bodyJSON, err := json.Marshal(requestBody)
	require.Nil(t, err)

	// Create and send POST /api/users request
	req, err := http.NewRequest(http.MethodPost, apiURL("/api/users"), strings.NewReader(string(bodyJSON)))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)

	defer func() { _ = res.Body.Close() }()

	// Verify status code and response data
	bytes, err := io.ReadAll(res.Body)
	require.Nil(t, err)

	responseBody := &response.WebResponse[dto.UserResponse]{}
	err = json.Unmarshal(bytes, responseBody)
	require.Nil(t, err)

	require.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, requestBody.Username, responseBody.Data.Username)
}

func loginDefaultUser(t *testing.T) string {
	t.Helper()

	return loginUser(t, defaultUsername, defaultUserPassword)
}

// loginUser performs an HTTP request to login a user and returns the JWT token.
func loginUser(t *testing.T, username, password string) string {
	t.Helper()

	// Prepare login request body
	requestBody := dto.LoginUserRequest{
		Username: username,
		Password: password,
	}

	bodyJSON, err := json.Marshal(requestBody)
	require.Nil(t, err)

	// Create and send POST /api/users/_login request
	req, err := http.NewRequest(http.MethodPost, apiURL("/api/users/_login"), strings.NewReader(string(bodyJSON)))
	require.Nil(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.Nil(t, err)

	defer func() { _ = res.Body.Close() }()

	// Verify status code and retrieve token
	bytes, err := io.ReadAll(res.Body)
	require.Nil(t, err)

	responseBody := &response.WebResponse[dto.UserLoginResponse]{}
	err = json.Unmarshal(bytes, responseBody)
	require.Nil(t, err)

	require.Equal(t, http.StatusOK, res.StatusCode)
	require.NotEmpty(t, responseBody.Data.Token)

	return responseBody.Data.Token
}

func registerAndLoginDefaultUser(t *testing.T) string {
	t.Helper()

	registerDefaultUser(t)
	return loginDefaultUser(t)
}

// adminToken returns a token of a platform admin and creates the user if needed.
func adminToken(t *testing.T) string {
	t.Helper()

	const username = "shopadmin"
	var count int64
	require.NoError(t, db.Model(&entity.User{}).Where("username = ?", username).Count(&count).Error)
	if count == 0 {
		registerUser(t, username, defaultUserPassword, "Shop Admin")
		require.NoError(t, db.Model(&entity.User{}).Where("username = ?", username).Update("is_admin", true).Error)
	}
	return loginUser(t, username, defaultUserPassword)
}

// shopToken logs in the seller of the products that a test buys. A buyer cannot buy
// their own products.
func shopToken(t *testing.T) string {
	t.Helper()

	const username = "shopkeeper"
	var count int64
	require.NoError(t, db.Model(&entity.User{}).Where("username = ?", username).Count(&count).Error)
	if count == 0 {
		registerUser(t, username, defaultUserPassword, "Shopkeeper")
	}
	return loginUser(t, username, defaultUserPassword)
}

func bearerToken(token string) string {
	return "Bearer " + token
}

func loginAndGetDefaultUser(t *testing.T) (string, *entity.User) {
	t.Helper()

	token := registerAndLoginDefaultUser(t)
	user := GetFirstUser(t)
	return token, user
}

// will remove when loginAndGetDefaultUser is actually used,
// this just so it not throw warning
var _ = loginAndGetDefaultUser

func requireNil(t *testing.T, f func() error) {
	require.Nil(t, f())
}

func ClearAll() {
	WaitForAsyncEventsToDrain()
	ClearNotifications()
	ClearChats()
	ClearSellerFollows()
	ClearWishlistItems()
	ClearMessageIdempotency()
	ClearShipments()
	ClearPayments()
	ClearOrderItemOptions()
	ClearOrderItems()
	ClearRefunds()
	ClearPayouts()
	ClearOrders()
	ClearCheckouts()
	ClearVouchers()
	ClearFlashSaleVariants()
	ClearFlashSales()
	ClearCartItems()
	ClearCarts()
	ClearProductVariantOptions()
	ClearProductVariants()
	ClearProductImages()
	ClearProducts()
	ClearCategories()
	ClearAddresses()
	ClearUsers()
}

// WaitForAsyncEventsToDrain checks publication and consumer progress before cleanup.
func WaitForAsyncEventsToDrain() {
	deadline := time.Now().Add(60 * time.Second)
	stable := 0
	var blocked string
	for {
		var pending int64
		err := db.Model(&entity.Outbox{}).
			Where("status = ?", entity.OutboxStatusPending).
			Count(&pending).Error
		if err != nil {
			logkit.Logger.Panicf("Failed count pending outbox : %+v", err)
		}
		if pending == 0 {
			blocked = consumerBacklog()
			if blocked == "" {
				// The reason for a second pass is because primary handlers can publish more work during the first snapshot.
				stable++
				if stable == 2 {
					return
				}
			} else {
				stable = 0
			}
		} else {
			stable = 0
		}
		if time.Now().After(deadline) {
			logkit.Logger.Panicf("Cleanup blocked: %d pending outbox rows; consumer: %s", pending, blocked)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// ClearMessageIdempotency drops processed-message markers so Kafka consumers
// re-process events. Needed because verification emails are sent asynchronously.
func ClearMessageIdempotency() {
	err := db.Unscoped().Where("idempotency_key is not null").Delete(&entity.MessageIdempotency{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear message idempotency data : %+v", err)
	}
}

func ClearNotifications() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Notification{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear notifications data : %+v", err)
	}
}

func ClearChats() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Chat{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear chats data : %+v", err)
	}
}

func ClearSellerFollows() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.SellerFollow{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear seller follows data : %+v", err)
	}
}

func ClearWishlistItems() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.WishlistItem{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear wishlist items data : %+v", err)
	}
}

func ClearUsers() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.User{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear user data : %+v", err)
	}
}

func ClearShipments() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Shipment{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear shipments data : %+v", err)
	}
}

func ClearPayments() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Payment{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear payments data : %+v", err)
	}
}

func ClearOrderItemOptions() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.OrderItemOption{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear order item options data : %+v", err)
	}
}

func ClearOrderItems() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.OrderItem{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear order items data : %+v", err)
	}
}

func ClearRefunds() {
	err := db.Where("id is not null").Delete(&entity.Refund{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear refunds data : %+v", err)
	}
}

func ClearPayouts() {
	err := db.Where("id is not null").Delete(&entity.Payout{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear payouts data : %+v", err)
	}
}

func ClearCheckouts() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Checkout{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear checkouts data : %+v", err)
	}
}

func ClearOrders() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Order{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear orders data : %+v", err)
	}
}

func ClearCartItems() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.CartItem{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear cart items data : %+v", err)
	}
}

func ClearCarts() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Cart{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear carts data : %+v", err)
	}
}

func ClearProductImages() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.ProductImage{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear product image data : %+v", err)
	}
}

func ClearProductVariantOptions() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.ProductVariantOption{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear product variant options data : %+v", err)
	}
}

func ClearProductVariants() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.ProductVariant{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear product variants data : %+v", err)
	}
}

func ClearProducts() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Product{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear product data : %+v", err)
	}
}

func ClearCategories() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Category{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear category data : %+v", err)
	}
}

func ClearAddresses() {
	err := db.Unscoped().Where("id is not null").Delete(&entity.Address{}).Error
	if err != nil {
		logkit.Logger.Panicf("Failed clear address data : %+v", err)
	}
}

func GetFirstUser(t *testing.T) *entity.User {
	user := &entity.User{}
	err := db.First(user).Error
	require.Nil(t, err)
	return user
}
