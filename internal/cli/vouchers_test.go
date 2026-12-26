package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1Voucher1 = `{"id":"vch_1","account_id":"acc_1","public_id":"VOUCHER1","code":"ABCD2345EFGH6789","currency":"EUR","initial_face_cents":5000,"initial_paid_cents":5000,"balance_cents":4500,"paid_remaining_cents":4500,"status":"active","source":"admin","block_reason":"","expires_at":"","version":1,"created_at":"2026-08-30T12:00:00Z","updated_at":"2026-08-30T12:05:00Z"}`
const v1Voucher2 = `{"id":"vch_2","account_id":"acc_1","public_id":"VOUCHER2","code":"WXYZ111122223333","currency":"EUR","initial_face_cents":5000,"initial_paid_cents":4000,"balance_cents":5000,"paid_remaining_cents":4000,"status":"active","source":"checkout","block_reason":"","expires_at":"","version":1,"created_at":"2026-08-30T12:00:00Z","updated_at":"2026-08-30T12:00:00Z"}`
const v1VoucherSummary = `{"count":2,"issued_cents":10000,"redeemed_cents":500,"outstanding_cents":9500,"sold_count":1,"sold_cents":5000,"bonus_cents":1000,"blocked_count":0}`
const v1VoucherTemplate1 = `{"id":"vt_1","public_id":"PRODUCT1","account_id":"acc_1","name":"Pay 50, get 75","description":"","amount_cents":5000,"min_amount_cents":0,"max_amount_cents":0,"bonus_bps":5000,"valid_days":720,"active":true,"version":1,"created_at":"2026-08-30T12:00:00Z","updated_at":"2026-08-30T12:00:00Z"}`

func TestVoucherCommandsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/vouchers/search":
			if r.URL.Query().Get("page") == "2" {
				_, _ = io.WriteString(w, `{"vouchers":[`+v1Voucher2+`],"summary":`+v1VoucherSummary+`,"currency":"EUR","total_count":2,"page":2,"page_size":1}`)
				return
			}
			_, _ = io.WriteString(w, `{"vouchers":[`+v1Voucher1+`],"summary":`+v1VoucherSummary+`,"currency":"EUR","total_count":2,"page":1,"page_size":1}`)
		case "/api/v1/accounts/acc_1/vouchers/lookup":
			_, _ = io.WriteString(w, `{"voucher":`+v1Voucher1+`,"available_cents":4500}`)
		case "/api/v1/accounts/acc_1/vouchers":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, v1Voucher1)
		case "/api/v1/accounts/acc_1/vouchers/VOUCHER1":
			_, _ = io.WriteString(w, `{"voucher":`+v1Voucher1+`,"entries":[{"id":"ve_1","kind":"redemption","amount_cents":-500,"balance_after_cents":4500,"created_at":"2026-08-30T12:05:00Z"}],"delivery":{"audience":"recipient","recipient_name":"Recipient","recipient_email":"recipient@example.com","scheduled_for":"2026-12-24T10:00:00Z","state":"scheduled","attempts":0}}`)
		case "/api/v1/accounts/acc_1/vouchers/VOUCHER1/adjust", "/api/v1/accounts/acc_1/vouchers/VOUCHER1/blocked":
			_, _ = io.WriteString(w, v1Voucher1)
		case "/api/v1/accounts/acc_1/vouchers/VOUCHER1/delivery/retry":
			_, _ = io.WriteString(w, `{"audience":"recipient","state":"pending","attempts":1}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List, pagination, count, report
	stdout, stderr, code := runCLI(t, []string{"--json", "vouchers", "list", "--status", "blocked"}, "", env, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, `"masked_code": "••••-6789"`) || !hasRequest(requests, "GET /api/v1/accounts/acc_1/vouchers/search?page=1&page_size=50&status=blocked") {
		t.Fatalf("list: %d %v %s %s", code, requests, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"--ids-only", "vouchers", "list", "--all", "--limit", "1"}, "", env, nil)
	if code != 0 || stdout != "VOUCHER1\nVOUCHER2\n" {
		t.Fatalf("all ids: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--count", "vouchers", "list", "--limit", "1"}, "", env, nil)
	if code != 0 || stdout != "2\n" {
		t.Fatalf("count: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--styled", "vouchers", "report"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Outstanding: 95.00 EUR") || !strings.Contains(stdout, "10.00 EUR bonus") {
		t.Fatalf("report: %d %q", code, stdout)
	}

	// Lookup by exact code via POST /vouchers/lookup
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "list", "--query", "ABCD-2345-EFGH-6789"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/vouchers/lookup") || lastBody["code"] != "ABCD-2345-EFGH-6789" {
		t.Fatalf("lookup: %d %v %#v %s", code, requests, lastBody, stdout)
	}

	// Show + retry-delivery
	stdout, _, code = runCLI(t, []string{"--styled", "vouchers", "show", "VOUCHER1"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "redemption") {
		t.Fatalf("show: %d %q", code, stdout)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "retry-delivery", "VOUCHER1", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/vouchers/VOUCHER1/delivery/retry") {
		t.Fatalf("retry delivery: %d %v %s", code, requests, stdout)
	}

	// Issue, adjust, block, unblock
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "issue", "--amount", "50.00", "--note", "Offline sale"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/vouchers") || lastBody["amount_cents"] != float64(5000) {
		t.Fatalf("issue: %d %v %#v %s", code, requests, lastBody, stdout)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "vouchers", "adjust", "VOUCHER1", "--direction", "debit", "--amount", "5.00", "--reason", "Correction", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/vouchers/VOUCHER1/adjust") || lastBody["delta_cents"] != float64(-500) {
		t.Fatalf("adjust: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "vouchers", "unblock", "VOUCHER1", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/vouchers/VOUCHER1/blocked") || lastBody["blocked"] != false {
		t.Fatalf("unblock: %d %v %#v", code, requests, lastBody)
	}
}

func TestVoucherProductsAndImportViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	tpl := v1VoucherTemplate1
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case "/api/v1/accounts/acc_1/voucher-templates":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, tpl)
				return
			}
			_, _ = io.WriteString(w, `[`+tpl+`]`)
		case "/api/v1/accounts/acc_1/voucher-templates/vt_1":
			tpl = strings.Replace(tpl, `"active":true`, `"active":false`, 1)
			_, _ = io.WriteString(w, tpl)
		case "/api/v1/accounts/acc_1/voucher-imports/upload":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"vi_1","public_id":"IMPORT1","status":"analyzed","rows_count":1,"valid_rows_count":1,"imported_rows_count":0,"validation_errors_json":"[]"}`)
		case "/api/v1/accounts/acc_1/voucher-imports/IMPORT1/applications":
			_, _ = io.WriteString(w, `{"id":"vi_1","public_id":"IMPORT1","status":"applied","rows_count":1,"valid_rows_count":1,"imported_rows_count":1,"validation_errors_json":"[]"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, _, code := runCLI(t, []string{"--styled", "vouchers", "products", "list"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Pay 50, get 75") || !strings.Contains(stdout, "+25.00 bonus") {
		t.Fatalf("products list: %d %q", code, stdout)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"--json", "vouchers", "products", "create", "--name", "Pay 50, get 75", "--amount", "75.00", "--purchase-price", "50.00", "--validity-months", "24"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/voucher-templates") || lastBody["amount_cents"] != float64(5000) || lastBody["bonus_bps"] != float64(5000) {
		t.Fatalf("product create: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "products", "update", "PRODUCT1", "--status", "archived", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/voucher-templates/vt_1") || !strings.Contains(stdout, `"status": "archived"`) {
		t.Fatalf("product archive: %d %v %s", code, requests, stdout)
	}

	// Remove-image honestly reports waiting on Paket 1/3
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "products", "remove-image", "PRODUCT1", "--yes"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("remove-image should fail honestly: %d %s", code, stdout)
	}

	// CSV upload + apply
	csvPath := filepath.Join(t.TempDir(), "vouchers.csv")
	_ = os.WriteFile(csvPath, []byte("code,amount\nTEST-ONE,25.00\n"), 0o600)
	requests = nil
	stdout, _, code = runCLI(t, []string{"--json", "vouchers", "import", csvPath, "--apply", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/voucher-imports/upload") || !hasRequest(requests, "POST /api/v1/accounts/acc_1/voucher-imports/IMPORT1/applications") {
		t.Fatalf("import: %d %v %s", code, requests, stdout)
	}
}
