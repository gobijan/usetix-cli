package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1WaitlistEntriesJSON = `[
  {"id":"wl_418","numeric_id":418,"account_id":"acc_1","event_id":"evt_1","kind":"places","email":"fan@example.com","name":"","quantity":1,"marketing_opt_in":false,"marketing_confirmed_at":"","status":"waiting","created_at":"2026-11-30T18:04:11Z","notified_at":""},
  {"id":"wl_419","numeric_id":419,"account_id":"acc_1","event_id":"evt_1","kind":"places","email":"second@example.com","name":"Ada","quantity":1,"marketing_opt_in":false,"marketing_confirmed_at":"","status":"notified","created_at":"2026-11-30T18:05:00Z","notified_at":"2026-12-01T09:00:00Z"}
]`

func TestEventsWaitlistViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	previewResp := `{"kind":"places","total_count":1,"notify_max":6,"preview_id":"3f9c88"}`
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if received != nil {
			lastBody = received
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case "/api/v1/accounts/acc_1/service-credit":
			_, _ = io.WriteString(w, `{"account":{"available_cents":2500,"currency":"EUR"}}`)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","waitlist_enabled":true,"waitlist_automatic":true}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/waitlist":
			_, _ = io.WriteString(w, v1WaitlistEntriesJSON)
		case "/api/v1/accounts/acc_1/events/evt_1/waitlist/wl_418":
			w.WriteHeader(http.StatusNoContent)
		case "/api/v1/accounts/acc_1/events/evt_1/waitlist/preview":
			_, _ = io.WriteString(w, previewResp)
		case "/api/v1/accounts/acc_1/events/evt_1/waitlist/notify":
			_, _ = io.WriteString(w, `[{"id":"wl_418","numeric_id":418,"status":"notified"}]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Show
	stdout, stderr, code := runCLI(t, []string{"--styled", "events", "waitlist", "show", "spring-showcase"}, "", env, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Spring Showcase") || !strings.Contains(stdout, "1 waiting · 0 unconfirmed · 1 notified") {
		t.Fatalf("show: %d %q %q", code, stdout, stderr)
	}

	// Entries with filter
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "entries", "spring-showcase", "--filter", "waiting", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "418\n" {
		t.Fatalf("entries waiting: %d %q", code, stdout)
	}

	// Remove requires --yes
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "remove", "spring-showcase", "418", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("remove without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "remove", "spring-showcase", "418", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/events/evt_1/waitlist/wl_418") {
		t.Fatalf("remove: %d %v %s", code, requests, stdout)
	}

	// Notify preview + send
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--json"}, "", env, nil)
	if code != 1 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/waitlist/preview") || !strings.Contains(stdout, "--yes") {
		t.Fatalf("notify preview: %d %v %s", code, requests, stdout)
	}
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--recipients", "6", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/waitlist/notify") || lastBody["preview_id"] != "3f9c88" {
		t.Fatalf("notify send: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	// Direct with explicit --preview-id skips preview POST
	requests = nil
	_, _, code = runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--recipients", "4", "--preview-id", "abc123", "--yes", "--json"}, "", env, nil)
	if code != 0 || hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/waitlist/preview") || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/waitlist/notify") {
		t.Fatalf("notify direct: %d %v", code, requests)
	}
}
