package cli

import (
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const waitlistJSON = `{
  "event":{"slug":"spring-showcase","title":"Spring Showcase"},
  "enabled":true,
  "automatic":true,
  "open_for":"places",
  "counts":{"waiting":12,"unconfirmed":3,"notified":6},
  "next_notice":{
    "count":6,
    "waiting_for":"places",
    "price_per_email":{"amount":"0.02","currency":"EUR"},
    "cost":{"amount":"0.12","currency":"EUR"},
    "available_credit":{"amount":"25.00","currency":"EUR"},
    "blocker":null,
    "preview_id":"3f9c88"
  }
}`

const waitlistEntriesPage1JSON = `{
  "entries":[
    {"id":418,"email":"fan@example.com","name":null,"customer_id":9021,"status":"waiting","waiting_for":"places","joined_at":"2026-11-30T18:04:11Z","notified_at":null}
  ],
  "next_page":"cursor-2"
}`

const waitlistEntriesPage2JSON = `{
  "entries":[
    {"id":419,"email":"second@example.com","name":"Ada","customer_id":9022,"status":"notified","waiting_for":"places","joined_at":"2026-11-30T18:05:00Z","notified_at":"2026-12-01T09:00:00Z"}
  ],
  "next_page":null
}`

const waitlistNoticePreviewJSON = `{
  "count":6,
  "waiting_for":"places",
  "price_per_email":{"amount":"0.02","currency":"EUR"},
  "cost":{"amount":"0.12","currency":"EUR"},
  "available_credit":{"amount":"25.00","currency":"EUR"},
  "blocker":null,
  "preview_id":"3f9c88"
}`

const waitlistNoticeBlockedJSON = `{
  "count":0,
  "waiting_for":"places",
  "price_per_email":{"amount":"0.02","currency":"EUR"},
  "cost":{"amount":"0.00","currency":"EUR"},
  "available_credit":{"amount":"0.00","currency":"EUR"},
  "blocker":"insufficient_credit",
  "preview_id":null
}`

func TestEventsWaitlistShowEntriesAndRemove(t *testing.T) {
	var requests []string
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/events/spring-showcase/waitlist.json":
			_, _ = io.WriteString(w, waitlistJSON)
		case r.Method == http.MethodGet && r.URL.Path == "/admin/events/spring-showcase/waitlist/entries.json":
			if r.URL.Query().Get("page") == "cursor-2" {
				_, _ = io.WriteString(w, waitlistEntriesPage2JSON)
			} else {
				_, _ = io.WriteString(w, waitlistEntriesPage1JSON)
			}
		case r.Method == http.MethodDelete && r.URL.Path == "/admin/events/spring-showcase/waitlist/entries/418.json":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"events", "waitlist", "show", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"GET /admin/events/spring-showcase/waitlist.json"}) {
		t.Fatalf("show json: %d %v %s %s", code, requests, stdout, stderr)
	}
	assertGuestListJSON(t, stdout, waitlistJSON)

	stdout, _, code = runCLI(t, []string{"--styled", "events", "waitlist", "show", "spring-showcase"}, "", env, nil)
	for _, want := range []string{"Spring Showcase", "(spring-showcase)", "on (automatic)", "12 waiting · 3 unconfirmed · 6 notified", "cost 0.12 EUR"} {
		if code != 0 || !strings.Contains(stdout, want) {
			t.Fatalf("show styled: %d %q missing %q", code, stdout, want)
		}
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "entries", "spring-showcase", "--filter", "waiting", "--all", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "418\n419\n" || !reflect.DeepEqual(requests, []string{
		"GET /admin/events/spring-showcase/waitlist/entries.json?filter=waiting",
		"GET /admin/events/spring-showcase/waitlist/entries.json?filter=waiting&page=cursor-2",
	}) {
		t.Fatalf("entries --all: %d %v %q", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "entries", "spring-showcase", "--filter", "bogus", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--filter") {
		t.Fatalf("invalid filter: %d %v %s", code, requests, stdout)
	}

	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "remove", "spring-showcase", "418", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("remove without --yes: %d %v %s", code, requests, stdout)
	}

	stdout, stderr, code = runCLI(t, []string{"events", "waitlist", "remove", "spring-showcase", "418", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"DELETE /admin/events/spring-showcase/waitlist/entries/418.json"}) {
		t.Fatalf("remove with --yes: %d %v %s %s", code, requests, stdout, stderr)
	}
}

func TestEventsWaitlistNotifyPreviewsAndSends(t *testing.T) {
	previewPayload := waitlistNoticePreviewJSON
	var requests []string
	var body map[string]any
	_, env := ticketUpgradeServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		body = received
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/admin/events/spring-showcase/waitlist/notice/new.json":
			_, _ = io.WriteString(w, previewPayload)
		case r.Method == http.MethodPost && r.URL.Path == "/admin/events/spring-showcase/waitlist/notice.json":
			w.Header().Set("Location", "https://app.usetix.io/admin/campaigns/55")
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":55,"status":"queued"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Without --yes: previews cost and refuses to send.
	stdout, _, code := runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--json"}, "", env, nil)
	if code != 1 || !reflect.DeepEqual(requests, []string{"GET /admin/events/spring-showcase/waitlist/notice/new.json"}) || !strings.Contains(stdout, "0.12 EUR") {
		t.Fatalf("notify preview: %d %v %s", code, requests, stdout)
	}

	// With --yes: previews to get preview_id, then sends.
	requests = nil
	stdout, stderr, code := runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--recipients", "6", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{
		"GET /admin/events/spring-showcase/waitlist/notice/new.json?count=6",
		"POST /admin/events/spring-showcase/waitlist/notice.json",
	}) {
		t.Fatalf("notify send: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(body, map[string]any{"count": float64(6), "preview_id": "3f9c88"}) {
		t.Fatalf("notify body: %#v", body)
	}

	// With explicit --preview-id and --recipients and --yes: skips preview GET and posts directly.
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--recipients", "4", "--preview-id", "abc123", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !reflect.DeepEqual(requests, []string{"POST /admin/events/spring-showcase/waitlist/notice.json"}) {
		t.Fatalf("notify direct preview_id: %d %v %s %s", code, requests, stdout, stderr)
	}
	if !reflect.DeepEqual(body, map[string]any{"count": float64(4), "preview_id": "abc123"}) {
		t.Fatalf("notify direct body: %#v", body)
	}

	// Blocked preview refuses to send even with --yes.
	previewPayload = waitlistNoticeBlockedJSON
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "waitlist", "notify", "spring-showcase", "--yes", "--json"}, "", env, nil)
	if code != 1 || !reflect.DeepEqual(requests, []string{"GET /admin/events/spring-showcase/waitlist/notice/new.json"}) || !strings.Contains(stdout, "insufficient_credit") {
		t.Fatalf("notify blocked: %d %v %s", code, requests, stdout)
	}
}
