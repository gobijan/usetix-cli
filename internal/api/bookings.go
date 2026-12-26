package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// CreateBooking books tickets straight away: free as a guest-list party, or
// as paid outside Usetix, whose Usetix fee comes from Usetix Credit. The body
// carries the selection at the top level and the payment under "booking".
func (client *Client) CreateBooking(ctx context.Context, slug string, body map[string]any) (OrderDetail, string, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return OrderDetail{}, "", err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return OrderDetail{}, "", err
	}

	bookingMap, _ := body["booking"].(map[string]any)
	paymentMethod, _ := bookingMap["payment_method"].(string)
	paymentReference, _ := bookingMap["payment_reference"].(string)
	customerName, _ := bookingMap["customer_name"].(string)
	customerEmail, _ := bookingMap["customer_email"].(string)

	var tickets []v1TicketType
	if err := client.get(ctx, v1AccountPath(info.ID, "/events/"+url.PathEscape(ev.ID)+"/tickets"), &tickets); err != nil {
		return OrderDetail{}, "", err
	}
	ticketByNum := make(map[int64]v1TicketType, len(tickets))
	for _, tt := range tickets {
		ticketByNum[tt.NumericID] = tt
	}

	placeIDs := toInt64SliceAttr(body["event_place_ids"])
	tableIDs := toInt64SliceAttr(body["event_table_ids"])
	poolIDs := toInt64SliceAttr(body["event_capacity_pool_ids"])
	ticketQtyMap := toIDInt64Map(body["tickets"])
	categoryTickets := toIDInt64Map(body["category_tickets"])
	standingTicketNum, _ := toInt64Attr(body["standing_ticket_id"])
	standingQtyNum, _ := toInt64Attr(body["quantity"])

	var seatmap v1EventSeatmap
	if len(placeIDs) > 0 || len(tableIDs) > 0 || len(poolIDs) > 0 {
		if err := client.get(ctx, v1AccountPath(info.ID, "/events/"+url.PathEscape(ev.ID)+"/seatmap"), &seatmap); err != nil {
			return OrderDetail{}, "", err
		}
	}

	resolveTicket := func(num int64) (v1TicketType, error) {
		tt, ok := ticketByNum[num]
		if !ok {
			return v1TicketType{}, &APIError{
				StatusCode: http.StatusNotFound,
				Message:    fmt.Sprintf("ticket %d not found on event %q", num, slug),
			}
		}
		return tt, nil
	}

	catNumByID := make(map[string]int64, len(seatmap.Categories))
	catTicketByID := make(map[string]string, len(seatmap.Categories))
	for _, cat := range seatmap.Categories {
		catNumByID[cat.ID] = cat.NumericID
		catTicketByID[cat.ID] = cat.TicketTypeID
	}
	placeByNum := make(map[int64]v1EventPlace, len(seatmap.Places))
	for _, p := range seatmap.Places {
		placeByNum[p.NumericID] = p
	}
	tableByNum := make(map[int64]v1EventTable, len(seatmap.Tables))
	for _, t := range seatmap.Tables {
		tableByNum[t.NumericID] = t
	}
	poolByNum := make(map[int64]v1EventCapacityPool, len(seatmap.CapacityPools))
	for _, pool := range seatmap.CapacityPools {
		poolByNum[pool.NumericID] = pool
	}

	resolveCategoryTicket := func(seatCatID string) (string, error) {
		if num := catNumByID[seatCatID]; num > 0 {
			if targetTTNum, ok := categoryTickets[strconv.FormatInt(num, 10)]; ok {
				tt, err := resolveTicket(targetTTNum)
				if err != nil {
					return "", err
				}
				return tt.ID, nil
			}
		}
		if def := catTicketByID[seatCatID]; def != "" {
			return def, nil
		}
		return "", &APIError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "missing --category mapping for selected place",
		}
	}

	if paymentMethod == "complimentary" {
		if len(poolIDs) > 0 {
			return OrderDetail{}, "", notMigratedError("complimentary standing-area booking", "Paket 10 — guest-list standing areas")
		}
		var ticketTypeID string
		var partySize int32
		var resolvedPlaceIDs []string
		if len(placeIDs) > 0 {
			for _, num := range placeIDs {
				p, ok := placeByNum[num]
				if !ok {
					return OrderDetail{}, "", &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("place %d not found", num)}
				}
				ttID, err := resolveCategoryTicket(p.SeatCategoryID)
				if err != nil {
					return OrderDetail{}, "", err
				}
				if ticketTypeID == "" {
					ticketTypeID = ttID
				}
				resolvedPlaceIDs = append(resolvedPlaceIDs, p.ID)
			}
			partySize = int32(len(resolvedPlaceIDs))
		} else {
			for k, qty := range ticketQtyMap {
				num, _ := strconv.ParseInt(k, 10, 64)
				tt, err := resolveTicket(num)
				if err != nil {
					return OrderDetail{}, "", err
				}
				ticketTypeID = tt.ID
				partySize = int32(qty)
				break
			}
		}
		if ticketTypeID == "" || partySize < 1 {
			return OrderDetail{}, "", &APIError{StatusCode: http.StatusUnprocessableEntity, Message: "ticket selection is required"}
		}
		payload := map[string]any{
			"ticket_type_id": ticketTypeID,
			"name":           customerName,
			"delivery_email": customerEmail,
			"party_size":     partySize,
		}
		if len(resolvedPlaceIDs) > 0 {
			payload["place_ids"] = resolvedPlaceIDs
		}
		var party struct {
			OrderID  string `json:"order_id"`
			PublicID string `json:"public_id"`
		}
		headers := map[string]string{"Idempotency-Key": newIdempotencyKey()}
		if _, err := client.postWithHeaders(ctx, v1AccountPath(info.ID, "/events/"+url.PathEscape(ev.ID)+"/guest-parties"), headers, payload, &party); err != nil {
			return OrderDetail{}, "", err
		}
		ref := party.OrderID
		if ref == "" {
			ref = party.PublicID
		}
		detail, err := client.GetOrder(ctx, ref)
		return detail, "", err
	}

	lineCounts := map[string]int32{}
	lineOrder := []string{}
	addLine := func(ttID string, qty int32) {
		if _, exists := lineCounts[ttID]; !exists {
			lineOrder = append(lineOrder, ttID)
		}
		lineCounts[ttID] += qty
	}

	for k, qty := range ticketQtyMap {
		num, _ := strconv.ParseInt(k, 10, 64)
		tt, err := resolveTicket(num)
		if err != nil {
			return OrderDetail{}, "", err
		}
		addLine(tt.ID, int32(qty))
	}

	var resolvedPlaceIDs []string
	for _, num := range placeIDs {
		p, ok := placeByNum[num]
		if !ok {
			return OrderDetail{}, "", &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("place %d not found", num)}
		}
		ttID, err := resolveCategoryTicket(p.SeatCategoryID)
		if err != nil {
			return OrderDetail{}, "", err
		}
		resolvedPlaceIDs = append(resolvedPlaceIDs, p.ID)
		addLine(ttID, 1)
	}

	var resolvedTableIDs []string
	for _, num := range tableIDs {
		tbl, ok := tableByNum[num]
		if !ok {
			return OrderDetail{}, "", &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("table %d not found", num)}
		}
		ttID, err := resolveCategoryTicket(tbl.SeatCategoryID)
		if err != nil {
			return OrderDetail{}, "", err
		}
		resolvedTableIDs = append(resolvedTableIDs, tbl.ID)
		qty := tbl.Capacity
		if qty < 1 {
			qty = 1
		}
		addLine(ttID, qty)
	}

	var standingClaims []map[string]any
	if len(poolIDs) > 0 {
		tt, err := resolveTicket(standingTicketNum)
		if err != nil {
			return OrderDetail{}, "", err
		}
		qty := int32(standingQtyNum)
		if qty < 1 {
			qty = 1
		}
		for _, num := range poolIDs {
			pool, ok := poolByNum[num]
			if !ok {
				return OrderDetail{}, "", &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("standing area %d not found", num)}
			}
			standingClaims = append(standingClaims, map[string]any{
				"pool_id":        pool.ID,
				"ticket_type_id": tt.ID,
				"quantity":       qty,
			})
			addLine(tt.ID, qty)
		}
	}

	lines := make([]map[string]any, 0, len(lineOrder))
	for _, ttID := range lineOrder {
		lines = append(lines, map[string]any{
			"ticket_type_id": ttID,
			"quantity":       lineCounts[ttID],
		})
	}
	payload := map[string]any{
		"outside_payment_method": strings.TrimSpace(paymentMethod),
		"payment_reference":      paymentReference,
		"buyer_name":             customerName,
		"buyer_email":            customerEmail,
		"lines":                  lines,
	}
	if len(resolvedPlaceIDs) > 0 {
		payload["place_ids"] = resolvedPlaceIDs
	}
	if len(resolvedTableIDs) > 0 {
		payload["table_ids"] = resolvedTableIDs
	}
	if len(standingClaims) > 0 {
		payload["standing_claims"] = standingClaims
	}

	var details v1OrderDetails
	headers := map[string]string{"Idempotency-Key": newIdempotencyKey()}
	if _, err := client.postWithHeaders(ctx, v1AccountPath(info.ID, "/box-office/orders"), headers, payload, &details); err != nil {
		return OrderDetail{}, "", err
	}
	return mapV1OrderDetails(details, client.shopBaseURL(info.Slug), map[string]v1Event{ev.ID: ev}, nil), "", nil
}

func toInt64SliceAttr(v any) []int64 {
	switch val := v.(type) {
	case []int64:
		return val
	case []any:
		out := make([]int64, 0, len(val))
		for _, item := range val {
			if n, ok := toInt64Attr(item); ok {
				out = append(out, n)
			}
		}
		return out
	default:
		return nil
	}
}

func toIDInt64Map(v any) map[string]int64 {
	switch val := v.(type) {
	case map[string]int64:
		return val
	case map[string]any:
		out := make(map[string]int64, len(val))
		for k, item := range val {
			if n, ok := toInt64Attr(item); ok {
				out[k] = n
			}
		}
		return out
	default:
		return nil
	}
}
