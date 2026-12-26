package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1OpenAnswersPayload = `{
  "buyer_count":27,"answer_count":31,"filtered_count":27,
  "page":2,"page_count":2,
  "counts":{"all":27,"uncontacted":12,"contacted":11,"locked":4},
  "groups":[{
    "order_id":"ord_1","order_public_id":"ORDER1","display_number":"7K3Q-9D2A",
    "buyer_email":"jane@example.com","buyer_name":"Jane Doe",
    "contacted":false,"locked":true,"fully_locked":false,"last_contact_at":"",
    "missing_fields":[
      {"field_key":"menu","field_label":"Menu choice","scope":"order","admission_id":"","attendee_name":"","deadline":"2026-04-30T19:00:00Z","locked":true},
      {"field_key":"shirt","field_label":"Shirt","scope":"attendee","admission_id":"ITEM1","attendee_name":"Jane Doe","deadline":"2026-05-01T19:00:00Z","locked":false}
    ]
  }]
}`

const v1Contact91 = `{"id":"cc_91","numeric_id":91,"account_id":"acc_1","customer_id":"cust_17","event_id":"evt_1","order_id":"ORDER1","creator_user_id":"usr_1","kind":"email_sent","note":"Asked for the missing menu choice.","occurred_at":"2026-04-23T09:15:00Z","automatically_recorded":false,"editable":true,"edited":false,"created_at":"2026-04-23T09:15:02Z","updated_at":"2026-04-23T09:15:02Z"}`

func TestEventOpenAnswersCommand(t *testing.T) {
	var query string
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/customers":
			_, _ = io.WriteString(w, `[`+v1Customer17+`]`)
		case "/api/v1/accounts/acc_1/events/evt_1/open-answers":
			query = r.URL.RawQuery
			_, _ = io.WriteString(w, v1OpenAnswersPayload)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--json", "events", "open-answers", "spring-showcase", "--status", "uncontacted", "--query", "jane@example.com", "--page", "2"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, `"order_id": "ORDER1"`) || stderr != "" {
		t.Fatalf("json: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	for _, value := range []string{"page=2", "query=jane%40example.com", "status=uncontacted"} {
		if !strings.Contains(query, value) {
			t.Fatalf("query %q does not contain %q", query, value)
		}
	}

	stdout, _, exitCode = runCLI(t, []string{"--count", "events", "open-answers", "spring-showcase"}, "", environment, nil)
	if exitCode != 0 || stdout != "27\n" {
		t.Fatalf("count: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "events", "open-answers", "spring-showcase"}, "", environment, nil)
	if exitCode != 0 || stdout != "ORDER1\n" {
		t.Fatalf("ids: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--styled", "events", "open-answers", "spring-showcase"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "7K3Q-9D2A") || !strings.Contains(stdout, "2 open · partly locked") || !strings.Contains(stdout, "12 uncontacted") {
		t.Fatalf("styled: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "events", "open-answers", "spring-showcase", "--status", "later"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "--status must be") {
		t.Fatalf("invalid status: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestCustomerContactCommands(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if body != nil {
			lastBody = body
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers":
			_, _ = io.WriteString(w, `[`+v1Customer17+`]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","starts_at":"2026-09-01T18:00:00Z"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/members":
			_, _ = io.WriteString(w, `[{"id":"mem_1","numeric_id":4,"user_id":"usr_1","user_numeric_id":4,"role":"owner","user_name":"Sam Organizer","user_email":"sam@example.com","active":true}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts/search":
			_, _ = io.WriteString(w, `{"contacts":[`+v1Contact91+`],"total_count":2}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts":
			_, _ = io.WriteString(w, `[`+v1Contact91+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, strings.Replace(v1Contact91, `"numeric_id":91`, `"numeric_id":92`, 1))
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	stdout, stderr, exitCode := runCLI(t, []string{"--styled", "customers", "contacts", "list", "17", "--limit", "1"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "email_sent") || !strings.Contains(stdout, "Next page:") || stderr != "" {
		t.Fatalf("list: exit=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	if !hasRequest(requests, "GET /api/v1/accounts/acc_1/customers/cust_17/contacts/search?limit=1&offset=0") {
		t.Fatalf("requests = %v", requests)
	}

	stdout, _, exitCode = runCLI(t, []string{"--count", "customers", "contacts", "list", "17"}, "", environment, nil)
	if exitCode != 0 || stdout != "2\n" {
		t.Fatalf("count: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--ids-only", "customers", "contacts", "list", "17"}, "", environment, nil)
	if exitCode != 0 || stdout != "91\n" {
		t.Fatalf("ids: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--styled", "customers", "contacts", "show", "17", "91"}, "", environment, nil)
	if exitCode != 0 || !strings.Contains(stdout, "Interaction #91") || !strings.Contains(stdout, "Sam Organizer") {
		t.Fatalf("show: exit=%d stdout=%q", exitCode, stdout)
	}

	requests = nil
	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "contacts", "log", "17", "--kind", "phone_call_made", "--note", "Will reply tomorrow", "--event", "spring-showcase", "--order", "ORDER1", "--occurred-at", "2026-04-23T09:15:00Z"}, "", environment, nil)
	if exitCode != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/customers/cust_17/contacts") {
		t.Fatalf("log: exit=%d requests=%v stdout=%q", exitCode, requests, stdout)
	}
	if lastBody["event_id"] != "evt_1" || lastBody["order_id"] != "ORDER1" || lastBody["kind"] != "phone_call_made" || lastBody["note"] != "Will reply tomorrow" {
		t.Fatalf("log body = %#v", lastBody)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "contacts", "log", "17", "--kind", "carrier_pigeon", "--note", "Nope"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "--kind must be") {
		t.Fatalf("invalid kind: exit=%d stdout=%q", exitCode, stdout)
	}

	stdout, _, exitCode = runCLI(t, []string{"--json", "customers", "contacts", "show", "zero", "91"}, "", environment, nil)
	if exitCode != 1 || !strings.Contains(stdout, "customer ID must be a positive integer") {
		t.Fatalf("invalid customer ID: exit=%d stdout=%q", exitCode, stdout)
	}
}

func TestCustomerContactMutations(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, environment := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers":
			_, _ = io.WriteString(w, `[`+v1Customer17+`]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts/search":
			_, _ = io.WriteString(w, `{"contacts":[`+v1Contact91+`],"total_count":1}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts":
			_, _ = io.WriteString(w, `[`+v1Contact91+`]`)
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts/cc_91":
			_, _ = io.WriteString(w, v1Contact91)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/customers/cust_17/contacts/cc_91":
			_, _ = io.WriteString(w, `{"status":"deleted"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase"}]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"--json", "customers", "contacts", "update", "17", "91", "--note", "Corrected"}, "", environment, nil)
	if code != 0 || !hasRequest(requests, "PATCH /api/v1/accounts/acc_1/customers/cust_17/contacts/cc_91") || lastBody["note"] != "Corrected" {
		t.Fatalf("update: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	requests = nil
	_, _, code = runCLI(t, []string{"--json", "customers", "contacts", "delete", "17", "91"}, "", environment, nil)
	if code == 0 || len(requests) != 0 {
		t.Fatal("delete must require --yes without making a request")
	}
	stdout, stderr, code = runCLI(t, []string{"--json", "customers", "contacts", "delete", "17", "91", "--yes"}, "", environment, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/customers/cust_17/contacts/cc_91") {
		t.Fatalf("delete: %d %v %s %s", code, requests, stdout, stderr)
	}
}
