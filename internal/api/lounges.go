package api

import (
	"context"
	"net/url"
)

type LoungeBookingFee struct {
	Amount       string `json:"amount"`
	Currency     string `json:"currency"`
	CreditAmount string `json:"credit_amount"`
}

type LoungesResponse struct {
	BookingFee LoungeBookingFee `json:"booking_fee"`
	Lounges    []map[string]any `json:"lounges"`
}

type LoungeBookingsResponse struct {
	BookingFee LoungeBookingFee `json:"booking_fee"`
	Bookings   []map[string]any `json:"bookings"`
}

type v1Lounge struct {
	ID                string `json:"id"`
	AccountID         string `json:"account_id"`
	VenueID           string `json:"venue_id"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Capacity          int32  `json:"capacity"`
	MinimumSpendCents int64  `json:"minimum_spend_cents"`
	PricingBasis      string `json:"pricing_basis"`
	Hidden            bool   `json:"hidden"`
}

type v1EventLounge struct {
	ID                        string `json:"id"`
	EventID                   string `json:"event_id"`
	LoungeID                  string `json:"lounge_id"`
	Enabled                   bool   `json:"enabled"`
	OverrideMinimumSpendCents *int64 `json:"override_minimum_spend_cents"`
	OverridePricingBasis      string `json:"override_pricing_basis"`
}

type v1LoungeBooking struct {
	ID                     string `json:"id"`
	AccountID              string `json:"account_id"`
	PublicID               string `json:"public_id"`
	EventID                string `json:"event_id"`
	LoungeID               string `json:"lounge_id"`
	Status                 string `json:"status"`
	PartySize              int32  `json:"party_size"`
	ArrivalAt              string `json:"arrival_at"`
	PricingBasis           string `json:"pricing_basis"`
	RateCents              int64  `json:"rate_cents"`
	TotalMinimumSpendCents int64  `json:"total_minimum_spend_cents"`
	GuestName              string `json:"guest_name"`
	GuestEmail             string `json:"guest_email"`
	GuestPhone             string `json:"guest_phone"`
	ConfirmedAt            string `json:"confirmed_at"`
	CancelledAt            string `json:"cancelled_at"`
	CreatedAt              string `json:"created_at"`
}

func (client *Client) loungeBookingFee(ctx context.Context) LoungeBookingFee {
	if acc, err := client.getV1Account(ctx); err == nil {
		return *makeLoungeBookingFee(acc)
	}
	return LoungeBookingFee{Amount: "0.00", Currency: "EUR", CreditAmount: "0.00"}
}

func (client *Client) ListLounges(ctx context.Context, slug string) (LoungesResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return LoungesResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return LoungesResponse{}, err
	}
	var eventLounges []v1EventLounge
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/lounges"), &eventLounges); err != nil {
		return LoungesResponse{}, err
	}
	elByLounge := map[string]v1EventLounge{}
	for _, el := range eventLounges {
		elByLounge[el.LoungeID] = el
	}
	var venueLounges []v1Lounge
	if ev.VenueID != "" {
		_ = client.get(ctx, v1AccountPath(accountID, "/venues/"+url.PathEscape(ev.VenueID)+"/lounges"), &venueLounges)
	}
	reservedByLounge := map[string]bool{}
	var bookings []v1LoungeBooking
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/lounge-bookings"), &bookings); err == nil {
		for _, b := range bookings {
			if b.Status == "confirmed" && b.CancelledAt == "" {
				reservedByLounge[b.LoungeID] = true
			}
		}
	}

	rows := make([]map[string]any, 0, len(venueLounges))
	for _, l := range venueLounges {
		el, hasEL := elByLounge[l.ID]
		rows = append(rows, map[string]any{
			"id":                  l.ID,
			"name":                l.Name,
			"description":         l.Description,
			"capacity":            l.Capacity,
			"enabled":             hasEL && el.Enabled,
			"reserved":            reservedByLounge[l.ID],
			"minimum_spend_cents": l.MinimumSpendCents,
			"pricing_basis":       l.PricingBasis,
		})
	}
	return LoungesResponse{
		BookingFee: client.loungeBookingFee(ctx),
		Lounges:    rows,
	}, nil
}

func mapV1LoungeBooking(b v1LoungeBooking, loungeNames map[string]string, currency string) map[string]any {
	id := b.PublicID
	if id == "" {
		id = b.ID
	}
	var cancelledAt any
	if b.CancelledAt != "" {
		cancelledAt = b.CancelledAt
	}
	var confirmedAt any
	if b.ConfirmedAt != "" {
		confirmedAt = b.ConfirmedAt
	}
	return map[string]any{
		"id":                  id,
		"name":                b.GuestName,
		"email":               b.GuestEmail,
		"phone":               b.GuestPhone,
		"lounge_id":           b.LoungeID,
		"lounge_name":         loungeNames[b.LoungeID],
		"status":              b.Status,
		"party_size":          b.PartySize,
		"arrival_at":          b.ArrivalAt,
		"total_minimum_spend": formatCents(b.TotalMinimumSpendCents, currency),
		"confirmed_at":        confirmedAt,
		"cancelled_at":        cancelledAt,
		"created_at":          b.CreatedAt,
	}
}

func (client *Client) ListLoungeBookings(ctx context.Context, slug string) (LoungeBookingsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return LoungeBookingsResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return LoungeBookingsResponse{}, err
	}
	var bookings []v1LoungeBooking
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/lounge-bookings"), &bookings); err != nil {
		return LoungeBookingsResponse{}, err
	}
	loungeNames := map[string]string{}
	if ev.VenueID != "" {
		var venueLounges []v1Lounge
		if err := client.get(ctx, v1AccountPath(accountID, "/venues/"+url.PathEscape(ev.VenueID)+"/lounges"), &venueLounges); err == nil {
			for _, l := range venueLounges {
				loungeNames[l.ID] = l.Name
			}
		}
	}
	cur := ev.Currency
	if cur == "" {
		cur = client.accountCurrency(ctx)
	}
	rows := make([]map[string]any, 0, len(bookings))
	for _, b := range bookings {
		rows = append(rows, mapV1LoungeBooking(b, loungeNames, cur))
	}
	return LoungeBookingsResponse{
		BookingFee: client.loungeBookingFee(ctx),
		Bookings:   rows,
	}, nil
}

func (client *Client) ReviewLoungeBooking(ctx context.Context, slug, bookingID, resource string) (map[string]any, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return nil, err
	}
	action := map[string]string{
		"acceptance":   "confirm",
		"rejection":    "decline",
		"cancellation": "cancel",
	}[resource]
	if action == "" {
		action = resource
	}
	targetUUID := bookingID
	if ev, evErr := client.resolveEvent(ctx, accountID, slug); evErr == nil {
		var bookings []v1LoungeBooking
		if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/lounge-bookings"), &bookings); err == nil {
			for _, b := range bookings {
				if b.PublicID == bookingID || b.ID == bookingID {
					targetUUID = b.ID
					break
				}
			}
		}
	}
	var updated v1LoungeBooking
	_, err = client.post(ctx, v1AccountPath(accountID, "/lounge-bookings/"+url.PathEscape(targetUUID)+"/"+action), nil, &updated)
	if err != nil {
		return nil, err
	}
	return mapV1LoungeBooking(updated, map[string]string{}, client.accountCurrency(ctx)), nil
}
