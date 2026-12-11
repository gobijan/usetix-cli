package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestEventArchivalAndWaitlistFlags(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		lastBody = received
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/events.json":
			_, _ = io.WriteString(w, `{"upcoming_events":[],"past_events":[{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":false,"listed":true,"archived_at":"2026-12-01T10:00:00Z"}],"stats":{"upcoming_count":0,"revenue":{"amount":"0.00","currency":"EUR"},"tickets_sold":0}}`)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/events/spring-showcase/archival.json":
			_, _ = io.WriteString(w, `{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":false,"listed":true,"archived_at":"2026-12-01T10:00:00Z"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/admin/events/spring-showcase/archival.json":
			_, _ = io.WriteString(w, `{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":false,"listed":true,"archived_at":null}`)
		case r.Method == http.MethodPatch && r.URL.Path == "/admin/events/spring-showcase.json":
			_, _ = io.WriteString(w, `{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":true,"listed":true,"waitlist_enabled":true,"waitlist_automatic":false}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, _, code := runCLI(t, []string{"--styled", "events", "list", "--archived"}, "", env, nil)
	if code != 0 || !reflect.DeepEqual(requests, []string{"GET /admin/events.json?archived=1"}) || !strings.Contains(stdout, "archived") {
		t.Fatalf("list --archived: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "archive", "spring-showcase", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("archive without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code := runCLI(t, []string{"events", "archive", "spring-showcase", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/events/spring-showcase/archival.json"}) {
		t.Fatalf("archive with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "unarchive", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"DELETE /admin/events/spring-showcase/archival.json"}) {
		t.Fatalf("unarchive: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "update", "spring-showcase", "--waitlist-enabled", "--waitlist-automatic=false", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"PATCH /admin/events/spring-showcase.json"}) {
		t.Fatalf("update waitlist flags: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(lastBody, map[string]any{"waitlist_enabled": true, "waitlist_automatic": false}) {
		t.Fatalf("waitlist update body: %#v", lastBody)
	}
}

func TestOrdersResendConfirmationVouchersOnSiteAndHoldsSellPlaces(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		lastBody = received
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/admin/orders/8WZN-28GT/confirmation_resend.json":
			_, _ = io.WriteString(w, `{"public_id":"ord_1","order_code":"8WZN28GT","display_number":"8WZN-28GT","status":"paid","origin":"checkout","customer_name":"Ada","total":{"amount":"20.00","currency":"EUR"}}`)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/voucher_on_site_redemption.json":
			_, _ = io.WriteString(w, `{"enabled":false}`)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/voucher_on_site_redemption.json":
			_, _ = io.WriteString(w, `{"enabled":true}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/admin/voucher_on_site_redemption.json":
			_, _ = io.WriteString(w, `{"enabled":false}`)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/events/spring-showcase/place_sale.json":
			w.WriteHeader(http.StatusNoContent)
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
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/orders/8WZN-28GT/confirmation_resend.json"}) {
		t.Fatalf("resend with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}

	// Vouchers on-site-redemption
	requests = nil
	stdout, _, code = runCLI(t, []string{"vouchers", "on-site-redemption", "status", "--json"}, "", env, nil)
	if code != 0 || !reflect.DeepEqual(requests, []string{"GET /admin/voucher_on_site_redemption.json"}) {
		t.Fatalf("on-site status: %d %v %s", code, requests, stdout)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"vouchers", "on-site-redemption", "enable", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("on-site enable without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, stderr, code = runCLI(t, []string{"vouchers", "on-site-redemption", "enable", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/voucher_on_site_redemption.json"}) {
		t.Fatalf("on-site enable: %d %v %s %s", code, requests, stdout, stderr)
	}
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"vouchers", "on-site-redemption", "disable", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"DELETE /admin/voucher_on_site_redemption.json"}) {
		t.Fatalf("on-site disable: %d %v %s %s", code, requests, stdout, stderr)
	}

	// Holds sell-places
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "holds", "sell-places", "spring-showcase", "--seat", "9010,9020", "--category", "3", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("sell-places without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, stderr, code = runCLI(t, []string{"events", "holds", "sell-places", "spring-showcase", "--seat", "9010,9020", "--category", "3", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/events/spring-showcase/place_sale.json"}) {
		t.Fatalf("sell-places with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
	wantBody := map[string]any{
		"seatmap_seat_ids": []any{float64(9010), float64(9020)},
		"seat_category_id": float64(3),
	}
	if !reflect.DeepEqual(lastBody, wantBody) {
		t.Fatalf("sell-places body: got %#v, want %#v", lastBody, wantBody)
	}
}

func TestSeatMap3DAndHardTicketBatchPDF(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		lastBody = received
		switch {
		case r.Method == http.MethodPatch && r.URL.Path == "/admin/events/spring-showcase.json":
			_, _ = io.WriteString(w, `{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":true,"listed":true,"seat_map_3d":true,"seat_map_3d_first":true}`)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/events/spring-showcase.json":
			_, _ = io.WriteString(w, `{"id":1,"slug":"spring-showcase","title":"Spring Showcase","published":true,"listed":true,"seat_map_3d":true,"seat_map_3d_first":true,"stats":{"sold_count":10,"admission_count":110,"hard_ticket_admissions_count":100,"total_orders":5,"total_revenue":{"amount":"250.00","currency":"EUR"}},"tickets_breakdown":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Update 3D seat view flags
	stdout, stderr, code := runCLI(t, []string{"events", "update", "spring-showcase", "--seat-map-3d", "--seat-map-3d-first", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"PATCH /admin/events/spring-showcase.json"}) {
		t.Fatalf("update 3D seat view: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(lastBody, map[string]any{"seat_map_3d": true, "seat_map_3d_first": true}) {
		t.Fatalf("3D update body: %#v", lastBody)
	}

	// Show event displays 3D view and hard-ticket count
	requests = nil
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
		accept = r.Header.Get("Accept")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/orders/8WZN-28GT/tickets.pdf":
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
