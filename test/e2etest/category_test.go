package e2etest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/inbound/http/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func categoryRequest(name, slug string, parentID *int64) dto.CreateCategoryRequest {
	return dto.CreateCategoryRequest{
		Name:     name,
		Slug:     slug,
		ParentID: parentID,
	}
}

func doCategoryRequest(t *testing.T, token, method, path string, body any) (int, []byte) {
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

func listCategoryTree(t *testing.T, token string) []dto.CategoryResponse {
	t.Helper()

	status, data := doCategoryRequest(t, token, http.MethodGet, "/api/categories", nil)
	require.Equal(t, http.StatusOK, status, string(data))

	body := &response.WebResponse[[]dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, body))
	return body.Data
}

func TestCategoryFlow(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	status, data := doCategoryRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics", "electronics", nil))
	require.Equal(t, http.StatusOK, status, string(data))
	parentBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, parentBody))
	parentID := parentBody.Data.ID
	require.NotZero(t, parentID)
	require.Nil(t, parentBody.Data.ParentID)
	require.Equal(t, "electronics", parentBody.Data.Slug)

	status, data = doCategoryRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Phones", "phones", &parentID))
	require.Equal(t, http.StatusOK, status, string(data))
	childBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, childBody))
	childID := childBody.Data.ID
	require.NotZero(t, childID)
	require.NotNil(t, childBody.Data.ParentID)
	require.Equal(t, parentID, *childBody.Data.ParentID)

	tree := listCategoryTree(t, token)
	require.Len(t, tree, 1)
	require.Equal(t, parentID, tree[0].ID)
	require.Len(t, tree[0].Children, 1)
	require.Equal(t, childID, tree[0].Children[0].ID)

	// Duplicate slug is a conflict.
	status, data = doCategoryRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Electronics Again", "electronics", nil))
	require.Equal(t, http.StatusConflict, status, string(data))

	// Unknown parent is not found.
	missing := int64(999999)
	status, data = doCategoryRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("Orphan", "orphan", &missing))
	require.Equal(t, http.StatusNotFound, status, string(data))

	// Delete parent is blocked while child exists.
	status, data = doCategoryRequest(t, adminToken(t), http.MethodDelete, fmt.Sprintf("/api/categories/%d", parentID), nil)
	require.Equal(t, http.StatusConflict, status, string(data))

	// Update child.
	status, data = doCategoryRequest(t, adminToken(t), http.MethodPut, fmt.Sprintf("/api/categories/%d", childID), dto.UpdateCategoryRequest{
		Name: "Mobile Phones",
		Slug: "mobile-phones",
	})
	require.Equal(t, http.StatusOK, status, string(data))
	updatedBody := &response.WebResponse[dto.CategoryResponse]{}
	require.NoError(t, json.Unmarshal(data, updatedBody))
	require.Equal(t, "Mobile Phones", updatedBody.Data.Name)
	require.Nil(t, updatedBody.Data.ParentID)

	tree = listCategoryTree(t, token)
	require.Len(t, tree, 2)

	// Delete child, then parent succeeds.
	status, data = doCategoryRequest(t, adminToken(t), http.MethodDelete, fmt.Sprintf("/api/categories/%d", childID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	status, data = doCategoryRequest(t, adminToken(t), http.MethodDelete, fmt.Sprintf("/api/categories/%d", parentID), nil)
	require.Equal(t, http.StatusOK, status, string(data))

	tree = listCategoryTree(t, token)
	require.Empty(t, tree)

	// Validation failure is a bad request.
	status, data = doCategoryRequest(t, adminToken(t), http.MethodPost, "/api/categories", categoryRequest("", "no-name", nil))
	require.Equal(t, http.StatusBadRequest, status, string(data))
}

func TestCategoryWritesRequireAuth(t *testing.T) {
	ClearAll()

	status, data := doCategoryRequest(t, "", http.MethodGet, "/api/categories", nil)
	require.Equal(t, http.StatusOK, status, string(data))

	for _, write := range []struct{ method, path string }{
		{http.MethodPost, "/api/categories"},
		{http.MethodPut, "/api/categories/1"},
		{http.MethodDelete, "/api/categories/1"},
	} {
		status, data = doCategoryRequest(t, "", write.method, write.path, categoryRequest("Open", "open", nil))
		require.Equal(t, http.StatusUnauthorized, status, string(data))
	}
}

func TestCategoryTreeEmpty(t *testing.T) {
	ClearAll()

	token := registerAndLoginDefaultUser(t)

	tree := listCategoryTree(t, token)
	require.Empty(t, tree)
	assert.NotNil(t, tree)
}
