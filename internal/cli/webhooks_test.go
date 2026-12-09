package cli

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const webhookJSON = `{
  "id":42,
  "name":"CRM updates",
  "url":"https://example.com/usetix",
  "active":true,
  "scope":"account",
  "subscribed_actions":["order.paid","ticket.redeemed"],
  "created_at":"2026-09-08T12:00:00Z",
  "updated_at":"2026-09-08T12:00:00Z",
  "signing_secret":"whsec_test_123"
}`

const webhookListJSON = `{"webhooks":[{"id":42,"name":"CRM updates","url":"https://example.com/usetix","active":true,"scope":"account","subscribed_actions":["order.paid"],"created_at":"2026-09-08T12:00:00Z","updated_at":"2026-09-08T12:00:00Z"}]}`

const webhookDeliveriesJSON = `{"deliveries":[{"id":901,"state":"errored","attempts_count":3,"next_attempt_at":null,"response":{"status":500},"created_at":"2026-12-01T10:00:00Z","redelivery_of_id":null}]}`

func TestWebhooksCRUDAndActivation(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		lastBody = received
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/webhooks.json":
			_, _ = io.WriteString(w, webhookListJSON)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/webhooks/42.json":
			_, _ = io.WriteString(w, webhookJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/webhooks.json":
			w.Header().Set("Location", "https://app.usetix.io/admin/webhooks/42")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, webhookJSON)
		case r.Method == http.MethodPatch && r.URL.Path == "/admin/webhooks/42.json":
			_, _ = io.WriteString(w, webhookJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/webhooks/42/activation.json":
			_, _ = io.WriteString(w, webhookJSON)
		case r.Method == http.MethodDelete && r.URL.Path == "/admin/webhooks/42.json":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"webhooks", "list", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"GET /admin/webhooks.json"}) {
		t.Fatalf("list: %d %v %s %s", code, requests, stdout, stderr)
	}
	assertGuestListJSON(t, stdout, webhookListJSON)

	stdout, _, code = runCLI(t, []string{"webhooks", "list", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "42\n" {
		t.Fatalf("ids-only: %d %q", code, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"--styled", "webhooks", "show", "42"}, "", env, nil)
	if code != 0 || !reflect.DeepEqual(requests, []string{"GET /admin/webhooks/42.json"}) || !strings.Contains(stdout, "whsec_test_123") {
		t.Fatalf("show: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "create", "--name", "CRM updates", "--url", "https://example.com/usetix", "--action", "order.paid,ticket.redeemed", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/webhooks.json"}) {
		t.Fatalf("create: %d %v %s %s", code, requests, stdout, stderr)
	}
	wantCreate := map[string]any{
		"webhook": map[string]any{
			"name":               "CRM updates",
			"url":                "https://example.com/usetix",
			"subscribed_actions": []any{"order.paid", "ticket.redeemed"},
		},
	}
	if !reflect.DeepEqual(lastBody, wantCreate) {
		t.Fatalf("create body: got %#v, want %#v", lastBody, wantCreate)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "update", "42", "--pause", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"PATCH /admin/webhooks/42.json"}) {
		t.Fatalf("update pause: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(lastBody, map[string]any{"webhook": map[string]any{"subscribed_actions": []any{}}}) {
		t.Fatalf("pause body: %#v", lastBody)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "update", "42", "--pause", "--action", "order.paid", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 {
		t.Fatalf("pause+action should fail: %d %v %s", code, requests, stdout)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"webhooks", "activate", "42", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/webhooks/42/activation.json"}) {
		t.Fatalf("activate: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "delete", "42", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("delete without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code = runCLI(t, []string{"webhooks", "delete", "42", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"DELETE /admin/webhooks/42.json"}) {
		t.Fatalf("delete with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
}

func TestWebhooksEventsDeliveriesAndRedeliver(t *testing.T) {
	var requests []string
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/webhook_events.json":
			_, _ = io.WriteString(w, `{"events":[{"action":"order.paid","id":"evt_1"}]}`)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/webhooks/42/deliveries.json":
			_, _ = io.WriteString(w, webhookDeliveriesJSON)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/webhooks/42/deliveries/901/redelivery.json":
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, `{"id":902,"state":"pending","redelivery_of_id":901}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"webhooks", "events", "--action", "order.paid", "--event", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"GET /admin/webhook_events.json?action_name=order.paid&event_slug=spring-showcase"}) {
		t.Fatalf("events: %d %v %s %s", code, requests, stdout, stderr)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "deliveries", "42", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "901\n" || !reflect.DeepEqual(requests, []string{"GET /admin/webhooks/42/deliveries.json"}) {
		t.Fatalf("deliveries: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"webhooks", "redeliver", "42", "901", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("redeliver without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code = runCLI(t, []string{"webhooks", "redeliver", "42", "901", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/webhooks/42/deliveries/901/redelivery.json"}) {
		t.Fatalf("redeliver with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
}
