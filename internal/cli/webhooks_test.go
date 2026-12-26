package cli

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const v1Webhook42 = `{"id":"wh_42","numeric_id":42,"account_id":"acc_1","name":"CRM updates","scope":"account","url":"https://example.com/usetix","secret":"whsec_test_123","events":["order.paid","ticket.redeemed"],"active":true,"consecutive_failures":0,"first_failure_at":"","disabled_reason":"","created_at":"2026-09-08T12:00:00Z","updated_at":"2026-09-08T12:00:00Z"}`
const v1Delivery901 = `{"id":"del_901","numeric_id":901,"account_id":"acc_1","webhook_id":"wh_42","account_event_id":"ae_1","status":"failed","attempts":3,"next_attempt_at":"","last_status_code":500,"last_error":"500","delivered_at":"","created_at":"2026-12-01T10:00:00Z"}`

func TestWebhooksCRUDAndActivation(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/webhooks":
			_, _ = io.WriteString(w, `[`+v1Webhook42+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/webhooks":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, v1Webhook42)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/accounts/acc_1/webhooks/wh_42":
			_, _ = io.WriteString(w, v1Webhook42)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/webhooks/wh_42":
			_, _ = io.WriteString(w, `{"status":"deleted"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"webhooks", "list", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/webhooks") || !strings.Contains(stdout, `"webhooks"`) {
		t.Fatalf("list: %d %v %s %s", code, requests, stdout, stderr)
	}

	stdout, _, code = runCLI(t, []string{"webhooks", "list", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "42\n" {
		t.Fatalf("ids-only: %d %q", code, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"--styled", "webhooks", "show", "42"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "whsec_test_123") {
		t.Fatalf("show: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "create", "--name", "CRM updates", "--url", "https://example.com/usetix", "--action", "order.paid,ticket.redeemed", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/webhooks") {
		t.Fatalf("create: %d %v %s %s", code, requests, stdout, stderr)
	}
	wantCreate := map[string]any{
		"name":   "CRM updates",
		"url":    "https://example.com/usetix",
		"events": []any{"order.paid", "ticket.redeemed"},
	}
	if !reflect.DeepEqual(lastBody, wantCreate) {
		t.Fatalf("create body: got %#v, want %#v", lastBody, wantCreate)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "update", "42", "--pause", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/webhooks/wh_42") {
		t.Fatalf("update pause: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(lastBody["events"], []any{}) {
		t.Fatalf("pause body: %#v", lastBody)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "update", "42", "--pause", "--action", "order.paid", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 {
		t.Fatalf("pause+action should fail: %d %v %s", code, requests, stdout)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "activate", "42", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/webhooks/wh_42") || lastBody["active"] != true {
		t.Fatalf("activate: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "delete", "42", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("delete without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code = runCLI(t, []string{"webhooks", "delete", "42", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/webhooks/wh_42") {
		t.Fatalf("delete with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
}

func TestWebhooksEventsDeliveriesAndRedeliver(t *testing.T) {
	var requests []string
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/integrations/sample/order.paid":
			_, _ = io.WriteString(w, `[{"action":"order.paid","id":"evt_1"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/webhooks":
			_, _ = io.WriteString(w, `[`+v1Webhook42+`]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/webhooks/wh_42/deliveries":
			_, _ = io.WriteString(w, `[`+v1Delivery901+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/webhooks/wh_42/deliveries/del_901/redeliver":
			_, _ = io.WriteString(w, `{"id":"del_902","numeric_id":902,"status":"pending","attempts":1,"created_at":"2026-12-01T10:05:00Z"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"webhooks", "events", "--action", "order.paid", "--event", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/integrations/sample/order.paid?account_id=acc_1&event_slug=spring-showcase") {
		t.Fatalf("events: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "deliveries", "42", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "901\n" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/webhooks/wh_42/deliveries?limit=100") {
		t.Fatalf("deliveries: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "redeliver", "42", "901", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("redeliver without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code = runCLI(t, []string{"webhooks", "redeliver", "42", "901", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/webhooks/wh_42/deliveries/del_901/redeliver") {
		t.Fatalf("redeliver with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
}
