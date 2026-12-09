package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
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

func waitlistPath(slug string) string {
	return "/admin/events/" + url.PathEscape(slug) + "/waitlist"
}

func (client *Client) GetWaitlist(ctx context.Context, slug string) (Waitlist, error) {
	var waitlist Waitlist
	err := client.get(ctx, waitlistPath(slug)+".json", &waitlist)
	return waitlist, err
}

func (client *Client) ListWaitlistEntries(ctx context.Context, slug string, query WaitlistEntriesQuery) (WaitlistEntriesResponse, error) {
	path := waitlistPath(slug) + "/entries.json"
	values := url.Values{}
	if query.Filter != "" {
		values.Set("filter", query.Filter)
	}
	if query.Page != "" {
		values.Set("page", query.Page)
	}
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var response WaitlistEntriesResponse
	err := client.get(ctx, path, &response)
	return response, err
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
	path := waitlistPath(slug) + "/entries/" + strconv.FormatInt(entryID, 10) + ".json"
	return client.delete(ctx, path, nil)
}

func (client *Client) PreviewWaitlistNotice(ctx context.Context, slug string, count int) (WaitlistNoticePreview, error) {
	path := waitlistPath(slug) + "/notice/new.json"
	if count > 0 {
		values := url.Values{"count": []string{strconv.Itoa(count)}}
		path += "?" + values.Encode()
	}
	var preview WaitlistNoticePreview
	err := client.get(ctx, path, &preview)
	return preview, err
}

func (client *Client) SendWaitlistNotice(ctx context.Context, slug string, count int, previewID string) (json.RawMessage, string, error) {
	body := map[string]any{
		"count":      count,
		"preview_id": previewID,
	}
	var campaign json.RawMessage
	response, err := client.post(ctx, waitlistPath(slug)+"/notice.json", body, &campaign)
	return campaign, response.Location, err
}
