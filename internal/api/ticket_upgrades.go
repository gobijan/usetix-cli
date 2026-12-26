package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type TicketUpgradeActivation struct {
	Activated   bool    `json:"activated"`
	ActivatedAt *string `json:"activated_at"`
	Fee         *Money  `json:"fee"`
	CreditReady bool    `json:"credit_ready"`
}

type TicketUpgradeTicket struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type TicketUpgradeResults struct {
	Shown           int   `json:"shown"`
	Clicks          int   `json:"clicks"`
	ClickRate       *int  `json:"click_rate"`
	Purchases       int   `json:"purchases"`
	PurchaseRate    *int  `json:"purchase_rate"`
	TicketsUpgraded int   `json:"tickets_upgraded"`
	Revenue         Money `json:"revenue"`
	Fees            Money `json:"fees"`
}

type TicketUpgrade struct {
	ID                int64                `json:"id"`
	FromTicket        TicketUpgradeTicket  `json:"from_ticket"`
	ToTicket          TicketUpgradeTicket  `json:"to_ticket"`
	PriceDifference   Money                `json:"price_difference"`
	Benefit           *string              `json:"benefit"`
	BenefitShown      *string              `json:"benefit_shown"`
	Layout            string               `json:"layout"`
	Active            bool                 `json:"active"`
	OnOffer           bool                 `json:"on_offer"`
	UnavailableReason *string              `json:"unavailable_reason"`
	Results           TicketUpgradeResults `json:"results"`
	CreatedAt         string               `json:"created_at"`
	UpdatedAt         string               `json:"updated_at"`
}

type TicketUpgradeSuggestion struct {
	FromTicket      TicketUpgradeTicket `json:"from_ticket"`
	ToTicket        TicketUpgradeTicket `json:"to_ticket"`
	PriceDifference Money               `json:"price_difference"`
	BenefitShown    *string             `json:"benefit_shown"`
}

type TicketUpgradesResponse struct {
	TicketUpgrades []TicketUpgrade           `json:"ticket_upgrades"`
	Suggestions    []TicketUpgradeSuggestion `json:"suggestions"`
}

type v1ServiceCreditDetails struct {
	Account struct {
		AvailableCents int64 `json:"available_cents"`
	} `json:"account"`
}

type v1TicketUpgrade struct {
	ID               string `json:"id"`
	NumericID        int64  `json:"numeric_id"`
	PublicID         string `json:"public_id"`
	EventID          string `json:"event_id"`
	FromTicketTypeID string `json:"from_ticket_type_id"`
	ToTicketTypeID   string `json:"to_ticket_type_id"`
	Benefit          string `json:"benefit"`
	Layout           string `json:"layout"`
	Active           bool   `json:"active"`
	ShownCount       int64  `json:"shown_count"`
	ClickCount       int64  `json:"click_count"`
	ConvertedCount   int64  `json:"converted_count"`
}

type v1TicketUpgradeTotals struct {
	Shown        int64  `json:"shown"`
	Clicks       int64  `json:"clicks"`
	Purchases    int64  `json:"purchases"`
	Upgraded     int64  `json:"upgraded"`
	RevenueCents int64  `json:"revenue_cents"`
	FeesCents    int64  `json:"fees_cents"`
	ClickRate    *int32 `json:"click_rate"`
	PurchaseRate *int32 `json:"purchase_rate"`
}

type v1TicketUpgradeInsights struct {
	Totals   v1TicketUpgradeTotals `json:"totals"`
	Upgrades []struct {
		Upgrade v1TicketUpgrade       `json:"upgrade"`
		Totals  v1TicketUpgradeTotals `json:"totals"`
	} `json:"upgrades"`
	Suggestions []struct {
		FromTicketTypeID     string `json:"from_ticket_type_id"`
		ToTicketTypeID       string `json:"to_ticket_type_id"`
		FromName             string `json:"from_name"`
		ToName               string `json:"to_name"`
		PriceDifferenceCents int64  `json:"price_difference_cents"`
	} `json:"suggestions"`
}

func (client *Client) buildTicketUpgradeActivation(ctx context.Context, acc v1Account) TicketUpgradeActivation {
	var fee *Money
	creditReady := true
	if acc.TicketUpgradeFeeCents > 0 {
		m := formatCents(acc.TicketUpgradeFeeCents, acc.Currency)
		fee = &m
		creditReady = false
		var credit v1ServiceCreditDetails
		if err := client.get(ctx, v1AccountPath(acc.ID, "/service-credit"), &credit); err == nil {
			creditReady = credit.Account.AvailableCents >= acc.TicketUpgradeFeeCents
		}
	}
	return TicketUpgradeActivation{
		Activated:   acc.TicketUpgradesActivatedAt != "",
		ActivatedAt: strPtr(acc.TicketUpgradesActivatedAt),
		Fee:         fee,
		CreditReady: creditReady,
	}
}

func (client *Client) GetTicketUpgradeActivation(ctx context.Context) (TicketUpgradeActivation, error) {
	acc, err := client.getV1Account(ctx)
	if err != nil {
		return TicketUpgradeActivation{}, err
	}
	return client.buildTicketUpgradeActivation(ctx, acc), nil
}

func (client *Client) ActivateTicketUpgrades(ctx context.Context) (TicketUpgradeActivation, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TicketUpgradeActivation{}, err
	}
	var acc v1Account
	_, err = client.post(ctx, v1AccountPath(accountID, "/ticket-upgrades/activate"), nil, &acc)
	if err != nil {
		return TicketUpgradeActivation{}, err
	}
	return client.buildTicketUpgradeActivation(ctx, acc), nil
}

func (client *Client) DeactivateTicketUpgrades(ctx context.Context) (TicketUpgradeActivation, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TicketUpgradeActivation{}, err
	}
	var acc v1Account
	_, err = client.post(ctx, v1AccountPath(accountID, "/ticket-upgrades/deactivate"), nil, &acc)
	if err != nil {
		return TicketUpgradeActivation{}, err
	}
	return client.buildTicketUpgradeActivation(ctx, acc), nil
}

func mapV1TicketUpgrade(u v1TicketUpgrade, totals *v1TicketUpgradeTotals, ticketsByID map[string]v1TicketType, currency string) TicketUpgrade {
	fromTT := ticketsByID[u.FromTicketTypeID]
	toTT := ticketsByID[u.ToTicketTypeID]
	diff := max(toTT.PriceCents-fromTT.PriceCents, int64(0))
	res := TicketUpgradeResults{
		Shown:           int(u.ShownCount),
		Clicks:          int(u.ClickCount),
		Purchases:       int(u.ConvertedCount),
		TicketsUpgraded: int(u.ConvertedCount),
		Revenue:         formatCents(0, currency),
		Fees:            formatCents(0, currency),
	}
	if totals != nil {
		res.Shown = int(totals.Shown)
		res.Clicks = int(totals.Clicks)
		res.Purchases = int(totals.Purchases)
		res.TicketsUpgraded = int(totals.Upgraded)
		res.Revenue = formatCents(totals.RevenueCents, currency)
		res.Fees = formatCents(totals.FeesCents, currency)
		if totals.ClickRate != nil {
			res.ClickRate = intPtr(int(*totals.ClickRate))
		}
		if totals.PurchaseRate != nil {
			res.PurchaseRate = intPtr(int(*totals.PurchaseRate))
		}
	}
	return TicketUpgrade{
		ID:              u.NumericID,
		FromTicket:      TicketUpgradeTicket{ID: fromTT.NumericID, Title: fromTT.Name},
		ToTicket:        TicketUpgradeTicket{ID: toTT.NumericID, Title: toTT.Name},
		PriceDifference: formatCents(diff, currency),
		Benefit:         strPtr(u.Benefit),
		BenefitShown:    strPtr(u.Benefit),
		Layout:          u.Layout,
		Active:          u.Active,
		OnOffer:         u.Active,
		Results:         res,
	}
}

func (client *Client) eventTicketsMap(ctx context.Context, accountID, eventID string) (map[string]v1TicketType, map[int64]v1TicketType) {
	byID := map[string]v1TicketType{}
	byNum := map[int64]v1TicketType{}
	var tickets []v1TicketType
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/tickets"), &tickets); err == nil {
		for _, t := range tickets {
			byID[t.ID] = t
			byNum[t.NumericID] = t
		}
	}
	return byID, byNum
}

func (client *Client) ListTicketUpgrades(ctx context.Context, slug string) (TicketUpgradesResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TicketUpgradesResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return TicketUpgradesResponse{}, err
	}
	var insights v1TicketUpgradeInsights
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/ticket-upgrades/insights"), &insights); err != nil {
		return TicketUpgradesResponse{}, err
	}
	ticketsByID, _ := client.eventTicketsMap(ctx, accountID, ev.ID)
	cur := ev.Currency
	if cur == "" {
		cur = client.accountCurrency(ctx)
	}
	upgrades := make([]TicketUpgrade, 0, len(insights.Upgrades))
	for _, item := range insights.Upgrades {
		t := item.Totals
		upgrades = append(upgrades, mapV1TicketUpgrade(item.Upgrade, &t, ticketsByID, cur))
	}
	suggestions := make([]TicketUpgradeSuggestion, 0, len(insights.Suggestions))
	for _, s := range insights.Suggestions {
		fromTT := ticketsByID[s.FromTicketTypeID]
		toTT := ticketsByID[s.ToTicketTypeID]
		suggestions = append(suggestions, TicketUpgradeSuggestion{
			FromTicket:      TicketUpgradeTicket{ID: fromTT.NumericID, Title: s.FromName},
			ToTicket:        TicketUpgradeTicket{ID: toTT.NumericID, Title: s.ToName},
			PriceDifference: formatCents(s.PriceDifferenceCents, cur),
		})
	}
	return TicketUpgradesResponse{
		TicketUpgrades: upgrades,
		Suggestions:    suggestions,
	}, nil
}

func (client *Client) CreateTicketUpgrade(ctx context.Context, slug string, attributes map[string]any) (TicketUpgrade, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TicketUpgrade{}, "", err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return TicketUpgrade{}, "", err
	}
	ticketsByID, ticketsByNum := client.eventTicketsMap(ctx, accountID, ev.ID)
	fromNum, _ := toInt64Attr(attributes["from_ticket_id"])
	toNum, _ := toInt64Attr(attributes["to_ticket_id"])
	fromTT, okFrom := ticketsByNum[fromNum]
	toTT, okTo := ticketsByNum[toNum]
	if !okFrom || !okTo {
		return TicketUpgrade{}, "", &APIError{StatusCode: http.StatusNotFound, Message: "ticket type not found on event"}
	}
	payload := map[string]any{
		"from_ticket_type_id": fromTT.ID,
		"to_ticket_type_id":   toTT.ID,
		"active":              true,
	}
	if b, ok := attributes["benefit"].(string); ok {
		payload["benefit"] = b
	}
	if l, ok := attributes["layout"].(string); ok && l != "" {
		payload["layout"] = l
	}
	var created v1TicketUpgrade
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/ticket-upgrades"), payload, &created)
	if err != nil {
		return TicketUpgrade{}, "", err
	}
	location := v1AccountPath(accountID, "/ticket-upgrades/"+url.PathEscape(created.ID))
	return mapV1TicketUpgrade(created, nil, ticketsByID, ev.Currency), location, nil
}

func (client *Client) findV1TicketUpgrade(ctx context.Context, accountID, eventID string, id int64) (v1TicketUpgrade, error) {
	var rows []v1TicketUpgrade
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/ticket-upgrades"), &rows); err != nil {
		return v1TicketUpgrade{}, err
	}
	for _, u := range rows {
		if u.NumericID == id {
			return u, nil
		}
	}
	return v1TicketUpgrade{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("ticket upgrade %d not found", id),
	}
}

func (client *Client) UpdateTicketUpgrade(ctx context.Context, slug string, id int64, attributes map[string]any) (TicketUpgrade, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return TicketUpgrade{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return TicketUpgrade{}, err
	}
	existing, err := client.findV1TicketUpgrade(ctx, accountID, ev.ID, id)
	if err != nil {
		return TicketUpgrade{}, err
	}
	payload := map[string]any{
		"benefit": existing.Benefit,
		"layout":  existing.Layout,
		"active":  existing.Active,
	}
	if b, ok := attributes["benefit"].(string); ok {
		payload["benefit"] = b
	}
	if l, ok := attributes["layout"].(string); ok && l != "" {
		payload["layout"] = l
	}
	if a, ok := attributes["active"].(bool); ok {
		payload["active"] = a
	}
	var updated v1TicketUpgrade
	if err := client.put(ctx, v1AccountPath(accountID, "/ticket-upgrades/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return TicketUpgrade{}, err
	}
	ticketsByID, _ := client.eventTicketsMap(ctx, accountID, ev.ID)
	return mapV1TicketUpgrade(updated, nil, ticketsByID, ev.Currency), nil
}

func (client *Client) PauseTicketUpgrade(ctx context.Context, slug string, id int64) (TicketUpgrade, error) {
	return client.UpdateTicketUpgrade(ctx, slug, id, map[string]any{"active": false})
}

func (client *Client) ResumeTicketUpgrade(ctx context.Context, slug string, id int64) (TicketUpgrade, error) {
	return client.UpdateTicketUpgrade(ctx, slug, id, map[string]any{"active": true})
}

func (client *Client) DeleteTicketUpgrade(ctx context.Context, slug string, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return err
	}
	existing, err := client.findV1TicketUpgrade(ctx, accountID, ev.ID, id)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/ticket-upgrades/"+url.PathEscape(existing.ID)), nil)
}
