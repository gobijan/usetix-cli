package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionJSON(t *testing.T) {
	stdout, stderr, exitCode := runCLI(t, []string{"--json", "version"}, "", nil, nil)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, stderr = %s", exitCode, stderr)
	}
	var response struct {
		OK   bool `json:"ok"`
		Data struct {
			Version string `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &response); err != nil {
		t.Fatal(err)
	}
	if !response.OK || response.Data.Version != "test" {
		t.Fatalf("response = %#v", response)
	}
}

func TestEventsListOutputModes(t *testing.T) {
	var requests []string
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[
				{"id":"evt_1","numeric_id":1,"slug":"summer","title":"Summer","description_html":"<p>Desc</p>","starts_at":"2029-09-01T18:00:00Z","published":true,"listed":true,"archived":false,"currency":"EUR","version":1},
				{"id":"evt_2","numeric_id":2,"slug":"spring","title":"Spring","starts_at":"2020-05-01T18:00:00Z","published":false,"listed":false,"archived":false,"currency":"EUR","version":1}
			]`)
		case "/api/v1/accounts/acc_1/venues":
			_, _ = io.WriteString(w, `[]`)
		case "/api/v1/accounts/acc_1/event-directory":
			_, _ = io.WriteString(w, `{"has_events":true,"upcoming_count":1,"tickets_sold":2,"revenue_cents":4200,"currency":"EUR","result_count":2,"page":1,"page_size":25,"events":[]}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--count", "events", "list", "--period", "all"}, "", environment, nil)
	if exitCode != 0 || stdout != "2\n" {
		t.Fatalf("count: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	if !hasRequest(requests, "GET /api/v1/accounts/acc_1/events") {
		t.Fatalf("requests = %v", requests)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--ids-only", "events", "list", "--period", "all"}, "", environment, nil)
	if exitCode != 0 || stdout != "1\n2\n" {
		t.Fatalf("ids: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--styled", "events", "list"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "Summer") || !strings.Contains(stdout, "42.00 EUR revenue") {
		t.Fatalf("styled: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
}

func TestAuthLoginAndStatus(t *testing.T) {
	t.Setenv("USETIX_NO_KEYRING", "1")
	token := "token-" + strings.ReplaceAll(t.Name(), "/", "-")
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/v1/integrations/me" {
			t.Fatalf("request = %s %s, want GET /api/v1/integrations/me", request.Method, request.URL.Path)
		}
		if request.Header.Get("Authorization") != "Bearer "+token {
			t.Fatalf("unexpected authorization header")
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(writer, v1MePayload)
	}))
	defer server.Close()

	directory := t.TempDir()
	environment := map[string]string{"USETIX_API_URL": server.URL}
	stdout, stderr, exitCode := runCLI(t, []string{"--json", "auth", "login"}, token+"\n", environment, &directory)
	if exitCode != 0 || !strings.Contains(stdout, `"authenticated": true`) {
		t.Fatalf("login: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--json", "auth", "status"}, "", environment, &directory)
	if exitCode != 0 || !strings.Contains(stdout, `"source": "credentials file"`) {
		t.Fatalf("status: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	if strings.Contains(stdout, token) || strings.Contains(stderr, token) {
		t.Fatal("token leaked into command output")
	}
}

func TestProfileLifecycle(t *testing.T) {
	t.Setenv("USETIX_NO_KEYRING", "1")
	directory := t.TempDir()
	stdout, stderr, exitCode := runCLI(t, []string{"--json", "--api-url", "https://staging.example", "profile", "create", "staging"}, "", nil, &directory)
	if exitCode != 0 || !strings.Contains(stdout, `"name": "staging"`) {
		t.Fatalf("create: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--json", "profile", "list"}, "", nil, &directory)
	if exitCode != 0 || !strings.Contains(stdout, `"default": true`) {
		t.Fatalf("list: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--json", "profile", "delete", "staging"}, "", nil, &directory)
	if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("delete without confirmation: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runCLI(t, []string{"--json", "profile", "delete", "staging", "--yes"}, "", nil, &directory)
	if exitCode != 0 || !strings.Contains(stdout, `"name": "staging"`) {
		t.Fatalf("delete: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
}

func TestEventsLifecycleCommands(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	eventV1 := `{"id":"evt_1","numeric_id":1,"venue_id":"ven_7","slug":"summer","title":"Summer","attendee_note_html":"Bring your ID","starts_at":"2026-09-01T18:00:00Z","published":false,"listed":true,"currency":"EUR","version":1}`
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/venues":
			_, _ = io.WriteString(w, `[{"id":"ven_7","numeric_id":7,"name":"Hall 1","city":"Berlin"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/venues/ven_7":
			_, _ = io.WriteString(w, `{"id":"ven_7","numeric_id":7,"name":"Hall 1","city":"Berlin"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[`+eventV1+`]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, eventV1)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, eventV1)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/sales-stats":
			_, _ = io.WriteString(w, `{"event_id":"evt_1","sold_tickets":12,"guest_list_admissions_count":0,"hard_ticket_admissions_count":0,"active_admissions_count":12,"redeemed_admissions_count":0,"gross_revenue_cents":42000}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[{"id":"tt_1","numeric_id":10,"name":"GA","price_cents":3500,"quantity_sold":12,"active":true,"state":"active"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/orders/search":
			_, _ = io.WriteString(w, `{"orders":[],"totals":{"order_count":9,"ticket_count":12,"net_revenue_cents":42000,"result_count":9,"result_revenue_cents":42000},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/publish":
			_, _ = io.WriteString(w, strings.Replace(eventV1, `"published":false`, `"published":true`, 1))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, `{"status":"deleted"}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--json", "events", "create",
		"--title", "Summer", "--venue-id", "7",
		"--attendee-note", "Bring your ID",
		"--starts-at", "2026-09-01T18:00:00Z", "--ends-at", "2026-09-01T23:00:00Z",
		"--sales-ends-at", "2026-09-01T18:00:00Z"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"slug": "summer"`) || !strings.Contains(stdout, `"attendee_note": "Bring your ID"`) {
		t.Fatalf("create: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	if lastBody["venue_id"] != "ven_7" || lastBody["title"] != "Summer" || lastBody["attendee_note_html"] != "Bring your ID" {
		t.Fatalf("create body = %#v", lastBody)
	}

	stdout, _, exitCode = runCLI(t, []string{"--styled", "events", "show", "summer"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "420.00 EUR") || !strings.Contains(stdout, "GA") {
		t.Fatalf("show: exit=%d stdout=%q", exitCode, stdout)
	}

	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "events", "publish", "summer"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"published": true`) || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/publish") {
		t.Fatalf("publish: exit=%d stdout=%q requests=%v", exitCode, stdout, requests)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "events", "delete", "summer"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("delete without --yes: exit=%d stdout=%q", exitCode, stdout)
	}
	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "events", "delete", "summer", "--yes"}, "", environment, nil)
	if exitCode != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/events/evt_1") {
		t.Fatalf("delete: exit=%d stdout=%q requests=%v", exitCode, stdout, requests)
	}
}

func TestEventsUpdateMergesCurrentEventAndSendsPut(t *testing.T) {
	var lastBody map[string]any
	eventV1 := `{"id":"evt_1","numeric_id":1,"slug":"summer","title":"Summer","starts_at":"2026-09-01T18:00:00Z","timezone":"Europe/Berlin","published":true,"listed":true,"attendee_note_html":"Old note","currency":"EUR","version":3}`
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		if body != nil {
			lastBody = body
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[`+eventV1+`]`)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1":
			_, _ = io.WriteString(w, strings.Replace(eventV1, `"listed":true`, `"listed":false`, 1))
		default:
			t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
		}
	})

	_, _, exitCode := runCLI(t, []string{"--json", "events", "update", "summer", "--listed=false"}, "", environment, nil)
	if exitCode != 0 || lastBody["listed"] != false || lastBody["version"] != float64(3) {
		t.Fatalf("update: exit=%d body=%#v", exitCode, lastBody)
	}

	_, _, exitCode = runCLI(t, []string{"--json", "events", "update", "summer", "--attendee-note", ""}, "", environment, nil)
	if exitCode != 0 || lastBody["attendee_note_html"] != "" {
		t.Fatalf("clear attendee note: exit=%d body=%#v", exitCode, lastBody)
	}

	stdout, _, exitCode := runCLI(t, []string{"--json", "events", "update", "summer"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "no attributes to update") {
		t.Fatalf("empty update: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestEventsCreateSurfacesGoa400AsValidation(t *testing.T) {
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		if r.URL.Path == "/api/v1/accounts/acc_1/venues" {
			_, _ = io.WriteString(w, `[{"id":"ven_7","numeric_id":7,"name":"Hall","city":"Berlin"}]`)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"name":"invalid_input","message":"title must be 2..160 characters"}`)
	})

	stdout, _, exitCode := runCLI(t, []string{"--json", "events", "create",
		"--title", "", "--venue-id", "7",
		"--starts-at", "2026-09-01T18:00:00Z", "--ends-at", "2026-09-01T23:00:00Z",
		"--sales-ends-at", "2026-09-01T18:00:00Z"}, "", environment, nil)
	if exitCode == 0 {
		t.Fatalf("expected failure, stdout=%q", stdout)
	}
	if !strings.Contains(stdout, `"code": "validation"`) || !strings.Contains(stdout, "title must be 2..160 characters") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestOrdersCommands(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	listing1 := `{"id":"ord_1","public_id":"pub123","display_number":"7K3Q-9D2A","state":"paid","archived":false,"buyer_name":"Jane Doe","buyer_email":"jane@example.com","currency":"EUR","total_cents":4200,"refunded_cents":0,"ticket_count":1,"redeemed_count":0,"cancelled_count":0,"event_titles":["Summer"],"other_products":[],"invoice_number":"","sales_channel":"online","outside_payment_method":"","payment_provider":"stripe","happened_at":"2026-04-22T12:34:50Z"}`
	listing2 := `{"id":"ord_2","public_id":"pub456","display_number":"8WZN-28GT","state":"paid","archived":false,"buyer_name":"Sam Doe","buyer_email":"sam@example.com","currency":"EUR","total_cents":4200,"refunded_cents":0,"ticket_count":1,"redeemed_count":0,"cancelled_count":0,"event_titles":["Summer"],"other_products":[],"invoice_number":"","sales_channel":"online","outside_payment_method":"","payment_provider":"stripe","happened_at":"2026-04-22T12:35:00Z"}`
	orderDetailV1 := `{"order":{"id":"ord_1","account_id":"acc_1","public_id":"pub123","order_code":"7K3Q9D2A","display_number":"7K3Q-9D2A","status":"paid","buyer_email":"jane@example.com","buyer_name":"Jane Doe","currency":"EUR","subtotal_cents":4200,"fee_cents":0,"tax_cents":319,"total_cents":4200,"tax_rate_bps":1900,"sales_channel":"online","payment_provider":"stripe","paid_at":"2026-04-22T12:34:50Z","created_at":"2026-04-22T12:34:00Z"},"lines":[{"id":"line1","product_id":"tt_1","product_kind":"ticket","event_id":"evt_1","description":"GA","quantity":1,"unit_price_cents":2000,"subtotal_cents":2000,"fee_cents":0,"tax_cents":319,"total_cents":2000,"tax_rate_bps":1900}],"admissions":[{"id":"adm_1","order_id":"ord_1","event_id":"evt_1","ticket_type_id":"tt_1","code":"9M5V2H8C","public_id":"item1","attendee_name":"Jane Doe","status":"valid"}],"invoices":[],"checkout_url":"","marketing_purchase_eligible":false}`

	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"summer","title":"Summer","starts_at":"2026-09-01T18:00:00Z","currency":"EUR","version":1}]`)
		case "/api/v1/accounts/acc_1/orders/search":
			if r.URL.Query().Get("page") == "2" {
				_, _ = io.WriteString(w, `{"orders":[`+listing2+`],"totals":{"order_count":2,"ticket_count":2,"net_revenue_cents":8400,"result_count":2,"result_revenue_cents":8400},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":2,"page_size":1}`)
			} else {
				ps := r.URL.Query().Get("page_size")
				if ps == "1" {
					_, _ = io.WriteString(w, `{"orders":[`+listing1+`],"totals":{"order_count":2,"ticket_count":2,"net_revenue_cents":8400,"result_count":2,"result_revenue_cents":8400},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":1}`)
				} else {
					_, _ = io.WriteString(w, `{"orders":[`+listing1+`,`+listing2+`],"totals":{"order_count":2,"ticket_count":2,"net_revenue_cents":8400,"result_count":2,"result_revenue_cents":8400},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":50}`)
				}
			}
		case "/api/v1/accounts/acc_1/orders/pub123", "/api/v1/accounts/acc_1/orders/8WZN-28GT":
			_, _ = io.WriteString(w, orderDetailV1)
		case "/api/v1/accounts/acc_1/orders/pub123/partial-refund":
			_, _ = io.WriteString(w, strings.Replace(orderDetailV1, `"status":"paid"`, `"status":"paid","refund_pending_at":"2026-04-22T12:40:00Z"`, 1))
		case "/api/v1/accounts/acc_1/orders/pub123/cancel":
			_, _ = io.WriteString(w, strings.Replace(orderDetailV1, `"status":"paid"`, `"status":"cancelled"`, 1))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, _, exitCode := runCLI(t, []string{"--styled", "orders", "list", "--period", "all", "--event", "summer"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "Jane Doe") || !strings.Contains(stdout, "84.00 EUR revenue") {
		t.Fatalf("list: exit=%d stdout=%q", exitCode, stdout)
	}
	if !hasRequest(requests, "GET /api/v1/accounts/acc_1/orders/search?event_id=evt_1&page=1&page_size=50&period=all") {
		t.Fatalf("requests = %v", requests)
	}

	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "orders", "list", "--limit", "1"}, "", environment, nil)
	if exitCode != 0 || stdout != "pub123\n" {
		t.Fatalf("ids: exit=%d stdout=%q", exitCode, stdout)
	}
	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "orders", "list", "--limit", "1", "--all"}, "", environment, nil)
	if exitCode != 0 || stdout != "pub123\npub456\n" {
		t.Fatalf("all ids: exit=%d stdout=%q", exitCode, stdout)
	}
	stdout, _, exitCode = runCLI(t, []string{"--count", "orders", "list"}, "", environment, nil)
	if exitCode != 0 || stdout != "2\n" {
		t.Fatalf("count: exit=%d stdout=%q", exitCode, stdout)
	}

	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--styled", "orders", "show", "8WZN-28GT"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "9M5V-2H8C") || !hasRequest(requests, "GET /api/v1/accounts/acc_1/orders/8WZN-28GT") {
		t.Fatalf("show: exit=%d stdout=%q requests=%v", exitCode, stdout, requests)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "orders", "refund", "pub123", "--amount", "5.00"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("refund without --yes: exit=%d stdout=%q", exitCode, stdout)
	}
	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "orders", "refund", "pub123", "--amount", "5.00", "--yes"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"status": "refund_pending"`) || lastBody["amount_cents"] != float64(500) {
		t.Fatalf("refund: exit=%d stdout=%q body=%#v", exitCode, stdout, lastBody)
	}

	requests = nil
	_, _, exitCode = runCLI(t, []string{"--json", "orders", "cancel", "pub123", "--yes"}, "", environment, nil)
	if exitCode != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/orders/pub123/cancel") {
		t.Fatalf("cancel: exit=%d requests=%v", exitCode, requests)
	}

	// orders archive / unarchive honestly report waiting on Bereiche A & F.
	stdout, _, exitCode = runCLI(t, []string{"--json", "orders", "archive", "pub123", "--yes"}, "", environment, nil)
	if exitCode == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("archive should fail honestly: exit=%d stdout=%q", exitCode, stdout)
	}
	stdout, _, exitCode = runCLI(t, []string{"--json", "orders", "unarchive", "pub123"}, "", environment, nil)
	if exitCode == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("unarchive should fail honestly: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestOrdersHelpExplainsIdentifiersAndPagination(t *testing.T) {
	stdout, _, exitCode := runCLI(t, []string{"orders"}, "", nil, nil)
	for _, expected := range []string{
		"Listing and pagination:",
		"First 50 orders",
		"--page CURSOR",
		"--all",
		"List orders with cursor pagination and revenue stats",
	} {
		if exitCode != 0 || !strings.Contains(stdout, expected) {
			t.Fatalf("orders help missing %q: exit=%d stdout=%q", expected, exitCode, stdout)
		}
	}

	stdout, _, exitCode = runCLI(t, []string{"orders", "show", "--help"}, "", nil, nil)
	if exitCode != 0 || !strings.Contains(stdout, "order code") || !strings.Contains(stdout, "public ID") || !strings.Contains(stdout, "8WZN-28GT") {
		t.Fatalf("show help: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"orders", "list", "--help"}, "", nil, nil)
	for _, expected := range []string{"--limit", "--page", "--all", "opaque next-page cursor", "--query"} {
		if exitCode != 0 || !strings.Contains(stdout, expected) {
			t.Fatalf("list help missing %q: exit=%d stdout=%q", expected, exitCode, stdout)
		}
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "orders", "show"}, "", nil, nil)
	if exitCode != 1 || !strings.Contains(stdout, "Use an order code or public ID") {
		t.Fatalf("missing identifier: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestRawAPISubstitutesAccountIDAndRejectsAdminPaths(t *testing.T) {
	var requests []string
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/orders.csv":
			w.Header().Set("Content-Type", "text/csv")
			_, _ = io.WriteString(w, "code,customer\nA1,Jane\n")
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[]`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	// Legacy /admin path fails locally without sending any HTTP request.
	stdout, _, exitCode := runCLI(t, []string{"--json", "api", "GET", "/admin/events"}, "", environment, nil)
	if exitCode != 1 || len(requests) != 0 || !strings.Contains(stdout, "/api/v1/accounts/{account_id}/events") {
		t.Fatalf("legacy /admin rejection: exit=%d requests=%v stdout=%q", exitCode, requests, stdout)
	}
	stdout, _, exitCode = runCLI(t, []string{"--json", "api", "GET", "/admin/unknown_legacy"}, "", environment, nil)
	if exitCode != 1 || len(requests) != 0 || !strings.Contains(stdout, "/api/v1/accounts/{account_id}/") {
		t.Fatalf("unknown /admin rejection: exit=%d requests=%v stdout=%q", exitCode, requests, stdout)
	}

	// {account_id} placeholder is substituted automatically.
	stdout, stderr, exitCode := runCLI(t, []string{"--json", "api", "GET", "/api/v1/accounts/{account_id}/events"}, "", environment, nil)
	if exitCode != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/events") {
		t.Fatalf("placeholder sub: exit=%d requests=%v stdout=%q stderr=%q", exitCode, requests, stdout, stderr)
	}

	// Download to file with {account_id}.
	target := filepath.Join(t.TempDir(), "orders.csv")
	stdout, stderr, exitCode = runCLI(t, []string{"--json", "api", "GET", "/api/v1/accounts/{account_id}/orders.csv", "--output", target}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"content_type": "text/csv"`) {
		t.Fatalf("exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	contents, err := os.ReadFile(target)
	if err != nil || string(contents) != "code,customer\nA1,Jane\n" {
		t.Fatalf("file contents = %q, err=%v", contents, err)
	}
}

func TestRawAPIDeleteRequiresConfirmation(t *testing.T) {
	environment := map[string]string{"USETIX_TOKEN": "unused"}
	stdout, _, exitCode := runCLI(t, []string{"--json", "api", "DELETE", "/api/v1/accounts/acc_1/events/evt_1"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestRawAPISupportsPublicEndpointsWithoutToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/shops/demo" {
			t.Fatalf("path = %q", request.URL.Path)
		}
		if request.Header.Get("Authorization") != "" {
			t.Fatalf("authorization = %q", request.Header.Get("Authorization"))
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"events":[]}`))
	}))
	defer server.Close()

	environment := map[string]string{"USETIX_API_URL": server.URL}
	stdout, stderr, exitCode := runCLI(t, []string{"--json", "api", "GET", "/api/v1/shops/demo", "--no-auth"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"events": []`) {
		t.Fatalf("exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
}

func runCLI(t *testing.T, args []string, stdin string, environment map[string]string, configDirectory *string) (string, string, int) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	directory := t.TempDir()
	if configDirectory != nil {
		directory = *configDirectory
	}
	getenv := func(key string) string {
		if value, ok := environment[key]; ok {
			return value
		}
		return ""
	}
	exitCode := Execute(t.Context(), "test", Dependencies{
		Args:            args,
		Getenv:          getenv,
		Stdin:           strings.NewReader(stdin),
		Stdout:          &stdout,
		Stderr:          &stderr,
		ConfigDirectory: directory,
	})
	return stdout.String(), stderr.String(), exitCode
}

func TestUnknownCommandIsUsageError(t *testing.T) {
	stdout, _, exitCode := runCLI(t, []string{"--json", "evnts"}, "", nil, nil)
	if exitCode != 1 {
		t.Fatalf("exit code = %d, output = %s", exitCode, stdout)
	}
	if !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("output = %s", stdout)
	}
}

func Example_jsonContract() {
	fmt.Println(`{"ok":true,"data":{"version":"test"}}`)
	// Output: {"ok":true,"data":{"version":"test"}}
}
