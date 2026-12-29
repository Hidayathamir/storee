package e2etest

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/stretchr/testify/require"
)

// TestProductReport follows a report until the admin removes the product and puts it back.
func TestProductReport(t *testing.T) {
	s := seedTwoShops(t)
	admin := adminToken(t)
	var productID int64
	require.NoError(t, db.Raw("select product_id from product_variants where id = ?", s.mug).Scan(&productID).Error)
	path := fmt.Sprintf("/api/products/%d", productID)
	report := dto.CreateProductReportRequest{Reason: "counterfeit", Note: "This is a copy."}
	reports := func(query string) []dto.ProductReportResponse {
		return getData[dto.ListProductReportsResponse](t, admin, "/api/products/_reports"+query).Items
	}

	requireStatus(t, http.StatusUnauthorized, "", http.MethodPost, path+"/reports", report)
	requireStatus(t, http.StatusBadRequest, s.rival, http.MethodPost, path+"/reports", report)
	requireStatus(t, http.StatusBadRequest, s.buyer, http.MethodPost, path+"/reports", dto.CreateProductReportRequest{Reason: "ugly"})
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodPost, "/api/products/999999/reports", report)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, path+"/reports", report)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, path+"/reports", report)

	requireStatus(t, http.StatusForbidden, s.rival, http.MethodGet, "/api/products/_reports", nil)
	requireStatus(t, http.StatusForbidden, s.buyer, http.MethodPut, path+"/removal", dto.RemoveProductRequest{Reason: "I do not like it"})
	open := reports("")
	require.Len(t, open, 1)
	require.Equal(t, []string{"Mug", "active", "counterfeit", "This is a copy."}, []string{open[0].ProductName, open[0].ProductStatus, open[0].Reason, open[0].Note})
	require.Equal(t, userIDOf(t, s.rival), open[0].Seller.ID)
	requireStatus(t, http.StatusOK, admin, http.MethodPut, fmt.Sprintf("/api/products/_reports/%d/resolve", open[0].ID), nil)
	require.Empty(t, reports(""))
	require.Len(t, reports("?resolved=true"), 1)
	requireStatus(t, http.StatusOK, s.buyer, http.MethodGet, path, nil)

	requireStatus(t, http.StatusOK, s.buyer, http.MethodPost, path+"/reports", report)
	requireStatus(t, http.StatusOK, s.owner, http.MethodPost, path+"/reports", report)
	createdID(t, s.buyer, "/api/cart/items", dto.AddCartItemRequest{VariantID: s.mug, Quantity: 1})
	requireStatus(t, http.StatusBadRequest, admin, http.MethodPut, path+"/removal", dto.RemoveProductRequest{Reason: " "})
	requireStatus(t, http.StatusOK, admin, http.MethodPut, path+"/removal", dto.RemoveProductRequest{Reason: "It is a copy"})
	requireStatus(t, http.StatusConflict, admin, http.MethodPut, path+"/removal", dto.RemoveProductRequest{Reason: "Again"})
	require.Empty(t, reports(""), "all reports about the product are closed")
	requireStatus(t, http.StatusNotFound, s.buyer, http.MethodGet, path, nil)
	requireStatus(t, http.StatusConflict, s.buyer, http.MethodPost, "/api/orders", dto.CreateOrderRequest{AddressID: s.address})
	news := waitForNotifications(t, s.rival, 1).Items[0]
	require.Equal(t, entity.NotificationTypeProductRemoved, news.Type)
	require.Equal(t, "An admin removed Mug. Reason: It is a copy", news.Message)

	mine := getData[dto.ProductResponse](t, s.rival, path)
	require.Equal(t, []string{"removed", "It is a copy"}, []string{mine.Status, mine.RemovedReason})
	requireStatus(t, http.StatusOK, s.rival, http.MethodPut, path, dto.UpdateProductRequest{Name: "Cup", Slug: "cup", CategoryID: mine.CategoryID, Status: "active"})
	require.Equal(t, "removed", getData[dto.ProductResponse](t, s.rival, path).Status, "the seller cannot put it back")

	requireStatus(t, http.StatusForbidden, s.rival, http.MethodDelete, path+"/removal", nil)
	requireStatus(t, http.StatusOK, admin, http.MethodDelete, path+"/removal", nil)
	requireStatus(t, http.StatusConflict, admin, http.MethodDelete, path+"/removal", nil)
	back := getData[dto.ProductResponse](t, s.buyer, path)
	require.Equal(t, []string{"Cup", "active", ""}, []string{back.Name, back.Status, back.RemovedReason})

	requireStatus(t, http.StatusOK, s.rival, http.MethodPut, path, dto.UpdateProductRequest{Name: "Cup", Slug: "cup", CategoryID: mine.CategoryID, Status: "draft"})
	requireStatus(t, http.StatusOK, admin, http.MethodPut, path+"/removal", dto.RemoveProductRequest{Reason: "Again"})
	requireStatus(t, http.StatusOK, admin, http.MethodDelete, path+"/removal", nil)
	require.Equal(t, "draft", getData[dto.ProductResponse](t, s.rival, path).Status, "a draft does not go for sale by itself")
}
