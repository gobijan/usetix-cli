package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEventArchivalAndWaitlistFlags(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	eventV1 := `{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z","timezone":"Europe/Berlin","published":false,"listed":true,"archived":false,"currency":"EUR","version":2,"updated_at":"2026-12-01T10:00:00Z"}`
	archivedEventV1 := strings.Replace(eventV1, `"archived":false`, `"archived":true`, 1)

	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			if r.URL.Query().Get("include_archived") == "true" {
				_, _ = io.WriteString(w, `[`+archivedEventV1+`]`)
			} else {
				_, _ = io.WriteString(w, `[`+eventV1+`]`)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/venues":
			_, _ = io.WriteString(w, `[]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/event-directory":
			_, _ = io.WriteString(w, `{"has_events":true,"upcoming_count":0,"tickets_sold":0,"revenue_cents":0,"currency":"EUR","result_count":1,"page":1,"page_size":25,"events":[]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/archive":
			_, _ = io.WriteString(w, archivedEventV1)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/unarchive":
			_, _ = io.WriteString(w, eventV1)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, strings.Replace(eventV1, `"published":false`, `"published":true,"waitlist_enabled":true,"waitlist_automatic":false`, 1))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, _, code := runCLI(t, []string{"--styled", "events", "list", "--archived"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "GET /api/v1/accounts/acc_1/events?include_archived=true") || !strings.Contains(stdout, "archived") {
		t.Fatalf("list --archived: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "archive", "spring-showcase", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("archive without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code := runCLI(t, []string{"events", "archive", "spring-showcase", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/archive") {
		t.Fatalf("archive with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "unarchive", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/unarchive") {
		t.Fatalf("unarchive: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "update", "spring-showcase", "--waitlist-enabled", "--waitlist-automatic=false", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/events/evt_1") {
		t.Fatalf("update waitlist flags: %d %v %s %s", code, requests, stdout, stderr)
	}
	if lastBody["waitlist_enabled"] != true || lastBody["waitlist_automatic"] != false {
		t.Fatalf("waitlist update body: %#v", lastBody)
	}
}

func TestOrdersResendConfirmationVouchersOnSiteAndHoldsSellPlaces(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/orders/8WZN-28GT/resend-confirmation":
			_, _ = io.WriteString(w, `{"order":{"id":"ord_1","public_id":"ord_1","order_code":"8WZN28GT","display_number":"8WZN-28GT","status":"paid","sales_channel":"online","buyer_name":"Ada","currency":"EUR","total_cents":2000,"created_at":"2026-09-01T10:00:00Z"},"lines":[],"admissions":[],"invoices":[]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/accounts/acc_1/settings/voucher-on-site":
			enabled, _ := received["enabled"].(bool)
			if enabled {
				_, _ = io.WriteString(w, strings.Replace(v1AccountPayload, `"voucher_on_site_redemption":false`, `"voucher_on_site_redemption":true`, 1))
			} else {
				_, _ = io.WriteString(w, v1AccountPayload)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z","currency":"EUR","version":1}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/seatmap":
			_, _ = io.WriteString(w, `{"event":{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase"},"categories":[{"id":"cat_3","numeric_id":3,"ticket_type_id":"tt_1","name":"Parkett","color":"#2563EB"}],"places":[{"id":"plc_1","numeric_id":9010,"place_key":"seat:9010","status":"off_sale"},{"id":"plc_2","numeric_id":9020,"place_key":"seat:9020","status":"off_sale"}],"capacity_pools":[],"tables":[]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/seatmap/places/move":
			_, _ = io.WriteString(w, `{"moved_count":2,"on_sale_count":2}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Orders resend-confirmation
	stdout, _, code := runCLI(t, []string{"orders", "resend-confirmation", "8WZN-28GT", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("resend without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, stderr, code := runCLI(t, []string{"orders", "resend-confirmation", "8WZN-28GT", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/orders/8WZN-28GT/resend-confirmation") {
		t.Fatalf("resend with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}

	// Vouchers on-site-redemption
	requests = nil
	stdout, _, code = runCLI(t, []string{"vouchers", "on-site-redemption", "status", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "GET /api/v1/accounts/acc_1") || !strings.Contains(stdout, `"enabled": false`) {
		t.Fatalf("on-site status: %d %v %s", code, requests, stdout)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"vouchers", "on-site-redemption", "enable", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("on-site enable without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, stderr, code = runCLI(t, []string{"vouchers", "on-site-redemption", "enable", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/settings/voucher-on-site") || lastBody["enabled"] != true {
		t.Fatalf("on-site enable: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"vouchers", "on-site-redemption", "disable", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/settings/voucher-on-site") || lastBody["enabled"] != false {
		t.Fatalf("on-site disable: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	// Holds sell-places
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "holds", "sell-places", "spring-showcase", "--seat", "9010,9020", "--category", "3", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("sell-places without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, stderr, code = runCLI(t, []string{"events", "holds", "sell-places", "spring-showcase", "--seat", "9010,9020", "--category", "3", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/seatmap/places/move") {
		t.Fatalf("sell-places with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
	if lastBody["seat_category_id"] != "cat_3" || lastBody["put_on_sale"] != true {
		t.Fatalf("sell-places body: %#v", lastBody)
	}
}

func TestSeatMap3DAndHardTicketBatchPDF(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	event3D := `{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z","timezone":"Europe/Berlin","published":true,"listed":true,"seat_map_3d":true,"seat_map_3d_first":true,"currency":"EUR","version":1}`
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[`+event3D+`]`)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, event3D)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, event3D)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/sales-stats":
			_, _ = io.WriteString(w, `{"event_id":"evt_1","sold_tickets":10,"guest_list_admissions_count":0,"hard_ticket_admissions_count":100,"active_admissions_count":110,"redeemed_admissions_count":0,"gross_revenue_cents":25000}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/orders/search":
			_, _ = io.WriteString(w, `{"orders":[],"totals":{"order_count":5,"ticket_count":10,"net_revenue_cents":25000,"result_count":5,"result_revenue_cents":25000},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Update 3D seat view flags
	stdout, stderr, code := runCLI(t, []string{"events", "update", "spring-showcase", "--seat-map-3d", "--seat-map-3d-first", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/events/evt_1") {
		t.Fatalf("update 3D seat view: %d %v %s %s", code, requests, stdout, stderr)
	}
	if lastBody["seat_map_3d"] != true || lastBody["seat_map_3d_first"] != true {
		t.Fatalf("3D update body: %#v", lastBody)
	}

	// Show event displays 3D view and hard-ticket count
	stdout, stderr, code = runCLI(t, []string{"--styled", "events", "show", "spring-showcase"}, "", env, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "100 hard tickets") || !strings.Contains(stdout, "on (opens in 3D)") {
		t.Fatalf("events show styled: %d %q %q", code, stdout, stderr)
	}

	// Download hard-ticket batch PDF
	var accept string
	pdfServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/api/v1/integrations/me" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, v1MePayload)
			return
		}
		accept = r.Header.Get("Accept")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/orders/8WZN-28GT/tickets.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "%PDF-1.4\n%hard-ticket-batch\n")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer pdfServer.Close()

	pdfEnv := map[string]string{
		"USETIX_API_URL":    pdfServer.URL,
		"USETIX_TOKEN":      "test-token",
		"USETIX_NO_KEYRING": "1",
		"XDG_CONFIG_HOME":   t.TempDir(),
	}
	pdfPath := filepath.Join(t.TempDir(), "tickets-8WZN-28GT.pdf")
	stdout, stderr, code = runCLI(t, []string{"orders", "tickets", "8WZN-28GT", "--output", pdfPath, "--json"}, "", pdfEnv, nil)
	if code != 0 || stderr != "" || accept != "application/pdf" || !strings.Contains(stdout, `"content_type": "application/pdf"`) {
		t.Fatalf("orders tickets: %d %q %s %s", code, accept, stdout, stderr)
	}
	content, err := os.ReadFile(pdfPath)
	if err != nil || string(content) != "%PDF-1.4\n%hard-ticket-batch\n" {
		t.Fatalf("pdf file content: %q, err=%v", string(content), err)
	}
}
