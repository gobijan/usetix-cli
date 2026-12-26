package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1EventArrivalsJSON = `{
  "event_id":"evt_1","event_slug":"club-night","event_title":"Club Night",
  "generated_at":"2026-09-08T20:30:00Z","timezone":"Europe/Berlin","live":true,"interval_minutes":15,
  "total_count":1000,"redeemed_count":417,"remaining_count":583,"arrival_rate_pct":41.7,
  "peak":{"starts_at":"2026-09-08T19:30:00Z","ends_at":"2026-09-08T19:45:00Z","redeemed_count":57},
  "intervals":[{"starts_at":"2026-09-08T19:30:00Z","ends_at":"2026-09-08T19:45:00Z","redeemed_count":57}]
}`

func TestEventArrivalsCommand(t *testing.T) {
	var requests []string
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/arrivals":
			_, _ = io.WriteString(w, v1EventArrivalsJSON)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"events", "arrivals", "club-night", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/events/evt_1/arrivals") {
		t.Fatalf("code=%d requests=%v stdout=%q stderr=%q", code, requests, stdout, stderr)
	}
	for _, want := range []string{`"slug": "club-night"`, `"redeemed_count": 417`, `"redemption_rate": 41.7`} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("json missing %q: %s", want, stdout)
		}
	}

	stdout, _, code = runCLI(t, []string{"events", "arrivals", "club-night", "--styled", "--intervals"}, "", env, nil)
	for _, text := range []string{"LIVE", "417 checked in / 1000", "41.7%", "583 outstanding", "2026-09-08 22:30 +02:00", "21:30 +02:00"} {
		if code != 0 || !strings.Contains(stdout, text) {
			t.Fatalf("missing %q in %q (code %d)", text, stdout, code)
		}
	}

	stdout, _, code = runCLI(t, []string{"events", "arrivals", "club-night", "--count"}, "", env, nil)
	if code != 0 || stdout != "417\n" {
		t.Fatalf("count=%q code=%d", stdout, code)
	}
}

func TestEventArrivalsErrorsAndTerminalSafety(t *testing.T) {
	status := http.StatusNotFound
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		if r.URL.Path == "/api/v1/accounts/acc_1/events" {
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night"}]`)
			return
		}
		w.WriteHeader(status)
		if status == http.StatusOK {
			_, _ = io.WriteString(w, strings.Replace(v1EventArrivalsJSON, "Club Night", `Club\u001b[2J Night`, 1))
		} else {
			_, _ = io.WriteString(w, `{"name":"not_found","message":"Report unavailable"}`)
		}
	})
	stdout, stderr, code := runCLI(t, []string{"events", "arrivals", "club-night", "--json"}, "", env, nil)
	if code == 0 || strings.Contains(stdout+stderr, "test-token") {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	status = http.StatusOK
	stdout, _, code = runCLI(t, []string{"events", "arrivals", "club-night", "--styled"}, "", env, nil)
	if code != 0 || strings.Contains(stdout, "\x1b[2J") {
		t.Fatalf("unsafe output %q", stdout)
	}
}
