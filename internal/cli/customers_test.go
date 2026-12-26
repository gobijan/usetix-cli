package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1Customer17 = `{"id":"cust_17","numeric_id":17,"account_id":"acc_1","email":"anna@example.com","salutation":"ms","title":"Dr.","name":"Anna Schmidt","company":"Acme GmbH","phone":"+49 30 1234567","email_marketable":true,"email_marketing_status":"subscribed","marketing_opt_in_at":"2026-04-22T12:34:50Z","created_at":"2026-04-22T12:34:50Z","updated_at":"2026-04-22T12:34:50Z"}`
const v1Customer18 = `{"id":"cust_18","numeric_id":18,"account_id":"acc_1","email":"buyer@example.com","salutation":"","title":"","name":"","company":"","phone":"","email_marketable":false,"email_marketing_status":"not_subscribed","marketing_opt_in_at":"","created_at":"2026-04-23T09:00:00Z","updated_at":"2026-04-23T09:00:00Z"}`

func TestCustomerListCommand(t *testing.T) {
	var queries []string
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/customers/search":
			queries = append(queries, r.URL.RawQuery)
			if r.URL.Query().Get("page") == "2" {
				_, _ = io.WriteString(w, `{"customers":[{"customer":`+v1Customer18+`,"order_count":0,"spent_cents":0}],"customer_count":2,"marketable_count":1,"spent_cents":12600,"any_customers":true,"currency":"EUR","timezone":"Europe/Berlin","page":2,"page_size":1}`)
				return
			}
			_, _ = io.WriteString(w, `{"customers":[{"customer":`+v1Customer17+`,"order_count":1,"spent_cents":12600}],"customer_count":2,"marketable_count":1,"spent_cents":12600,"any_customers":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":1}`)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--styled", "customers", "list", "--event", "spring-showcase", "--query", "acme", "--marketing-only", "--period", "all", "--limit", "1"}, "", environment, nil)
	if exitCode != 0 || stderr != "" {
		t.Fatalf("styled: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	for _, expected := range []string{"Dr. Anna Schmidt", "anna@example.com", "Acme GmbH", "126.00 EUR", "2 customers · 126.00 EUR spent", "Continue with --page "} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("styled output %q does not contain %q", stdout, expected)
		}
	}
	for _, value := range []string{"event_id=evt_1", "page_size=1", "marketing_only=true", "period=all", "query=acme"} {
		if !strings.Contains(queries[0], value) {
			t.Fatalf("query %q does not contain %q", queries[0], value)
		}
	}

	stdout, _, exitCode = runCLI(t, []string{"--count", "customers", "list"}, "", environment, nil)
	if exitCode != 0 || stdout != "2\n" {
		t.Fatalf("count: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "customers", "list", "--limit", "1", "--all"}, "", environment, nil)
	if exitCode != 0 || stdout != "17\n18\n" {
		t.Fatalf("all ids: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "list", "--limit", "101"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "--limit must be between 1 and 100") {
		t.Fatalf("invalid limit: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestCustomerShowCommand(t *testing.T) {
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/customers":
			_, _ = io.WriteString(w, `[`+v1Customer17+`,`+v1Customer18+`]`)
		case "/api/v1/accounts/acc_1/customers/cust_17/listing":
			_, _ = io.WriteString(w, `{"customer":`+v1Customer17+`,"order_count":1,"spent_cents":12600}`)
		case "/api/v1/accounts/acc_1/customers/cust_18/listing":
			_, _ = io.WriteString(w, `{"customer":`+v1Customer18+`,"order_count":0,"spent_cents":0}`)
		case "/api/v1/accounts/acc_1/orders/search":
			if r.URL.Query().Get("customer_id") == "cust_17" {
				_, _ = io.WriteString(w, `{"orders":[{"id":"ord_1","public_id":"ORDER1","display_number":"7K3Q-9D2A","state":"paid","buyer_name":"Anna Schmidt","buyer_email":"anna@example.com","currency":"EUR","total_cents":4200,"ticket_count":2,"payment_provider":"stripe","sales_channel":"online","happened_at":"2026-04-22T12:34:00Z"}],"totals":{"order_count":1,"result_count":1},"currency":"EUR","page":1,"page_size":100}`)
				return
			}
			_, _ = io.WriteString(w, `{"orders":[],"totals":{"order_count":0,"result_count":0},"currency":"EUR","page":1,"page_size":100}`)
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"name":"not_found","message":"Not found"}`)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--styled", "customers", "show", "17"}, "", environment, nil)
	if exitCode != 0 || stderr != "" {
		t.Fatalf("show: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	for _, expected := range []string{"Dr. Anna Schmidt", "(#17)", "Salutation  Ms", "Company     Acme GmbH", "Phone       +49 30 1234567", "Marketing   yes", "7K3Q-9D2A"} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("show output %q does not contain %q", stdout, expected)
		}
	}

	stdout, _, exitCode = runCLI(t, []string{"--styled", "customers", "show", "18"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "buyer@example.com") || !strings.Contains(stdout, "(#18)") || strings.Contains(stdout, "Salutation") {
		t.Fatalf("anonymous show: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "show", "17"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"salutation": "ms"`) || !strings.Contains(stdout, `"public_id": "ORDER1"`) {
		t.Fatalf("json show: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "show", "99"}, "", environment, nil)
	if exitCode == 0 || !strings.Contains(stdout, "not_found") {
		t.Fatalf("missing: exit=%d stdout=%q", exitCode, stdout)
	}

	_, _, exitCode = runCLI(t, []string{"--json", "customers", "show", "abc"}, "", environment, nil)
	if exitCode != 1 {
		t.Fatalf("invalid id: exit=%d", exitCode)
	}
}

func TestCustomerUpdateCommand(t *testing.T) {
	var lastMethod, lastPath string
	var lastBody map[string]any
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/customers":
			_, _ = io.WriteString(w, `[`+v1Customer17+`]`)
		case "/api/v1/accounts/acc_1/customers/cust_17":
			lastMethod, lastPath, lastBody = r.Method, r.URL.Path, body
			_, _ = io.WriteString(w, v1Customer17)
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--styled", "customers", "update", "17", "--salutation", "ms", "--title", "Dr.", "--phone", ""}, "", environment, nil)
	if exitCode != 0 || stderr != "" || !strings.Contains(stdout, "Updated customer #17 · Dr. Anna Schmidt") {
		t.Fatalf("update: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	if lastMethod != http.MethodPut || lastPath != "/api/v1/accounts/acc_1/customers/cust_17" {
		t.Fatalf("request = %s %s", lastMethod, lastPath)
	}
	if lastBody["salutation"] != "ms" || lastBody["title"] != "Dr." || lastBody["phone"] != "" {
		t.Fatalf("body = %#v", lastBody)
	}

	_, _, exitCode = runCLI(t, []string{"--json", "customers", "update", "17", "--salutation", "none"}, "", environment, nil)
	if exitCode != 0 || lastBody["salutation"] != "" {
		t.Fatalf("clear salutation: exit=%d body=%#v", exitCode, lastBody)
	}

	lastPath = ""
	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "update", "17", "--salutation", "sir"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "--salutation must be ms, mr, mx, or none") || lastPath != "" {
		t.Fatalf("invalid salutation: exit=%d stdout=%q path=%q", exitCode, stdout, lastPath)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "update", "17"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "provide --salutation") || lastPath != "" {
		t.Fatalf("no changes: exit=%d stdout=%q path=%q", exitCode, stdout, lastPath)
	}
}
