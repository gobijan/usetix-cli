package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type accountInfo struct {
	ID         string
	Slug       string
	Name       string
	Role       string
	TokenScope string
	UserID     string
	UserName   string
	UserEmail  string
	Currency   string
	Timezone   string
}

type v1IntegrationsMe struct {
	User struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
	Accounts []struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		Name string `json:"name"`
		Role string `json:"role"`
	} `json:"accounts"`
	TokenScope    string   `json:"token_scope"`
	WebhookEvents []string `json:"webhook_events"`
}

type v1Account struct {
	ID                        string `json:"id"`
	Slug                      string `json:"slug"`
	Name                      string `json:"name"`
	Currency                  string `json:"currency"`
	Timezone                  string `json:"timezone"`
	VoucherOnSiteRedemption   bool   `json:"voucher_on_site_redemption"`
	TicketUpgradesActivatedAt string `json:"ticket_upgrades_activated_at"`
	TicketUpgradeFeeCents     int64  `json:"ticket_upgrade_fee_cents"`
	LoungeBookingFeeCents     int64  `json:"lounge_booking_fee_cents"`
	PlatformVATRateBPS        int32  `json:"platform_vat_rate_bps"`
	ShopLookJSON              string `json:"shop_look_json"`
}

type v1Venue struct {
	ID        string `json:"id"`
	NumericID int64  `json:"numeric_id"`
	AccountID string `json:"account_id"`
	Name      string `json:"name"`
	City      string `json:"city"`
}

type v1Event struct {
	ID                         string `json:"id"`
	NumericID                  int64  `json:"numeric_id"`
	AccountID                  string `json:"account_id"`
	VenueID                    string `json:"venue_id"`
	Slug                       string `json:"slug"`
	Title                      string `json:"title"`
	DescriptionHTML            string `json:"description_html"`
	StartsAt                   string `json:"starts_at"`
	DoorsOpenAt                string `json:"doors_open_at"`
	EndsAt                     string `json:"ends_at"`
	SalesStartsAt              string `json:"sales_starts_at"`
	SalesEndsAt                string `json:"sales_ends_at"`
	Timezone                   string `json:"timezone"`
	Currency                   string `json:"currency"`
	Published                  bool   `json:"published"`
	Listed                     bool   `json:"listed"`
	Archived                   bool   `json:"archived"`
	Capacity                   int32  `json:"capacity"`
	MinimumAge                 *int32 `json:"minimum_age"`
	CustomerVATRateOverrideBPS *int32 `json:"customer_vat_rate_override_bps"`
	WaitlistEnabled            bool   `json:"waitlist_enabled"`
	WaitlistAutomatic          bool   `json:"waitlist_automatic"`
	SeatMap3D                  bool   `json:"seat_map_3d"`
	SeatMap3DFirst             bool   `json:"seat_map_3d_first"`
	LoungesEnabled             bool   `json:"lounges_enabled"`
	LoungeBookingMode          string `json:"lounge_booking_mode"`
	ShowEndTime                bool   `json:"show_end_time"`
	VideoURL                   string `json:"video_url"`
	VideoTitle                 string `json:"video_title"`
	AttendeeNoteHTML           string `json:"attendee_note_html"`
	ArrivalInstructions        string `json:"arrival_instructions"`
	CheckoutFeePolicy          string `json:"checkout_fee_policy"`
	PlatformFeePayer           string `json:"platform_fee_payer"`
	CustomFeeFixedCents        int64  `json:"custom_fee_fixed_cents"`
	CustomFeeBPS               int32  `json:"custom_fee_bps"`
	Version                    int64  `json:"version"`
	CreatedAt                  string `json:"created_at"`
	UpdatedAt                  string `json:"updated_at"`
}

type v1EventDirectory struct {
	HasEvents     bool   `json:"has_events"`
	UpcomingCount int64  `json:"upcoming_count"`
	TicketsSold   int64  `json:"tickets_sold"`
	RevenueCents  int64  `json:"revenue_cents"`
	Currency      string `json:"currency"`
	ResultCount   int64  `json:"result_count"`
	Page          int32  `json:"page"`
	PageSize      int32  `json:"page_size"`
	Events        []struct {
		Event        v1Event `json:"event"`
		VenueName    string  `json:"venue_name"`
		VenueCity    string  `json:"venue_city"`
		TicketsSold  int64   `json:"tickets_sold"`
		RevenueCents int64   `json:"revenue_cents"`
	} `json:"events"`
}

type v1EventSalesStats struct {
	EventID                   string `json:"event_id"`
	SoldTickets               int64  `json:"sold_tickets"`
	GuestListAdmissionsCount  int64  `json:"guest_list_admissions_count"`
	HardTicketAdmissionsCount int64  `json:"hard_ticket_admissions_count"`
	ActiveAdmissionsCount     int64  `json:"active_admissions_count"`
	RedeemedAdmissionsCount   int64  `json:"redeemed_admissions_count"`
	GrossRevenueCents         int64  `json:"gross_revenue_cents"`
}

type v1TicketType struct {
	ID            string `json:"id"`
	NumericID     int64  `json:"numeric_id"`
	AccountID     string `json:"account_id"`
	EventID       string `json:"event_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	PriceCents    int64  `json:"price_cents"`
	QuantityTotal int32  `json:"quantity_total"`
	Unlimited     bool   `json:"unlimited"`
	QuantitySold  int32  `json:"quantity_sold"`
	GroupSize     int32  `json:"group_size"`
	Active        bool   `json:"active"`
	State         string `json:"state"`
}

func (client *Client) accountInfo(ctx context.Context) (accountInfo, error) {
	client.mu.Lock()
	if client.account != nil {
		info := *client.account
		client.mu.Unlock()
		return info, nil
	}
	client.mu.Unlock()

	var me v1IntegrationsMe
	if err := client.get(ctx, "/api/v1/integrations/me", &me); err != nil {
		return accountInfo{}, err
	}
	if len(me.Accounts) == 0 {
		return accountInfo{}, &APIError{
			StatusCode: http.StatusForbidden,
			Message:    "this token has no accessible Usetix account",
		}
	}
	primary := me.Accounts[0]
	info := accountInfo{
		ID:         primary.ID,
		Slug:       primary.Slug,
		Name:       primary.Name,
		Role:       primary.Role,
		TokenScope: me.TokenScope,
		UserID:     me.User.ID,
		UserName:   me.User.Name,
		UserEmail:  me.User.Email,
	}
	client.mu.Lock()
	client.account = &info
	client.mu.Unlock()
	return info, nil
}

func (client *Client) getV1Account(ctx context.Context) (v1Account, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return v1Account{}, err
	}
	var acc v1Account
	if err := client.get(ctx, v1AccountPath(info.ID, ""), &acc); err != nil {
		return v1Account{}, err
	}
	client.mu.Lock()
	if client.account != nil {
		if acc.Currency != "" {
			client.account.Currency = acc.Currency
		}
		if acc.Timezone != "" {
			client.account.Timezone = acc.Timezone
		}
		if acc.Slug != "" {
			client.account.Slug = acc.Slug
		}
	}
	client.mu.Unlock()
	return acc, nil
}

func (client *Client) accountCurrency(ctx context.Context) string {
	client.mu.Lock()
	if client.account != nil && client.account.Currency != "" {
		c := client.account.Currency
		client.mu.Unlock()
		return c
	}
	client.mu.Unlock()
	if acc, err := client.getV1Account(ctx); err == nil && acc.Currency != "" {
		return acc.Currency
	}
	return "EUR"
}

func v1AccountPath(accountID, suffix string) string {
	return "/api/v1/accounts/" + url.PathEscape(accountID) + suffix
}

func (client *Client) listV1Events(ctx context.Context, accountID string, includeArchived bool) ([]v1Event, error) {
	path := v1AccountPath(accountID, "/events")
	if includeArchived {
		path += "?include_archived=true"
	}
	var events []v1Event
	if err := client.get(ctx, path, &events); err != nil {
		return nil, err
	}
	return events, nil
}

func (client *Client) resolveEvent(ctx context.Context, accountID, ref string) (v1Event, error) {
	events, err := client.listV1Events(ctx, accountID, true)
	if err != nil {
		return v1Event{}, err
	}
	clean := strings.TrimSpace(ref)
	for _, ev := range events {
		if ev.Slug == clean || ev.ID == clean || (ev.NumericID > 0 && strconv.FormatInt(ev.NumericID, 10) == clean) {
			return ev, nil
		}
	}
	for _, ev := range events {
		if strings.EqualFold(ev.Slug, clean) {
			return ev, nil
		}
	}
	return v1Event{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("event %q not found", ref),
	}
}

func (client *Client) resolveEventByNumericID(ctx context.Context, accountID string, numericID int64) (v1Event, error) {
	events, err := client.listV1Events(ctx, accountID, true)
	if err != nil {
		return v1Event{}, err
	}
	for _, ev := range events {
		if ev.NumericID == numericID {
			return ev, nil
		}
	}
	return v1Event{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("event %d not found", numericID),
	}
}

func (client *Client) listV1Venues(ctx context.Context, accountID string) ([]v1Venue, error) {
	var venues []v1Venue
	if err := client.get(ctx, v1AccountPath(accountID, "/venues"), &venues); err != nil {
		return nil, err
	}
	return venues, nil
}

func (client *Client) resolveVenueByNumericID(ctx context.Context, accountID string, numericID int64) (v1Venue, error) {
	venues, err := client.listV1Venues(ctx, accountID)
	if err != nil {
		return v1Venue{}, err
	}
	for _, v := range venues {
		if v.NumericID == numericID {
			return v, nil
		}
	}
	return v1Venue{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("venue %d not found", numericID),
	}
}

func (client *Client) shopBaseURL(slug string) string {
	if client.baseURL == nil || slug == "" {
		return ""
	}
	base := strings.TrimRight(client.baseURL.String(), "/")
	return base + "/s/" + url.PathEscape(slug)
}

var zeroDecimalCurrencies = map[string]struct{}{
	"BIF": {}, "CLP": {}, "DJF": {}, "GNF": {}, "HUF": {}, "ISK": {}, "JPY": {},
	"KMF": {}, "KRW": {}, "MGA": {}, "PYG": {}, "RWF": {}, "UGX": {}, "VND": {},
	"VUV": {}, "XAF": {}, "XOF": {}, "XPF": {},
}

func formatCents(cents int64, currency string) Money {
	cur := strings.ToUpper(strings.TrimSpace(currency))
	if cur == "" {
		cur = "EUR"
	}
	if _, zero := zeroDecimalCurrencies[cur]; zero {
		return Money{Amount: strconv.FormatInt(cents, 10), Currency: cur}
	}
	neg := cents < 0
	abs := cents
	if neg {
		abs = -abs
	}
	whole := abs / 100
	frac := abs % 100
	if neg {
		return Money{Amount: fmt.Sprintf("-%d.%02d", whole, frac), Currency: cur}
	}
	return Money{Amount: fmt.Sprintf("%d.%02d", whole, frac), Currency: cur}
}

func parseMajorToCents(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: "amount is required"}
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: fmt.Sprintf("invalid amount %q", raw)}
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 {
		return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: fmt.Sprintf("invalid amount %q", raw)}
	}
	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		if len(f) == 0 || len(f) > 2 {
			return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: fmt.Sprintf("invalid amount %q", raw)}
		}
		if len(f) == 1 {
			f += "0"
		}
		frac, err = strconv.ParseInt(f, 10, 64)
		if err != nil || frac < 0 {
			return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: fmt.Sprintf("invalid amount %q", raw)}
		}
	}
	cents := whole*100 + frac
	if neg {
		cents = -cents
	}
	return cents, nil
}

func formatPercentFromBPS(bps int32) string {
	whole := bps / 100
	rem := bps % 100
	if rem < 0 {
		rem = -rem
	}
	if rem%10 == 0 {
		return fmt.Sprintf("%d.%d", whole, rem/10)
	}
	return fmt.Sprintf("%d.%02d", whole, rem)
}

func parsePercentToBPS(raw string) (int64, error) {
	cents, err := parseMajorToCents(raw)
	if err != nil {
		return 0, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: fmt.Sprintf("invalid percentage %q", raw)}
	}
	return cents, nil
}

func encodePageCursor(page int) string {
	return base64.RawURLEncoding.EncodeToString([]byte("p:" + strconv.Itoa(page)))
}

func decodePageCursor(cursor string) (int, error) {
	clean := strings.TrimSpace(cursor)
	if clean == "" {
		return 1, nil
	}
	if n, err := strconv.Atoi(clean); err == nil && n >= 1 {
		return n, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(clean)
	if err != nil {
		return 0, &APIError{StatusCode: http.StatusBadRequest, Message: "invalid pagination cursor"}
	}
	s := string(decoded)
	if !strings.HasPrefix(s, "p:") {
		return 0, &APIError{StatusCode: http.StatusBadRequest, Message: "invalid pagination cursor"}
	}
	n, err := strconv.Atoi(strings.TrimPrefix(s, "p:"))
	if err != nil || n < 1 {
		return 0, &APIError{StatusCode: http.StatusBadRequest, Message: "invalid pagination cursor"}
	}
	return n, nil
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func intPtr(n int) *int {
	v := n
	return &v
}

func int64Ptr(n int64) *int64 {
	v := n
	return &v
}

func boolPtr(b bool) *bool {
	v := b
	return &v
}

func newIdempotencyKey() string {
	var buf [16]byte
	_, _ = rand.Read(buf[:])
	return "cli_" + hex.EncodeToString(buf[:])
}

func notMigratedError(feature, paket string) error {
	return &APIError{
		StatusCode: http.StatusNotImplemented,
		Message:    fmt.Sprintf("%s is not yet available on /api/v1 (%s)", feature, paket),
	}
}

func formatCheckInCode(code string) string {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
	if len(clean) == 8 {
		return clean[:4] + "-" + clean[4:]
	}
	return clean
}

func parseJSONMap(raw string) map[string]any {
	out := map[string]any{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func periodCutoff(period string, now time.Time) *time.Time {
	switch strings.ToLower(strings.TrimSpace(period)) {
	case "all":
		return nil
	case "today":
		t := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		return &t
	case "week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		t := time.Date(now.Year(), now.Month(), now.Day()-(weekday-1), 0, 0, 0, 0, now.Location())
		return &t
	case "year":
		t := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		return &t
	case "month", "":
		t := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return &t
	default:
		return nil
	}
}

func toInt64Attr(v any) (int64, bool) {
	switch val := v.(type) {
	case int:
		return int64(val), true
	case int32:
		return int64(val), true
	case int64:
		return val, true
	case float64:
		return int64(val), true
	case json.Number:
		n, err := val.Int64()
		return n, err == nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}
