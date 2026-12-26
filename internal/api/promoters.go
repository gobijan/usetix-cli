package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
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
	ID                   string `json:"id"`
	NumericID            int64  `json:"numeric_id"`
	AccountID            string `json:"account_id"`
	EventID              string `json:"event_id"`
	PromoterMembershipID string `json:"promoter_membership_id"`
	Code                 string `json:"code"`
	DiscountKind         string `json:"discount_kind"`
	DiscountValue        int64  `json:"discount_value"`
	MinSubtotalCents     int64  `json:"min_subtotal_cents"`
	MaxRedemptions       int32  `json:"max_redemptions"`
	HasMaxRedemptions    bool   `json:"has_max_redemptions"`
	MaxPerCustomer       *int32 `json:"max_per_customer"`
	HasMaxPerCustomer    bool   `json:"has_max_per_customer"`
	RedemptionsCount     int32  `json:"redemptions_count"`
	StartsAt             string `json:"starts_at"`
	EndsAt               string `json:"ends_at"`
	Active               bool   `json:"active"`
	Version              int64  `json:"version"`
	CreatedAt            string `json:"created_at"`
	UpdatedAt            string `json:"updated_at"`
}

type v1PromoterReportCode struct {
	CodeID           string `json:"code_id"`
	CodeNumericID    int64  `json:"code_numeric_id"`
	Code             string `json:"code"`
	EventNumericID   *int64 `json:"event_numeric_id"`
	ProgramID        string `json:"program_id"`
	ProgramName      string `json:"program_name"`
	Active           bool   `json:"active"`
	Removed          bool   `json:"removed"`
	ProgramPaused    bool   `json:"program_paused"`
	ProgramArchived  bool   `json:"program_archived"`
	Available        bool   `json:"available"`
	RedemptionsCount int32  `json:"redemptions_count"`
	MaxRedemptions   *int32 `json:"max_redemptions"`
	DiscountKind     string `json:"discount_kind"`
	DiscountValue    int64  `json:"discount_value"`
	SharePath        string `json:"share_path"`
	TicketsSold      int64  `json:"tickets_sold"`
	NetRevenueCents  int64  `json:"net_revenue_cents"`
}

type v1PromoterReportMember struct {
	MembershipID        string                 `json:"membership_id"`
	MembershipNumericID int64                  `json:"membership_numeric_id"`
	UserID              string                 `json:"user_id"`
	Name                string                 `json:"name"`
	Email               string                 `json:"email"`
	Role                string                 `json:"role"`
	Active              bool                   `json:"active"`
	Rank                int32                  `json:"rank"`
	TicketsSold         int64                  `json:"tickets_sold"`
	NetRevenueCents     int64                  `json:"net_revenue_cents"`
	Codes               []v1PromoterReportCode `json:"codes"`
}

type v1PromoterReport struct {
	Currency         string                   `json:"currency"`
	Period           string                   `json:"period"`
	SelectedEventID  string                   `json:"selected_event_id"`
	TicketsSold      int64                    `json:"tickets_sold"`
	NetRevenueCents  int64                    `json:"net_revenue_cents"`
	ActivePromoters  int32                    `json:"active_promoters"`
	SellingPromoters int32                    `json:"selling_promoters"`
	AllTickets       int64                    `json:"all_tickets"`
	SharePercent     float64                  `json:"share_percent"`
	Promoters        []v1PromoterReportMember `json:"promoters"`
}

func mapV1PromoCode(p v1PromoCode, eventsByID map[string]v1Event, memberNumByID map[string]int64, shopBase string) PromoCode {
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
	var promoterMembershipID *int64
	if p.PromoterMembershipID != "" {
		if numID := memberNumByID[p.PromoterMembershipID]; numID > 0 {
			promoterMembershipID = int64Ptr(numID)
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
		dest := shopBase
		if p.EventID != "" {
			if ev, ok := eventsByID[p.EventID]; ok && ev.Slug != "" {
				dest = shopBase + "/events/" + url.PathEscape(ev.Slug)
			}
		}
		shareURL = dest + "?promo=" + url.QueryEscape(p.Code)
	}
	return PromoCode{
		ID:                   p.NumericID,
		Code:                 p.Code,
		DiscountType:         discountType,
		DiscountAmount:       discountAmount,
		EventID:              eventID,
		EventTitle:           eventTitle,
		ExpiresAt:            strPtr(p.EndsAt),
		UsageLimit:           usageLimit,
		MaxPerCustomer:       maxPerCustomer,
		RedemptionsCount:     int(p.RedemptionsCount),
		Active:               p.Active,
		PromoterMembershipID: promoterMembershipID,
		ShareURL:             shareURL,
		CreatedAt:            p.CreatedAt,
		UpdatedAt:            p.UpdatedAt,
	}
}

func (client *Client) memberNumericIDMap(ctx context.Context, accountID string) (map[string]int64, error) {
	out := map[string]int64{}
	for _, removed := range []bool{false, true} {
		rows, err := client.listV1Members(ctx, accountID, removed)
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			if m.NumericID > 0 {
				out[m.ID] = m.NumericID
			}
		}
	}
	return out, nil
}

func (client *Client) resolveMemberByNumericID(ctx context.Context, accountID string, numericID int64) (v1Member, error) {
	for _, removed := range []bool{false, true} {
		rows, err := client.listV1Members(ctx, accountID, removed)
		if err != nil {
			if !removed {
				return v1Member{}, err
			}
			continue
		}
		for _, m := range rows {
			if m.NumericID == numericID {
				return m, nil
			}
		}
	}
	return v1Member{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("member %d not found", numericID),
	}
}

func (client *Client) absolutePromoterShareURL(sharePath, slug, code string) string {
	trimmed := strings.TrimSpace(sharePath)
	if trimmed != "" {
		if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
			return trimmed
		}
		if client.baseURL != nil {
			return strings.TrimRight(client.baseURL.String(), "/") + trimmed
		}
		return trimmed
	}
	shopBase := client.shopBaseURL(slug)
	if shopBase != "" && code != "" {
		return shopBase + "?promo=" + url.QueryEscape(code)
	}
	return ""
}

func (client *Client) ListPromoters(ctx context.Context, eventID int64, period string) (PromotersResponse, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return PromotersResponse{}, err
	}
	q := url.Values{}
	if period != "" {
		q.Set("period", period)
	}
	if eventID > 0 {
		ev, err := client.resolveEventByNumericID(ctx, info.ID, eventID)
		if err != nil {
			return PromotersResponse{}, err
		}
		q.Set("event_id", ev.ID)
	}
	path := v1AccountPath(info.ID, "/promoters/report")
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var rep v1PromoterReport
	if err := client.get(ctx, path, &rep); err != nil {
		return PromotersResponse{}, err
	}
	currency := rep.Currency
	if currency == "" {
		currency = client.accountCurrency(ctx)
	}
	needMemberLookup := false
	needCodeLookup := false
	for _, m := range rep.Promoters {
		if m.MembershipNumericID <= 0 {
			needMemberLookup = true
		}
		for _, c := range m.Codes {
			if c.CodeNumericID <= 0 {
				needCodeLookup = true
			}
		}
	}

	var memberNumByID map[string]int64
	if needMemberLookup {
		memberNumByID, err = client.memberNumericIDMap(ctx, info.ID)
		if err != nil {
			return PromotersResponse{}, err
		}
	}
	promoByID := map[string]v1PromoCode{}
	eventNumByID := map[string]int64{}
	if needCodeLookup {
		codes, cErr := client.listV1PromoCodes(ctx, info.ID)
		if cErr != nil {
			return PromotersResponse{}, cErr
		}
		for _, c := range codes {
			promoByID[c.ID] = c
		}
		events, eErr := client.listV1Events(ctx, info.ID, true)
		if eErr != nil {
			return PromotersResponse{}, eErr
		}
		for _, ev := range events {
			if ev.NumericID > 0 {
				eventNumByID[ev.ID] = ev.NumericID
			}
		}
	}

	out := make([]Promoter, 0, len(rep.Promoters))
	for _, m := range rep.Promoters {
		state := "deactivated"
		if m.Active {
			state = "active"
		}
		codes := make([]PromoterCode, 0, len(m.Codes))
		for _, c := range m.Codes {
			codeID := c.CodeNumericID
			codeEventID := c.EventNumericID
			if codeID <= 0 {
				if pc, ok := promoByID[c.CodeID]; ok {
					codeID = pc.NumericID
					if codeEventID == nil && pc.EventID != "" {
						if numEv := eventNumByID[pc.EventID]; numEv > 0 {
							codeEventID = int64Ptr(numEv)
						}
					}
				}
			}
			codes = append(codes, PromoterCode{
				ID:          codeID,
				Code:        c.Code,
				EventID:     codeEventID,
				ShareURL:    client.absolutePromoterShareURL(c.SharePath, info.Slug, c.Code),
				TicketsSold: int(c.TicketsSold),
				Revenue:     formatCents(c.NetRevenueCents, currency),
			})
		}
		membershipID := m.MembershipNumericID
		if membershipID <= 0 {
			membershipID = memberNumByID[m.MembershipID]
		}
		out = append(out, Promoter{
			MembershipID: membershipID,
			Name:         m.Name,
			Email:        m.Email,
			State:        state,
			TicketsSold:  int(m.TicketsSold),
			Revenue:      formatCents(m.NetRevenueCents, currency),
			PromoCodes:   codes,
		})
	}
	return PromotersResponse{Promoters: out}, nil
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
	events, eErr := client.listV1Events(ctx, info.ID, true)
	if eErr != nil {
		return PromoCodesResponse{}, eErr
	}
	for _, ev := range events {
		eventsByID[ev.ID] = ev
	}
	hasPromoter := false
	for _, p := range rows {
		if p.PromoterMembershipID != "" {
			hasPromoter = true
			break
		}
	}
	var memberNumByID map[string]int64
	if hasPromoter {
		memberNumByID, err = client.memberNumericIDMap(ctx, info.ID)
		if err != nil {
			return PromoCodesResponse{}, err
		}
	}
	shopBase := client.shopBaseURL(info.Slug)
	out := make([]PromoCode, 0, len(rows))
	for _, p := range rows {
		out = append(out, mapV1PromoCode(p, eventsByID, memberNumByID, shopBase))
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
			if p.EventID != "" {
				events, eErr := client.listV1Events(ctx, info.ID, true)
				if eErr != nil {
					return PromoCode{}, eErr
				}
				for _, ev := range events {
					eventsByID[ev.ID] = ev
				}
			}
			var memberNumByID map[string]int64
			if p.PromoterMembershipID != "" {
				memberNumByID, err = client.memberNumericIDMap(ctx, info.ID)
				if err != nil {
					return PromoCode{}, err
				}
			}
			return mapV1PromoCode(p, eventsByID, memberNumByID, client.shopBaseURL(info.Slug)), nil
		}
	}
	return PromoCode{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("promo code %d not found", id),
	}
}

func (client *Client) buildPromoCodePayload(ctx context.Context, accountID string, attributes map[string]any, existing *v1PromoCode) (map[string]any, error) {
	payload := map[string]any{}
	discountKind := "percentage_bps"
	var discountValue int64
	if existing != nil {
		payload["version"] = existing.Version
		payload["code"] = existing.Code
		payload["event_id"] = existing.EventID
		payload["promoter_membership_id"] = existing.PromoterMembershipID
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

	if rawPromoter, present := attributes["promoter_membership_id"]; present {
		if rawPromoter == nil {
			payload["promoter_membership_id"] = ""
		} else if mid, ok := toInt64Attr(rawPromoter); ok && mid > 0 {
			mb, err := client.resolveMemberByNumericID(ctx, accountID, mid)
			if err != nil {
				return nil, err
			}
			payload["promoter_membership_id"] = mb.ID
		} else if s, ok := rawPromoter.(string); ok {
			payload["promoter_membership_id"] = s
		}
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
		events, eErr := client.listV1Events(ctx, info.ID, true)
		if eErr != nil {
			return PromoCode{}, "", eErr
		}
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	var memberNumByID map[string]int64
	if created.PromoterMembershipID != "" {
		memberNumByID, err = client.memberNumericIDMap(ctx, info.ID)
		if err != nil {
			return PromoCode{}, "", err
		}
	}
	location := v1AccountPath(info.ID, "/promo-codes/"+url.PathEscape(created.ID))
	return mapV1PromoCode(created, eventsByID, memberNumByID, client.shopBaseURL(info.Slug)), location, nil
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
		events, eErr := client.listV1Events(ctx, info.ID, true)
		if eErr != nil {
			return PromoCode{}, eErr
		}
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	var memberNumByID map[string]int64
	if updated.PromoterMembershipID != "" {
		memberNumByID, err = client.memberNumericIDMap(ctx, info.ID)
		if err != nil {
			return PromoCode{}, err
		}
	}
	return mapV1PromoCode(updated, eventsByID, memberNumByID, client.shopBaseURL(info.Slug)), nil
}
