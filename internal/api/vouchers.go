package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Voucher struct {
	ID               string  `json:"id"`
	Code             string  `json:"code,omitempty"`
	MaskedCode       string  `json:"masked_code,omitempty"`
	ProductID        *string `json:"product_id"`
	ProductName      *string `json:"product_name"`
	Source           string  `json:"source"`
	Status           string  `json:"status"`
	IssuedAmount     Money   `json:"issued_amount"`
	Balance          Money   `json:"balance"`
	AvailableBalance Money   `json:"available_balance"`
	ExpiresAt        *string `json:"expires_at"`
	BlockedAt        *string `json:"blocked_at"`
	BlockReason      *string `json:"block_reason"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type VoucherActor struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type VoucherEntry struct {
	ID           string         `json:"id"`
	Kind         string         `json:"kind"`
	Amount       Money          `json:"amount"`
	BalanceAfter Money          `json:"balance_after"`
	OrderID      *string        `json:"order_id"`
	Actor        *VoucherActor  `json:"actor"`
	Reason       *string        `json:"reason"`
	Metadata     map[string]any `json:"metadata"`
	CreatedAt    string         `json:"created_at"`
}

type VoucherDetail struct {
	Voucher
	Purchase *VoucherPurchase `json:"purchase"`
	Entries  []VoucherEntry   `json:"entries"`
}

type VoucherPurchase struct {
	ID              string            `json:"id"`
	Status          string            `json:"status"`
	PaymentProvider string            `json:"payment_provider"`
	Amount          Money             `json:"amount"`
	PaidAmount      Money             `json:"paid_amount"`
	BonusAmount     Money             `json:"bonus_amount"`
	CustomerName    string            `json:"customer_name"`
	CustomerEmail   string            `json:"customer_email"`
	RecipientName   *string           `json:"recipient_name"`
	RecipientEmail  *string           `json:"recipient_email"`
	DeliveryMode    string            `json:"delivery_mode"`
	ScheduledFor    *string           `json:"scheduled_for"`
	DeliveredAt     *string           `json:"delivered_at"`
	Message         *string           `json:"message"`
	PaidAt          *string           `json:"paid_at"`
	CreatedAt       string            `json:"created_at"`
	Deliveries      []VoucherDelivery `json:"deliveries"`
}

type VoucherDelivery struct {
	ID              string  `json:"id"`
	Audience        string  `json:"audience"`
	RecipientName   string  `json:"recipient_name"`
	RecipientEmail  string  `json:"recipient_email"`
	ScheduledFor    *string `json:"scheduled_for"`
	QueuedAt        *string `json:"queued_at"`
	DeliveringAt    *string `json:"delivering_at"`
	LastAttemptedAt *string `json:"last_attempted_at"`
	DeliveredAt     *string `json:"delivered_at"`
	FailedAt        *string `json:"failed_at"`
	FailureMessage  *string `json:"failure_message"`
	AttemptsCount   int     `json:"attempts_count"`
}

type VoucherDeliveryRetry struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

type VouchersResponse struct {
	Summary struct {
		Count        int   `json:"count"`
		Issued       Money `json:"issued"`
		Redeemed     Money `json:"redeemed"`
		Outstanding  Money `json:"outstanding"`
		SoldCount    int   `json:"sold_count"`
		Sold         Money `json:"sold"`
		Bonus        Money `json:"bonus"`
		BlockedCount int   `json:"blocked_count"`
	} `json:"summary"`
	Vouchers   []Voucher          `json:"vouchers"`
	Pagination VouchersPagination `json:"pagination"`
}

type VouchersPagination struct {
	TotalCount int     `json:"total_count"`
	Limit      int     `json:"limit"`
	NextPage   *string `json:"next_page"`
}

type VouchersQuery struct {
	Query  string
	Status string
	Limit  int
	Page   string
}

type VoucherProduct struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Description    *string `json:"description"`
	PricingType    string  `json:"pricing_type"`
	Visibility     string  `json:"visibility"`
	Status         string  `json:"status"`
	Currency       string  `json:"currency"`
	FixedAmount    *Money  `json:"fixed_amount"`
	PurchasePrice  *Money  `json:"purchase_price"`
	BonusAmount    *Money  `json:"bonus_amount"`
	MinimumAmount  *Money  `json:"minimum_amount"`
	MaximumAmount  *Money  `json:"maximum_amount"`
	ValidityMonths int     `json:"validity_months"`
	Position       int     `json:"position"`
	ImageURL       *string `json:"image_url"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type VoucherProductsResponse struct {
	VoucherProducts []VoucherProduct `json:"voucher_products"`
}

type VoucherImportError struct {
	Line    int    `json:"line"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type VoucherImport struct {
	ID                string               `json:"id"`
	Status            string               `json:"status"`
	RowsCount         int                  `json:"rows_count"`
	ValidRowsCount    int                  `json:"valid_rows_count"`
	ImportedRowsCount int                  `json:"imported_rows_count"`
	ValidationErrors  []VoucherImportError `json:"validation_errors"`
	FailureMessage    *string              `json:"failure_message"`
	AnalyzedAt        *string              `json:"analyzed_at"`
	AppliedAt         *string              `json:"applied_at"`
	CreatedAt         string               `json:"created_at"`
}

type VoucherOnSiteRedemption struct {
	Enabled bool `json:"enabled"`
}

type v1Voucher struct {
	ID                 string `json:"id"`
	AccountID          string `json:"account_id"`
	PublicID           string `json:"public_id"`
	Code               string `json:"code"`
	TemplateID         string `json:"template_id"`
	OrderID            string `json:"order_id"`
	Currency           string `json:"currency"`
	InitialFaceCents   int64  `json:"initial_face_cents"`
	InitialPaidCents   int64  `json:"initial_paid_cents"`
	BalanceCents       int64  `json:"balance_cents"`
	PaidRemainingCents int64  `json:"paid_remaining_cents"`
	Status             string `json:"status"`
	Source             string `json:"source"`
	BlockReason        string `json:"block_reason"`
	ExpiresAt          string `json:"expires_at"`
	Version            int64  `json:"version"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}

type v1VoucherEntry struct {
	ID                     string `json:"id"`
	AccountID              string `json:"account_id"`
	VoucherID              string `json:"voucher_id"`
	OrderID                string `json:"order_id"`
	Kind                   string `json:"kind"`
	AmountCents            int64  `json:"amount_cents"`
	PaidConsiderationCents int64  `json:"paid_consideration_cents"`
	BalanceAfterCents      int64  `json:"balance_after_cents"`
	ActorName              string `json:"actor_name"`
	Channel                string `json:"channel"`
	Note                   string `json:"note"`
	CreatedAt              string `json:"created_at"`
}

type v1VoucherDelivery struct {
	Audience       string `json:"audience"`
	RecipientName  string `json:"recipient_name"`
	RecipientEmail string `json:"recipient_email"`
	Message        string `json:"message"`
	ScheduledFor   string `json:"scheduled_for"`
	State          string `json:"state"`
	DeliveredAt    string `json:"delivered_at"`
	Attempts       int32  `json:"attempts"`
	LastError      string `json:"last_error"`
}

type v1VoucherDetails struct {
	Voucher  v1Voucher          `json:"voucher"`
	Entries  []v1VoucherEntry   `json:"entries"`
	Delivery *v1VoucherDelivery `json:"delivery"`
}

type v1VoucherSearchResult struct {
	Vouchers []v1Voucher `json:"vouchers"`
	Summary  struct {
		Count            int64 `json:"count"`
		IssuedCents      int64 `json:"issued_cents"`
		RedeemedCents    int64 `json:"redeemed_cents"`
		OutstandingCents int64 `json:"outstanding_cents"`
		SoldCount        int64 `json:"sold_count"`
		SoldCents        int64 `json:"sold_cents"`
		BonusCents       int64 `json:"bonus_cents"`
		BlockedCount     int64 `json:"blocked_count"`
	} `json:"summary"`
	Currency   string `json:"currency"`
	TotalCount int64  `json:"total_count"`
	Page       int32  `json:"page"`
	PageSize   int32  `json:"page_size"`
}

type v1VoucherLookup struct {
	Voucher        v1Voucher `json:"voucher"`
	AvailableCents int64     `json:"available_cents"`
}

type v1VoucherTemplate struct {
	ID             string `json:"id"`
	PublicID       string `json:"public_id"`
	AccountID      string `json:"account_id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	AmountCents    int64  `json:"amount_cents"`
	MinAmountCents int64  `json:"min_amount_cents"`
	MaxAmountCents int64  `json:"max_amount_cents"`
	BonusBPS       int32  `json:"bonus_bps"`
	ValidDays      int32  `json:"valid_days"`
	Active         bool   `json:"active"`
	Version        int64  `json:"version"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type v1VoucherImport struct {
	ID                string `json:"id"`
	PublicID          string `json:"public_id"`
	Status            string `json:"status"`
	RowsCount         int32  `json:"rows_count"`
	ValidRowsCount    int32  `json:"valid_rows_count"`
	ImportedRowsCount int32  `json:"imported_rows_count"`
	ValidationErrors  []struct {
		Line    int32  `json:"line"`
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"validation_errors"`
	FailureMessage string `json:"failure_message"`
	AnalyzedAt     string `json:"analyzed_at"`
	AppliedAt      string `json:"applied_at"`
	CreatedAt      string `json:"created_at"`
}

func formatVoucherCode(raw string) string {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""))
	if len(clean) <= 4 {
		return clean
	}
	var b strings.Builder
	for i := 0; i < len(clean); i++ {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(clean[i])
	}
	return b.String()
}

func maskVoucherCode(raw string) string {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(raw), "-", ""))
	if len(clean) <= 4 {
		return clean
	}
	return "••••-" + clean[len(clean)-4:]
}

func mapV1Voucher(v v1Voucher, availableCents int64, includeFullCode bool, templates map[string]v1VoucherTemplate) Voucher {
	id := v.PublicID
	if id == "" {
		id = v.ID
	}
	cur := v.Currency
	if cur == "" {
		cur = "EUR"
	}
	var prodID, prodName *string
	if tpl, ok := templates[v.TemplateID]; ok {
		pid := tpl.PublicID
		if pid == "" {
			pid = tpl.ID
		}
		prodID = strPtr(pid)
		prodName = strPtr(tpl.Name)
	} else if v.TemplateID != "" {
		prodID = strPtr(v.TemplateID)
	}
	var blockedAt *string
	if v.Status == "blocked" {
		blockedAt = strPtr(v.UpdatedAt)
	}
	source := v.Source
	if source == "" {
		source = "manual"
	}
	out := Voucher{
		ID:               id,
		MaskedCode:       maskVoucherCode(v.Code),
		ProductID:        prodID,
		ProductName:      prodName,
		Source:           source,
		Status:           v.Status,
		IssuedAmount:     formatCents(v.InitialFaceCents, cur),
		Balance:          formatCents(v.BalanceCents, cur),
		AvailableBalance: formatCents(availableCents, cur),
		ExpiresAt:        strPtr(v.ExpiresAt),
		BlockedAt:        blockedAt,
		BlockReason:      strPtr(v.BlockReason),
		CreatedAt:        v.CreatedAt,
		UpdatedAt:        v.UpdatedAt,
	}
	if includeFullCode && v.Code != "" {
		out.Code = formatVoucherCode(v.Code)
	}
	return out
}

func mapV1VoucherEntryKind(kind string, amountCents int64) string {
	switch kind {
	case "issue":
		return "issuance"
	case "checkout_redemption":
		return "redemption"
	case "refund_restore":
		return "refund"
	case "manual_adjustment":
		if amountCents < 0 {
			return "adjustment_debit"
		}
		return "adjustment_credit"
	case "expiry":
		return "expiration"
	default:
		return kind
	}
}

func mapV1VoucherTemplate(t v1VoucherTemplate, currency string, pos int) VoucherProduct {
	id := t.PublicID
	if id == "" {
		id = t.ID
	}
	cur := currency
	if cur == "" {
		cur = "EUR"
	}
	pricingType := "fixed"
	var fixedAmt, purchasePrice, bonusAmt, minAmt, maxAmt *Money
	if t.MinAmountCents > 0 || t.MaxAmountCents > 0 {
		pricingType = "flexible"
		m1 := formatCents(t.MinAmountCents, cur)
		m2 := formatCents(t.MaxAmountCents, cur)
		minAmt = &m1
		maxAmt = &m2
	} else {
		paidCents := t.AmountCents
		bonusCents := (paidCents*int64(t.BonusBPS) + 5000) / 10000
		faceCents := paidCents + bonusCents
		f := formatCents(faceCents, cur)
		fixedAmt = &f
		if bonusCents > 0 {
			p := formatCents(paidCents, cur)
			b := formatCents(bonusCents, cur)
			purchasePrice = &p
			bonusAmt = &b
		}
	}
	status := "active"
	if !t.Active {
		status = "archived"
	}
	months := int((t.ValidDays + 15) / 30)
	if months == 0 && t.ValidDays > 0 {
		months = 1
	}
	return VoucherProduct{
		ID:             id,
		Name:           t.Name,
		Description:    strPtr(t.Description),
		PricingType:    pricingType,
		Visibility:     "public_catalog",
		Status:         status,
		Currency:       cur,
		FixedAmount:    fixedAmt,
		PurchasePrice:  purchasePrice,
		BonusAmount:    bonusAmt,
		MinimumAmount:  minAmt,
		MaximumAmount:  maxAmt,
		ValidityMonths: months,
		Position:       pos,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}

func (client *Client) voucherTemplateMap(ctx context.Context, accountID string) map[string]v1VoucherTemplate {
	out := map[string]v1VoucherTemplate{}
	var templates []v1VoucherTemplate
	if err := client.get(ctx, v1AccountPath(accountID, "/voucher-templates"), &templates); err == nil {
		for _, t := range templates {
			out[t.ID] = t
		}
	}
	return out
}

func (client *Client) ListVouchers(ctx context.Context, query VouchersQuery) (VouchersResponse, error) {
	if query.Query != "" {
		voucher, err := client.LookupVoucher(ctx, query.Query)
		if err != nil {
			return VouchersResponse{}, err
		}
		return VouchersResponse{
			Vouchers:   []Voucher{voucher},
			Pagination: VouchersPagination{TotalCount: 1, Limit: 1},
		}, nil
	}

	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VouchersResponse{}, err
	}
	page, err := decodePageCursor(query.Page)
	if err != nil {
		return VouchersResponse{}, err
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	values := url.Values{
		"page":      {strconv.Itoa(page)},
		"page_size": {strconv.Itoa(limit)},
	}
	if query.Status != "" {
		values.Set("status", query.Status)
	}

	var raw v1VoucherSearchResult
	if err := client.get(ctx, v1AccountPath(accountID, "/vouchers/search?"+values.Encode()), &raw); err != nil {
		return VouchersResponse{}, err
	}

	templates := client.voucherTemplateMap(ctx, accountID)
	vouchers := make([]Voucher, 0, len(raw.Vouchers))
	for _, v := range raw.Vouchers {
		vouchers = append(vouchers, mapV1Voucher(v, v.BalanceCents, false, templates))
	}

	pageSize := int(raw.PageSize)
	if pageSize <= 0 {
		pageSize = limit
	}
	var nextPage *string
	if int64(page)*int64(pageSize) < raw.TotalCount {
		nextPage = strPtr(encodePageCursor(page + 1))
	}

	cur := raw.Currency
	if cur == "" {
		cur = "EUR"
	}
	resp := VouchersResponse{
		Vouchers: vouchers,
		Pagination: VouchersPagination{
			TotalCount: int(raw.TotalCount),
			Limit:      pageSize,
			NextPage:   nextPage,
		},
	}
	resp.Summary.Count = int(raw.Summary.Count)
	resp.Summary.Issued = formatCents(raw.Summary.IssuedCents, cur)
	resp.Summary.Redeemed = formatCents(raw.Summary.RedeemedCents, cur)
	resp.Summary.Outstanding = formatCents(raw.Summary.OutstandingCents, cur)
	resp.Summary.SoldCount = int(raw.Summary.SoldCount)
	resp.Summary.Sold = formatCents(raw.Summary.SoldCents, cur)
	resp.Summary.Bonus = formatCents(raw.Summary.BonusCents, cur)
	resp.Summary.BlockedCount = int(raw.Summary.BlockedCount)
	return resp, nil
}

func (client *Client) ListAllVouchers(ctx context.Context, query VouchersQuery) (VouchersResponse, error) {
	response, err := client.ListVouchers(ctx, query)
	if err != nil {
		return VouchersResponse{}, err
	}

	totalCount := response.Pagination.TotalCount
	seen := map[string]struct{}{}
	for response.Pagination.NextPage != nil {
		cursor := *response.Pagination.NextPage
		if _, exists := seen[cursor]; exists {
			return VouchersResponse{}, fmt.Errorf("Usetix API returned a repeated vouchers pagination cursor")
		}
		seen[cursor] = struct{}{}

		query.Page = cursor
		next, err := client.ListVouchers(ctx, query)
		if err != nil {
			return VouchersResponse{}, err
		}
		response.Vouchers = append(response.Vouchers, next.Vouchers...)
		response.Pagination = next.Pagination
	}

	response.Pagination.TotalCount = totalCount
	return response, nil
}

func (client *Client) LookupVoucher(ctx context.Context, code string) (Voucher, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Voucher{}, err
	}
	var raw v1VoucherLookup
	_, err = client.post(ctx, v1AccountPath(accountID, "/vouchers/lookup"), map[string]any{"code": code}, &raw)
	if err != nil {
		return Voucher{}, err
	}
	templates := client.voucherTemplateMap(ctx, accountID)
	return mapV1Voucher(raw.Voucher, raw.AvailableCents, true, templates), nil
}

func (client *Client) GetVoucher(ctx context.Context, id string) (VoucherDetail, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherDetail{}, err
	}
	var raw v1VoucherDetails
	if err := client.get(ctx, v1AccountPath(accountID, "/vouchers/"+url.PathEscape(id)), &raw); err != nil {
		return VoucherDetail{}, err
	}
	templates := client.voucherTemplateMap(ctx, accountID)
	cur := raw.Voucher.Currency
	if cur == "" {
		cur = "EUR"
	}
	entries := make([]VoucherEntry, 0, len(raw.Entries))
	for _, e := range raw.Entries {
		var actor *VoucherActor
		if e.ActorName != "" {
			actor = &VoucherActor{Name: e.ActorName}
		}
		entries = append(entries, VoucherEntry{
			ID:           e.ID,
			Kind:         mapV1VoucherEntryKind(e.Kind, e.AmountCents),
			Amount:       formatCents(e.AmountCents, cur),
			BalanceAfter: formatCents(e.BalanceAfterCents, cur),
			OrderID:      strPtr(e.OrderID),
			Actor:        actor,
			Reason:       strPtr(e.Note),
			Metadata:     map[string]any{},
			CreatedAt:    e.CreatedAt,
		})
	}
	var purchase *VoucherPurchase
	if raw.Delivery != nil {
		d := raw.Delivery
		deliveryMode := "self_managed"
		if d.Audience == "recipient" {
			if d.ScheduledFor != "" {
				deliveryMode = "email_scheduled"
			} else {
				deliveryMode = "email_now"
			}
		}
		var failedAt *string
		if d.State == "failed" {
			failedAt = strPtr(raw.Voucher.UpdatedAt)
		}
		vid := raw.Voucher.PublicID
		if vid == "" {
			vid = raw.Voucher.ID
		}
		purchase = &VoucherPurchase{
			ID:             vid,
			Status:         "paid",
			Amount:         formatCents(raw.Voucher.InitialFaceCents, cur),
			PaidAmount:     formatCents(raw.Voucher.InitialPaidCents, cur),
			BonusAmount:    formatCents(max(raw.Voucher.InitialFaceCents-raw.Voucher.InitialPaidCents, 0), cur),
			RecipientName:  strPtr(d.RecipientName),
			RecipientEmail: strPtr(d.RecipientEmail),
			DeliveryMode:   deliveryMode,
			ScheduledFor:   strPtr(d.ScheduledFor),
			DeliveredAt:    strPtr(d.DeliveredAt),
			Message:        strPtr(d.Message),
			CreatedAt:      raw.Voucher.CreatedAt,
			Deliveries: []VoucherDelivery{{
				ID:             vid,
				Audience:       d.Audience,
				RecipientName:  d.RecipientName,
				RecipientEmail: d.RecipientEmail,
				ScheduledFor:   strPtr(d.ScheduledFor),
				DeliveredAt:    strPtr(d.DeliveredAt),
				FailedAt:       failedAt,
				FailureMessage: strPtr(d.LastError),
				AttemptsCount:  int(d.Attempts),
			}},
		}
	}
	return VoucherDetail{
		Voucher:  mapV1Voucher(raw.Voucher, raw.Voucher.BalanceCents, true, templates),
		Purchase: purchase,
		Entries:  entries,
	}, nil
}

func (client *Client) CreateVoucher(ctx context.Context, attributes map[string]any) (Voucher, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Voucher{}, "", err
	}
	var amountCents int64
	validDays := int32(1095)
	if rawAmt, ok := attributes["amount"].(string); ok && strings.TrimSpace(rawAmt) != "" {
		amountCents, err = parseMajorToCents(rawAmt)
		if err != nil {
			return Voucher{}, "", err
		}
	}
	if prodID, ok := attributes["voucher_product_id"].(string); ok && strings.TrimSpace(prodID) != "" {
		tpl, tErr := client.findV1VoucherTemplate(ctx, accountID, prodID)
		if tErr != nil {
			return Voucher{}, "", tErr
		}
		if amountCents == 0 {
			bonus := (tpl.AmountCents*int64(tpl.BonusBPS) + 5000) / 10000
			amountCents = tpl.AmountCents + bonus
		}
		if tpl.ValidDays > 0 {
			validDays = tpl.ValidDays
		}
	}
	if expiresRaw, ok := attributes["expires_at"].(string); ok && strings.TrimSpace(expiresRaw) != "" {
		if ts, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(expiresRaw)); parseErr == nil {
			days := int32(time.Until(ts).Hours()/24) + 1
			if days > 0 {
				validDays = days
			}
		}
	}
	payload := map[string]any{
		"amount_cents": amountCents,
		"valid_days":   validDays,
	}
	if note, ok := attributes["note"].(string); ok && note != "" {
		payload["note"] = note
	}
	var created v1Voucher
	_, err = client.post(ctx, v1AccountPath(accountID, "/vouchers"), payload, &created)
	if err != nil {
		return Voucher{}, "", err
	}
	id := created.PublicID
	if id == "" {
		id = created.ID
	}
	location := v1AccountPath(accountID, "/vouchers/"+url.PathEscape(id))
	return mapV1Voucher(created, created.BalanceCents, true, nil), location, nil
}

func (client *Client) AdjustVoucher(ctx context.Context, id, direction, amount, reason string) (Voucher, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Voucher{}, err
	}
	cents, err := parseMajorToCents(amount)
	if err != nil {
		return Voucher{}, err
	}
	if direction == "debit" && cents > 0 {
		cents = -cents
	}
	var updated v1Voucher
	_, err = client.post(ctx, v1AccountPath(accountID, "/vouchers/"+url.PathEscape(id)+"/adjust"), map[string]any{
		"delta_cents": cents,
		"note":        reason,
	}, &updated)
	if err != nil {
		return Voucher{}, err
	}
	return mapV1Voucher(updated, updated.BalanceCents, false, nil), nil
}

func (client *Client) BlockVoucher(ctx context.Context, id, _ string) (Voucher, error) {
	return client.setVoucherBlocked(ctx, id, true)
}

func (client *Client) UnblockVoucher(ctx context.Context, id string) (Voucher, error) {
	return client.setVoucherBlocked(ctx, id, false)
}

func (client *Client) setVoucherBlocked(ctx context.Context, id string, blocked bool) (Voucher, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Voucher{}, err
	}
	var updated v1Voucher
	if err := client.put(ctx, v1AccountPath(accountID, "/vouchers/"+url.PathEscape(id)+"/blocked"), map[string]any{"blocked": blocked}, &updated); err != nil {
		return Voucher{}, err
	}
	return mapV1Voucher(updated, updated.BalanceCents, false, nil), nil
}

func (client *Client) RetryVoucherDelivery(ctx context.Context, id string) (VoucherDeliveryRetry, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherDeliveryRetry{}, err
	}
	var delivery v1VoucherDelivery
	_, err = client.post(ctx, v1AccountPath(accountID, "/vouchers/"+url.PathEscape(id)+"/delivery/retry"), nil, &delivery)
	if err != nil {
		return VoucherDeliveryRetry{}, err
	}
	return VoucherDeliveryRetry{ID: id, Status: delivery.State}, nil
}

func (client *Client) findV1VoucherTemplate(ctx context.Context, accountID, id string) (v1VoucherTemplate, error) {
	var templates []v1VoucherTemplate
	if err := client.get(ctx, v1AccountPath(accountID, "/voucher-templates"), &templates); err != nil {
		return v1VoucherTemplate{}, err
	}
	for _, t := range templates {
		if t.ID == id || t.PublicID == id {
			return t, nil
		}
	}
	return v1VoucherTemplate{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("voucher product %q not found", id),
	}
}

func (client *Client) ListVoucherProducts(ctx context.Context) (VoucherProductsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherProductsResponse{}, err
	}
	var templates []v1VoucherTemplate
	if err := client.get(ctx, v1AccountPath(accountID, "/voucher-templates"), &templates); err != nil {
		return VoucherProductsResponse{}, err
	}
	cur := client.accountCurrency(ctx)
	products := make([]VoucherProduct, 0, len(templates))
	for i, t := range templates {
		products = append(products, mapV1VoucherTemplate(t, cur, i))
	}
	return VoucherProductsResponse{VoucherProducts: products}, nil
}

func (client *Client) GetVoucherProduct(ctx context.Context, id string) (VoucherProduct, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherProduct{}, err
	}
	tpl, err := client.findV1VoucherTemplate(ctx, accountID, id)
	if err != nil {
		return VoucherProduct{}, err
	}
	return mapV1VoucherTemplate(tpl, client.accountCurrency(ctx), 0), nil
}

func voucherTemplatePayloadFromAttributes(attributes map[string]any, existing *v1VoucherTemplate) (map[string]any, error) {
	payload := map[string]any{}
	if existing != nil {
		payload["version"] = existing.Version
		payload["name"] = existing.Name
		payload["description"] = existing.Description
		payload["amount_cents"] = existing.AmountCents
		payload["min_amount_cents"] = existing.MinAmountCents
		payload["max_amount_cents"] = existing.MaxAmountCents
		payload["bonus_bps"] = existing.BonusBPS
		payload["valid_days"] = existing.ValidDays
		payload["active"] = existing.Active
	} else {
		payload["valid_days"] = int32(1080)
		payload["active"] = true
	}

	if v, ok := attributes["name"].(string); ok {
		payload["name"] = v
	}
	if v, ok := attributes["description"].(string); ok {
		payload["description"] = v
	}
	if v, ok := attributes["status"].(string); ok {
		payload["active"] = v == "active"
	}
	if months, ok := toInt64Attr(attributes["validity_months"]); ok && months > 0 {
		payload["valid_days"] = int32(months * 30)
	}

	pricingType, _ := attributes["pricing_type"].(string)
	if pricingType == "flexible" {
		payload["amount_cents"] = int64(0)
		payload["bonus_bps"] = int32(0)
	}
	if rawMin, ok := attributes["minimum_amount"].(string); ok && rawMin != "" {
		c, err := parseMajorToCents(rawMin)
		if err != nil {
			return nil, err
		}
		payload["min_amount_cents"] = c
	}
	if rawMax, ok := attributes["maximum_amount"].(string); ok && rawMax != "" {
		c, err := parseMajorToCents(rawMax)
		if err != nil {
			return nil, err
		}
		payload["max_amount_cents"] = c
	}
	if rawFixed, ok := attributes["fixed_amount"].(string); ok && rawFixed != "" {
		fixedCents, err := parseMajorToCents(rawFixed)
		if err != nil {
			return nil, err
		}
		payload["min_amount_cents"] = int64(0)
		payload["max_amount_cents"] = int64(0)
		if rawPurchase, ok := attributes["purchase_price"].(string); ok && rawPurchase != "" {
			purchaseCents, err := parseMajorToCents(rawPurchase)
			if err != nil {
				return nil, err
			}
			payload["amount_cents"] = purchaseCents
			if purchaseCents > 0 && fixedCents > purchaseCents {
				payload["bonus_bps"] = int32(((fixedCents - purchaseCents) * 10000) / purchaseCents)
			} else {
				payload["bonus_bps"] = int32(0)
			}
		} else {
			payload["amount_cents"] = fixedCents
			payload["bonus_bps"] = int32(0)
		}
	} else if rawPurchase, ok := attributes["purchase_price"].(string); ok {
		if rawPurchase == "" {
			payload["bonus_bps"] = int32(0)
		} else if existing != nil {
			purchaseCents, err := parseMajorToCents(rawPurchase)
			if err != nil {
				return nil, err
			}
			faceCents := existing.AmountCents + (existing.AmountCents*int64(existing.BonusBPS)+5000)/10000
			payload["amount_cents"] = purchaseCents
			if purchaseCents > 0 && faceCents > purchaseCents {
				payload["bonus_bps"] = int32(((faceCents - purchaseCents) * 10000) / purchaseCents)
			} else {
				payload["bonus_bps"] = int32(0)
			}
		}
	}
	return payload, nil
}

func (client *Client) CreateVoucherProduct(ctx context.Context, attributes map[string]any) (VoucherProduct, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherProduct{}, "", err
	}
	payload, err := voucherTemplatePayloadFromAttributes(attributes, nil)
	if err != nil {
		return VoucherProduct{}, "", err
	}
	var created v1VoucherTemplate
	_, err = client.post(ctx, v1AccountPath(accountID, "/voucher-templates"), payload, &created)
	if err != nil {
		return VoucherProduct{}, "", err
	}
	prod := mapV1VoucherTemplate(created, client.accountCurrency(ctx), 0)
	location := v1AccountPath(accountID, "/voucher-templates/"+url.PathEscape(prod.ID))
	return prod, location, nil
}

func (client *Client) UpdateVoucherProduct(ctx context.Context, id string, attributes map[string]any) (VoucherProduct, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherProduct{}, err
	}
	existing, err := client.findV1VoucherTemplate(ctx, accountID, id)
	if err != nil {
		return VoucherProduct{}, err
	}
	payload, err := voucherTemplatePayloadFromAttributes(attributes, &existing)
	if err != nil {
		return VoucherProduct{}, err
	}
	var updated v1VoucherTemplate
	if err := client.put(ctx, v1AccountPath(accountID, "/voucher-templates/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return VoucherProduct{}, err
	}
	return mapV1VoucherTemplate(updated, client.accountCurrency(ctx), 0), nil
}

func (client *Client) ArchiveVoucherProduct(ctx context.Context, id string) error {
	_, err := client.UpdateVoucherProduct(ctx, id, map[string]any{"status": "archived"})
	return err
}

func (client *Client) RemoveVoucherProductImage(_ context.Context, _ string) error {
	return notMigratedError("vouchers products remove-image", "Paket 1/3 — voucher template artwork")
}

func mapV1VoucherImport(v v1VoucherImport) VoucherImport {
	id := v.PublicID
	if id == "" {
		id = v.ID
	}
	errs := make([]VoucherImportError, 0, len(v.ValidationErrors))
	for _, e := range v.ValidationErrors {
		errs = append(errs, VoucherImportError{
			Line:    int(e.Line),
			Field:   e.Field,
			Message: e.Message,
		})
	}
	return VoucherImport{
		ID:                id,
		Status:            v.Status,
		RowsCount:         int(v.RowsCount),
		ValidRowsCount:    int(v.ValidRowsCount),
		ImportedRowsCount: int(v.ImportedRowsCount),
		ValidationErrors:  errs,
		FailureMessage:    strPtr(v.FailureMessage),
		AnalyzedAt:        strPtr(v.AnalyzedAt),
		AppliedAt:         strPtr(v.AppliedAt),
		CreatedAt:         v.CreatedAt,
	}
}

func (client *Client) CreateVoucherImport(ctx context.Context, csv string) (VoucherImport, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherImport{}, "", err
	}
	var created v1VoucherImport
	_, err = client.postRaw(
		ctx,
		v1AccountPath(accountID, "/voucher-imports/upload"),
		"text/csv; charset=utf-8",
		map[string]string{"X-Filename": "vouchers.csv"},
		[]byte(csv),
		&created,
	)
	if err != nil {
		return VoucherImport{}, "", err
	}
	mapped := mapV1VoucherImport(created)
	location := v1AccountPath(accountID, "/voucher-imports/"+url.PathEscape(mapped.ID))
	return mapped, location, nil
}

func (client *Client) ApplyVoucherImport(ctx context.Context, id string) (VoucherImport, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherImport{}, err
	}
	var applied v1VoucherImport
	_, err = client.post(ctx, v1AccountPath(accountID, "/voucher-imports/"+url.PathEscape(id)+"/applications"), nil, &applied)
	if err != nil {
		return VoucherImport{}, err
	}
	return mapV1VoucherImport(applied), nil
}

func (client *Client) GetVoucherOnSiteRedemption(ctx context.Context) (VoucherOnSiteRedemption, error) {
	acc, err := client.getV1Account(ctx)
	if err != nil {
		return VoucherOnSiteRedemption{}, err
	}
	return VoucherOnSiteRedemption{Enabled: acc.VoucherOnSiteRedemption}, nil
}

func (client *Client) EnableVoucherOnSiteRedemption(ctx context.Context) (VoucherOnSiteRedemption, error) {
	return client.setVoucherOnSiteRedemption(ctx, true)
}

func (client *Client) DisableVoucherOnSiteRedemption(ctx context.Context) (VoucherOnSiteRedemption, error) {
	return client.setVoucherOnSiteRedemption(ctx, false)
}

func (client *Client) setVoucherOnSiteRedemption(ctx context.Context, enabled bool) (VoucherOnSiteRedemption, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return VoucherOnSiteRedemption{}, err
	}
	var acc v1Account
	if err := client.put(ctx, v1AccountPath(accountID, "/settings/voucher-on-site"), map[string]any{"enabled": enabled}, &acc); err != nil {
		return VoucherOnSiteRedemption{}, err
	}
	return VoucherOnSiteRedemption{Enabled: acc.VoucherOnSiteRedemption}, nil
}
