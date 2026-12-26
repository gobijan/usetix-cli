package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Webhook struct {
	ID                int64    `json:"id"`
	Name              string   `json:"name"`
	URL               string   `json:"url"`
	Active            bool     `json:"active"`
	Scope             string   `json:"scope"`
	SubscribedActions []string `json:"subscribed_actions"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	SigningSecret     string   `json:"signing_secret,omitempty"`
}

type WebhooksResponse struct {
	Webhooks []Webhook `json:"webhooks"`
}

type WebhookEventsResponse struct {
	Events []json.RawMessage `json:"events"`
}

type WebhookDelivery struct {
	ID             int64           `json:"id"`
	State          string          `json:"state"`
	AttemptsCount  int             `json:"attempts_count"`
	NextAttemptAt  *string         `json:"next_attempt_at"`
	Response       json.RawMessage `json:"response"`
	CreatedAt      string          `json:"created_at"`
	RedeliveryOfID *int64          `json:"redelivery_of_id"`
}

type WebhookDeliveriesResponse struct {
	Deliveries []WebhookDelivery `json:"deliveries"`
	Raw        json.RawMessage   `json:"-"`
}

type v1Webhook struct {
	ID                  string   `json:"id"`
	NumericID           int64    `json:"numeric_id"`
	AccountID           string   `json:"account_id"`
	Name                string   `json:"name"`
	URL                 string   `json:"url"`
	Secret              string   `json:"secret"`
	Scope               string   `json:"scope"`
	Events              []string `json:"events"`
	Active              bool     `json:"active"`
	ConsecutiveFailures int32    `json:"consecutive_failures"`
	FirstFailureAt      string   `json:"first_failure_at"`
	DisabledReason      string   `json:"disabled_reason"`
	CreatedAt           string   `json:"created_at"`
	UpdatedAt           string   `json:"updated_at"`
}

type v1WebhookDelivery struct {
	ID             string `json:"id"`
	NumericID      int64  `json:"numeric_id"`
	AccountID      string `json:"account_id"`
	WebhookID      string `json:"webhook_id"`
	AccountEventID string `json:"account_event_id"`
	Status         string `json:"status"`
	Attempts       int32  `json:"attempts"`
	NextAttemptAt  string `json:"next_attempt_at"`
	LastStatusCode int32  `json:"last_status_code"`
	LastError      string `json:"last_error"`
	DeliveredAt    string `json:"delivered_at"`
	CreatedAt      string `json:"created_at"`
}

func mapV1Webhook(w v1Webhook, includeSecret bool) Webhook {
	scope := w.Scope
	if scope == "" {
		scope = "account"
	}
	actions := w.Events
	if actions == nil {
		actions = []string{}
	}
	out := Webhook{
		ID:                w.NumericID,
		Name:              w.Name,
		URL:               w.URL,
		Active:            w.Active,
		Scope:             scope,
		SubscribedActions: actions,
		CreatedAt:         w.CreatedAt,
		UpdatedAt:         w.UpdatedAt,
	}
	if includeSecret {
		out.SigningSecret = w.Secret
	}
	return out
}

func mapV1WebhookDelivery(d v1WebhookDelivery) WebhookDelivery {
	respObj := map[string]any{}
	if d.LastStatusCode > 0 {
		respObj["status_code"] = d.LastStatusCode
	}
	if d.LastError != "" {
		respObj["error"] = d.LastError
	}
	respRaw, _ := json.Marshal(respObj)
	return WebhookDelivery{
		ID:            d.NumericID,
		State:         d.Status,
		AttemptsCount: int(d.Attempts),
		NextAttemptAt: strPtr(d.NextAttemptAt),
		Response:      respRaw,
		CreatedAt:     d.CreatedAt,
	}
}

func (client *Client) listV1Webhooks(ctx context.Context, accountID string) ([]v1Webhook, error) {
	var rows []v1Webhook
	if err := client.get(ctx, v1AccountPath(accountID, "/webhooks"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (client *Client) resolveWebhookByNumericID(ctx context.Context, accountID string, id int64) (v1Webhook, error) {
	rows, err := client.listV1Webhooks(ctx, accountID)
	if err != nil {
		return v1Webhook{}, err
	}
	for _, w := range rows {
		if w.NumericID == id {
			return w, nil
		}
	}
	return v1Webhook{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("webhook %d not found", id),
	}
}

func (client *Client) ListWebhooks(ctx context.Context) (WebhooksResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return WebhooksResponse{}, err
	}
	rows, err := client.listV1Webhooks(ctx, accountID)
	if err != nil {
		return WebhooksResponse{}, err
	}
	out := make([]Webhook, 0, len(rows))
	for _, w := range rows {
		out = append(out, mapV1Webhook(w, false))
	}
	return WebhooksResponse{Webhooks: out}, nil
}

func (client *Client) GetWebhook(ctx context.Context, id int64) (Webhook, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Webhook{}, err
	}
	w, err := client.resolveWebhookByNumericID(ctx, accountID, id)
	if err != nil {
		return Webhook{}, err
	}
	return mapV1Webhook(w, true), nil
}

func (client *Client) CreateWebhook(ctx context.Context, attributes map[string]any) (Webhook, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Webhook{}, "", err
	}
	payload := map[string]any{
		"name":   attributes["name"],
		"url":    attributes["url"],
		"events": attributes["subscribed_actions"],
	}
	var created v1Webhook
	_, err = client.postWithHeaders(ctx, v1AccountPath(accountID, "/webhooks"), map[string]string{
		"Idempotency-Key": newIdempotencyKey(),
	}, payload, &created)
	if err != nil {
		return Webhook{}, "", err
	}
	location := v1AccountPath(accountID, "/webhooks/"+url.PathEscape(created.ID))
	return mapV1Webhook(created, true), location, nil
}

func (client *Client) UpdateWebhook(ctx context.Context, id int64, attributes map[string]any) (Webhook, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Webhook{}, err
	}
	existing, err := client.resolveWebhookByNumericID(ctx, accountID, id)
	if err != nil {
		return Webhook{}, err
	}
	payload := map[string]any{
		"active": existing.Active,
	}
	if name, ok := attributes["name"].(string); ok {
		payload["name"] = name
	}
	if actions, ok := attributes["subscribed_actions"]; ok {
		payload["events"] = actions
	}
	if active, ok := attributes["active"].(bool); ok {
		payload["active"] = active
	}
	var updated v1Webhook
	if err := client.put(ctx, v1AccountPath(accountID, "/webhooks/"+url.PathEscape(existing.ID)), payload, &updated); err != nil {
		return Webhook{}, err
	}
	return mapV1Webhook(updated, false), nil
}

func (client *Client) ActivateWebhook(ctx context.Context, id int64) (Webhook, error) {
	return client.UpdateWebhook(ctx, id, map[string]any{"active": true})
}

func (client *Client) DeleteWebhook(ctx context.Context, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	existing, err := client.resolveWebhookByNumericID(ctx, accountID, id)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/webhooks/"+url.PathEscape(existing.ID)), nil)
}

func (client *Client) ListWebhookEvents(ctx context.Context, actionName, eventSlug string) (WebhookEventsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return WebhookEventsResponse{}, err
	}
	values := url.Values{"account_id": {accountID}}
	if eventSlug != "" {
		values.Set("event_slug", eventSlug)
	}
	var events []json.RawMessage
	path := "/api/v1/integrations/sample/" + url.PathEscape(actionName) + "?" + values.Encode()
	if err := client.get(ctx, path, &events); err != nil {
		return WebhookEventsResponse{}, err
	}
	if events == nil {
		events = []json.RawMessage{}
	}
	return WebhookEventsResponse{Events: events}, nil
}

func (client *Client) ListWebhookDeliveries(ctx context.Context, id int64) (WebhookDeliveriesResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return WebhookDeliveriesResponse{}, err
	}
	existing, err := client.resolveWebhookByNumericID(ctx, accountID, id)
	if err != nil {
		return WebhookDeliveriesResponse{}, err
	}
	var rows []v1WebhookDelivery
	if err := client.get(ctx, v1AccountPath(accountID, "/webhooks/"+url.PathEscape(existing.ID)+"/deliveries?limit=100"), &rows); err != nil {
		return WebhookDeliveriesResponse{}, err
	}
	deliveries := make([]WebhookDelivery, 0, len(rows))
	for _, d := range rows {
		deliveries = append(deliveries, mapV1WebhookDelivery(d))
	}
	raw, _ := json.Marshal(struct {
		Deliveries []WebhookDelivery `json:"deliveries"`
	}{Deliveries: deliveries})
	return WebhookDeliveriesResponse{
		Deliveries: deliveries,
		Raw:        raw,
	}, nil
}

func (client *Client) RedeliverWebhookDelivery(ctx context.Context, webhookID, deliveryID int64) (json.RawMessage, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return nil, err
	}
	existing, err := client.resolveWebhookByNumericID(ctx, accountID, webhookID)
	if err != nil {
		return nil, err
	}
	var rows []v1WebhookDelivery
	if err := client.get(ctx, v1AccountPath(accountID, "/webhooks/"+url.PathEscape(existing.ID)+"/deliveries?limit=200"), &rows); err != nil {
		return nil, err
	}
	var targetUUID string
	for _, d := range rows {
		if d.NumericID == deliveryID {
			targetUUID = d.ID
			break
		}
	}
	if targetUUID == "" {
		return nil, &APIError{
			StatusCode: http.StatusNotFound,
			Message:    fmt.Sprintf("webhook delivery %d not found", deliveryID),
		}
	}
	var redelivered v1WebhookDelivery
	_, err = client.post(ctx, v1AccountPath(accountID, "/webhooks/"+url.PathEscape(existing.ID)+"/deliveries/"+url.PathEscape(targetUUID)+"/redeliver"), nil, &redelivered)
	if err != nil {
		return nil, err
	}
	out, _ := json.Marshal(mapV1WebhookDelivery(redelivered))
	return out, nil
}
