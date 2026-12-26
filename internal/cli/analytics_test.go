package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestAnalyticsCommands(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	pubV1 := `{"id":"pub_42","numeric_id":42,"account_id":"acc_1","event_id":"evt_1","creator_user_id":"usr_1","token":"secret","period":"30","start_on":"2026-08-01","end_on":"2026-08-30","expires_at":"2026-09-06T12:00:00Z","branded":false,"report_url":"https://tickets.example/reports/secret","pdf_url":"https://tickets.example/reports/secret.pdf","created_at":"2026-08-30T12:00:00Z"}`
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"summer","title":"Summer"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/analytics/publications":
			_, _ = io.WriteString(w, `[`+pubV1+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/analytics/publications":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, pubV1)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/analytics/publications/pub_42":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, _, exitCode := runCLI(t, []string{"--styled", "analytics", "shares"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "Summer") || !strings.Contains(stdout, "/reports/secret") {
		t.Fatalf("list: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "analytics", "shares"}, "", environment, nil)
	if exitCode != 0 || stdout != "42\n" {
		t.Fatalf("ids: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--count", "analytics", "shares"}, "", environment, nil)
	if exitCode != 0 || stdout != "1\n" {
		t.Fatalf("count: exit=%d stdout=%q", exitCode, stdout)
	}

	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "analytics", "share", "--period", "custom", "--start-on", "2026-08-01", "--end-on", "2026-08-30", "--event", "summer", "--expires-in", "7", "--branded=false"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"public_url": "https://tickets.example/reports/secret"`) {
		t.Fatalf("create: exit=%d stdout=%q", exitCode, stdout)
	}
	if lastBody["period"] != "custom" || lastBody["start_on"] != "2026-08-01" || lastBody["end_on"] != "2026-08-30" || lastBody["event_ref"] != "summer" || lastBody["expires_in_days"] != float64(7) || lastBody["branded"] != false {
		t.Fatalf("create body = %#v", lastBody)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "analytics", "revoke", "42"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
		t.Fatalf("revoke without --yes: exit=%d stdout=%q", exitCode, stdout)
	}

	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "analytics", "revoke", "42", "--yes"}, "", environment, nil)
	if exitCode != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/analytics/publications/pub_42") {
		t.Fatalf("revoke: exit=%d stdout=%q requests=%v", exitCode, stdout, requests)
	}
}

func TestAnalyticsShareValidatesPeriodAndExpiry(t *testing.T) {
	environment := map[string]string{"USETIX_TOKEN": "unused"}
	for _, args := range [][]string{
		{"--json", "analytics", "share", "--period", "all"},
		{"--json", "analytics", "share", "--expires-in", "365"},
		{"--json", "analytics", "share", "--period", "custom"},
		{"--json", "analytics", "share", "--period", "custom", "--start-on", "08/01/2026", "--end-on", "2026-08-30"},
		{"--json", "analytics", "share", "--period", "30", "--start-on", "2026-08-01"},
	} {
		stdout, _, exitCode := runCLI(t, args, "", environment, nil)
		if exitCode != 1 || !strings.Contains(stdout, `"code": "usage"`) {
			t.Fatalf("args=%v exit=%d stdout=%q", args, exitCode, stdout)
		}
	}
}
