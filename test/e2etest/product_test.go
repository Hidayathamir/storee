package e2etest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doProductRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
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
	if token != "" {
		req.Header.Set("Authorization", bearerToken(token))
	}

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	data, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return res.StatusCode, data
}

func listProducts(t *testing.T, token, query string) dto.ListProductsResponse {
	t.Helper()

	status, data := doProductRequest(t, token, http.MethodGet, "/api/products"+query, nil)
	require.Equal(t, http.StatusOK, status, string(data))

	body := &response.WebResponse[dto.ListProductsResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func productIDs(items []dto.ProductResponse) []int64 {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func TestProductFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID
	require.NotZero(t, categoryID)

	// Duplicate category slug is a conflict.
	status, data = doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics Again", "electronics", nil))
	require.Equal(t, http.StatusConflict, status, string(data))

	// Create a draft product.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryID,
	})
	require.Equal(t, http.StatusOK, status, string(data))
	created := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, created))
	productID := created.Data.ID
	require.NotZero(t, productID)
	require.Equal(t, "draft", created.Data.Status)
	require.Empty(t, created.Data.Images)

	// Duplicate product slug is a conflict.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X Again", Slug: "phone-x", CategoryID: categoryID,
	})
	require.Equal(t, http.StatusConflict, status, string(data))

	// Unknown category is not found.
	missing := int64(999999)
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Orphan", Slug: "orphan", CategoryID: missing,
	})
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Guest list hides the draft; owner list shows it.
	guestList := listProducts(t, "", "?category_id="+fmt.Sprint(categoryID))
	require.NotContains(t, productIDs(guestList.Items), productID)

	ownerDrafts := listProducts(t, token, fmt.Sprintf("?category_id=%d&seller_id=%d&status=draft", categoryID, GetFirstUser(t).ID))
	require.Contains(t, productIDs(ownerDrafts.Items), productID)

	// Guest detail hides the draft; owner detail shows it.
	status, data = doProductRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	status, data = doProductRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	// Activate the product.
	status, data = doProductRequest(t, token, http.MethodPut, fmt.Sprintf("/api/products/%d", productID), dto.UpdateProductRequest{
		Name: "Phone X", Slug: "phone-x", Description: "A phone", CategoryID: categoryID, Status: "active",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	updated := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, updated))
	require.Equal(t, "active", updated.Data.Status)

	// Guest list and detail now show it.
	guestList = listProducts(t, "", "?category_id="+fmt.Sprint(categoryID))
	require.Contains(t, productIDs(guestList.Items), productID)

	status, data = doProductRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	// Upload an image through the storage outbound.
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", `form-data; name="file"; filename="phone.jpg"`)
	header.Set("Content-Type", "image/jpeg")
	part, err := writer.CreatePart(header)
	require.NoError(t, err)
	_, err = part.Write([]byte("\xff\xd8\xff\xe0fake-jpeg-bytes"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req, err := http.NewRequest(http.MethodPost, fmt.Sprintf("%s/api/products/%d/images", e2eBaseURL(), productID), &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", bearerToken(token))

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	uploadData, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, res.StatusCode, string(uploadData))

	uploaded := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(uploadData, uploaded))
	require.Len(t, uploaded.Data.Images, 1)
	assert.Contains(t, uploaded.Data.Images[0], "products/")

	// The uploaded image is visible from the public detail and list.
	status, data = doProductRequest(t, "", http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))
	detail := &response.WebResponse[dto.ProductResponse]{}
	require.NoError(t, json.Unmarshal(data, detail))
	require.Equal(t, uploaded.Data.Images, detail.Data.Images)

	guestList = listProducts(t, "", "?category_id="+fmt.Sprint(categoryID))
	require.Len(t, guestList.Items, 1)
	require.Equal(t, uploaded.Data.Images, guestList.Items[0].Images)

	// Soft delete removes it from every list.
	status, data = doProductRequest(t, token, http.MethodDelete, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	ownerList := listProducts(t, token, "?category_id="+fmt.Sprint(categoryID))
	require.NotContains(t, productIDs(ownerList.Items), productID)

	status, data = doProductRequest(t, token, http.MethodGet, fmt.Sprintf("/api/products/%d", productID), nil)
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Validation failure is a bad request.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "", Slug: "no-name", CategoryID: categoryID,
	})
	require.Equal(t, http.StatusBadRequest, status, string(data))

	// A soft-deleted slug can be reused.
	status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X Reborn", Slug: "phone-x", CategoryID: categoryID,
	})
	require.Equal(t, http.StatusOK, status, string(data))
}

func TestProductRequiresAuthForWrites(t *testing.T) {
	ClearAll()

	status, data := doProductRequest(t, "", http.MethodPost, "/api/products", dto.CreateProductRequest{
		Name: "Phone X", Slug: "phone-x", CategoryID: 1,
	})
	require.Equal(t, http.StatusUnauthorized, status, string(data))

	status, data = doProductRequest(t, "", http.MethodPut, "/api/products/1", dto.UpdateProductRequest{
		Name: "Phone X", Slug: "phone-x", CategoryID: 1,
	})
	require.Equal(t, http.StatusUnauthorized, status, string(data))

	status, data = doProductRequest(t, "", http.MethodDelete, "/api/products/1", nil)
	require.Equal(t, http.StatusUnauthorized, status, string(data))
}

func TestProductPagination(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doProductRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	categoryBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, categoryBody))
	categoryID := categoryBody.Data.ID

	ids := make([]int64, 0, 3)
	for i := 0; i < 3; i++ {
		status, data = doProductRequest(t, token, http.MethodPost, "/api/products", dto.CreateProductRequest{
			Name: fmt.Sprintf("Phone %d", i), Slug: fmt.Sprintf("phone-%d", i), CategoryID: categoryID, Status: "active",
		})
		require.Equal(t, http.StatusOK, status, string(data))
		body := &response.WebResponse[dto.ProductResponse]{}
		require.NoError(t, json.Unmarshal(data, body))
		ids = append(ids, body.Data.ID)
	}

	firstPage := listProducts(t, "", "?category_id="+fmt.Sprint(categoryID)+"&limit=2")
	require.Len(t, firstPage.Items, 2)
	require.True(t, firstPage.HasMore)
	require.NotEmpty(t, firstPage.NextCursor)

	secondPage := listProducts(t, "", "?category_id="+fmt.Sprint(categoryID)+"&limit=2&cursor="+firstPage.NextCursor)
	require.Len(t, secondPage.Items, 1)
	require.False(t, secondPage.HasMore)

	seen := append(productIDs(firstPage.Items), productIDs(secondPage.Items)...)
	require.Len(t, seen, 3)
	for _, id := range ids {
		require.Contains(t, seen, id)
	}
}
