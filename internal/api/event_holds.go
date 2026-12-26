package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Occupancy struct {
	RevisionID *int64                    `json:"revision_id,omitempty"`
	Counts     OccupancyCounts           `json:"counts"`
	Categories []OccupancyCategory       `json:"categories"`
	Holds      []OccupancyHold           `json:"holds"`
	Orders     map[string]OccupancyOrder `json:"orders"`
	Places     []OccupancyPlace          `json:"places"`
	Tables     []OccupancyTable          `json:"tables"`
	Standing   []OccupancyStanding       `json:"standing"`
}

type OccupancyCounts struct {
	Free    int `json:"free"`
	Cart    int `json:"cart"`
	Held    int `json:"held"`
	Blocked int `json:"blocked"`
	Sold    int `json:"sold"`
}

type OccupancyCategory struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type OccupancyHold struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Email      *string `json:"email,omitempty"`
	Color      string  `json:"color"`
	Kind       string  `json:"kind"`
	ExpiresAt  *string `json:"expires_at,omitempty"`
	PlaceCount int     `json:"place_count"`
	InCheckout bool    `json:"in_checkout"`
}

type OccupancyOrder struct {
	Code      string  `json:"code"`
	Name      *string `json:"name,omitempty"`
	Status    string  `json:"status"`
	GuestList bool    `json:"guest_list,omitempty"`
}

type OccupancyPlace struct {
	Key        string  `json:"key"`
	ID         int64   `json:"id"`
	CategoryID *int64  `json:"category_id"`
	State      string  `json:"state"`
	HoldID     *int64  `json:"hold_id,omitempty"`
	Order      *string `json:"order,omitempty"`
}

type OccupancyTable struct {
	Key        string  `json:"key"`
	ID         int64   `json:"id"`
	CategoryID *int64  `json:"category_id"`
	Capacity   int     `json:"capacity"`
	State      string  `json:"state"`
	HoldID     *int64  `json:"hold_id,omitempty"`
	Order      *string `json:"order,omitempty"`
}

type OccupancyStanding struct {
	Key      string                  `json:"key"`
	ID       int64                   `json:"id"`
	Capacity int                     `json:"capacity"`
	Sold     int                     `json:"sold"`
	Cart     int                     `json:"cart"`
	Holds    []OccupancyStandingHold `json:"holds"`
	Free     int                     `json:"free"`
}

type OccupancyStandingHold struct {
	ID       int64 `json:"id"`
	Quantity int   `json:"quantity"`
}

type EventHold struct {
	ID            int64                `json:"id"`
	Name          *string              `json:"name"`
	Email         *string              `json:"email"`
	Note          *string              `json:"note"`
	Kind          string               `json:"kind"`
	SalesPoint    *SalesPointReference `json:"sales_point"`
	Status        string               `json:"status"`
	Color         string               `json:"color"`
	ExpiresAt     *string              `json:"expires_at"`
	LinkSentAt    *string              `json:"link_sent_at"`
	BuyURL        *string              `json:"buy_url"`
	AttendeeCount int                  `json:"attendee_count"`
	Places        []EventHoldPlace     `json:"places"`
	Tables        []EventHoldTable     `json:"tables"`
	Standing      []EventHoldStanding  `json:"standing"`
	CreatedAt     string               `json:"created_at"`
	ClosedAt      *string              `json:"closed_at"`
}

type EventHoldPlace struct {
	ID    int64  `json:"id"`
	Key   string `json:"key"`
	Label string `json:"label"`
}

type EventHoldTable struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type EventHoldStanding struct {
	ID       int64  `json:"id"`
	Label    string `json:"label"`
	Quantity int    `json:"quantity"`
}

type EventHoldsResponse struct {
	Holds []EventHold `json:"holds"`
}

type v1SeatCategory struct {
	ID           string `json:"id"`
	NumericID    int64  `json:"numeric_id"`
	TicketTypeID string `json:"ticket_type_id"`
	Name         string `json:"name"`
	Color        string `json:"color"`
}

type v1EventPlace struct {
	ID             string `json:"id"`
	NumericID      int64  `json:"numeric_id"`
	PlaceKey       string `json:"place_key"`
	SectionName    string `json:"section_name"`
	RowName        string `json:"row_name"`
	SeatLabel      string `json:"seat_label"`
	Kind           string `json:"kind"`
	SeatCategoryID string `json:"seat_category_id"`
	Capacity       int32  `json:"capacity"`
	SoldCount      int32  `json:"sold_count"`
	Status         string `json:"status"`
	OrderID        string `json:"order_id"`
	HoldID         string `json:"hold_id"`
}

type v1EventCapacityPool struct {
	ID             string   `json:"id"`
	NumericID      int64    `json:"numeric_id"`
	AreaKey        string   `json:"area_key"`
	Label          string   `json:"label"`
	Capacity       int32    `json:"capacity"`
	ClaimedCount   int32    `json:"claimed_count"`
	BlockedCount   int32    `json:"blocked_count"`
	AvailableCount int32    `json:"available_count"`
	TicketTypeIDs  []string `json:"ticket_type_ids"`
}

type v1EventTable struct {
	ID             string `json:"id"`
	NumericID      int64  `json:"numeric_id"`
	TableKey       string `json:"table_key"`
	Label          string `json:"label"`
	Capacity       int32  `json:"capacity"`
	SaleMode       string `json:"sale_mode"`
	SeatCategoryID string `json:"seat_category_id"`
	Status         string `json:"status"`
	OrderID        string `json:"order_id"`
	HoldID         string `json:"hold_id"`
}

type v1EventSeatmap struct {
	Event         v1Event               `json:"event"`
	Categories    []v1SeatCategory      `json:"categories"`
	Places        []v1EventPlace        `json:"places"`
	CapacityPools []v1EventCapacityPool `json:"capacity_pools"`
	Tables        []v1EventTable        `json:"tables"`
}

type v1EventHold struct {
	ID           string `json:"id"`
	NumericID    int64  `json:"numeric_id"`
	AccountID    string `json:"account_id"`
	EventID      string `json:"event_id"`
	Kind         string `json:"kind"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	SalesPointID string `json:"sales_point_id"`
	Token        string `json:"token"`
	Color        string `json:"color"`
	Note         string `json:"note"`
	Status       string `json:"status"`
	ExpiresAt    string `json:"expires_at"`
	CreatedAt    string `json:"created_at"`
}

func mapPlaceState(status string) string {
	switch status {
	case "available":
		return "free"
	case "reserved":
		return "cart"
	default:
		return status
	}
}

func (client *Client) getV1Seatmap(ctx context.Context, accountID, eventID string) (v1EventSeatmap, error) {
	var sm v1EventSeatmap
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/seatmap"), &sm); err != nil {
		return v1EventSeatmap{}, err
	}
	return sm, nil
}

func (client *Client) GetOccupancy(ctx context.Context, slug string) (Occupancy, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Occupancy{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return Occupancy{}, err
	}
	sm, err := client.getV1Seatmap(ctx, accountID, ev.ID)
	if err != nil {
		return Occupancy{}, err
	}
	if len(sm.Places) == 0 && len(sm.Tables) == 0 && len(sm.CapacityPools) == 0 && len(sm.Categories) == 0 {
		return Occupancy{}, &APIError{StatusCode: http.StatusNotFound, Message: "event has no seat map"}
	}

	var rawHolds []v1EventHold
	_ = client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/holds"), &rawHolds)

	catNumByID := map[string]int64{}
	categories := make([]OccupancyCategory, 0, len(sm.Categories))
	for _, c := range sm.Categories {
		catNumByID[c.ID] = c.NumericID
		categories = append(categories, OccupancyCategory{ID: c.NumericID, Name: c.Name, Color: c.Color})
	}
	holdNumByID := map[string]int64{}
	holdPlaceCounts := map[string]int{}
	for _, h := range rawHolds {
		holdNumByID[h.ID] = h.NumericID
	}

	var counts OccupancyCounts
	places := make([]OccupancyPlace, 0, len(sm.Places))
	for _, p := range sm.Places {
		state := mapPlaceState(p.Status)
		switch state {
		case "free":
			counts.Free++
		case "cart":
			counts.Cart++
		case "held":
			counts.Held++
		case "blocked":
			counts.Blocked++
		case "sold":
			counts.Sold++
		}
		var catID, holdID *int64
		if n, ok := catNumByID[p.SeatCategoryID]; ok && n > 0 {
			catID = int64Ptr(n)
		}
		if p.HoldID != "" {
			holdPlaceCounts[p.HoldID]++
			if n, ok := holdNumByID[p.HoldID]; ok && n > 0 {
				holdID = int64Ptr(n)
			}
		}
		places = append(places, OccupancyPlace{
			Key:        p.PlaceKey,
			ID:         p.NumericID,
			CategoryID: catID,
			State:      state,
			HoldID:     holdID,
			Order:      strPtr(p.OrderID),
		})
	}

	tables := make([]OccupancyTable, 0, len(sm.Tables))
	for _, t := range sm.Tables {
		if t.SaleMode != "whole" {
			continue
		}
		state := mapPlaceState(t.Status)
		capN := int(t.Capacity)
		switch state {
		case "free":
			counts.Free += capN
		case "cart":
			counts.Cart += capN
		case "held":
			counts.Held += capN
		case "blocked":
			counts.Blocked += capN
		case "sold":
			counts.Sold += capN
		}
		var catID, holdID *int64
		if n, ok := catNumByID[t.SeatCategoryID]; ok && n > 0 {
			catID = int64Ptr(n)
		}
		if t.HoldID != "" {
			holdPlaceCounts[t.HoldID] += capN
			if n, ok := holdNumByID[t.HoldID]; ok && n > 0 {
				holdID = int64Ptr(n)
			}
		}
		tables = append(tables, OccupancyTable{
			Key:        t.TableKey,
			ID:         t.NumericID,
			CategoryID: catID,
			Capacity:   capN,
			State:      state,
			HoldID:     holdID,
			Order:      strPtr(t.OrderID),
		})
	}

	standing := make([]OccupancyStanding, 0, len(sm.CapacityPools))
	for _, pool := range sm.CapacityPools {
		counts.Free += int(pool.AvailableCount)
		counts.Sold += int(pool.ClaimedCount)
		counts.Blocked += int(pool.BlockedCount)
		standing = append(standing, OccupancyStanding{
			Key:      pool.AreaKey,
			ID:       pool.NumericID,
			Capacity: int(pool.Capacity),
			Sold:     int(pool.ClaimedCount),
			Holds:    []OccupancyStandingHold{},
			Free:     int(pool.AvailableCount),
		})
	}

	holds := make([]OccupancyHold, 0, len(rawHolds))
	for _, h := range rawHolds {
		if h.Status != "open" {
			continue
		}
		holds = append(holds, OccupancyHold{
			ID:         h.NumericID,
			Name:       h.Name,
			Email:      strPtr(h.Email),
			Color:      h.Color,
			Kind:       h.Kind,
			ExpiresAt:  strPtr(h.ExpiresAt),
			PlaceCount: holdPlaceCounts[h.ID],
		})
	}

	return Occupancy{
		Counts:     counts,
		Categories: categories,
		Holds:      holds,
		Orders:     map[string]OccupancyOrder{},
		Places:     places,
		Tables:     tables,
		Standing:   standing,
	}, nil
}

func (client *Client) mapV1EventHold(h v1EventHold, sm *v1EventSeatmap, spRefs map[string]*SalesPointReference) EventHold {
	var places []EventHoldPlace
	var tables []EventHoldTable
	attendeeCount := 0
	if sm != nil {
		for _, p := range sm.Places {
			if p.HoldID == h.ID {
				places = append(places, EventHoldPlace{ID: p.NumericID, Key: p.PlaceKey, Label: p.SeatLabel})
				attendeeCount++
			}
		}
		for _, t := range sm.Tables {
			if t.HoldID == h.ID {
				tables = append(tables, EventHoldTable{ID: t.NumericID, Label: t.Label})
				attendeeCount += int(t.Capacity)
			}
		}
	}
	if places == nil {
		places = []EventHoldPlace{}
	}
	if tables == nil {
		tables = []EventHoldTable{}
	}
	var buyURL *string
	if h.Token != "" && h.Kind == "reservation" && client.baseURL != nil {
		u := strings.TrimRight(client.baseURL.String(), "/") + "/holds/" + url.PathEscape(h.Token)
		buyURL = &u
	}
	return EventHold{
		ID:            h.NumericID,
		Name:          strPtr(h.Name),
		Email:         strPtr(h.Email),
		Note:          strPtr(h.Note),
		Kind:          h.Kind,
		SalesPoint:    spRefs[h.SalesPointID],
		Status:        h.Status,
		Color:         h.Color,
		ExpiresAt:     strPtr(h.ExpiresAt),
		BuyURL:        buyURL,
		AttendeeCount: attendeeCount,
		Places:        places,
		Tables:        tables,
		Standing:      []EventHoldStanding{},
		CreatedAt:     h.CreatedAt,
	}
}

func (client *Client) ListEventHolds(ctx context.Context, slug, status string) (EventHoldsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventHoldsResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return EventHoldsResponse{}, err
	}
	var raw []v1EventHold
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/holds"), &raw); err != nil {
		return EventHoldsResponse{}, err
	}
	sm, _ := client.getV1Seatmap(ctx, accountID, ev.ID)
	spRefs := client.salesPointRefMap(ctx, accountID)
	want := status
	if want == "" {
		want = "open"
	}
	holds := make([]EventHold, 0, len(raw))
	for _, h := range raw {
		if want != "all" && h.Status != want {
			continue
		}
		holds = append(holds, client.mapV1EventHold(h, &sm, spRefs))
	}
	return EventHoldsResponse{Holds: holds}, nil
}

func (client *Client) GetEventHold(ctx context.Context, slug string, id int64) (EventHold, error) {
	resp, err := client.ListEventHolds(ctx, slug, "all")
	if err != nil {
		return EventHold{}, err
	}
	for _, h := range resp.Holds {
		if h.ID == id {
			return h, nil
		}
	}
	return EventHold{}, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("hold %d not found", id)}
}

func (client *Client) CreateEventHold(ctx context.Context, slug string, body map[string]any) (EventHold, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventHold{}, "", err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return EventHold{}, "", err
	}
	sm, err := client.getV1Seatmap(ctx, accountID, ev.ID)
	if err != nil {
		return EventHold{}, "", err
	}

	placeUUIDByNum := map[int64]string{}
	for _, p := range sm.Places {
		placeUUIDByNum[p.NumericID] = p.ID
	}
	tableUUIDByNum := map[int64]string{}
	for _, t := range sm.Tables {
		tableUUIDByNum[t.NumericID] = t.ID
	}
	poolUUIDByNum := map[int64]string{}
	for _, p := range sm.CapacityPools {
		poolUUIDByNum[p.NumericID] = p.ID
	}

	kind := "block"
	var spUUID string
	if rawSP, ok := body["sales_point_id"].(string); ok && strings.TrimSpace(rawSP) != "" {
		kind = "allotment"
		if sp, spErr := client.findV1SalesPoint(ctx, accountID, rawSP); spErr == nil {
			spUUID = sp.ID
		} else {
			spUUID = rawSP
		}
	} else if email, ok := body["email"].(string); ok && strings.TrimSpace(email) != "" {
		kind = "reservation"
	}

	name, _ := body["name"].(string)
	if strings.TrimSpace(name) == "" {
		if email, ok := body["email"].(string); ok && strings.TrimSpace(email) != "" {
			name = email
		} else {
			name = "Hold"
		}
	}

	payload := map[string]any{
		"kind": kind,
		"name": name,
	}
	if email, ok := body["email"].(string); ok && email != "" {
		payload["email"] = email
	}
	if spUUID != "" {
		payload["sales_point_id"] = spUUID
	}
	if note, ok := body["note"].(string); ok && note != "" {
		payload["note"] = note
	}
	if exp, ok := body["expires_at"].(string); ok && exp != "" {
		payload["expires_at"] = exp
	}

	if placeIDs := resolveNumericIDSlice(body["event_place_ids"], placeUUIDByNum); len(placeIDs) > 0 {
		payload["place_ids"] = placeIDs
	}
	if tableIDs := resolveNumericIDSlice(body["event_table_ids"], tableUUIDByNum); len(tableIDs) > 0 {
		payload["table_ids"] = tableIDs
	}
	if poolIDs := resolveNumericIDSlice(body["event_capacity_pool_ids"], poolUUIDByNum); len(poolIDs) > 0 {
		qty, _ := toInt64Attr(body["quantity"])
		if qty <= 0 {
			qty = 1
		}
		blocks := make([]map[string]any, 0, len(poolIDs))
		for _, pid := range poolIDs {
			blocks = append(blocks, map[string]any{"pool_id": pid, "quantity": int32(qty)})
		}
		payload["standing_blocks"] = blocks
	}

	var created v1EventHold
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/holds"), payload, &created)
	if err != nil {
		return EventHold{}, "", err
	}
	smAfter, _ := client.getV1Seatmap(ctx, accountID, ev.ID)
	spRefs := client.salesPointRefMap(ctx, accountID)
	location := v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/holds/"+url.PathEscape(created.ID))
	return client.mapV1EventHold(created, &smAfter, spRefs), location, nil
}

func resolveNumericIDSlice(raw any, lookup map[int64]string) []string {
	var out []string
	switch typed := raw.(type) {
	case []int64:
		for _, n := range typed {
			if u, ok := lookup[n]; ok {
				out = append(out, u)
			}
		}
	case []any:
		for _, item := range typed {
			if n, ok := toInt64Attr(item); ok {
				if u, found := lookup[n]; found {
					out = append(out, u)
				}
			}
		}
	}
	return out
}

func (client *Client) UpdateEventHold(_ context.Context, _ string, _ int64, _ map[string]any) (EventHold, error) {
	return EventHold{}, notMigratedError("events holds update", "Paket 10 — seatmap hold editing")
}

func (client *Client) ReleaseEventHold(ctx context.Context, slug string, id int64) (EventHold, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return EventHold{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return EventHold{}, err
	}
	var raw []v1EventHold
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/holds"), &raw); err != nil {
		return EventHold{}, err
	}
	var target *v1EventHold
	for i := range raw {
		if raw[i].NumericID == id {
			target = &raw[i]
			break
		}
	}
	if target == nil {
		return EventHold{}, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("hold %d not found", id)}
	}
	var released v1EventHold
	_, err = client.post(ctx, v1AccountPath(accountID, "/holds/"+url.PathEscape(target.ID)+"/release"), nil, &released)
	if err != nil {
		return EventHold{}, err
	}
	return client.mapV1EventHold(released, nil, client.salesPointRefMap(ctx, accountID)), nil
}

func (client *Client) AddEventHoldPlaces(_ context.Context, _ string, _ int64, _ map[string]any) (EventHold, error) {
	return EventHold{}, notMigratedError("events holds add-places", "Paket 10 — seatmap hold editing")
}

func (client *Client) RemoveEventHoldPlaces(_ context.Context, _ string, _ int64, _ map[string]any) (EventHold, error) {
	return EventHold{}, notMigratedError("events holds remove-places", "Paket 10 — seatmap hold editing")
}

func (client *Client) SendEventHoldLink(_ context.Context, _ string, _ int64) (EventHold, error) {
	return EventHold{}, notMigratedError("events holds send-link", "Paket 10 — seatmap hold link email")
}

func (client *Client) ReleasePlaces(_ context.Context, _ string, _ map[string]any) error {
	return notMigratedError("events holds release-places", "Paket 10 — bulk place release")
}

func (client *Client) SellPlaces(ctx context.Context, slug string, seatmapSeatIDs []int64, seatCategoryID int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return err
	}
	sm, err := client.getV1Seatmap(ctx, accountID, ev.ID)
	if err != nil {
		return err
	}
	placeUUIDByNum := map[int64]string{}
	for _, p := range sm.Places {
		placeUUIDByNum[p.NumericID] = p.ID
	}
	var catUUID string
	for _, c := range sm.Categories {
		if c.NumericID == seatCategoryID {
			catUUID = c.ID
			break
		}
	}
	if catUUID == "" {
		return &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("seat category %d not found", seatCategoryID)}
	}
	placeUUIDs := make([]string, 0, len(seatmapSeatIDs))
	for _, sid := range seatmapSeatIDs {
		u, ok := placeUUIDByNum[sid]
		if !ok {
			return &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("place %d not found", sid)}
		}
		placeUUIDs = append(placeUUIDs, u)
	}
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/seatmap/places/move"), map[string]any{
		"seat_category_id": catUUID,
		"place_ids":        placeUUIDs,
		"put_on_sale":      true,
	}, nil)
	return err
}
