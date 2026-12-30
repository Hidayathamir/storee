package orderusecase

import (
	"context"
	"errors"
	"math/bits"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/converter"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/internal/entity"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/pagination"
	"github.com/Hidayathamir/storee/pkg/sweepkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

func (u *OrderUsecaseImpl) Create(ctx context.Context, req dto.CreateOrderRequest) (dto.CheckoutResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.CheckoutResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	address := entity.Address{}
	if err := u.AddressRepository.FindByID(ctx, u.DB, &address, req.AddressID, req.UserID); err != nil {
		return dto.CheckoutResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	checkout := entity.Checkout{UserID: req.UserID}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		cart := entity.Cart{}
		if err := u.CartRepository.FindByUserIDForUpdate(ctx, tx, &cart, req.UserID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				err = errkit.SetMessage(errkit.SetCode(errors.New("cart is empty"), http.StatusBadRequest), "cart is empty")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		itemList := entity.CartItemList{}
		if err := u.CartRepository.FindItemsByCartID(ctx, tx, &itemList, cart.ID); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		if len(itemList) == 0 {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart is empty"), http.StatusBadRequest), "cart is empty")
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		itemList, ok := itemList.Only(req.ItemIDs)
		if !ok {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart changed during checkout"), http.StatusConflict), "cart changed during checkout")
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		// The reason variants are locked in ascending id order is because
		// Create and Cancel then take the same lock sequence; opposite orders
		// deadlock on multi-item orders.
		sort.Slice(itemList, func(i, j int) bool { return itemList[i].VariantID < itemList[j].VariantID })
		variants, products, err := u.lockItems(ctx, tx, itemList)
		if err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		for _, product := range products {
			if product.SellerID != nil && *product.SellerID == req.UserID {
				// The reason the checkout checks this too is because the cart can hold items from before the rule.
				msg := "you cannot buy your own product: " + product.Name
				err := errkit.SetMessage(errkit.SetCode(errors.New("you cannot buy your own product"), http.StatusConflict), msg)
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}
		orderItems := make(entity.OrderItemList, 0, len(itemList))
		rowSubtotals := make([]int64, 0, len(itemList))
		var subtotal int64
		flashRedeems := make([]flashRedeem, 0, len(itemList))
		for i, item := range itemList {
			variant := variants[i]
			product := products[variant.ProductID]
			locked := entity.ProductVariantList{variant}
			if err := u.FlashSaleRepository.AttachActiveForVariantsForUpdate(ctx, tx, &locked, time.Now()); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			variant = locked[0]
			oi, rowSubtotal, redeem, rerr := splitOrderItem(item, variant, product, "orderusecase.(*OrderUsecaseImpl).Create")
			if rerr != nil {
				return rerr
			}
			orderItems = append(orderItems, oi)
			if redeem.linkID > 0 {
				flashRedeems = append(flashRedeems, redeem)
			}
			if rowSubtotal > 0 && subtotal > 0 && (subtotal+rowSubtotal) < subtotal {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			subtotal += rowSubtotal
			rowSubtotals = append(rowSubtotals, rowSubtotal)
		}

		orders, orderOf := splitByShop(orderItems, rowSubtotals)
		bundleDiscount, err := u.applyBundleDeals(ctx, tx, orders, orderItems)
		if err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		subtotal -= bundleDiscount
		parcels := make([]int64, len(orders))
		for i, item := range orderItems {
			var ok bool
			parcels[orderOf[i]], ok = entity.AddWeight(parcels[orderOf[i]], products[item.ProductID].WeightGrams, item.Quantity)
			if !ok {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order is too heavy"), http.StatusBadRequest), "order is too heavy")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}
		if err := chooseShipping(orders, parcels, address.Province, req.Shipping); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		shopVoucher := false
		if code := strings.TrimSpace(req.VoucherCode); code != "" {
			voucher, err := u.redeemVoucher(ctx, tx, orders, code, req.UserID, subtotal)
			if err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
			shopVoucher = voucher.SellerID != nil
		}
		if code := strings.TrimSpace(req.ShippingVoucherCode); code != "" {
			if err := u.redeemShippingVoucher(ctx, tx, orders, code, req.UserID, subtotal); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		expiresAt := time.Now().Add(time.Duration(u.Config.GetOrderPaymentTTLSeconds()) * time.Second)
		for i := range orders {
			orders[i].UserID = req.UserID
			orders[i].AddressID = req.AddressID
			orders[i].DeliveryAddress = &entity.DeliveryAddress{
				RecipientName: address.RecipientName,
				Phone:         address.Phone,
				Province:      address.Province,
				City:          address.City,
				District:      address.District,
				PostalCode:    address.PostalCode,
				Detail:        address.Detail,
			}
			orders[i].Status = entity.OrderStatusPendingPayment
			orders[i].ExpiresAt = expiresAt
			orders[i].Total = orders[i].GoodsTotal() - orders[i].DiscountAmount + orders[i].ShippingCost - orders[i].ShippingDiscount
			orders[i].SellerAmount = orders[i].GoodsTotal() - orders[i].DiscountAmount
			if !shopVoucher {
				// The reason the seller gets the discount back is because the platform pays its own vouchers.
				orders[i].SellerAmount = orders[i].GoodsTotal()
			}
			checkout.Total += orders[i].Total
			if orders[i].Total < 0 || checkout.Total < 0 {
				err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}
		if err := u.OrderRepository.CreateCheckout(ctx, tx, &checkout); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}
		for i := range orders {
			orders[i].CheckoutID = checkout.ID
			if err := u.OrderRepository.Create(ctx, tx, &orders[i]); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		for i := range orderItems {
			orderItems[i].OrderID = orders[orderOf[i]].ID
		}
		if err := u.OrderRepository.CreateItems(ctx, tx, &orderItems); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		optionList := entity.OrderItemOptionList{}
		for _, item := range orderItems {
			for _, option := range item.Options {
				option.OrderItemID = item.ID
				optionList = append(optionList, option)
			}
		}
		if err := u.OrderRepository.CreateItemOptions(ctx, tx, &optionList); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		for _, item := range itemList {
			if err := u.ProductVariantRepository.DecrementStock(ctx, tx, item.VariantID, item.Quantity); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		sort.Slice(flashRedeems, func(i, j int) bool { return flashRedeems[i].linkID < flashRedeems[j].linkID })
		for _, redeem := range flashRedeems {
			if err := u.FlashSaleRepository.RedeemFlash(ctx, tx, redeem.linkID, redeem.quantity); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
			}
		}

		if err := u.sendProductsChanged(ctx, tx, orderItems); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		if err := u.CartRepository.ClearItemsByCartID(ctx, tx, &itemList); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
		}

		for i, item := range orderItems {
			orders[orderOf[i]].Items = append(orders[orderOf[i]].Items, item)
		}
		checkout.Orders = orders
		return nil
	})
	if err != nil {
		return dto.CheckoutResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Create")
	}

	res := dto.CheckoutResponse{}
	converter.EntityCheckoutToDtoCheckoutResponse(checkout, &res)
	return res, nil
}

// splitByShop makes one order per seller, in the order in which the sellers
// first appear. The second result gives the index of the order of each item.
func splitByShop(itemList entity.OrderItemList, subtotals []int64) (entity.OrderList, []int) {
	orders := entity.OrderList{}
	orderOf := make([]int, len(itemList))
	bySeller := map[int64]int{}
	for i, item := range itemList {
		seller := int64(0)
		if item.SellerID != nil {
			seller = *item.SellerID
		}
		pos, ok := bySeller[seller]
		if !ok {
			pos = len(orders)
			bySeller[seller] = pos
			orders = append(orders, entity.Order{SellerID: item.SellerID})
		}
		orders[pos].Subtotal += subtotals[i]
		orderOf[i] = pos
	}
	return orders, orderOf
}

// applyBundleDeals puts the discount of the bundle deals on the orders and returns their
// sum. Units at a flash price do not count.
func (u *OrderUsecaseImpl) applyBundleDeals(ctx context.Context, tx *gorm.DB, orders entity.OrderList, itemList entity.OrderItemList) (int64, error) {
	lines := make([]entity.BundleLine, len(itemList))
	productIDs := make([]int64, len(itemList))
	for i, item := range itemList {
		productIDs[i] = item.ProductID
		lines[i] = entity.BundleLine{ProductID: item.ProductID, Quantity: item.RegularQuantity, Amount: item.RegularQuantity * item.UnitPrice}
	}
	deals := entity.BundleDealList{}
	if err := u.BundleDealRepository.FindActive(ctx, tx, &deals, productIDs, time.Now()); err != nil {
		return 0, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).applyBundleDeals")
	}
	discounts := deals.Discounts(lines)
	var total int64
	for i := range orders {
		if orders[i].SellerID != nil {
			orders[i].BundleDiscount = discounts[*orders[i].SellerID]
			total += orders[i].BundleDiscount
		}
	}
	return total, nil
}

// chooseShipping puts the courier and the shipping cost on every order. parcels has
// the weight of each order in grams.
func chooseShipping(orders entity.OrderList, parcels []int64, province string, choices []dto.ShippingChoice) error {
	codes := converter.DtoShippingChoicesToCodes(choices)
	for i := range orders {
		seller := int64(0)
		if orders[i].SellerID != nil {
			seller = *orders[i].SellerID
		}
		option, ok := entity.PickShipping(entity.ShippingOptions(province, parcels[i]), codes[seller])
		if !ok {
			err := errkit.SetMessage(errkit.SetCode(errors.New("unknown shipping option"), http.StatusBadRequest), "unknown shipping option")
			return errkit.AddFuncName(err, "orderusecase.chooseShipping")
		}
		orders[i].ShippingCost, orders[i].ShippingCourier, orders[i].ShippingService = option.Cost, option.Courier, option.Service
	}
	return nil
}

// useVoucher locks the voucher and uses it one time for the checkout. It returns the
// part of the cart that the voucher discounts.
func (u *OrderUsecaseImpl) useVoucher(ctx context.Context, tx *gorm.DB, orders entity.OrderList, code string, shipping bool, userID int64, subtotal int64) (entity.Voucher, int64, error) {
	caller := "orderusecase.(*OrderUsecaseImpl).useVoucher"
	voucher := entity.Voucher{}
	if err := u.VoucherRepository.FindByCodeForUpdate(ctx, tx, &voucher, code); err != nil {
		return entity.Voucher{}, 0, errkit.AddFuncName(err, caller)
	}
	var used int64
	if voucher.PerUserLimit > 0 {
		if err := u.VoucherRepository.CountUserRedemptions(ctx, tx, &used, voucher.ID, userID); err != nil {
			return entity.Voucher{}, 0, errkit.AddFuncName(err, caller)
		}
	}
	bySeller := map[int64]int64{}
	for _, order := range orders {
		if order.SellerID != nil {
			bySeller[*order.SellerID] = order.GoodsTotal()
		}
	}
	now := time.Now()
	eligible, err := voucher.CheckUse(now, used, shipping, subtotal, bySeller)
	if err != nil {
		return entity.Voucher{}, 0, errkit.AddFuncName(err, caller)
	}
	if err := u.VoucherRepository.Redeem(ctx, tx, &voucher, now); err != nil {
		return entity.Voucher{}, 0, errkit.AddFuncName(err, caller)
	}
	return voucher, eligible, nil
}

// redeemShippingVoucher puts the discount on the shipping cost of all orders. The
// platform pays it, so the sellers do not notice it.
func (u *OrderUsecaseImpl) redeemShippingVoucher(ctx context.Context, tx *gorm.DB, orders entity.OrderList, code string, userID int64, subtotal int64) error {
	voucher, _, err := u.useVoucher(ctx, tx, orders, code, true, userID, subtotal)
	if err != nil {
		return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).redeemShippingVoucher")
	}
	var cost int64
	for _, order := range orders {
		cost += order.ShippingCost
	}
	discount := min(voucher.DiscountValue, cost)
	var before, given int64
	for i := range orders {
		order := &orders[i]
		before += order.ShippingCost
		upTo := shareOf(discount, before, cost)
		order.ShippingDiscount = upTo - given
		given = upTo
		order.ShippingVoucherID = &voucher.ID
		order.ShippingVoucherCode = voucher.Code
	}
	return nil
}

// redeemVoucher uses the voucher one time for the checkout and puts the discount
// on its orders: on the shop's own order, or on all orders by their subtotal.
func (u *OrderUsecaseImpl) redeemVoucher(ctx context.Context, tx *gorm.DB, orders entity.OrderList, code string, userID int64, subtotal int64) (entity.Voucher, error) {
	voucher, eligible, err := u.useVoucher(ctx, tx, orders, code, false, userID, subtotal)
	if err != nil {
		return entity.Voucher{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).redeemVoucher")
	}

	discount := voucherDiscount(voucher.DiscountType, voucher.DiscountValue, eligible)
	var before, given int64
	for i := range orders {
		order := &orders[i]
		if voucher.SellerID != nil && (order.SellerID == nil || *order.SellerID != *voucher.SellerID) {
			continue
		}
		// The reason each share is a difference of running totals is because separate rounding would lose or add units.
		before += order.GoodsTotal()
		upTo := shareOf(discount, before, eligible)
		order.DiscountAmount = upTo - given
		given = upTo
		order.VoucherID = &voucher.ID
		order.VoucherCode = voucher.Code
	}
	return voucher, nil
}

// shareOf returns amount*part/whole without overflow. It needs amount <= whole
// and part <= whole.
func shareOf(amount int64, part int64, whole int64) int64 {
	if whole <= 0 {
		return 0
	}
	hi, lo := bits.Mul64(uint64(amount), uint64(part))
	share, _ := bits.Div64(hi, lo, uint64(whole))
	return int64(share)
}

// sendProductsChanged tells search that the stock of the ordered products moved.
func (u *OrderUsecaseImpl) sendProductsChanged(ctx context.Context, tx *gorm.DB, itemList entity.OrderItemList) error {
	seen := make(map[int64]bool, len(itemList))
	for _, item := range itemList {
		if seen[item.ProductID] {
			continue
		}
		seen[item.ProductID] = true
		if err := u.ProductChangedProducer.SendProductChanged(ctx, tx, &dto.ProductChangedEvent{ProductID: item.ProductID}); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).sendProductsChanged")
		}
	}
	return nil
}

// unavailableItem turns a missing row into the conflict a buyer can act on.
func unavailableItem(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errkit.SetMessage(errkit.SetCode(errors.New("cart item unavailable"), http.StatusConflict), "cart item unavailable")
	}
	return err
}

// lockItems locks every variant and then every product of a checkout. itemList
// must be sorted by variant id; the returned variants have the same order.
func (u *OrderUsecaseImpl) lockItems(ctx context.Context, tx *gorm.DB, itemList entity.CartItemList) (entity.ProductVariantList, map[int64]entity.Product, error) {
	variants := make(entity.ProductVariantList, len(itemList))
	productIDs := make([]int64, 0, len(itemList))
	for i, item := range itemList {
		if err := u.ProductVariantRepository.FindByIDForUpdate(ctx, tx, &variants[i], item.VariantID); err != nil {
			return nil, nil, errkit.AddFuncName(unavailableItem(err), "orderusecase.(*OrderUsecaseImpl).lockItems")
		}
		if item.Quantity > variants[i].Stock {
			err := errkit.SetMessage(errkit.SetCode(errors.New("insufficient stock"), http.StatusConflict), "insufficient stock")
			return nil, nil, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).lockItems")
		}
		productIDs = append(productIDs, variants[i].ProductID)
	}

	// The reason products are locked after all variants and in id order is because variant order does not give one product order, so two checkouts could wait for each other.
	slices.Sort(productIDs)
	productIDs = slices.Compact(productIDs)
	products := make(map[int64]entity.Product, len(productIDs))
	for _, id := range productIDs {
		product := entity.Product{}
		if err := u.ProductRepository.FindByIDForUpdate(ctx, tx, &product, id); err != nil {
			return nil, nil, errkit.AddFuncName(unavailableItem(err), "orderusecase.(*OrderUsecaseImpl).lockItems")
		}
		if product.Status != entity.ProductStatusActive {
			err := errkit.SetMessage(errkit.SetCode(errors.New("cart item unavailable"), http.StatusConflict), "cart item unavailable")
			return nil, nil, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).lockItems")
		}
		products[id] = product
	}
	return variants, products, nil
}

func (u *OrderUsecaseImpl) GetByID(ctx context.Context, req dto.GetOrderRequest) (dto.OrderResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).GetByID")
	}

	order := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, u.DB, &order, req.ID); err != nil {
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).GetByID")
	}
	if order.UserID != req.UserID {
		if !req.Actor.ManagesAny(order.SellerIDs()) {
			err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
			return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).GetByID")
		}
	}
	hideFromSeller(&order, req.UserID)

	res := dto.OrderResponse{}
	converter.EntityOrderToDtoOrderResponse(order, &res)
	return res, nil
}

func (u *OrderUsecaseImpl) List(ctx context.Context, req dto.ListOrdersRequest) (dto.ListOrdersResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	cursor, hasCursor, derr := pagination.Decode(req.Cursor)
	if derr != nil {
		derr = errkit.SetCode(derr, http.StatusBadRequest)
		return dto.ListOrdersResponse{}, errkit.AddFuncName(derr, "orderusecase.(*OrderUsecaseImpl).List")
	}

	limit := req.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}

	// The reason seller scope requires SellerID to equal UserID is because
	// the controller stamps both from the session; a mismatch means a
	// hand-built request trying to read another seller's orders.
	if req.Scope == dto.ListOrdersScopeSeller && (req.SellerID == nil || *req.SellerID != req.UserID) {
		err = errkit.SetMessage(errkit.SetCode(errors.New("seller_id must be the current user"), http.StatusBadRequest), "seller_id must be the current user")
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	if req.Scope == dto.ListOrdersScopeAll && !req.Actor.IsAdmin {
		err = errkit.SetMessage(errkit.SetCode(errors.New("only an admin may do this"), http.StatusForbidden), "only an admin may do this")
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	orderList := entity.OrderList{}
	err = u.OrderRepository.FindPage(ctx, u.DB, &orderList, req.Scope, req.UserID, req.Status, cursor, hasCursor, limit+1)
	if err != nil {
		return dto.ListOrdersResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).List")
	}

	hasMore := len(orderList) > limit
	if hasMore {
		orderList = orderList[:limit]
	}

	items := make([]dto.OrderResponse, 0, len(orderList))
	for _, order := range orderList {
		hideFromSeller(&order, req.UserID)
		res := dto.OrderResponse{}
		converter.EntityOrderToDtoOrderResponse(order, &res)
		items = append(items, res)
	}

	nextCursor := ""
	if hasMore && len(orderList) > 0 {
		last := orderList[len(orderList)-1]
		nextCursor = pagination.Encode(pagination.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}

	return dto.ListOrdersResponse{Items: items, NextCursor: nextCursor, HasMore: hasMore}, nil
}

// hideFromSeller removes what a reader who is not the buyer must not see.
func hideFromSeller(order *entity.Order, readerID int64) {
	if order.UserID == readerID {
		return
	}
	// The reason the checkout is removed is because it names the buyer's orders at other shops.
	order.Checkout = nil
	if order.Status == entity.OrderStatusPendingPayment || order.Status == entity.OrderStatusCancelled {
		// The reason the address is removed is because the seller needs it only to ship.
		order.DeliveryAddress = nil
	}
}

func firstProductImageURL(product entity.Product) string {
	if len(product.Images) == 0 {
		return ""
	}
	return product.Images[0].ImageURL
}

func snapshotOrderItem(item entity.CartItem, variant entity.ProductVariant, product entity.Product) entity.OrderItem {
	options := make([]entity.OrderItemOption, 0, len(variant.Options))
	for _, option := range variant.Options {
		options = append(options, entity.OrderItemOption{OptionName: option.OptionName, OptionValue: option.OptionValue})
	}
	return entity.OrderItem{
		SellerID:    product.SellerID,
		VariantID:   variant.ID,
		ProductID:   product.ID,
		ProductName: product.Name,
		ImageURL:    firstProductImageURL(product),
		VariantSKU:  variant.SKU,
		UnitPrice:   variant.Price,
		Quantity:    item.Quantity,
		Options:     options,
	}
}

func splitOrderItem(item entity.CartItem, variant entity.ProductVariant, product entity.Product, caller string) (entity.OrderItem, int64, flashRedeem, error) {
	flashQty := int64(0)
	if variant.FlashSaleLinkID != nil && variant.FlashSaleAvailable != nil && variant.FlashSalePriceVal != nil {
		flashQty = item.Quantity
		if *variant.FlashSaleAvailable < flashQty {
			flashQty = *variant.FlashSaleAvailable
		}
		if flashQty < 0 {
			flashQty = 0
		}
	}
	regularQty := item.Quantity - flashQty
	rowSubtotal := variant.Price * regularQty
	if variant.FlashSalePriceVal != nil {
		rowSubtotal += *variant.FlashSalePriceVal * flashQty
	}
	if variant.Price > 0 && variant.Price*regularQty/variant.Price != regularQty {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	if variant.FlashSalePriceVal != nil && multipliedOverflows(*variant.FlashSalePriceVal, flashQty) {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	if rowSubtotal < 0 {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order total overflow"), http.StatusBadRequest), "order total overflow")
		return entity.OrderItem{}, 0, flashRedeem{}, errkit.AddFuncName(err, caller)
	}
	oi := snapshotOrderItem(item, variant, product)
	oi.RegularQuantity = regularQty
	oi.FlashQuantity = flashQty
	if variant.FlashSalePriceVal != nil {
		oi.FlashSalePrice = variant.FlashSalePriceVal
	}
	redeem := flashRedeem{}
	if flashQty > 0 && variant.FlashSaleLinkID != nil {
		redeem = flashRedeem{linkID: *variant.FlashSaleLinkID, quantity: flashQty}
		linkID := *variant.FlashSaleLinkID
		oi.FlashSaleVariantID = &linkID
	}
	return oi, rowSubtotal, redeem, nil
}

type flashRedeem struct {
	linkID   int64
	quantity int64
}

func voucherDiscount(discountType string, discountValue int64, subtotal int64) int64 {
	var discount int64
	if discountType == entity.VoucherDiscountPercent {
		// The reason the division comes first is because subtotal * discountValue can exceed int64.
		discount = subtotal/100*discountValue + subtotal%100*discountValue/100
	} else {
		discount = discountValue
	}
	if discount > subtotal {
		discount = subtotal
	}
	if discount < 0 {
		discount = 0
	}
	return discount
}

func multipliedOverflows(a int64, b int64) bool {
	if a == 0 || b == 0 {
		return false
	}
	return a*b/a != b
}

// Cancel cancels a pending_payment order owned by req.UserID, with every other
// order of the same checkout because one payment covers them all. It returns
// their stock, flash pool and voucher redemption exactly once. Repeating the
// call on an already-cancelled order refuses with 409 (no second release,
// no second event): the caller must not mistake a double-cancel for a
// fresh cancellation. A paid order that is not shipped is cancelled alone and
// refunded. Shipped and completed orders refuse with 409.
func (u *OrderUsecaseImpl) Cancel(ctx context.Context, req dto.CancelOrderRequest) (dto.OrderResponse, error) {
	err := validatorkit.Validate.Struct(&req)
	if err != nil {
		err = errkit.SetCode(err, http.StatusBadRequest)
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Cancel")
	}

	order := entity.Order{}
	err = u.DB.Transaction(func(tx *gorm.DB) error {
		if err := u.OrderRepository.FindByID(ctx, tx, &order, req.ID); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Cancel")
		}
		if order.UserID == req.UserID && order.Status == entity.OrderStatusPaid {
			return u.cancelPaidByBuyerTx(ctx, tx, &order)
		}
		return u.cancelOrderTx(ctx, tx, &order, req.ID, &req.UserID, time.Time{})
	})
	if err != nil {
		return dto.OrderResponse{}, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).Cancel")
	}

	res := dto.OrderResponse{}
	converter.EntityOrderToDtoOrderResponse(order, &res)
	return res, nil
}

// ExpirePending cancels every pending_payment order whose deadline has
// passed, each in its own transaction. One poison order (e.g. a release
// guard abort) logs and counts as a failure but never blocks the rest of
// the batch; the row-lock + status flip inside cancelOrderTx keeps racing
// ticks, manual cancels and payments exactly-once. limit caps one scan;
// the worker loops ticks for the remainder.
func (u *OrderUsecaseImpl) ExpirePending(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	if limit <= 0 {
		limit = u.Config.GetOrderExpiryBatchSize()
	}
	var ids []int64
	if err := u.OrderRepository.FindDueIDs(ctx, u.DB, &ids, entity.OrderStatusPendingPayment, now, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).ExpirePending")
	}

	cancelled, failedIDs := sweepkit.Each(ctx, "expire pending", ids, func(id int64) (bool, error) {
		order := entity.Order{}
		err := u.DB.Transaction(func(tx *gorm.DB) error {
			return u.cancelOrderTx(ctx, tx, &order, id, nil, now)
		})
		return order.Status == entity.OrderStatusCancelled, err
	})
	return len(ids), cancelled, failedIDs, nil
}

// cancelOrderTx is the single cancel core shared by the user endpoint
// (userID set: ownership enforced) and the expiry sweep (userID nil: the
// caller already selected a due pending order, and this tx re-checks the
// deadline under lock). It cancels every order of the checkout. The lock on
// those rows serializes racers; the guarded
// UpdateStatus flip from pending_payment is the exactly-once claim — only
// the winning transaction runs the releases below, in variant/link
// ascending order to match Create's lock sequence. An already-cancelled
// order refuses with 409 on the user path (userID set); the sweep path
// (userID nil) never sees one because it only selects pending orders, and
// a racing manual cancel loses to the row lock then hits this same 409.
func (u *OrderUsecaseImpl) cancelOrderTx(ctx context.Context, tx *gorm.DB, order *entity.Order, orderID int64, userID *int64, sweepNow time.Time) error {
	caller := "orderusecase.(*OrderUsecaseImpl).cancelOrderTx"
	if err := u.OrderRepository.FindByID(ctx, tx, order, orderID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if userID != nil && order.UserID != *userID {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order not found"), http.StatusNotFound), "order not found")
		return errkit.AddFuncName(err, caller)
	}
	orders := entity.OrderList{}
	if err := u.OrderRepository.FindByCheckoutIDForUpdate(ctx, tx, &orders, order.CheckoutID); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	// The reason the first order decides is because all orders of a checkout stay pending_payment until one step pays or cancels all of them.
	first := orders[0]
	if first.Status == entity.OrderStatusCancelled {
		if userID == nil {
			// The reason the sweep treats an already-cancelled order as done is because a racing manual cancel, or this batch, already released stock; counting it as failure would exclude it and log a false error.
			order.Status = first.Status
			return nil
		}
		err := errkit.SetMessage(errkit.SetCode(errors.New("order already cancelled"), http.StatusConflict), "order already cancelled")
		return errkit.AddFuncName(err, caller)
	}
	if first.Status != entity.OrderStatusPendingPayment {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be cancelled"), http.StatusConflict), "order cannot be cancelled")
		return errkit.AddFuncName(err, caller)
	}
	if userID == nil && !sweepNow.IsZero() && sweepNow.Before(first.ExpiresAt) {
		// The reason the order is left pending is because the sweep peeked a
		// stale due set (deadline moved after the scan); it then waits for
		// its real deadline.
		err := errkit.SetMessage(errkit.SetCode(errors.New("order not expired"), http.StatusConflict), "order not expired")
		return errkit.AddFuncName(err, caller)
	}

	// The reason the transition is claimed first is because the CAS flip
	// succeeds for exactly one transaction; losers block on the row lock,
	// then see cancelled above.
	itemList := entity.OrderItemList{}
	for i := range orders {
		orderItems := entity.OrderItemList{}
		if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &orderItems, orders[i].ID); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		if err := u.OrderRepository.UpdateStatus(ctx, tx, &orders[i], entity.OrderStatusCancelled); err != nil {
			return errkit.AddFuncName(err, caller)
		}
		itemList = append(itemList, orderItems...)
	}
	order.Status = entity.OrderStatusCancelled

	if err := u.returnStock(ctx, tx, itemList); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if err := u.releaseVouchers(ctx, tx, orders, orders); err != nil {
		return errkit.AddFuncName(err, caller)
	}

	// The reason the pending payment is deliberately NOT failed here is
	// because Confirm locks payment->order while cancel locks
	// order->variants, so updating the payment row inside this tx deadlocks
	// against a racing Confirm. Confirm's cancelled branch refunds the payment
	// lazily, and Pay refuses cancelled orders, so no new payable row can
	// appear meanwhile.

	if err := u.sendProductsChanged(ctx, tx, itemList); err != nil {
		return errkit.AddFuncName(err, caller)
	}
	for _, o := range orders {
		event := dto.OrderStatusEvent{UserID: o.UserID, OrderID: o.ID, Status: entity.OrderStatusCancelled}
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return errkit.AddFuncName(err, caller)
		}
	}
	return nil
}

// releaseVouchers gives the voucher uses of the cancelled orders back. A voucher that also
// discounts another order of the checkout stays used until that order is cancelled too.
func (u *OrderUsecaseImpl) releaseVouchers(ctx context.Context, tx *gorm.DB, checkout entity.OrderList, cancelled entity.OrderList) error {
	discount := func(order entity.Order) *int64 { return order.VoucherID }
	shipping := func(order entity.Order) *int64 { return order.ShippingVoucherID }
	// The reason the discount voucher comes first is because a checkout locks them in this order too.
	for _, voucherOf := range []func(entity.Order) *int64{discount, shipping} {
		free := map[int64]int64{}
		for _, order := range cancelled {
			if id := voucherOf(order); id != nil {
				free[*id] = 1
			}
		}
		for _, order := range checkout {
			if id := voucherOf(order); id != nil && order.Status != entity.OrderStatusCancelled {
				delete(free, *id)
			}
		}
		for _, id := range sortedKeys(free) {
			if err := u.VoucherRepository.Release(ctx, tx, id); err != nil {
				return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).releaseVouchers")
			}
		}
	}
	return nil
}

// CancelUnshipped cancels and refunds paid orders that the seller did not ship in
// time. The other orders of the checkout stay as they are.
func (u *OrderUsecaseImpl) CancelUnshipped(ctx context.Context, now time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	var ids []int64
	if err := u.OrderRepository.FindDueIDs(ctx, u.DB, &ids, entity.OrderStatusPaid, now, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).CancelUnshipped")
	}
	isDue := func(_ *gorm.DB, order entity.Order) (bool, error) { return !now.Before(order.ExpiresAt), nil }
	cancelled, failedIDs := u.cancelPaid(ctx, "cancel unshipped", ids, entity.RefundReasonNotShipped, isDue)
	return len(ids), cancelled, failedIDs, nil
}

// CancelOfBannedSellers cancels and refunds the paid orders of banned sellers. It also
// ends an order that the buyer paid after the ban.
func (u *OrderUsecaseImpl) CancelOfBannedSellers(ctx context.Context, _ time.Time, limit int, excludeIDs []int64) (int, int, []int64, error) {
	var ids []int64
	if err := u.OrderRepository.FindIDsOfBannedSellers(ctx, u.DB, &ids, entity.OrderStatusPaid, limit, excludeIDs); err != nil {
		return 0, 0, nil, errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).CancelOfBannedSellers")
	}
	// The reason the ban is checked again is because an admin can remove it while this batch runs, and a cancelled order does not come back.
	isBanned := func(tx *gorm.DB, order entity.Order) (bool, error) {
		banned := false
		err := u.ProductRepository.LockSeller(ctx, tx, &banned, *order.SellerID)
		return banned, err
	}
	cancelled, failedIDs := u.cancelPaid(ctx, "cancel of banned sellers", ids, entity.RefundReasonShopClosed, isBanned)
	return len(ids), cancelled, failedIDs, nil
}

// cancelPaidByBuyerTx cancels and refunds one paid order. The other orders of the
// checkout stay as they are, because other shops can already pack them.
func (u *OrderUsecaseImpl) cancelPaidByBuyerTx(ctx context.Context, tx *gorm.DB, order *entity.Order) error {
	caller := "orderusecase.(*OrderUsecaseImpl).cancelPaidByBuyerTx"
	always := func(*gorm.DB, entity.Order) (bool, error) { return true, nil }
	changed, err := u.cancelPaidTx(ctx, tx, order.ID, entity.RefundReasonBuyerCancelled, always)
	if err != nil {
		return errkit.AddFuncName(err, caller)
	}
	if !changed {
		err := errkit.SetMessage(errkit.SetCode(errors.New("order cannot be cancelled"), http.StatusConflict), "order cannot be cancelled")
		return errkit.AddFuncName(err, caller)
	}
	order.Status = entity.OrderStatusCancelled
	return nil
}

func (u *OrderUsecaseImpl) cancelPaid(ctx context.Context, name string, ids []int64, reason string, isDue func(tx *gorm.DB, order entity.Order) (bool, error)) (int, []int64) {
	return sweepkit.Each(ctx, name, ids, func(id int64) (bool, error) {
		changed := false
		err := u.DB.Transaction(func(tx *gorm.DB) error {
			var err error
			changed, err = u.cancelPaidTx(ctx, tx, id, reason, isDue)
			return err
		})
		return changed, err
	})
}

func (u *OrderUsecaseImpl) cancelPaidTx(ctx context.Context, tx *gorm.DB, id int64, reason string, isDue func(tx *gorm.DB, order entity.Order) (bool, error)) (bool, error) {
	caller := "orderusecase.(*OrderUsecaseImpl).cancelPaidTx"
	peek := entity.Order{}
	if err := u.OrderRepository.FindByID(ctx, tx, &peek, id); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	// The reason all orders of the checkout are locked is because the last cancelled one gives the voucher use back.
	orders := entity.OrderList{}
	if err := u.OrderRepository.FindByCheckoutIDForUpdate(ctx, tx, &orders, peek.CheckoutID); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	pos := slices.IndexFunc(orders, func(o entity.Order) bool { return o.ID == id })
	if pos < 0 || orders[pos].Status != entity.OrderStatusPaid {
		return false, nil
	}
	due, err := isDue(tx, orders[pos])
	if err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if !due {
		return false, nil
	}
	order := &orders[pos]

	itemList := entity.OrderItemList{}
	if err := u.OrderRepository.FindItemsByOrderID(ctx, tx, &itemList, order.ID); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if err := u.OrderRepository.UpdateStatus(ctx, tx, order, entity.OrderStatusCancelled); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	refund := entity.Refund{OrderID: order.ID, UserID: order.UserID, Amount: order.Total, Reason: reason}
	if err := u.OrderRepository.CreateRefund(ctx, tx, &refund); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if err := u.returnStock(ctx, tx, itemList); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if err := u.releaseVouchers(ctx, tx, orders, entity.OrderList{*order}); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	if err := u.sendProductsChanged(ctx, tx, itemList); err != nil {
		return false, errkit.AddFuncName(err, caller)
	}
	buyerEvent, sellerEvent := dto.OrderEventNotShipped, dto.OrderEventSellerNotShipped
	switch reason {
	case entity.RefundReasonShopClosed:
		buyerEvent, sellerEvent = dto.OrderEventShopClosed, ""
	case entity.RefundReasonBuyerCancelled:
		buyerEvent, sellerEvent = dto.OrderEventCancelledRefunded, dto.OrderEventSellerCancelled
	}
	events := []dto.OrderStatusEvent{{UserID: order.UserID, OrderID: order.ID, Status: buyerEvent}}
	if sellerEvent != "" && order.SellerID != nil {
		events = append(events, dto.OrderStatusEvent{UserID: *order.SellerID, OrderID: order.ID, Status: sellerEvent})
	}
	for _, event := range events {
		if err := u.OrderStatusProducer.SendOrderStatus(ctx, tx, &event); err != nil {
			return false, errkit.AddFuncName(err, caller)
		}
	}
	return true, nil
}

// returnStock gives the stock and the flash sale units of cancelled items back,
// in ascending id order to match the lock sequence of Create.
func (u *OrderUsecaseImpl) returnStock(ctx context.Context, tx *gorm.DB, itemList entity.OrderItemList) error {
	stockReturns := map[int64]int64{}
	flashReturns := map[int64]int64{}
	for _, item := range itemList {
		stockReturns[item.VariantID] += item.Quantity
		if item.FlashQuantity <= 0 {
			continue
		}
		if item.FlashSaleVariantID == nil {
			// The reason legacy items only log is because their flash sale link was never saved, so the flash units cannot be returned.
			logkit.Logger.WithContext(ctx).WithField("order_id", item.OrderID).
				WithField("variant_id", item.VariantID).
				WithField("flash_quantity", item.FlashQuantity).
				Warn("legacy order item has no flash link id, flash units not returned")
			continue
		}
		flashReturns[*item.FlashSaleVariantID] += item.FlashQuantity
	}
	for _, variantID := range sortedKeys(stockReturns) {
		if err := u.ProductVariantRepository.IncrementStock(ctx, tx, variantID, stockReturns[variantID]); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).returnStock")
		}
	}
	for _, linkID := range sortedKeys(flashReturns) {
		if err := u.FlashSaleRepository.ReleaseFlash(ctx, tx, linkID, flashReturns[linkID]); err != nil {
			return errkit.AddFuncName(err, "orderusecase.(*OrderUsecaseImpl).returnStock")
		}
	}
	return nil
}

func sortedKeys(m map[int64]int64) []int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}
