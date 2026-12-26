package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type Event struct {
	LoungesEnabled    *bool             `json:"lounges_enabled,omitempty"`
	LoungeBookingMode string            `json:"lounge_booking_mode,omitempty"`
	LoungeBookingFee  *LoungeBookingFee `json:"lounge_booking_fee,omitempty"`
	ID                int64             `json:"id"`
	Slug              string            `json:"slug"`
	Title             string            `json:"title"`
	// Description is raw for compatibility with older Usetix servers that
	// serialized Action Text as an object instead of the documented string.
	Description       json.RawMessage `json:"description"`
	AttendeeNote      *string         `json:"attendee_note"`
	StartsAt          *string         `json:"starts_at"`
	DoorsOpenAt       *string         `json:"doors_open_at"`
	EndsAt            *string         `json:"ends_at"`
	ShowEndTime       bool            `json:"show_end_time"`
	SalesStartsAt     *string         `json:"sales_starts_at"`
	SalesEndsAt       *string         `json:"sales_ends_at"`
	Published         bool            `json:"published"`
	Listed            bool            `json:"listed"`
	SeatMap3D         *bool           `json:"seat_map_3d,omitempty"`
	SeatMap3DFirst    *bool           `json:"seat_map_3d_first,omitempty"`
	ArchivedAt        *string         `json:"archived_at,omitempty"`
	WaitlistEnabled   *bool           `json:"waitlist_enabled,omitempty"`
	WaitlistAutomatic *bool           `json:"waitlist_automatic,omitempty"`
	Capacity          *int            `json:"capacity"`
	Media             map[string]any  `json:"media,omitempty"`
	CheckoutFees      map[string]any  `json:"checkout_fees"`
	Venue             *Venue          `json:"venue"`
}

type Venue struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	City string `json:"city"`
}

type EventStats struct {
	SoldCount                 int      `json:"sold_count"`
	AdmissionCount            int      `json:"admission_count"`
	HardTicketAdmissionsCount int      `json:"hard_ticket_admissions_count,omitempty"`
	RemainingCount            *int     `json:"remaining_count"`
	TotalOrders               int      `json:"total_orders"`
	TotalRevenue              Money    `json:"total_revenue"`
	RedemptionRate            *float64 `json:"redemption_rate"`
	CapacityConsumed          *int     `json:"capacity_consumed"`
	CapacityRemaining         *int     `json:"capacity_remaining"`
}

type TicketBreakdown struct {
	Title   string `json:"title"`
	Kind    string `json:"kind"`
	Sold    int    `json:"sold"`
	Stock   *int   `json:"stock"`
	Price   Money  `json:"price"`
	Revenue Money  `json:"revenue"`
}

type EventDetail struct {
	Event
	Stats            EventStats        `json:"stats"`
	TicketsBreakdown []TicketBreakdown `json:"tickets_breakdown"`
}

type EventsResponse struct {
	UpcomingEvents []Event `json:"upcoming_events"`
	PastEvents     []Event `json:"past_events"`
	Stats          struct {
		UpcomingCount int   `json:"upcoming_count"`
		Revenue       Money `json:"revenue"`
		TicketsSold   int   `json:"tickets_sold"`
	} `json:"stats"`
}

func mapV1Event(e v1Event, venue *Venue, loungeFee *LoungeBookingFee) Event {
	descRaw, _ := json.Marshal(e.DescriptionHTML)
	var archivedAt *string
	if e.Archived {
		ts := e.UpdatedAt
		if ts == "" {
			ts = e.CreatedAt
		}
		archivedAt = strPtr(ts)
	}
	var capacity *int
	if e.Capacity > 0 {
		c := int(e.Capacity)
		capacity = &c
	}
	checkoutFees := map[string]any{
		"policy": e.CheckoutFeePolicy,
	}
	if e.PlatformFeePayer != "" {
		checkoutFees["platform_fee_payer"] = e.PlatformFeePayer
	}
	if e.CustomFeeFixedCents > 0 {
		checkoutFees["custom_fee_fixed"] = formatCents(e.CustomFeeFixedCents, e.Currency)
	}
	if e.CustomFeeBPS > 0 {
		checkoutFees["custom_fee_percentage"] = formatPercentFromBPS(e.CustomFeeBPS)
	}
	return Event{
		LoungesEnabled:    boolPtr(e.LoungesEnabled),
		LoungeBookingMode: e.LoungeBookingMode,
		LoungeBookingFee:  loungeFee,
		ID:                e.NumericID,
		Slug:              e.Slug,
		Title:             e.Title,
		Description:       descRaw,
		AttendeeNote:      strPtr(e.AttendeeNoteHTML),
		StartsAt:          strPtr(e.StartsAt),
		DoorsOpenAt:       strPtr(e.DoorsOpenAt),
		EndsAt:            strPtr(e.EndsAt),
		ShowEndTime:       e.ShowEndTime,
		SalesStartsAt:     strPtr(e.SalesStartsAt),
		SalesEndsAt:       strPtr(e.SalesEndsAt),
		Published:         e.Published,
		Listed:            e.Listed,
		SeatMap3D:         boolPtr(e.SeatMap3D),
		SeatMap3DFirst:    boolPtr(e.SeatMap3DFirst),
		ArchivedAt:        archivedAt,
		WaitlistEnabled:   boolPtr(e.WaitlistEnabled),
		WaitlistAutomatic: boolPtr(e.WaitlistAutomatic),
		Capacity:          capacity,
		CheckoutFees:      checkoutFees,
		Venue:             venue,
	}
}

func (client *Client) ListEvents(ctx context.Context, period string, archived bool) (EventsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventsResponse{}, err
	}

	rawEvents, err := client.listV1Events(ctx, accountID, archived)
	if err != nil {
		return EventsResponse{}, err
	}

	venueMap := map[string]*Venue{}
	if venues, vErr := client.listV1Venues(ctx, accountID); vErr == nil {
		for _, v := range venues {
			venueMap[v.ID] = &Venue{ID: v.NumericID, Name: v.Name, City: v.City}
		}
	}

	dirValues := url.Values{"timeline": {"upcoming"}}
	if period != "" {
		dirValues.Set("period", period)
	} else {
		dirValues.Set("period", "month")
	}
	var dir v1EventDirectory
	dirErr := client.get(ctx, v1AccountPath(accountID, "/event-directory?"+dirValues.Encode()), &dir)

	now := time.Now().UTC()
	cutoff := periodCutoff(period, now)
	resp := EventsResponse{
		UpcomingEvents: []Event{},
		PastEvents:     []Event{},
	}

	type datedEvent struct {
		ev v1Event
		ts time.Time
	}
	var upcoming, past []datedEvent
	for _, ev := range rawEvents {
		ts, _ := time.Parse(time.RFC3339, ev.StartsAt)
		if archived {
			if !ev.Archived {
				continue
			}
			past = append(past, datedEvent{ev: ev, ts: ts})
			continue
		}
		if ev.Archived {
			continue
		}
		endRef := ts
		if ev.EndsAt != "" {
			if parsedEnd, err := time.Parse(time.RFC3339, ev.EndsAt); err == nil {
				endRef = parsedEnd
			}
		}
		if endRef.IsZero() || !endRef.Before(now) {
			upcoming = append(upcoming, datedEvent{ev: ev, ts: ts})
		} else {
			if cutoff == nil || !ts.Before(*cutoff) {
				past = append(past, datedEvent{ev: ev, ts: ts})
			}
		}
	}

	sort.Slice(upcoming, func(i, j int) bool { return upcoming[i].ts.Before(upcoming[j].ts) })
	sort.Slice(past, func(i, j int) bool { return past[i].ts.After(past[j].ts) })

	for _, item := range upcoming {
		resp.UpcomingEvents = append(resp.UpcomingEvents, mapV1Event(item.ev, venueMap[item.ev.VenueID], nil))
	}
	for _, item := range past {
		resp.PastEvents = append(resp.PastEvents, mapV1Event(item.ev, venueMap[item.ev.VenueID], nil))
	}

	currency := "EUR"
	if dirErr == nil {
		if dir.Currency != "" {
			currency = dir.Currency
		}
		resp.Stats.UpcomingCount = int(dir.UpcomingCount)
		resp.Stats.Revenue = formatCents(dir.RevenueCents, currency)
		resp.Stats.TicketsSold = int(dir.TicketsSold)
	} else {
		if len(rawEvents) > 0 && rawEvents[0].Currency != "" {
			currency = rawEvents[0].Currency
		}
		resp.Stats.UpcomingCount = len(resp.UpcomingEvents)
		resp.Stats.Revenue = formatCents(0, currency)
	}
	return resp, nil
}

func (client *Client) GetEvent(ctx context.Context, slug string) (EventDetail, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventDetail{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return EventDetail{}, err
	}

	var venue *Venue
	if ev.VenueID != "" {
		var v v1Venue
		if vErr := client.get(ctx, v1AccountPath(accountID, "/venues/"+url.PathEscape(ev.VenueID)), &v); vErr == nil {
			venue = &Venue{ID: v.NumericID, Name: v.Name, City: v.City}
		}
	}

	var loungeFee *LoungeBookingFee
	if acc, aErr := client.getV1Account(ctx); aErr == nil && acc.LoungeBookingFeeCents > 0 {
		loungeFee = makeLoungeBookingFee(acc)
	}

	var stats v1EventSalesStats
	_ = client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/sales-stats"), &stats)

	var tickets []v1TicketType
	_ = client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/tickets"), &tickets)

	currency := ev.Currency
	if currency == "" {
		currency = "EUR"
	}

	breakdown := make([]TicketBreakdown, 0, len(tickets))
	var totalRemaining int
	hasBounded := false
	for _, tt := range tickets {
		var stock *int
		if !tt.Unlimited {
			hasBounded = true
			s := int(tt.QuantityTotal)
			stock = &s
			rem := max(s-int(tt.QuantitySold), 0)
			totalRemaining += rem
		}
		kind := "StandardTicket"
		if tt.GroupSize > 1 {
			kind = "GroupTicket"
		}
		breakdown = append(breakdown, TicketBreakdown{
			Title:   tt.Name,
			Kind:    kind,
			Sold:    int(tt.QuantitySold),
			Stock:   stock,
			Price:   formatCents(tt.PriceCents, currency),
			Revenue: formatCents(int64(tt.QuantitySold)*tt.PriceCents, currency),
		})
	}

	var remainingPtr *int
	if hasBounded {
		remainingPtr = &totalRemaining
	}
	var capConsumed, capRemaining *int
	if ev.Capacity > 0 {
		consumed := int(stats.ActiveAdmissionsCount)
		rem := max(int(ev.Capacity)-consumed, 0)
		capConsumed = &consumed
		capRemaining = &rem
	}
	var redemptionRate *float64
	if stats.ActiveAdmissionsCount > 0 {
		rate := float64(stats.RedeemedAdmissionsCount) * 100.0 / float64(stats.ActiveAdmissionsCount)
		redemptionRate = &rate
	}

	totalOrders := 0
	var dir v1OrderDirectory
	if err := client.get(ctx, v1AccountPath(accountID, "/orders/search?event_id="+url.QueryEscape(ev.ID)+"&page_size=1"), &dir); err == nil {
		totalOrders = int(dir.Totals.OrderCount)
	}

	return EventDetail{
		Event: mapV1Event(ev, venue, loungeFee),
		Stats: EventStats{
			SoldCount:                 int(stats.SoldTickets),
			AdmissionCount:            int(stats.ActiveAdmissionsCount),
			HardTicketAdmissionsCount: int(stats.HardTicketAdmissionsCount),
			RemainingCount:            remainingPtr,
			TotalOrders:               totalOrders,
			TotalRevenue:              formatCents(stats.GrossRevenueCents, currency),
			RedemptionRate:            redemptionRate,
			CapacityConsumed:          capConsumed,
			CapacityRemaining:         capRemaining,
		},
		TicketsBreakdown: breakdown,
	}, nil
}

func (client *Client) CreateEvent(ctx context.Context, attributes map[string]any) (Event, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Event{}, "", err
	}
	payload := map[string]any{}
	if v, ok := attributes["title"].(string); ok {
		payload["title"] = v
	}
	if v, ok := attributes["slug"].(string); ok && strings.TrimSpace(v) != "" {
		payload["slug"] = v
	}
	if v, ok := attributes["description"].(string); ok {
		payload["description_html"] = v
	}
	if v, ok := attributes["attendee_note"].(string); ok {
		payload["attendee_note_html"] = v
	}
	if rawVenue, ok := attributes["venue_id"]; ok {
		if vid, ok := toInt64Attr(rawVenue); ok && vid > 0 {
			venue, vErr := client.resolveVenueByNumericID(ctx, accountID, vid)
			if vErr != nil {
				return Event{}, "", vErr
			}
			payload["venue_id"] = venue.ID
		} else if s, ok := rawVenue.(string); ok && s != "" {
			payload["venue_id"] = s
		}
	}
	for _, key := range []string{"starts_at", "doors_open_at", "ends_at", "sales_starts_at", "sales_ends_at", "timezone", "arrival_instructions"} {
		if v, ok := attributes[key].(string); ok && v != "" {
			payload[key] = v
		}
	}
	for _, key := range []string{"show_end_time", "listed", "waitlist_enabled", "waitlist_automatic"} {
		if v, ok := attributes[key].(bool); ok {
			payload[key] = v
		}
	}
	if v, ok := toInt64Attr(attributes["capacity"]); ok && v > 0 {
		payload["capacity"] = v
	}
	if v, ok := toInt64Attr(attributes["minimum_age"]); ok && v > 0 {
		payload["minimum_age"] = v
	}

	var created v1Event
	_, err = client.postWithHeaders(ctx, v1AccountPath(accountID, "/events"), map[string]string{
		"Idempotency-Key": newIdempotencyKey(),
	}, payload, &created)
	if err != nil {
		return Event{}, "", err
	}
	location := v1AccountPath(accountID, "/events/"+url.PathEscape(created.ID))
	return mapV1Event(created, nil, nil), location, nil
}

func (client *Client) UpdateEvent(ctx context.Context, slug string, attributes map[string]any) (Event, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Event{}, err
	}
	cur, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return Event{}, err
	}

	// `events lounges configure` sends {"event": {"lounges_enabled": ..., "lounge_booking_mode": ...}}.
	if nested, ok := attributes["event"].(map[string]any); ok {
		enabled := cur.LoungesEnabled
		if v, ok := nested["lounges_enabled"].(bool); ok {
			enabled = v
		}
		mode := cur.LoungeBookingMode
		if mode == "" {
			mode = "request"
		}
		if v, ok := nested["lounge_booking_mode"].(string); ok && v != "" {
			mode = v
		}
		var updated v1Event
		err := client.put(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(cur.ID)+"/lounge-settings"), map[string]any{
			"lounges_enabled":     enabled,
			"lounge_booking_mode": mode,
		}, &updated)
		if err != nil {
			return Event{}, err
		}
		return mapV1Event(updated, nil, nil), nil
	}

	payload := map[string]any{
		"version":              cur.Version,
		"venue_id":             cur.VenueID,
		"slug":                 cur.Slug,
		"title":                cur.Title,
		"description_html":     cur.DescriptionHTML,
		"starts_at":            cur.StartsAt,
		"doors_open_at":        cur.DoorsOpenAt,
		"ends_at":              cur.EndsAt,
		"sales_starts_at":      cur.SalesStartsAt,
		"sales_ends_at":        cur.SalesEndsAt,
		"timezone":             cur.Timezone,
		"capacity":             cur.Capacity,
		"waitlist_enabled":     cur.WaitlistEnabled,
		"waitlist_automatic":   cur.WaitlistAutomatic,
		"seat_map_3d":          cur.SeatMap3D,
		"seat_map_3d_first":    cur.SeatMap3DFirst,
		"listed":               cur.Listed,
		"show_end_time":        cur.ShowEndTime,
		"video_url":            cur.VideoURL,
		"video_title":          cur.VideoTitle,
		"attendee_note_html":   cur.AttendeeNoteHTML,
		"arrival_instructions": cur.ArrivalInstructions,
	}
	if cur.MinimumAge != nil {
		payload["minimum_age"] = *cur.MinimumAge
	}
	if cur.CustomerVATRateOverrideBPS != nil {
		payload["customer_vat_rate_override_bps"] = *cur.CustomerVATRateOverrideBPS
	}

	if v, ok := attributes["title"].(string); ok {
		payload["title"] = v
	}
	if v, ok := attributes["slug"].(string); ok {
		payload["slug"] = v
	}
	if v, ok := attributes["description"].(string); ok {
		payload["description_html"] = v
	}
	if v, ok := attributes["attendee_note"].(string); ok {
		payload["attendee_note_html"] = v
	}
	if rawVenue, ok := attributes["venue_id"]; ok {
		if vid, ok := toInt64Attr(rawVenue); ok && vid > 0 {
			venue, vErr := client.resolveVenueByNumericID(ctx, accountID, vid)
			if vErr != nil {
				return Event{}, vErr
			}
			payload["venue_id"] = venue.ID
		} else if s, ok := rawVenue.(string); ok {
			payload["venue_id"] = s
		}
	}
	for _, key := range []string{"starts_at", "doors_open_at", "ends_at", "sales_starts_at", "sales_ends_at", "timezone", "arrival_instructions"} {
		if v, ok := attributes[key].(string); ok {
			payload[key] = v
		}
	}
	for _, key := range []string{"show_end_time", "listed", "seat_map_3d", "seat_map_3d_first", "waitlist_enabled", "waitlist_automatic"} {
		if v, ok := attributes[key].(bool); ok {
			payload[key] = v
		}
	}
	if rawCap, ok := attributes["capacity"]; ok {
		if v, ok := toInt64Attr(rawCap); ok {
			payload["capacity"] = v
		}
	}
	if rawAge, ok := attributes["minimum_age"]; ok {
		if v, ok := toInt64Attr(rawAge); ok {
			if v <= 0 {
				delete(payload, "minimum_age")
				payload["clear_minimum_age"] = true
			} else {
				payload["minimum_age"] = v
			}
		}
	}

	var updated v1Event
	if err := client.put(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(cur.ID)), payload, &updated); err != nil {
		return Event{}, err
	}
	return mapV1Event(updated, nil, nil), nil
}

func (client *Client) DeleteEvent(ctx context.Context, slug string) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)), nil)
}

func (client *Client) PublishEvent(ctx context.Context, slug string) (Event, error) {
	return client.eventAction(ctx, slug, "/publish")
}

func (client *Client) UnpublishEvent(ctx context.Context, slug string) (Event, error) {
	return client.eventAction(ctx, slug, "/unpublish")
}

func (client *Client) ArchiveEvent(ctx context.Context, slug string) (Event, error) {
	return client.eventAction(ctx, slug, "/archive")
}

func (client *Client) UnarchiveEvent(ctx context.Context, slug string) (Event, error) {
	return client.eventAction(ctx, slug, "/unarchive")
}

func (client *Client) eventAction(ctx context.Context, slug, actionSuffix string) (Event, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Event{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return Event{}, err
	}
	var updated v1Event
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+actionSuffix), nil, &updated)
	if err != nil {
		return Event{}, err
	}
	return mapV1Event(updated, nil, nil), nil
}

func (response EventsResponse) AllEvents() []Event {
	events := make([]Event, 0, len(response.UpcomingEvents)+len(response.PastEvents))
	events = append(events, response.UpcomingEvents...)
	events = append(events, response.PastEvents...)
	return events
}

func makeLoungeBookingFee(acc v1Account) *LoungeBookingFee {
	cur := acc.Currency
	if cur == "" {
		cur = "EUR"
	}
	grossCents := acc.LoungeBookingFeeCents + (acc.LoungeBookingFeeCents*int64(acc.PlatformVATRateBPS)+5000)/10000
	return &LoungeBookingFee{
		Amount:       formatCents(acc.LoungeBookingFeeCents, cur).Amount,
		Currency:     cur,
		CreditAmount: formatCents(grossCents, cur).Amount,
	}
}

// Placeholder to keep HTTP error references consistent.
var _ = http.StatusOK
