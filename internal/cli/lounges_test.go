package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestLoungeCommandsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	failed := false
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"venue_id":"ven_1","slug":"club-night","title":"Club Night","lounges_enabled":true,"lounge_booking_mode":"request","currency":"EUR"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, `{"id":"evt_1","numeric_id":1,"venue_id":"ven_1","slug":"club-night","title":"Club Night","lounges_enabled":true,"lounge_booking_mode":"request","currency":"EUR"}`)
		case "/api/v1/accounts/acc_1/events/evt_1/sales-stats":
			_, _ = io.WriteString(w, `{"event_id":"evt_1","sold_tickets":0,"gross_revenue_cents":0}`)
		case "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[]`)
		case "/api/v1/accounts/acc_1/orders/search":
			_, _ = io.WriteString(w, `{"orders":[],"totals":{"order_count":0},"currency":"EUR","page":1,"page_size":1}`)
		case "/api/v1/accounts/acc_1/venues/ven_1/lounges":
			_, _ = io.WriteString(w, `[{"id":"lng_1","venue_id":"ven_1","name":"Velvet","capacity":6,"minimum_spend_cents":50000,"pricing_basis":"per_lounge","hidden":false}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/lounges":
			_, _ = io.WriteString(w, `[{"id":"el_1","event_id":"evt_1","lounge_id":"lng_1","enabled":true,"override_pricing_basis":""}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/lounge-bookings":
			_, _ = io.WriteString(w, `[{"id":"lb_1","public_id":"BOOKING1","event_id":"evt_1","lounge_id":"lng_1","status":"confirmed","party_size":4,"guest_name":"Anna","guest_email":"anna@example.com","credit_fee_cents":952,"total_minimum_spend_cents":50000,"answers_json":"{\"Occasion\":\"Birthday\"}","created_at":"2026-09-09T12:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/lounge-settings":
			_, _ = io.WriteString(w, `{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night","lounges_enabled":false,"lounge_booking_mode":"request","currency":"EUR"}`)
		case "/api/v1/accounts/acc_1/lounge-bookings/lb_1/confirm",
			"/api/v1/accounts/acc_1/lounge-bookings/lb_1/decline",
			"/api/v1/accounts/acc_1/lounge-bookings/lb_1/cancel":
			if failed {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"name":"invalid_input","message":"Insufficient Credit"}`)
				return
			}
			_, _ = io.WriteString(w, `{"id":"lb_1","public_id":"BOOKING1","status":"confirmed"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List lounges + bookings
	stdout, stderr, code := runCLI(t, []string{"events", "lounges", "list", "club-night", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"Velvet"`) {
		t.Fatalf("lounges list: %d %s %s", code, stdout, stderr)
	}
	for _, check := range []struct{ flag, want string }{{"--json", "BOOKING1"}, {"--count", "1\n"}, {"--ids-only", "BOOKING1\n"}, {"--styled", "9.52"}} {
		stdout, stderr, code = runCLI(t, []string{"events", "lounges", "bookings", "club-night", check.flag}, "", env, nil)
		if code != 0 || stderr != "" || !strings.Contains(stdout, check.want) {
			t.Fatalf("bookings %s: %d %s %s", check.flag, code, stdout, stderr)
		}
	}

	// Accept preview without --yes
	stdout, stderr, code = runCLI(t, []string{"events", "lounges", "accept", "club-night", "BOOKING1", "--styled"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout+stderr, "9.52") {
		t.Fatalf("accept preview: %d %s %s", code, stdout, stderr)
	}

	// Accept / reject / cancel with --yes
	for _, check := range []struct{ action, v1Action string }{{"accept", "confirm"}, {"reject", "decline"}, {"cancel", "cancel"}} {
		requests = nil
		_, _, code = runCLI(t, []string{"events", "lounges", check.action, "club-night", "BOOKING1", "--yes", "--json"}, "", env, nil)
		if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/lounge-bookings/lb_1/"+check.v1Action) {
			t.Fatalf("%s: %d %v", check.action, code, requests)
		}
	}

	// Configure
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "lounges", "configure", "club-night", "--enabled=false", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/events/evt_1/lounge-settings") || lastBody["lounges_enabled"] != false {
		t.Fatalf("configure: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	// Insufficient credit failure
	failed = true
	_, _, code = runCLI(t, []string{"events", "lounges", "accept", "club-night", "BOOKING1", "--yes", "--json"}, "", env, nil)
	if code == 0 {
		t.Fatal("insufficient Credit must fail")
	}
}
