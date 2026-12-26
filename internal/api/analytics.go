package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type AnalyticsPublicationPeriod struct {
	Preset  string `json:"preset"`
	StartOn string `json:"start_on"`
	EndOn   string `json:"end_on"`
}

type AnalyticsPublicationEvent struct {
	Title string `json:"title"`
	Slug  string `json:"slug"`
}

type AnalyticsPublication struct {
	ID        int64                      `json:"id"`
	Period    AnalyticsPublicationPeriod `json:"period"`
	Event     *AnalyticsPublicationEvent `json:"event"`
	Branded   bool                       `json:"branded"`
	ExpiresAt string                     `json:"expires_at"`
	CreatedAt string                     `json:"created_at"`
	PublicURL string                     `json:"public_url"`
	PDFURL    string                     `json:"pdf_url"`
}

type AnalyticsPublicationsResponse struct {
	AnalyticsPublications []AnalyticsPublication `json:"analytics_publications"`
}

type CreateAnalyticsPublicationInput struct {
	Period        string `json:"period"`
	StartOn       string `json:"start_on,omitempty"`
	EndOn         string `json:"end_on,omitempty"`
	EventSlug     string `json:"event_slug,omitempty"`
	ExpiresInDays int    `json:"expires_in_days"`
	Branded       bool   `json:"branded"`
}

type v1AnalyticsPublication struct {
	ID            string `json:"id"`
	NumericID     int64  `json:"numeric_id"`
	AccountID     string `json:"account_id"`
	EventID       string `json:"event_id"`
	CreatorUserID string `json:"creator_user_id"`
	Token         string `json:"token"`
	Period        string `json:"period"`
	StartOn       string `json:"start_on"`
	EndOn         string `json:"end_on"`
	ExpiresAt     string `json:"expires_at"`
	Branded       bool   `json:"branded"`
	ReportURL     string `json:"report_url"`
	PDFURL        string `json:"pdf_url"`
	CreatedAt     string `json:"created_at"`
}

func mapV1AnalyticsPublication(p v1AnalyticsPublication, events map[string]v1Event) AnalyticsPublication {
	var evRef *AnalyticsPublicationEvent
	if p.EventID != "" {
		if ev, ok := events[p.EventID]; ok {
			evRef = &AnalyticsPublicationEvent{Title: ev.Title, Slug: ev.Slug}
		}
	}
	return AnalyticsPublication{
		ID: p.NumericID,
		Period: AnalyticsPublicationPeriod{
			Preset:  p.Period,
			StartOn: p.StartOn,
			EndOn:   p.EndOn,
		},
		Event:     evRef,
		Branded:   p.Branded,
		ExpiresAt: p.ExpiresAt,
		CreatedAt: p.CreatedAt,
		PublicURL: p.ReportURL,
		PDFURL:    p.PDFURL,
	}
}

func (client *Client) ListAnalyticsPublications(ctx context.Context) (AnalyticsPublicationsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return AnalyticsPublicationsResponse{}, err
	}
	var rows []v1AnalyticsPublication
	if err := client.get(ctx, v1AccountPath(accountID, "/analytics/publications"), &rows); err != nil {
		return AnalyticsPublicationsResponse{}, err
	}
	eventsByID := map[string]v1Event{}
	if events, eErr := client.listV1Events(ctx, accountID, true); eErr == nil {
		for _, ev := range events {
			eventsByID[ev.ID] = ev
		}
	}
	out := make([]AnalyticsPublication, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapV1AnalyticsPublication(row, eventsByID))
	}
	return AnalyticsPublicationsResponse{AnalyticsPublications: out}, nil
}

func (client *Client) CreateAnalyticsPublication(ctx context.Context, input CreateAnalyticsPublicationInput) (AnalyticsPublication, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return AnalyticsPublication{}, "", err
	}
	payload := map[string]any{
		"period":          input.Period,
		"expires_in_days": input.ExpiresInDays,
		"branded":         input.Branded,
	}
	if input.StartOn != "" {
		payload["start_on"] = input.StartOn
	}
	if input.EndOn != "" {
		payload["end_on"] = input.EndOn
	}
	if input.EventSlug != "" {
		payload["event_ref"] = input.EventSlug
	}
	var created v1AnalyticsPublication
	_, err = client.post(ctx, v1AccountPath(accountID, "/analytics/publications"), payload, &created)
	if err != nil {
		return AnalyticsPublication{}, "", err
	}
	eventsByID := map[string]v1Event{}
	if created.EventID != "" {
		if events, eErr := client.listV1Events(ctx, accountID, true); eErr == nil {
			for _, ev := range events {
				eventsByID[ev.ID] = ev
			}
		}
	}
	location := v1AccountPath(accountID, "/analytics/publications/"+url.PathEscape(created.ID))
	return mapV1AnalyticsPublication(created, eventsByID), location, nil
}

func (client *Client) RevokeAnalyticsPublication(ctx context.Context, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	var rows []v1AnalyticsPublication
	if err := client.get(ctx, v1AccountPath(accountID, "/analytics/publications"), &rows); err != nil {
		return err
	}
	for _, row := range rows {
		if row.NumericID == id {
			return client.delete(ctx, v1AccountPath(accountID, "/analytics/publications/"+url.PathEscape(row.ID)), nil)
		}
	}
	return &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("analytics publication %d not found", id),
	}
}
