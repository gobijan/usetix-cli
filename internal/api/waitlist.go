package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type WaitlistEventRef struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

type WaitlistCounts struct {
	Waiting     int `json:"waiting"`
	Unconfirmed int `json:"unconfirmed"`
	Notified    int `json:"notified"`
}

type WaitlistNoticePreview struct {
	Count           int     `json:"count"`
	WaitingFor      string  `json:"waiting_for"`
	PricePerEmail   *Money  `json:"price_per_email"`
	Cost            *Money  `json:"cost"`
	AvailableCredit *Money  `json:"available_credit"`
	Blocker         *string `json:"blocker"`
	PreviewID       *string `json:"preview_id"`
}

type Waitlist struct {
	Event      WaitlistEventRef       `json:"event"`
	Enabled    bool                   `json:"enabled"`
	Automatic  bool                   `json:"automatic"`
	OpenFor    *string                `json:"open_for"`
	Counts     WaitlistCounts         `json:"counts"`
	NextNotice *WaitlistNoticePreview `json:"next_notice"`
}

type WaitlistEntry struct {
	ID         int64   `json:"id"`
	Email      string  `json:"email"`
	Name       *string `json:"name"`
	CustomerID *int64  `json:"customer_id"`
	Status     string  `json:"status"`
	WaitingFor string  `json:"waiting_for"`
	JoinedAt   string  `json:"joined_at"`
	NotifiedAt *string `json:"notified_at"`
}

type WaitlistEntriesQuery struct {
	Filter string
	Page   string
}

type WaitlistEntriesResponse struct {
	Entries  []WaitlistEntry `json:"entries"`
	NextPage *string         `json:"next_page"`
}

type v1WaitlistEntry struct {
	ID                   string `json:"id"`
	NumericID            int64  `json:"numeric_id"`
	AccountID            string `json:"account_id"`
	EventID              string `json:"event_id"`
	Kind                 string `json:"kind"`
	Email                string `json:"email"`
	Name                 string `json:"name"`
	Quantity             int32  `json:"quantity"`
	MarketingOptIn       bool   `json:"marketing_opt_in"`
	MarketingConfirmedAt string `json:"marketing_confirmed_at"`
	Status               string `json:"status"`
	AccessToken          string `json:"access_token"`
	NotifiedAt           string `json:"notified_at"`
	ExpiresAt            string `json:"expires_at"`
	CreatedAt            string `json:"created_at"`
}

type v1WaitlistPreview struct {
	Kind       string `json:"kind"`
	TotalCount int32  `json:"total_count"`
	NotifyMax  int32  `json:"notify_max"`
	PreviewID  string `json:"preview_id"`
}

func (client *Client) listV1WaitlistEntries(ctx context.Context, accountID, eventID string) ([]v1WaitlistEntry, error) {
	var rows []v1WaitlistEntry
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/waitlist"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func waitlistActiveKind(ev v1Event, rows []v1WaitlistEntry) string {
	for _, r := range rows {
		if r.Status == "waiting" && r.Kind != "" {
			return r.Kind
		}
	}
	if ev.SalesStartsAt != "" {
		return "sales_start"
	}
	return "places"
}

func (client *Client) GetWaitlist(ctx context.Context, slug string) (Waitlist, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return Waitlist{}, err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return Waitlist{}, err
	}
	rows, err := client.listV1WaitlistEntries(ctx, info.ID, ev.ID)
	if err != nil {
		return Waitlist{}, err
	}
	counts := WaitlistCounts{}
	for _, r := range rows {
		switch r.Status {
		case "notified":
			counts.Notified++
		case "waiting":
			if r.MarketingOptIn && r.MarketingConfirmedAt == "" {
				counts.Unconfirmed++
			} else {
				counts.Waiting++
			}
		}
	}
	kind := waitlistActiveKind(ev, rows)
	var openFor *string
	if ev.WaitlistEnabled {
		openFor = strPtr(kind)
	}
	out := Waitlist{
		Event:     WaitlistEventRef{Slug: ev.Slug, Title: ev.Title},
		Enabled:   ev.WaitlistEnabled,
		Automatic: ev.WaitlistAutomatic,
		OpenFor:   openFor,
		Counts:    counts,
	}
	if preview, pErr := client.previewWaitlistKind(ctx, info.ID, ev.ID, kind, 0); pErr == nil {
		out.NextNotice = &preview
	}
	return out, nil
}

func (client *Client) ListWaitlistEntries(ctx context.Context, slug string, query WaitlistEntriesQuery) (WaitlistEntriesResponse, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return WaitlistEntriesResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return WaitlistEntriesResponse{}, err
	}
	rows, err := client.listV1WaitlistEntries(ctx, info.ID, ev.ID)
	if err != nil {
		return WaitlistEntriesResponse{}, err
	}
	pageNum, err := decodePageCursor(query.Page)
	if err != nil {
		return WaitlistEntriesResponse{}, err
	}
	filter := strings.ToLower(strings.TrimSpace(query.Filter))
	filtered := make([]WaitlistEntry, 0, len(rows))
	for _, r := range rows {
		status := r.Status
		if status == "waiting" && r.MarketingOptIn && r.MarketingConfirmedAt == "" {
			status = "unconfirmed"
		}
		if filter != "" && status != filter {
			continue
		}
		filtered = append(filtered, WaitlistEntry{
			ID:         r.NumericID,
			Email:      r.Email,
			Name:       strPtr(r.Name),
			Status:     status,
			WaitingFor: r.Kind,
			JoinedAt:   r.CreatedAt,
			NotifiedAt: strPtr(r.NotifiedAt),
		})
	}
	const pageSize = 100
	start := (pageNum - 1) * pageSize
	if start >= len(filtered) {
		return WaitlistEntriesResponse{Entries: []WaitlistEntry{}}, nil
	}
	end := start + pageSize
	var nextPage *string
	if end < len(filtered) {
		nextPage = strPtr(encodePageCursor(pageNum + 1))
	} else {
		end = len(filtered)
	}
	return WaitlistEntriesResponse{
		Entries:  filtered[start:end],
		NextPage: nextPage,
	}, nil
}

func (client *Client) ListAllWaitlistEntries(ctx context.Context, slug string, query WaitlistEntriesQuery) (WaitlistEntriesResponse, error) {
	var combined WaitlistEntriesResponse
	seenCursors := map[string]struct{}{}
	current := query
	for {
		page, err := client.ListWaitlistEntries(ctx, slug, current)
		if err != nil {
			return WaitlistEntriesResponse{}, err
		}
		combined.Entries = append(combined.Entries, page.Entries...)
		if page.NextPage == nil || *page.NextPage == "" {
			combined.NextPage = nil
			return combined, nil
		}
		if _, exists := seenCursors[*page.NextPage]; exists {
			return WaitlistEntriesResponse{}, fmt.Errorf("waitlist entries pagination repeated cursor %q", *page.NextPage)
		}
		seenCursors[*page.NextPage] = struct{}{}
		current.Page = *page.NextPage
	}
}

func (client *Client) DeleteWaitlistEntry(ctx context.Context, slug string, entryID int64) error {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return err
	}
	rows, err := client.listV1WaitlistEntries(ctx, info.ID, ev.ID)
	if err != nil {
		return err
	}
	for _, r := range rows {
		if r.NumericID == entryID {
			return client.delete(ctx, v1AccountPath(info.ID, "/events/"+url.PathEscape(ev.ID)+"/waitlist/"+url.PathEscape(r.ID)), nil)
		}
	}
	return &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("waitlist entry %d not found", entryID),
	}
}

func (client *Client) previewWaitlistKind(ctx context.Context, accountID, eventID, kind string, count int) (WaitlistNoticePreview, error) {
	places := count
	if places <= 0 {
		places = 1
	}
	var raw v1WaitlistPreview
	_, err := client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/waitlist/preview"), map[string]any{
		"kind":   kind,
		"places": places,
	}, &raw)
	if err != nil {
		return WaitlistNoticePreview{}, err
	}
	currency := client.accountCurrency(ctx)
	var availCredit *Money
	var credit struct {
		Account struct {
			AvailableCents int64  `json:"available_cents"`
			Currency       string `json:"currency"`
		} `json:"account"`
	}
	if cErr := client.get(ctx, v1AccountPath(accountID, "/service-credit"), &credit); cErr == nil {
		cur := credit.Account.Currency
		if cur == "" {
			cur = currency
		}
		m := formatCents(credit.Account.AvailableCents, cur)
		availCredit = &m
	}
	notifyCount := int(raw.NotifyMax)
	if count > 0 && count < notifyCount {
		notifyCount = count
	}
	var blocker *string
	if notifyCount == 0 {
		blocker = strPtr("no waiting subscribers")
	}
	return WaitlistNoticePreview{
		Count:           notifyCount,
		WaitingFor:      raw.Kind,
		AvailableCredit: availCredit,
		Blocker:         blocker,
		PreviewID:       strPtr(raw.PreviewID),
	}, nil
}

func (client *Client) PreviewWaitlistNotice(ctx context.Context, slug string, count int) (WaitlistNoticePreview, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return WaitlistNoticePreview{}, err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return WaitlistNoticePreview{}, err
	}
	rows, err := client.listV1WaitlistEntries(ctx, info.ID, ev.ID)
	if err != nil {
		return WaitlistNoticePreview{}, err
	}
	return client.previewWaitlistKind(ctx, info.ID, ev.ID, waitlistActiveKind(ev, rows), count)
}

func (client *Client) SendWaitlistNotice(ctx context.Context, slug string, count int, previewID string) (json.RawMessage, string, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return nil, "", err
	}
	ev, err := client.resolveEvent(ctx, info.ID, slug)
	if err != nil {
		return nil, "", err
	}
	rows, err := client.listV1WaitlistEntries(ctx, info.ID, ev.ID)
	if err != nil {
		return nil, "", err
	}
	places := count
	if places <= 0 {
		places = 1
	}
	var notified json.RawMessage
	_, err = client.post(ctx, v1AccountPath(info.ID, "/events/"+url.PathEscape(ev.ID)+"/waitlist/notify"), map[string]any{
		"kind":       waitlistActiveKind(ev, rows),
		"places":     places,
		"preview_id": previewID,
	}, &notified)
	return notified, "", err
}
