package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func addressRequest(recipient, label string, isDefault bool) dto.CreateAddressRequest {
	return dto.CreateAddressRequest{
		RecipientName: recipient,
		Phone:         "081234567890",
		Label:         label,
		Province:      "DKI Jakarta",
		City:          "Jakarta Selatan",
		District:      "Kebayoran Baru",
		PostalCode:    "12180",
		Detail:        "Jl. Sudirman No. 1",
		IsDefault:     isDefault,
	}
}

func doAddressRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		require.NoError(t, err)
		reader = strings.NewReader(string(data))
	}

	req, err := http.NewRequest(method, e2eBaseURL()+path, reader)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, data
}

func listAddresses(t *testing.T, token string) []dto.AddressResponse {
	t.Helper()

	status, data := doAddressRequest(t, token, http.MethodGet, "/api/addresses", nil)
	require.Equal(t, http.StatusOK, status, string(data))

	body := &response.WebResponse[[]dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func TestAddressBookFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doAddressRequest(t, token, http.MethodPost, "/api/addresses", addressRequest("Eko Khannedy", "home", true))
	require.Equal(t, http.StatusOK, status, string(data))
	createdBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, createdBody))
	firstID := createdBody.Data.ID
	require.NotZero(t, firstID)
	require.True(t, createdBody.Data.IsDefault)
	require.Equal(t, "home", createdBody.Data.Label)

	addresses := listAddresses(t, token)
	require.Len(t, addresses, 1)
	require.Equal(t, firstID, addresses[0].ID)

	status, data = doAddressRequest(t, token, http.MethodPost, "/api/addresses", addressRequest("Eko Khannedy", "office", false))
	require.Equal(t, http.StatusOK, status, string(data))
	secondBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, secondBody))
	secondID := secondBody.Data.ID
	require.NotZero(t, secondID)
	require.NotEqual(t, firstID, secondID)

	addresses = listAddresses(t, token)
	require.Len(t, addresses, 2)
	assert.Equal(t, firstID, addresses[0].ID)
	require.True(t, addresses[0].IsDefault)

	status, data = doAddressRequest(t, token, http.MethodPut, fmt.Sprintf("/api/addresses/%d/default", secondID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	defaultBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, defaultBody))
	require.True(t, defaultBody.Data.IsDefault)
	require.Equal(t, secondID, defaultBody.Data.ID)

	addresses = listAddresses(t, token)
	require.Len(t, addresses, 2)
	defaultCount := 0
	for _, address := range addresses {
		if address.IsDefault {
			defaultCount++
			require.Equal(t, secondID, address.ID)
		}
	}
	require.Equal(t, 1, defaultCount)

	update := dto.UpdateAddressRequest{
		RecipientName: "Eko Khannedy Updated",
		Phone:         "081200000000",
		Label:         "office",
		Province:      "Jawa Barat",
		City:          "Bandung",
		District:      "Coblong",
		PostalCode:    "40132",
		Detail:        "Jl. Dago No. 2",
	}
	status, data = doAddressRequest(t, token, http.MethodPut, fmt.Sprintf("/api/addresses/%d", secondID), update)
	require.Equal(t, http.StatusOK, status, string(data))
	updatedBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, updatedBody))
	require.Equal(t, "Eko Khannedy Updated", updatedBody.Data.RecipientName)
	require.True(t, updatedBody.Data.IsDefault)

	status, data = doAddressRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/addresses/%d", secondID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	addresses = listAddresses(t, token)
	require.Len(t, addresses, 1)
	require.Equal(t, firstID, addresses[0].ID)
	require.False(t, addresses[0].IsDefault)

	status, data = doAddressRequest(t, token, http.MethodPut, fmt.Sprintf("/api/addresses/%d", firstID), dto.UpdateAddressRequest{
		RecipientName: "Eko Khannedy",
		Phone:         "081234567890",
		Label:         "castle",
		Province:      "DKI Jakarta",
		City:          "Jakarta Selatan",
		District:      "Kebayoran Baru",
		PostalCode:    "12180",
		Detail:        "Jl. Sudirman No. 1",
	})
	require.Equal(t, http.StatusBadRequest, status, string(data))
}

func TestAddressBookRequiresAuth(t *testing.T) {
	ClearAll()

	req, err := http.NewRequest(http.MethodGet, apiURL("/api/addresses"), nil)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}

func TestAddressBookOwnershipIsolation(t *testing.T) {
	ClearAll()

	tokenA := registerAndLoginDefaultUser(t)

	status, data := doAddressRequest(t, tokenA, http.MethodPost, "/api/addresses", addressRequest("Eko Khannedy", "home", true))
	require.Equal(t, http.StatusOK, status, string(data))
	createdBody := &response.WebResponse[dto.AddressResponse]{}
	require.NoError(t, json.Unmarshal(data, createdBody))
	addressID := createdBody.Data.ID
	require.NotZero(t, addressID)

	registerUser(t, "bob_user", "password12345", "Bob User")
	tokenB := loginUser(t, "bob_user", "password12345")

	// Bob must not see Alice's address in his list.
	addresses := listAddresses(t, tokenB)
	require.Empty(t, addresses)

	// Bob must not update, set default, or delete Alice's address.
	update := dto.UpdateAddressRequest{
		RecipientName: "Bob",
		Phone:         "081200000000",
		Label:         "office",
		Province:      "Jawa Barat",
		City:          "Bandung",
		District:      "Coblong",
		PostalCode:    "40132",
		Detail:        "Jl. Dago No. 2",
	}
	status, data = doAddressRequest(t, tokenB, http.MethodPut, fmt.Sprintf("/api/addresses/%d", addressID), update)
	require.Equal(t, http.StatusNotFound, status, string(data))

	status, data = doAddressRequest(t, tokenB, http.MethodPut, fmt.Sprintf("/api/addresses/%d/default", addressID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	status, data = doAddressRequest(t, tokenB, http.MethodDelete, fmt.Sprintf("/api/addresses/%d", addressID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Alice's address is untouched.
	addresses = listAddresses(t, tokenA)
	require.Len(t, addresses, 1)
	require.Equal(t, addressID, addresses[0].ID)
	require.Equal(t, "Eko Khannedy", addresses[0].RecipientName)
	require.True(t, addresses[0].IsDefault)
}

func TestSimultaneousDefaultAddresses(t *testing.T) {
	ClearAll()
	token := registerAndLoginDefaultUser(t)
	for range 10 {
		statuses := make([]int, 4)
		wg := sync.WaitGroup{}
		for i := range statuses {
			wg.Go(func() {
				statuses[i], _, _ = rawCancelExpiryRequest(token, http.MethodPost, "/api/addresses", addressRequest("Alice", "home", true))
			})
		}
		wg.Wait()
		require.Equal(t, []int{http.StatusOK, http.StatusOK, http.StatusOK, http.StatusOK}, statuses)
		require.NoError(t, db.Unscoped().Where("id is not null").Delete(&entity.Address{}).Error)
	}
}
