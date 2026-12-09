package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"strconv"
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

func webhookPath(id int64) string {
	return "/admin/webhooks/" + strconv.FormatInt(id, 10)
}

func (client *Client) ListWebhooks(ctx context.Context) (WebhooksResponse, error) {
	var response WebhooksResponse
	err := client.get(ctx, "/admin/webhooks.json", &response)
	return response, err
}

func (client *Client) GetWebhook(ctx context.Context, id int64) (Webhook, error) {
	var webhook Webhook
	err := client.get(ctx, webhookPath(id)+".json", &webhook)
	return webhook, err
}

func (client *Client) CreateWebhook(ctx context.Context, attributes map[string]any) (Webhook, string, error) {
	var webhook Webhook
	response, err := client.post(ctx, "/admin/webhooks.json", map[string]any{"webhook": attributes}, &webhook)
	return webhook, response.Location, err
}

func (client *Client) UpdateWebhook(ctx context.Context, id int64, attributes map[string]any) (Webhook, error) {
	var webhook Webhook
	err := client.patch(ctx, webhookPath(id)+".json", map[string]any{"webhook": attributes}, &webhook)
	return webhook, err
}

func (client *Client) ActivateWebhook(ctx context.Context, id int64) (Webhook, error) {
	var webhook Webhook
	_, err := client.post(ctx, webhookPath(id)+"/activation.json", nil, &webhook)
	return webhook, err
}

func (client *Client) DeleteWebhook(ctx context.Context, id int64) error {
	return client.delete(ctx, webhookPath(id)+".json", nil)
}

func (client *Client) ListWebhookEvents(ctx context.Context, actionName, eventSlug string) (WebhookEventsResponse, error) {
	values := url.Values{"action_name": []string{actionName}}
	if eventSlug != "" {
		values.Set("event_slug", eventSlug)
	}
	var response WebhookEventsResponse
	err := client.get(ctx, "/admin/webhook_events.json?"+values.Encode(), &response)
	return response, err
}

func (client *Client) ListWebhookDeliveries(ctx context.Context, id int64) (WebhookDeliveriesResponse, error) {
	var raw json.RawMessage
	if err := client.get(ctx, webhookPath(id)+"/deliveries.json", &raw); err != nil {
		return WebhookDeliveriesResponse{}, err
	}
	result := WebhookDeliveriesResponse{Raw: raw}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &result.Deliveries); err != nil {
			return WebhookDeliveriesResponse{}, err
		}
		return result, nil
	}
	var wrapped struct {
		Deliveries []WebhookDelivery `json:"deliveries"`
	}
	if err := json.Unmarshal(trimmed, &wrapped); err != nil {
		return WebhookDeliveriesResponse{}, err
	}
	result.Deliveries = wrapped.Deliveries
	return result, nil
}

func (client *Client) RedeliverWebhookDelivery(ctx context.Context, webhookID, deliveryID int64) (json.RawMessage, error) {
	path := webhookPath(webhookID) + "/deliveries/" + strconv.FormatInt(deliveryID, 10) + "/redelivery.json"
	var delivery json.RawMessage
	_, err := client.post(ctx, path, nil, &delivery)
	return delivery, err
}
