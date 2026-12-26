package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1PromoCode17 = `{"id":"pc_17","numeric_id":17,"account_id":"acc_1","event_id":"evt_7","promoter_membership_id":"mb_42","code":"LISA","discount_kind":"percentage_bps","discount_value":0,"min_subtotal_cents":0,"max_redemptions":0,"has_max_redemptions":false,"max_per_customer":null,"has_max_per_customer":false,"redemptions_count":0,"starts_at":"","ends_at":"","active":true,"version":2,"created_at":"2026-09-09T12:00:00Z","updated_at":"2026-09-09T12:00:00Z"}`

func TestPromoCodesAndPromotersReportViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	var lastReportQuery string
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_7","numeric_id":7,"slug":"friday","title":"Friday"}]`)
		case "/api/v1/accounts/acc_1/members":
			if r.URL.Query().Get("removed") == "true" {
				_, _ = io.WriteString(w, `[]`)
				return
			}
			_, _ = io.WriteString(w, `[{"id":"mb_42","numeric_id":42,"user_numeric_id":99,"account_id":"acc_1","user_id":"usr_99","role":"promoter","active":true,"user_email":"lisa@example.org","user_name":"Lisa","created_at":"2026-09-01T10:00:00Z","administrable":true}]`)
		case "/api/v1/accounts/acc_1/promoters/report":
			lastReportQuery = r.URL.RawQuery
			_, _ = io.WriteString(w, `{"currency":"EUR","period":"month","selected_event_id":"evt_7","events":[],"tickets_sold":12,"net_revenue_cents":36000,"active_promoters":1,"selling_promoters":1,"all_tickets":24,"share_percent":50,"promoters":[{"membership_id":"mb_42","membership_numeric_id":42,"user_id":"usr_99","name":"Lisa","email":"lisa@example.org","role":"promoter","active":true,"rank":1,"tickets_sold":12,"net_revenue_cents":36000,"codes":[{"code_id":"pc_17","code_numeric_id":17,"code":"LISA","event_numeric_id":7,"program_id":"","program_name":"","active":true,"removed":false,"program_paused":false,"program_archived":false,"available":true,"redemptions_count":6,"discount_kind":"percentage_bps","discount_value":1000,"share_path":"/s/klangwerk/events/friday?promo=LISA","tickets_sold":12,"net_revenue_cents":36000}]}]}`)
		case "/api/v1/accounts/acc_1/promo-codes":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1PromoCode17)
				return
			}
			_, _ = io.WriteString(w, `[`+v1PromoCode17+`]`)
		case "/api/v1/accounts/acc_1/promo-codes/pc_17":
			_, _ = io.WriteString(w, v1PromoCode17)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List, count, ids-only, show
	for _, tc := range []struct {
		args     []string
		contains string
	}{
		{[]string{"--json", "promo-codes", "list"}, `"promoter_membership_id": 42`},
		{[]string{"--json", "promo-codes", "list"}, `/s/klangwerk/events/friday?promo=LISA`},
		{[]string{"--json", "promo-codes", "show", "17"}, `"code": "LISA"`},
		{[]string{"--json", "promo-codes", "show", "17"}, `/s/klangwerk/events/friday?promo=LISA`},
		{[]string{"--count", "promo-codes", "list"}, "1\n"},
		{[]string{"--ids-only", "promo-codes", "list"}, "17\n"},
	} {
		stdout, stderr, code := runCLI(t, tc.args, "", env, nil)
		if code != 0 || stderr != "" || !strings.Contains(stdout, tc.contains) {
			t.Fatalf("%v code=%d stdout=%s stderr=%s", tc.args, code, stdout, stderr)
		}
	}

	// Create with event + promoter assignment
	requests = nil
	stdout, stderr, code := runCLI(t, []string{"--json", "promo-codes", "create", "--code", "LISA", "--event", "friday", "--promoter", "42", "--discount-amount", "10"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/promo-codes") || lastBody["event_id"] != "evt_7" || lastBody["promoter_membership_id"] != "mb_42" || lastBody["discount_value"] != float64(1000) {
		t.Fatalf("create: code=%d requests=%v body=%#v stdout=%s stderr=%s", code, requests, lastBody, stdout, stderr)
	}

	// Update, clear promoter, deactivate, reactivate
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "promo-codes", "update", "17", "--discount-amount", "15", "--promoter", "0"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/promo-codes/pc_17") || lastBody["discount_value"] != float64(1500) || lastBody["promoter_membership_id"] != "" || lastBody["version"] != float64(2) {
		t.Fatalf("update: code=%d requests=%v body=%#v stdout=%s", code, requests, lastBody, stdout)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "promo-codes", "deactivate", "17", "--yes"}, "", env, nil)
	if code != 0 || lastBody["active"] != false {
		t.Fatalf("deactivate: code=%d body=%#v", code, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "promo-codes", "reactivate", "17", "--yes"}, "", env, nil)
	if code != 0 || lastBody["active"] != true {
		t.Fatalf("reactivate: code=%d body=%#v", code, lastBody)
	}

	// Promoters report with event & period filters, plus --count and --ids-only
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"--json", "promoters", "list", "--event", "friday", "--period", "month"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/promoters/report") || !strings.Contains(lastReportQuery, "event_id=evt_7") || !strings.Contains(lastReportQuery, "period=month") {
		t.Fatalf("promoters list: code=%d requests=%v query=%q stdout=%s stderr=%s", code, requests, lastReportQuery, stdout, stderr)
	}
	if !strings.Contains(stdout, `"membership_id": 42`) || !strings.Contains(stdout, `"tickets_sold": 12`) || !strings.Contains(stdout, `"amount": "360.00"`) || !strings.Contains(stdout, `/s/klangwerk/events/friday?promo=LISA`) {
		t.Fatalf("promoters list body: %s", stdout)
	}
	stdout, _, code = runCLI(t, []string{"--ids-only", "promoters", "list"}, "", env, nil)
	if code != 0 || stdout != "42\n" {
		t.Fatalf("promoters list --ids-only: code=%d stdout=%q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--count", "promoters", "list"}, "", env, nil)
	if code != 0 || stdout != "1\n" {
		t.Fatalf("promoters list --count: code=%d stdout=%q", code, stdout)
	}
}

func TestInvalidPromoterCommandsDoNotCallAPI(t *testing.T) {
	_, env := v1TestServer(t, func(_ http.ResponseWriter, r *http.Request, _ map[string]any) {
		t.Errorf("unexpected API request %s %s", r.Method, r.URL.Path)
	})
	for _, args := range [][]string{
		{"team", "invite", "lisa@example.org", "--role", "promoter", "--event", "friday"},
		{"promoters", "list", "--period", "yesterday"},
		{"promo-codes", "create", "--promoter", "42"},
		{"promo-codes", "update", "17"},
		{"promo-codes", "update", "17", "--promoter", "-1"},
		{"promo-codes", "show", "0"},
		{"promo-codes", "deactivate", "17"},
		{"promo-codes", "reactivate", "17"},
	} {
		_, _, code := runCLI(t, append([]string{"--json"}, args...), "", env, nil)
		if code != 1 {
			t.Errorf("%v exit=%d", args, code)
		}
	}
}

func TestPromotersListCoOrganizerNoMembers403AndReloadErrorPropagation(t *testing.T) {
	// Co-organizer receives 403 on /members, yet promoters list succeeds with real numeric IDs from /promoters/report.
	_, envCoOrg := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/members":
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"error":"forbidden"}`)
		case "/api/v1/accounts/acc_1/promoters/report":
			_, _ = io.WriteString(w, `{"currency":"EUR","period":"all","selected_event_id":"","events":[],"tickets_sold":3,"net_revenue_cents":9000,"active_promoters":1,"selling_promoters":1,"all_tickets":10,"share_percent":30,"promoters":[{"membership_id":"mb_77","membership_numeric_id":77,"user_id":"usr_77","name":"Mira","email":"mira@example.org","role":"promoter","active":true,"rank":1,"tickets_sold":3,"net_revenue_cents":9000,"codes":[{"code_id":"pc_33","code_numeric_id":33,"code":"MIRA","event_numeric_id":9,"program_id":"","program_name":"","active":true,"removed":false,"program_paused":false,"program_archived":false,"available":true,"redemptions_count":3,"discount_kind":"percentage_bps","discount_value":1000,"share_path":"/s/klangwerk/events/tango?promo=MIRA","tickets_sold":3,"net_revenue_cents":9000}]}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	stdout, stderr, code := runCLI(t, []string{"--json", "promoters", "list"}, "", envCoOrg, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"membership_id": 77`) || !strings.Contains(stdout, `"id": 33`) || !strings.Contains(stdout, `"event_id": 9`) {
		t.Fatalf("co-org promoters list: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"--ids-only", "promoters", "list"}, "", envCoOrg, nil)
	if code != 0 || stdout != "77\n" {
		t.Fatalf("co-org promoters --ids-only: code=%d stdout=%q", code, stdout)
	}

	// If server omits numeric IDs and fallback /members returns 500, CLI propagates the error instead of returning 0.
	_, envErr := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/promoters/report":
			_, _ = io.WriteString(w, `{"currency":"EUR","period":"all","selected_event_id":"","events":[],"tickets_sold":1,"net_revenue_cents":1000,"active_promoters":1,"selling_promoters":1,"all_tickets":1,"share_percent":100,"promoters":[{"membership_id":"mb_77","user_id":"usr_77","name":"Mira","email":"mira@example.org","role":"promoter","active":true,"rank":1,"tickets_sold":1,"net_revenue_cents":1000,"codes":[]}]}`)
		case "/api/v1/accounts/acc_1/members":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, `{"error":"boom"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	stdout, _, code = runCLI(t, []string{"--json", "promoters", "list"}, "", envErr, nil)
	if code == 0 || strings.Contains(stdout, `"membership_id": 0`) {
		t.Fatalf("expected fallback reload error propagated, got code=%d stdout=%s", code, stdout)
	}

	// Unmigrated commands report cleanly without internal package/area labels (C14).
	stdout, _, code = runCLI(t, []string{"--json", "orders", "archive", "ord_1", "--yes"}, "", envCoOrg, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") || strings.Contains(stdout, "Paket") || strings.Contains(stdout, "Bereiche") {
		t.Fatalf("expected clean unmigrated error without internal labels, got code=%d stdout=%s", code, stdout)
	}
}
