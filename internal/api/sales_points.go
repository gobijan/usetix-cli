package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
)

// SalesPointReference names the sales point an allotment, an order, a
// membership or an invitation belongs to.
type SalesPointReference struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// SalesPoint is a business that sells the account's tickets at its own
// counter. ID is its public ID.
type SalesPoint struct {
	ID                 string                  `json:"id"`
	Name               string                  `json:"name"`
	ContactName        *string                 `json:"contact_name"`
	Email              *string                 `json:"email"`
	Phone              *string                 `json:"phone"`
	Note               *string                 `json:"note"`
	AllEvents          bool                    `json:"all_events"`
	EventIDs           []int64                 `json:"event_ids"`
	SellsOpenInventory bool                    `json:"sells_open_inventory"`
	ArchivedAt         *string                 `json:"archived_at"`
	OpenSince          string                  `json:"open_since"`
	OpenSales          SalesPointSales         `json:"open_sales"`
	Settlements        *[]SalesPointSettlement `json:"settlements,omitempty"`
}

// SalesPointSales is the open period: Owed is Sales less Refunded, and
// UsetixFees is what these sales took from the account's Usetix Credit.
type SalesPointSales struct {
	OrderCount  int   `json:"order_count"`
	TicketCount int   `json:"ticket_count"`
	Sales       Money `json:"sales"`
	Refunded    Money `json:"refunded"`
	Owed        Money `json:"owed"`
	UsetixFees  Money `json:"usetix_fees"`
}

type SalesPointsResponse struct {
	SalesPoints []SalesPoint `json:"sales_points"`
}

// SalesPointSettlement keeps a sales point's figures for a period as they
// were when it was settled.
type SalesPointSettlement struct {
	ID          int64   `json:"id"`
	PeriodStart string  `json:"period_start"`
	PeriodEnd   string  `json:"period_end"`
	OrderCount  int     `json:"order_count"`
	TicketCount int     `json:"ticket_count"`
	Sales       Money   `json:"sales"`
	Refunded    Money   `json:"refunded"`
	Net         Money   `json:"net"`
	Note        *string `json:"note"`
	CreatedAt   string  `json:"created_at"`
}

// SalesPointSettlements is what "sales-points settlements" prints: the
// settlements of one sales point, newest first.
type SalesPointSettlements struct {
	Settlements []SalesPointSettlement `json:"settlements"`
}

type v1SalesPointStatement struct {
	SalesPointID    string `json:"sales_point_id"`
	PeriodStart     string `json:"period_start"`
	PeriodEnd       string `json:"period_end"`
	OrderCount      int32  `json:"order_count"`
	TicketCount     int32  `json:"ticket_count"`
	GrossCents      int64  `json:"gross_cents"`
	RefundedCents   int64  `json:"refunded_cents"`
	CommissionCents int64  `json:"commission_cents"`
	NetPayoutCents  int64  `json:"net_payout_cents"`
	UsetixFeeCents  int64  `json:"usetix_fee_cents"`
}

type v1SalesPoint struct {
	ID                 string                 `json:"id"`
	PublicID           string                 `json:"public_id"`
	AccountID          string                 `json:"account_id"`
	Name               string                 `json:"name"`
	CommissionBPS      int32                  `json:"commission_bps"`
	Active             bool                   `json:"active"`
	SellsOpenInventory bool                   `json:"sells_open_inventory"`
	ContactName        string                 `json:"contact_name"`
	Email              string                 `json:"email"`
	Phone              string                 `json:"phone"`
	Note               string                 `json:"note"`
	AllEvents          bool                   `json:"all_events"`
	EventIDs           []string               `json:"event_ids"`
	OpenStatement      *v1SalesPointStatement `json:"open_statement"`
	CreatedAt          string                 `json:"created_at"`
	UpdatedAt          string                 `json:"updated_at"`
}

type v1SalesPointSettlement struct {
	ID              string `json:"id"`
	NumericID       int64  `json:"numeric_id"`
	AccountID       string `json:"account_id"`
	SalesPointID    string `json:"sales_point_id"`
	PeriodStart     string `json:"period_start"`
	PeriodEnd       string `json:"period_end"`
	OrderCount      int32  `json:"order_count"`
	TicketCount     int32  `json:"ticket_count"`
	GrossCents      int64  `json:"gross_cents"`
	RefundedCents   int64  `json:"refunded_cents"`
	CommissionCents int64  `json:"commission_cents"`
	NetPayoutCents  int64  `json:"net_payout_cents"`
	UsetixFeeCents  int64  `json:"usetix_fee_cents"`
	Note            string `json:"note"`
	Status          string `json:"status"`
	ReversedAt      string `json:"reversed_at"`
	CreatedAt       string `json:"created_at"`
}

func (client *Client) listV1SalesPoints(ctx context.Context, accountID string) ([]v1SalesPoint, error) {
	var rows []v1SalesPoint
	if err := client.get(ctx, v1AccountPath(accountID, "/sales-points"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (client *Client) findV1SalesPoint(ctx context.Context, accountID, id string) (v1SalesPoint, error) {
	rows, err := client.listV1SalesPoints(ctx, accountID)
	if err != nil {
		return v1SalesPoint{}, err
	}
	for _, sp := range rows {
		if sp.PublicID == id || sp.ID == id {
			return sp, nil
		}
	}
	return v1SalesPoint{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("sales point %q not found", id),
	}
}

func mapV1SalesPointSettlement(s v1SalesPointSettlement, currency string) SalesPointSettlement {
	return SalesPointSettlement{
		ID:          s.NumericID,
		PeriodStart: s.PeriodStart,
		PeriodEnd:   s.PeriodEnd,
		OrderCount:  int(s.OrderCount),
		TicketCount: int(s.TicketCount),
		Sales:       formatCents(s.GrossCents, currency),
		Refunded:    formatCents(s.RefundedCents, currency),
		Net:         formatCents(s.NetPayoutCents, currency),
		Note:        strPtr(s.Note),
		CreatedAt:   s.CreatedAt,
	}
}

func mapV1SalesPoint(sp v1SalesPoint, eventNumByUUID map[string]int64, currency string, settlements *[]SalesPointSettlement) SalesPoint {
	id := sp.PublicID
	if id == "" {
		id = sp.ID
	}
	evIDs := make([]int64, 0, len(sp.EventIDs))
	for _, u := range sp.EventIDs {
		if n, ok := eventNumByUUID[u]; ok && n > 0 {
			evIDs = append(evIDs, n)
		}
	}
	var archivedAt *string
	if !sp.Active {
		archivedAt = strPtr(sp.UpdatedAt)
	}
	openSince := sp.CreatedAt
	if settlements != nil && len(*settlements) > 0 {
		openSince = (*settlements)[0].PeriodEnd
	}
	zero := formatCents(0, currency)
	openSales := SalesPointSales{
		Sales:      zero,
		Refunded:   zero,
		Owed:       zero,
		UsetixFees: zero,
	}
	if sp.OpenStatement != nil {
		if sp.OpenStatement.PeriodStart != "" {
			openSince = sp.OpenStatement.PeriodStart
		}
		openSales = SalesPointSales{
			OrderCount:  int(sp.OpenStatement.OrderCount),
			TicketCount: int(sp.OpenStatement.TicketCount),
			Sales:       formatCents(sp.OpenStatement.GrossCents, currency),
			Refunded:    formatCents(sp.OpenStatement.RefundedCents, currency),
			Owed:        formatCents(sp.OpenStatement.GrossCents-sp.OpenStatement.RefundedCents, currency),
			UsetixFees:  formatCents(sp.OpenStatement.UsetixFeeCents, currency),
		}
	}
	return SalesPoint{
		ID:                 id,
		Name:               sp.Name,
		ContactName:        strPtr(sp.ContactName),
		Email:              strPtr(sp.Email),
		Phone:              strPtr(sp.Phone),
		Note:               strPtr(sp.Note),
		AllEvents:          sp.AllEvents,
		EventIDs:           evIDs,
		SellsOpenInventory: sp.SellsOpenInventory,
		ArchivedAt:         archivedAt,
		OpenSince:          openSince,
		OpenSales:          openSales,
		Settlements:        settlements,
	}
}

func (client *Client) eventNumericIDMap(ctx context.Context, accountID string) map[string]int64 {
	out := map[string]int64{}
	if events, err := client.listV1Events(ctx, accountID, true); err == nil {
		for _, ev := range events {
			out[ev.ID] = ev.NumericID
		}
	}
	return out
}

func (client *Client) ListSalesPoints(ctx context.Context) (SalesPointsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return SalesPointsResponse{}, err
	}
	rows, err := client.listV1SalesPoints(ctx, accountID)
	if err != nil {
		return SalesPointsResponse{}, err
	}
	evMap := client.eventNumericIDMap(ctx, accountID)
	cur := client.accountCurrency(ctx)
	out := make([]SalesPoint, 0, len(rows))
	for _, sp := range rows {
		if !sp.Active {
			continue
		}
		out = append(out, mapV1SalesPoint(sp, evMap, cur, nil))
	}
	return SalesPointsResponse{SalesPoints: out}, nil
}

func (client *Client) GetSalesPoint(ctx context.Context, id string) (SalesPoint, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return SalesPoint{}, err
	}
	sp, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return SalesPoint{}, err
	}
	var rawSettlements []v1SalesPointSettlement
	_ = client.get(ctx, v1AccountPath(accountID, "/sales-points/"+url.PathEscape(sp.ID)+"/settlements"), &rawSettlements)

	cur := client.accountCurrency(ctx)
	settlements := make([]SalesPointSettlement, 0, len(rawSettlements))
	for _, s := range rawSettlements {
		if s.ReversedAt != "" || s.Status == "reversed" {
			continue
		}
		settlements = append(settlements, mapV1SalesPointSettlement(s, cur))
	}
	sort.Slice(settlements, func(i, j int) bool { return settlements[i].CreatedAt > settlements[j].CreatedAt })
	if len(settlements) > 24 {
		settlements = settlements[:24]
	}
	return mapV1SalesPoint(sp, client.eventNumericIDMap(ctx, accountID), cur, &settlements), nil
}

func (client *Client) buildSalesPointPayload(ctx context.Context, accountID string, attributes map[string]any, existing *v1SalesPoint) (map[string]any, error) {
	payload := map[string]any{
		"commission_bps":       int32(0),
		"active":               true,
		"sells_open_inventory": true,
		"all_events":           true,
	}
	if existing != nil {
		payload["name"] = existing.Name
		payload["commission_bps"] = existing.CommissionBPS
		payload["active"] = existing.Active
		payload["sells_open_inventory"] = existing.SellsOpenInventory
		payload["contact_name"] = existing.ContactName
		payload["email"] = existing.Email
		payload["phone"] = existing.Phone
		payload["note"] = existing.Note
		payload["all_events"] = existing.AllEvents
		payload["event_ids"] = existing.EventIDs
	}

	for _, key := range []string{"name", "contact_name", "email", "phone", "note"} {
		if v, ok := attributes[key].(string); ok {
			payload[key] = v
		}
	}
	if v, ok := attributes["sells_open_inventory"].(bool); ok {
		payload["sells_open_inventory"] = v
	}
	if v, ok := attributes["all_events"].(bool); ok {
		payload["all_events"] = v
		if v {
			payload["event_ids"] = []string{}
		}
	}
	if v, ok := attributes["active"].(bool); ok {
		payload["active"] = v
	}
	if rawIDs, present := attributes["event_ids"]; present {
		events, err := client.listV1Events(ctx, accountID, true)
		if err != nil {
			return nil, err
		}
		uuidByNum := map[int64]string{}
		for _, ev := range events {
			uuidByNum[ev.NumericID] = ev.ID
		}
		var uuids []string
		switch typed := rawIDs.(type) {
		case []int64:
			for _, n := range typed {
				u, ok := uuidByNum[n]
				if !ok {
					return nil, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("event %d not found", n)}
				}
				uuids = append(uuids, u)
			}
		case []any:
			for _, item := range typed {
				if n, ok := toInt64Attr(item); ok {
					u, found := uuidByNum[n]
					if !found {
						return nil, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("event %d not found", n)}
					}
					uuids = append(uuids, u)
				}
			}
		}
		payload["event_ids"] = uuids
	}
	return payload, nil
}

func (client *Client) CreateSalesPoint(ctx context.Context, attributes map[string]any) (SalesPoint, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return SalesPoint{}, "", err
	}
	payload, err := client.buildSalesPointPayload(ctx, accountID, attributes, nil)
	if err != nil {
		return SalesPoint{}, "", err
	}
	var created v1SalesPoint
	_, err = client.post(ctx, v1AccountPath(accountID, "/sales-points"), payload, &created)
	if err != nil {
		return SalesPoint{}, "", err
	}
	sp := mapV1SalesPoint(created, client.eventNumericIDMap(ctx, accountID), client.accountCurrency(ctx), nil)
	location := v1AccountPath(accountID, "/sales-points/"+url.PathEscape(sp.ID))
	return sp, location, nil
}

func (client *Client) UpdateSalesPoint(ctx context.Context, id string, attributes map[string]any) (SalesPoint, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return SalesPoint{}, err
	}
	existing, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return SalesPoint{}, err
	}
	payload, err := client.buildSalesPointPayload(ctx, accountID, attributes, &existing)
	if err != nil {
		return SalesPoint{}, err
	}
	var updated v1SalesPoint
	if err := client.put(ctx, v1AccountPath(accountID, "/sales-points/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return SalesPoint{}, err
	}
	return mapV1SalesPoint(updated, client.eventNumericIDMap(ctx, accountID), client.accountCurrency(ctx), nil), nil
}

func (client *Client) ArchiveSalesPoint(ctx context.Context, id string) (SalesPoint, error) {
	return client.UpdateSalesPoint(ctx, id, map[string]any{"active": false})
}

func (client *Client) InviteSalesPointSeller(ctx context.Context, id, email string) (Invitation, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Invitation{}, err
	}
	sp, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return Invitation{}, err
	}
	var created v1CreatedInvitation
	_, err = client.post(ctx, v1AccountPath(accountID, "/invitations"), map[string]any{
		"email":          email,
		"role":           "sales_point",
		"sales_point_id": sp.ID,
	}, &created)
	if err != nil {
		return Invitation{}, err
	}
	pubID := sp.PublicID
	if pubID == "" {
		pubID = sp.ID
	}
	return mapV1Invitation(created.Invitation, nil, &SalesPointReference{ID: pubID, Name: sp.Name}), nil
}

func (client *Client) SettleSalesPoint(ctx context.Context, id, note string) (SalesPointSettlement, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return SalesPointSettlement{}, err
	}
	sp, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return SalesPointSettlement{}, err
	}
	payload := map[string]any{}
	if note != "" {
		payload["note"] = note
	}
	var settled v1SalesPointSettlement
	_, err = client.post(ctx, v1AccountPath(accountID, "/sales-points/"+url.PathEscape(sp.ID)+"/settlements"), payload, &settled)
	if err != nil {
		return SalesPointSettlement{}, err
	}
	return mapV1SalesPointSettlement(settled, client.accountCurrency(ctx)), nil
}

func (client *Client) RemoveSalesPointSettlement(ctx context.Context, id string, settlementID int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	sp, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return err
	}
	var existing []v1SalesPointSettlement
	if err := client.get(ctx, v1AccountPath(accountID, "/sales-points/"+url.PathEscape(sp.ID)+"/settlements"), &existing); err != nil {
		return err
	}
	for _, s := range existing {
		if s.NumericID == settlementID {
			_, err := client.post(ctx, v1AccountPath(accountID, "/sales-point-settlements/"+url.PathEscape(s.ID)+"/reverse"), nil, nil)
			return err
		}
	}
	return &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("settlement %d not found", settlementID),
	}
}

func (client *Client) ExportSalesPointSales(ctx context.Context, id string, open func() (io.Writer, error)) (APIResponse, int64, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return APIResponse{}, 0, err
	}
	sp, err := client.findV1SalesPoint(ctx, accountID, id)
	if err != nil {
		return APIResponse{}, 0, err
	}
	return client.Export(ctx, v1AccountPath(accountID, "/sales-points/"+url.PathEscape(sp.ID)+"/sales.csv"), "text/csv", open)
}
