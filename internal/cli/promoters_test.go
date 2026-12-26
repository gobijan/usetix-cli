package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1PromoCode17 = `{"id":"pc_17","numeric_id":17,"account_id":"acc_1","event_id":"","code":"LISA","discount_kind":"percentage_bps","discount_value":0,"min_subtotal_cents":0,"max_redemptions":0,"has_max_redemptions":false,"max_per_customer":null,"has_max_per_customer":false,"redemptions_count":0,"starts_at":"","ends_at":"","active":true,"version":2,"created_at":"2026-09-09T12:00:00Z","updated_at":"2026-09-09T12:00:00Z"}`

func TestPromoCodesViaV1AndPromotersHonestError(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_7","numeric_id":7,"slug":"friday","title":"Friday"}]`)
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
		{[]string{"--json", "promo-codes", "list"}, `"promo_codes"`},
		{[]string{"--json", "promo-codes", "show", "17"}, `"code": "LISA"`},
		{[]string{"--count", "promo-codes", "list"}, "1\n"},
		{[]string{"--ids-only", "promo-codes", "list"}, "17\n"},
	} {
		stdout, stderr, code := runCLI(t, tc.args, "", env, nil)
		if code != 0 || stderr != "" || !strings.Contains(stdout, tc.contains) {
			t.Fatalf("%v code=%d stdout=%s stderr=%s", tc.args, code, stdout, stderr)
		}
	}

	// Create with event
	requests = nil
	stdout, stderr, code := runCLI(t, []string{"--json", "promo-codes", "create", "--code", "LISA", "--event", "friday", "--discount-amount", "10"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/promo-codes") || lastBody["event_id"] != "evt_7" || lastBody["discount_value"] != float64(1000) {
		t.Fatalf("create: code=%d requests=%v body=%#v stdout=%s stderr=%s", code, requests, lastBody, stdout, stderr)
	}

	// Update, deactivate, reactivate
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "promo-codes", "update", "17", "--discount-amount", "15"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/promo-codes/pc_17") || lastBody["discount_value"] != float64(1500) || lastBody["version"] != float64(2) {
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

	// Promoters report & --promoter assignment honestly report waiting on Paket 11
	stdout, _, code = runCLI(t, []string{"--json", "promoters", "list"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("promoters list should fail honestly: %d %s", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--json", "promo-codes", "create", "--code", "LISA", "--promoter", "42"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("create with --promoter should fail honestly: %d %s", code, stdout)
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
