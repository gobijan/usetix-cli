package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type PromoCode struct {
	ID                   int64   `json:"id"`
	Code                 string  `json:"code"`
	DiscountType         string  `json:"discount_type"`
	DiscountAmount       string  `json:"discount_amount"`
	EventID              *int64  `json:"event_id"`
	EventTitle           *string `json:"event_title"`
	ExpiresAt            *string `json:"expires_at"`
	UsageLimit           *int    `json:"usage_limit"`
	MaxPerCustomer       *int    `json:"max_per_customer"`
	RedemptionsCount     int     `json:"redemptions_count"`
	Active               bool    `json:"active"`
	PromoterMembershipID *int64  `json:"promoter_membership_id"`
	ShareURL             string  `json:"share_url"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

type PromoCodesResponse struct {
	PromoCodes []PromoCode `json:"promo_codes"`
}

type PromoterCode struct {
	ID          int64  `json:"id"`
	Code        string `json:"code"`
	EventID     *int64 `json:"event_id"`
	ShareURL    string `json:"share_url"`
	TicketsSold int    `json:"tickets_sold"`
	Revenue     Money  `json:"revenue"`
}

type Promoter struct {
	MembershipID int64          `json:"membership_id"`
	Name         string         `json:"name"`
	Email        string         `json:"email"`
	State        string         `json:"state"`
	TicketsSold  int            `json:"tickets_sold"`
	Revenue      Money          `json:"revenue"`
	PromoCodes   []PromoterCode `json:"promo_codes"`
}

type PromotersResponse struct {
	Promoters []Promoter `json:"promoters"`
}

type v1PromoCode struct {
	ID                string `json:"id"`
	NumericID         int64  `json:"numeric_id"`
	AccountID         string `json:"account_id"`
	EventID           string `json:"event_id"`
	Code              string `json:"code"`
	DiscountKind      string `json:"discount_kind"`
	DiscountValue     int64  `json:"discount_value"`
	MinSubtotalCents  int64  `json:"min_subtotal_cents"`
	MaxRedemptions    int32  `json:"max_redemptions"`
	HasMaxRedemptions bool   `json:"has_max_redemptions"`
	MaxPerCustomer    *int32 `json:"max_per_customer"`
	HasMaxPerCustomer bool   `json:"has_max_per_customer"`
	RedemptionsCount  int32  `json:"redemptions_count"`
	StartsAt          string `json:"starts_at"`
	EndsAt            string `json:"ends_at"`
	Active            bool   `json:"active"`
	Version           int64  `json:"version"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

func mapV1PromoCode(p v1PromoCode, eventsByID map[string]v1Event, shopBase string) PromoCode {
	discountType := "percentage"
	discountAmount := formatPercentFromBPS(int32(p.DiscountValue))
	if p.DiscountKind == "fixed_cents" {
		discountType = "fixed"
		discountAmount = formatCents(p.DiscountValue, "EUR").Amount
	}
	var eventID *int64
	var eventTitle *string
	if p.EventID != "" {
		if ev, ok := eventsByID[p.EventID]; ok {
			if ev.NumericID > 0 {
				eventID = int64Ptr(ev.NumericID)
			}
			eventTitle = strPtr(ev.Title)
		}
	}
	var usageLimit *int
	if p.HasMaxRedemptions {
		usageLimit = intPtr(int(p.MaxRedemptions))
	}
	var maxPerCustomer *int
	if p.HasMaxPerCustomer && p.MaxPerCustomer != nil {
		maxPerCustomer = intPtr(int(*p.MaxPerCustomer))
	}
	shareURL := ""
	if shopBase != "" && p.Code != "" {
		shareURL = shopBase + "/promo/" + url.PathEscape(p.Code)
	}
	return PromoCode{
		ID:               p.NumericID,
		Code:             p.Code,
		DiscountType:     discountType,
		DiscountAmount:   discountAmount,
		EventID:          eventID,
		EventTitle:       eventTitle,
		ExpiresAt:        strPtr(p.EndsAt),
		UsageLimit:       usageLimit,
		MaxPerCustomer:   maxPerCustomer,
		RedemptionsCount: int(p.RedemptionsCount),
		Active:           p.Active,
		ShareURL:         shareURL,
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
}

func (client *Client) ListPromoters(_ context.Context, _ int64, _ string) (PromotersResponse, error) {
	return PromotersResponse{}, notMigratedError("promoters list", "Paket 11 / Gap 85 — promoter sales reporting")
}

func (client *Client) listV1PromoCodes(ctx context.Context, accountID string) ([]v1PromoCode, error) {
	var rows []v1PromoCode
	if err := client.get(ctx, v1AccountPath(accountID, "/promo-codes"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (client *Client) ListPromoCodes(ctx context.Context) (PromoCodesResponse, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return PromoCodesResponse{}, err
	}
	rows, err := client.listV1PromoCodes(ctx, info.ID)
	if err != nil {
		return PromoCodesResponse{}, err
	}
	eventsByID := map[string]v1Event{}
	if events, eErr := client.listV1Events(ctx, info.ID, true); eErr == nil {
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	shopBase := client.shopBaseURL(info.Slug)
	out := make([]PromoCode, 0, len(rows))
	for _, p := range rows {
		out = append(out, mapV1PromoCode(p, eventsByID, shopBase))
	}
	return PromoCodesResponse{PromoCodes: out}, nil
}

func (client *Client) GetPromoCode(ctx context.Context, id int64) (PromoCode, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return PromoCode{}, err
	}
	rows, err := client.listV1PromoCodes(ctx, info.ID)
	if err != nil {
		return PromoCode{}, err
	}
	for _, p := range rows {
		if p.NumericID == id {
			eventsByID := map[string]v1Event{}
			if events, eErr := client.listV1Events(ctx, info.ID, true); eErr == nil {
				for _, ev := range events {
					eventsByID[ev.ID] = ev
				}
			}
			return mapV1PromoCode(p, eventsByID, client.shopBaseURL(info.Slug)), nil
		}
	}
	return PromoCode{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("promo code %d not found", id),
	}
}

func (client *Client) buildPromoCodePayload(ctx context.Context, accountID string, attributes map[string]any, existing *v1PromoCode) (map[string]any, error) {
	if rawPromoter, present := attributes["promoter_membership_id"]; present && rawPromoter != nil {
		return nil, notMigratedError("promo-codes --promoter", "Paket 11 / Gap 85 — promoter code assignment")
	}

	payload := map[string]any{}
	discountKind := "percentage_bps"
	var discountValue int64
	if existing != nil {
		payload["version"] = existing.Version
		payload["code"] = existing.Code
		payload["event_id"] = existing.EventID
		payload["min_subtotal_cents"] = existing.MinSubtotalCents
		payload["starts_at"] = existing.StartsAt
		payload["ends_at"] = existing.EndsAt
		payload["active"] = existing.Active
		discountKind = existing.DiscountKind
		discountValue = existing.DiscountValue
		if existing.HasMaxRedemptions {
			payload["max_redemptions"] = existing.MaxRedemptions
		}
		if existing.HasMaxPerCustomer && existing.MaxPerCustomer != nil {
			payload["max_per_customer"] = *existing.MaxPerCustomer
		}
	} else {
		payload["active"] = true
	}

	if v, ok := attributes["code"].(string); ok {
		payload["code"] = v
	}
	if v, ok := attributes["discount_type"].(string); ok {
		if v == "fixed" {
			discountKind = "fixed_cents"
		} else {
			discountKind = "percentage_bps"
		}
	}
	if rawAmt, ok := attributes["discount_amount"].(string); ok {
		var err error
		if discountKind == "fixed_cents" {
			discountValue, err = parseMajorToCents(rawAmt)
		} else {
			discountValue, err = parsePercentToBPS(rawAmt)
		}
		if err != nil {
			return nil, err
		}
	}
	payload["discount_kind"] = discountKind
	payload["discount_value"] = discountValue

	if rawEvent, present := attributes["event_id"]; present {
		if rawEvent == nil {
			payload["event_id"] = ""
		} else if eid, ok := toInt64Attr(rawEvent); ok && eid > 0 {
			ev, err := client.resolveEventByNumericID(ctx, accountID, eid)
			if err != nil {
				return nil, err
			}
			payload["event_id"] = ev.ID
		} else if s, ok := rawEvent.(string); ok {
			payload["event_id"] = s
		}
	}
	if rawExp, present := attributes["expires_at"]; present {
		if s, ok := rawExp.(string); ok {
			payload["ends_at"] = s
		} else if rawExp == nil {
			payload["ends_at"] = ""
		}
	}
	if rawLimit, present := attributes["usage_limit"]; present {
		if rawLimit == nil {
			delete(payload, "max_redemptions")
		} else if n, ok := toInt64Attr(rawLimit); ok {
			payload["max_redemptions"] = int32(n)
		}
	}
	if rawMaxPer, present := attributes["max_per_customer"]; present {
		if rawMaxPer == nil {
			delete(payload, "max_per_customer")
		} else if n, ok := toInt64Attr(rawMaxPer); ok {
			payload["max_per_customer"] = int32(n)
		}
	}
	if active, ok := attributes["active"].(bool); ok {
		payload["active"] = active
	}
	return payload, nil
}

func (client *Client) CreatePromoCode(ctx context.Context, attributes map[string]any) (PromoCode, string, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return PromoCode{}, "", err
	}
	payload, err := client.buildPromoCodePayload(ctx, info.ID, attributes, nil)
	if err != nil {
		return PromoCode{}, "", err
	}
	var created v1PromoCode
	_, err = client.postWithHeaders(ctx, v1AccountPath(info.ID, "/promo-codes"), map[string]string{
		"Idempotency-Key": newIdempotencyKey(),
	}, payload, &created)
	if err != nil {
		return PromoCode{}, "", err
	}
	eventsByID := map[string]v1Event{}
	if created.EventID != "" {
		if events, eErr := client.listV1Events(ctx, info.ID, true); eErr == nil {
			for _, ev := range events {
				eventsByID[ev.ID] = ev
			}
		}
	}
	location := v1AccountPath(info.ID, "/promo-codes/"+url.PathEscape(created.ID))
	return mapV1PromoCode(created, eventsByID, client.shopBaseURL(info.Slug)), location, nil
}

func (client *Client) UpdatePromoCode(ctx context.Context, id int64, attributes map[string]any) (PromoCode, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return PromoCode{}, err
	}
	rows, err := client.listV1PromoCodes(ctx, info.ID)
	if err != nil {
		return PromoCode{}, err
	}
	var existing *v1PromoCode
	for i := range rows {
		if rows[i].NumericID == id {
			existing = &rows[i]
			break
		}
	}
	if existing == nil {
		return PromoCode{}, &APIError{
			StatusCode: http.StatusNotFound,
			Message:    fmt.Sprintf("promo code %d not found", id),
		}
	}
	payload, err := client.buildPromoCodePayload(ctx, info.ID, attributes, existing)
	if err != nil {
		return PromoCode{}, err
	}
	var updated v1PromoCode
	if err := client.put(ctx, v1AccountPath(info.ID, "/promo-codes/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return PromoCode{}, err
	}
	eventsByID := map[string]v1Event{}
	if updated.EventID != "" {
		if events, eErr := client.listV1Events(ctx, info.ID, true); eErr == nil {
			for _, ev := range events {
				eventsByID[ev.ID] = ev
			}
		}
	}
	return mapV1PromoCode(updated, eventsByID, client.shopBaseURL(info.Slug)), nil
}
