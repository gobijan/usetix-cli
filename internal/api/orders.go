package api

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

type Order struct {
	PublicID        string               `json:"public_id"`
	ShopURL         string               `json:"shop_url,omitempty"`
	OrderCode       string               `json:"order_code"`
	DisplayNumber   string               `json:"display_number"`
	Status          string               `json:"status"`
	Origin          string               `json:"origin"`
	CustomerName    string               `json:"customer_name"`
	CustomerEmail   *string              `json:"customer_email"`
	DeliveryEmail   *string              `json:"delivery_email"`
	StaffNote       *string              `json:"staff_note"`
	Total           Money                `json:"total"`
	Fees            OrderFees            `json:"fees"`
	PaymentProvider string               `json:"payment_provider"`
	OutsidePayment  *OrderOutsidePayment `json:"outside_payment"`
	SalesPoint      *SalesPointReference `json:"sales_point"`
	Archived        bool                 `json:"archived"`
	PaidAt          *string              `json:"paid_at"`
	CreatedAt       string               `json:"created_at"`
	ItemCount       int                  `json:"item_count"`
	LineCount       int                  `json:"line_count"`
	ProductQuantity int                  `json:"product_quantity"`
	Attribution     map[string]any       `json:"attribution"`
}

// OrderOutsidePayment says how a box_office order was paid outside Usetix:
// till, bank_transfer, invoice, sales_point or other, with the optional
// reference given when it was booked.
type OrderOutsidePayment struct {
	Method    string  `json:"method"`
	Reference *string `json:"reference"`
}

type OrderFees struct {
	BuyerPlatformFee string `json:"buyer_platform_fee"`
	Custom           string `json:"custom"`
}

type OrderItem struct {
	PublicID                    string  `json:"public_id"`
	CheckInCode                 string  `json:"check_in_code"`
	DisplayCheckInCode          string  `json:"display_check_in_code"`
	TicketTitle                 string  `json:"ticket_title"`
	AttendeeName                *string `json:"attendee_name"`
	PlaceLabel                  *string `json:"place_label"`
	EventID                     int64   `json:"event_id"`
	EventSlug                   string  `json:"event_slug"`
	Redeemed                    bool    `json:"redeemed"`
	RedeemedAt                  *string `json:"redeemed_at"`
	AdmissionStatus             string  `json:"admission_status"`
	AdmissionCancellationStatus *string `json:"admission_cancellation_status"`
	BlockedReason               *string `json:"blocked_reason"`
}

type OrderTax struct {
	Rate     string `json:"rate"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type VoucherPurchaseSummary struct {
	PublicID       string  `json:"public_id"`
	Status         string  `json:"status"`
	VoucherAmount  Money   `json:"voucher_amount"`
	PaidAmount     Money   `json:"paid_amount"`
	BonusAmount    Money   `json:"bonus_amount"`
	RecipientName  *string `json:"recipient_name"`
	RecipientEmail *string `json:"recipient_email"`
	DeliveryMode   string  `json:"delivery_mode"`
	ScheduledFor   *string `json:"scheduled_for"`
	DeliveredAt    *string `json:"delivered_at"`
	VoucherID      *string `json:"voucher_id"`
}

type OrderLine struct {
	PublicID        string                  `json:"public_id"`
	ProductID       *string                 `json:"product_id"`
	ProductType     string                  `json:"product_type"`
	Name            string                  `json:"name"`
	Description     *string                 `json:"description"`
	Quantity        int                     `json:"quantity"`
	UnitPrice       Money                   `json:"unit_price"`
	Subtotal        Money                   `json:"subtotal"`
	Discount        Money                   `json:"discount"`
	Tax             OrderTax                `json:"tax"`
	Total           Money                   `json:"total"`
	FulfilledAt     *string                 `json:"fulfilled_at"`
	VoucherPurchase *VoucherPurchaseSummary `json:"voucher_purchase,omitempty"`
}

type OrderDetail struct {
	Order
	Lines []OrderLine `json:"lines"`
	Items []OrderItem `json:"items"`
}

type OrdersResponse struct {
	Orders []Order `json:"orders"`
	Stats  struct {
		OrderCount int   `json:"order_count"`
		Revenue    Money `json:"revenue"`
	} `json:"stats"`
	Pagination OrdersPagination `json:"pagination"`
}

type OrdersPagination struct {
	TotalCount int     `json:"total_count"`
	Limit      int     `json:"limit"`
	NextPage   *string `json:"next_page"`
}

type OrdersQuery struct {
	Period          string
	EventSlug       string
	Query           string
	IncludeArchived bool
	Limit           int
	Page            string
}

type v1OrderListing struct {
	ID                   string   `json:"id"`
	PublicID             string   `json:"public_id"`
	DisplayNumber        string   `json:"display_number"`
	State                string   `json:"state"`
	Archived             bool     `json:"archived"`
	BuyerName            string   `json:"buyer_name"`
	BuyerEmail           string   `json:"buyer_email"`
	Currency             string   `json:"currency"`
	TotalCents           int64    `json:"total_cents"`
	RefundedCents        int64    `json:"refunded_cents"`
	TicketCount          int64    `json:"ticket_count"`
	RedeemedCount        int64    `json:"redeemed_count"`
	CancelledCount       int64    `json:"cancelled_count"`
	EventTitles          []string `json:"event_titles"`
	OtherProducts        []string `json:"other_products"`
	InvoiceNumber        string   `json:"invoice_number"`
	SalesChannel         string   `json:"sales_channel"`
	OutsidePaymentMethod string   `json:"outside_payment_method"`
	PaymentProvider      string   `json:"payment_provider"`
	HappenedAt           string   `json:"happened_at"`
}

type v1OrderDirectory struct {
	Orders []v1OrderListing `json:"orders"`
	Totals struct {
		OrderCount         int64 `json:"order_count"`
		TicketCount        int64 `json:"ticket_count"`
		NetRevenueCents    int64 `json:"net_revenue_cents"`
		ResultCount        int64 `json:"result_count"`
		ResultRevenueCents int64 `json:"result_revenue_cents"`
	} `json:"totals"`
	AnyOrders bool   `json:"any_orders"`
	Currency  string `json:"currency"`
	Timezone  string `json:"timezone"`
	Page      int32  `json:"page"`
	PageSize  int32  `json:"page_size"`
}

type v1Order struct {
	ID                      string `json:"id"`
	AccountID               string `json:"account_id"`
	PublicID                string `json:"public_id"`
	OrderCode               string `json:"order_code"`
	DisplayNumber           string `json:"display_number"`
	Status                  string `json:"status"`
	BuyerEmail              string `json:"buyer_email"`
	BuyerName               string `json:"buyer_name"`
	BuyerPhone              string `json:"buyer_phone"`
	RefundedCents           int64  `json:"refunded_cents"`
	Currency                string `json:"currency"`
	SubtotalCents           int64  `json:"subtotal_cents"`
	FeeCents                int64  `json:"fee_cents"`
	PlatformFeeCents        int64  `json:"platform_fee_cents"`
	TaxCents                int64  `json:"tax_cents"`
	TotalCents              int64  `json:"total_cents"`
	TaxRateBPS              int32  `json:"tax_rate_bps"`
	SalesChannel            string `json:"sales_channel"`
	OutsidePaymentMethod    string `json:"outside_payment_method"`
	OutsidePaymentReference string `json:"outside_payment_reference"`
	SalesPointID            string `json:"sales_point_id"`
	PromoCodeID             string `json:"promo_code_id"`
	DiscountCents           int64  `json:"discount_cents"`
	VoucherCents            int64  `json:"voucher_cents"`
	PaymentProvider         string `json:"payment_provider"`
	CustomerID              string `json:"customer_id"`
	PaidAt                  string `json:"paid_at"`
	CancelledAt             string `json:"cancelled_at"`
	RefundedAt              string `json:"refunded_at"`
	RefundPendingAt         string `json:"refund_pending_at"`
	DisputedAt              string `json:"disputed_at"`
	ArchivedAt              string `json:"archived_at"`
	CreatedAt               string `json:"created_at"`
}

type v1OrderLine struct {
	ID             string `json:"id"`
	ProductID      string `json:"product_id"`
	ProductKind    string `json:"product_kind"`
	EventID        string `json:"event_id"`
	Description    string `json:"description"`
	Quantity       int32  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	SubtotalCents  int64  `json:"subtotal_cents"`
	FeeCents       int64  `json:"fee_cents"`
	TaxCents       int64  `json:"tax_cents"`
	TotalCents     int64  `json:"total_cents"`
	TaxRateBPS     int32  `json:"tax_rate_bps"`
}

type v1Admission struct {
	ID            string `json:"id"`
	OrderID       string `json:"order_id"`
	EventID       string `json:"event_id"`
	TicketTypeID  string `json:"ticket_type_id"`
	Code          string `json:"code"`
	PublicID      string `json:"public_id"`
	AttendeeName  string `json:"attendee_name"`
	AttendeeEmail string `json:"attendee_email"`
	Status        string `json:"status"`
	RedeemedAt    string `json:"redeemed_at"`
	CancelledAt   string `json:"cancelled_at"`
	EventPlaceID  string `json:"event_place_id"`
	PlaceLabel    string `json:"place_label"`
}

type v1OrderDetails struct {
	Order      v1Order       `json:"order"`
	Lines      []v1OrderLine `json:"lines"`
	Admissions []v1Admission `json:"admissions"`
}

func mapV1OrderListing(o v1OrderListing, shopBase string) Order {
	cur := o.Currency
	if cur == "" {
		cur = "EUR"
	}
	orderCode := strings.ReplaceAll(o.DisplayNumber, "-", "")
	status := o.State
	if status == "awaiting_payment" {
		status = "pending"
	}
	var outside *OrderOutsidePayment
	if o.OutsidePaymentMethod != "" {
		outside = &OrderOutsidePayment{Method: o.OutsidePaymentMethod}
	}
	shopURL := ""
	if shopBase != "" && o.PublicID != "" {
		shopURL = shopBase + "/orders/" + url.PathEscape(o.PublicID)
	}
	var paidAt *string
	if status == "paid" || status == "partially_refunded" || status == "refunded" || status == "refund_pending" {
		paidAt = strPtr(o.HappenedAt)
	}
	return Order{
		PublicID:        o.PublicID,
		ShopURL:         shopURL,
		OrderCode:       orderCode,
		DisplayNumber:   o.DisplayNumber,
		Status:          status,
		Origin:          mapOrderOrigin(o.SalesChannel),
		CustomerName:    o.BuyerName,
		CustomerEmail:   strPtr(o.BuyerEmail),
		Total:           formatCents(o.TotalCents, cur),
		Fees:            OrderFees{BuyerPlatformFee: formatCents(0, cur).Amount, Custom: formatCents(0, cur).Amount},
		PaymentProvider: o.PaymentProvider,
		OutsidePayment:  outside,
		Archived:        o.Archived,
		PaidAt:          paidAt,
		CreatedAt:       o.HappenedAt,
		ItemCount:       int(o.TicketCount),
		ProductQuantity: int(o.TicketCount),
		Attribution:     map[string]any{},
	}
}

func mapV1OrderDetails(d v1OrderDetails, shopBase string, eventsByID map[string]v1Event, salesPoint *SalesPointReference) OrderDetail {
	o := d.Order
	cur := o.Currency
	if cur == "" {
		cur = "EUR"
	}
	orderCode := o.OrderCode
	if orderCode == "" {
		orderCode = strings.ReplaceAll(o.DisplayNumber, "-", "")
	}
	status := deriveOrderStatus(o)
	var outside *OrderOutsidePayment
	if o.OutsidePaymentMethod != "" {
		outside = &OrderOutsidePayment{
			Method:    o.OutsidePaymentMethod,
			Reference: strPtr(o.OutsidePaymentReference),
		}
	}
	shopURL := ""
	if shopBase != "" && o.PublicID != "" {
		shopURL = shopBase + "/orders/" + url.PathEscape(o.PublicID)
	}

	ticketTitles := map[string]string{}
	lines := make([]OrderLine, 0, len(d.Lines))
	productQty := 0
	for _, l := range d.Lines {
		productQty += int(l.Quantity)
		if l.ProductID != "" && l.Description != "" {
			ticketTitles[l.ProductID] = l.Description
		}
		prodType := l.ProductKind
		if prodType == "ticket_type" || prodType == "" {
			prodType = "ticket"
		}
		lines = append(lines, OrderLine{
			PublicID:    l.ID,
			ProductID:   strPtr(l.ProductID),
			ProductType: prodType,
			Name:        l.Description,
			Quantity:    int(l.Quantity),
			UnitPrice:   formatCents(l.UnitPriceCents, cur),
			Subtotal:    formatCents(l.SubtotalCents, cur),
			Discount:    formatCents(0, cur),
			Tax: OrderTax{
				Rate:     formatPercentFromBPS(l.TaxRateBPS),
				Amount:   formatCents(l.TaxCents, cur).Amount,
				Currency: cur,
			},
			Total: formatCents(l.TotalCents, cur),
		})
	}

	items := make([]OrderItem, 0, len(d.Admissions))
	for _, a := range d.Admissions {
		ev := eventsByID[a.EventID]
		pubID := a.PublicID
		if pubID == "" {
			pubID = a.ID
		}
		admStatus := a.Status
		if admStatus == "valid" {
			admStatus = "active"
		}
		items = append(items, OrderItem{
			PublicID:           pubID,
			CheckInCode:        strings.ReplaceAll(a.Code, "-", ""),
			DisplayCheckInCode: formatCheckInCode(a.Code),
			TicketTitle:        ticketTitles[a.TicketTypeID],
			AttendeeName:       strPtr(a.AttendeeName),
			PlaceLabel:         strPtr(a.PlaceLabel),
			EventID:            ev.NumericID,
			EventSlug:          ev.Slug,
			Redeemed:           a.Status == "redeemed" || a.RedeemedAt != "",
			RedeemedAt:         strPtr(a.RedeemedAt),
			AdmissionStatus:    admStatus,
		})
	}

	var deliveryEmail *string
	if o.SalesChannel == "guest_list" {
		deliveryEmail = strPtr(o.BuyerEmail)
	}

	return OrderDetail{
		Order: Order{
			PublicID:        o.PublicID,
			ShopURL:         shopURL,
			OrderCode:       orderCode,
			DisplayNumber:   o.DisplayNumber,
			Status:          status,
			Origin:          mapOrderOrigin(o.SalesChannel),
			CustomerName:    o.BuyerName,
			CustomerEmail:   strPtr(o.BuyerEmail),
			DeliveryEmail:   deliveryEmail,
			Total:           formatCents(o.TotalCents, cur),
			Fees:            OrderFees{BuyerPlatformFee: formatCents(o.FeeCents, cur).Amount, Custom: formatCents(0, cur).Amount},
			PaymentProvider: o.PaymentProvider,
			OutsidePayment:  outside,
			SalesPoint:      salesPoint,
			Archived:        o.ArchivedAt != "",
			PaidAt:          strPtr(o.PaidAt),
			CreatedAt:       o.CreatedAt,
			ItemCount:       len(items),
			LineCount:       len(lines),
			ProductQuantity: productQty,
			Attribution:     map[string]any{},
		},
		Lines: lines,
		Items: items,
	}
}

func deriveOrderStatus(o v1Order) string {
	switch {
	case o.DisputedAt != "":
		return "disputed"
	case o.RefundPendingAt != "":
		return "refund_pending"
	case o.Status == "pending_payment":
		return "pending"
	case o.Status == "paid" && o.RefundedCents > 0 && o.RefundedCents < o.TotalCents:
		return "partially_refunded"
	default:
		return o.Status
	}
}

func mapOrderOrigin(channel string) string {
	switch channel {
	case "online", "":
		return "checkout"
	case "sales_point":
		return "box_office"
	default:
		return channel
	}
}

func (client *Client) ListOrders(ctx context.Context, query OrdersQuery) (OrdersResponse, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return OrdersResponse{}, err
	}
	page, err := decodePageCursor(query.Page)
	if err != nil {
		return OrdersResponse{}, err
	}

	values := url.Values{}
	if query.Period != "" {
		values.Set("period", query.Period)
	}
	if query.EventSlug != "" {
		ev, evErr := client.resolveEvent(ctx, info.ID, query.EventSlug)
		if evErr != nil {
			return OrdersResponse{}, evErr
		}
		values.Set("event_id", ev.ID)
	}
	if query.Query != "" {
		values.Set("query", query.Query)
	}
	if query.IncludeArchived {
		values.Set("include_archived", "true")
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	values.Set("page", strconv.Itoa(page))
	values.Set("page_size", strconv.Itoa(limit))

	var dir v1OrderDirectory
	if err := client.get(ctx, v1AccountPath(info.ID, "/orders/search?"+values.Encode()), &dir); err != nil {
		return OrdersResponse{}, err
	}

	shopBase := client.shopBaseURL(info.Slug)
	orders := make([]Order, 0, len(dir.Orders))
	for _, o := range dir.Orders {
		orders = append(orders, mapV1OrderListing(o, shopBase))
	}

	var nextPage *string
	pageSize := int(dir.PageSize)
	if pageSize <= 0 {
		pageSize = limit
	}
	if int64(page)*int64(pageSize) < dir.Totals.ResultCount {
		nextPage = strPtr(encodePageCursor(page + 1))
	}

	resp := OrdersResponse{
		Orders: orders,
		Pagination: OrdersPagination{
			TotalCount: int(dir.Totals.ResultCount),
			Limit:      pageSize,
			NextPage:   nextPage,
		},
	}
	resp.Stats.OrderCount = int(dir.Totals.ResultCount)
	resp.Stats.Revenue = formatCents(dir.Totals.ResultRevenueCents, dir.Currency)
	return resp, nil
}

func (client *Client) ListAllOrders(ctx context.Context, query OrdersQuery) (OrdersResponse, error) {
	response, err := client.ListOrders(ctx, query)
	if err != nil {
		return OrdersResponse{}, err
	}

	seen := map[string]struct{}{}
	for response.Pagination.NextPage != nil {
		cursor := *response.Pagination.NextPage
		if _, exists := seen[cursor]; exists {
			return OrdersResponse{}, fmt.Errorf("Usetix API returned a repeated orders pagination cursor")
		}
		seen[cursor] = struct{}{}

		query.Page = cursor
		next, err := client.ListOrders(ctx, query)
		if err != nil {
			return OrdersResponse{}, err
		}
		response.Orders = append(response.Orders, next.Orders...)
		response.Pagination = next.Pagination
	}

	response.Pagination.TotalCount = response.Stats.OrderCount
	return response, nil
}

func (client *Client) GetOrder(ctx context.Context, identifier string) (OrderDetail, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return OrderDetail{}, err
	}
	var details v1OrderDetails
	if err := client.get(ctx, v1AccountPath(info.ID, "/orders/"+url.PathEscape(identifier)), &details); err != nil {
		return OrderDetail{}, err
	}
	eventsByID := map[string]v1Event{}
	if events, eErr := client.listV1Events(ctx, info.ID, true); eErr == nil {
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	var spRef *SalesPointReference
	if details.Order.SalesPointID != "" {
		if sps, spErr := client.listV1SalesPoints(ctx, info.ID); spErr == nil {
			for _, sp := range sps {
				if sp.ID == details.Order.SalesPointID {
					id := sp.PublicID
					if id == "" {
						id = sp.ID
					}
					spRef = &SalesPointReference{ID: id, Name: sp.Name}
					break
				}
			}
		}
	}
	return mapV1OrderDetails(details, client.shopBaseURL(info.Slug), eventsByID, spRef), nil
}

// RefundOrder issues a partial refund of the given amount, or a full refund
// when amount is empty.
func (client *Client) RefundOrder(ctx context.Context, identifier, amount string) (Order, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return Order{}, err
	}
	var details v1OrderDetails
	if amount != "" {
		cents, parseErr := parseMajorToCents(amount)
		if parseErr != nil {
			return Order{}, parseErr
		}
		_, err = client.post(ctx, v1AccountPath(info.ID, "/orders/"+url.PathEscape(identifier)+"/partial-refund"), map[string]any{
			"amount_cents": cents,
		}, &details)
	} else {
		_, err = client.post(ctx, v1AccountPath(info.ID, "/orders/"+url.PathEscape(identifier)+"/refund"), map[string]any{}, &details)
	}
	if err != nil {
		return Order{}, err
	}
	return mapV1OrderDetails(details, client.shopBaseURL(info.Slug), nil, nil).Order, nil
}

func (client *Client) CancelOrder(ctx context.Context, identifier string) (Order, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return Order{}, err
	}
	var details v1OrderDetails
	_, err = client.post(ctx, v1AccountPath(info.ID, "/orders/"+url.PathEscape(identifier)+"/cancel"), nil, &details)
	if err != nil {
		return Order{}, err
	}
	return mapV1OrderDetails(details, client.shopBaseURL(info.Slug), nil, nil).Order, nil
}

func (client *Client) ArchiveOrder(_ context.Context, _ string) (Order, error) {
	return Order{}, notMigratedError("orders archive", "Bereiche A & F — order archival")
}

func (client *Client) UnarchiveOrder(_ context.Context, _ string) (Order, error) {
	return Order{}, notMigratedError("orders unarchive", "Bereiche A & F — order archival")
}

func (client *Client) ResendOrderConfirmation(ctx context.Context, identifier string) (Order, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return Order{}, err
	}
	var details v1OrderDetails
	_, err = client.post(ctx, v1AccountPath(info.ID, "/orders/"+url.PathEscape(identifier)+"/resend-confirmation"), nil, &details)
	if err != nil {
		return Order{}, err
	}
	return mapV1OrderDetails(details, client.shopBaseURL(info.Slug), nil, nil).Order, nil
}

// ExportOrderTicketsPDF streams the multi-page A4 print PDF of a hard-ticket
// batch to the writer open returns.
func (client *Client) ExportOrderTicketsPDF(ctx context.Context, identifier string, open func() (io.Writer, error)) (APIResponse, int64, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return APIResponse{}, 0, err
	}
	return client.Export(ctx, v1AccountPath(accountID, "/orders/"+url.PathEscape(identifier)+"/tickets.pdf"), "application/pdf", open)
}
