package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1GuestFormJSON = `{"id":"form_1","account_id":"acc_1","event_id":"evt_1","ticket_type_id":"tt_42","title":"Press","public_token":"TOKEN","auto_approve":false,"max_companions":2,"capacity":50,"admission_count":8,"active":true,"created_at":"2026-09-09T10:00:00Z","updated_at":"2026-09-09T10:00:00Z"}`
const v1GuestReqJSON = `{"id":"req_1","account_id":"acc_1","form_id":"form_1","event_id":"evt_1","email":"anna@example.com","name":"Anna","companions_count":1,"status":"pending","order_id":"","note":"","created_at":"2026-09-09T12:00:00Z","updated_at":"2026-09-09T12:00:00Z"}`

func TestGuestListFormsRequestsAndReviewsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[{"id":"tt_42","numeric_id":42,"name":"Guest","price_cents":0}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/guest-list-forms":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1GuestFormJSON)
				return
			}
			_, _ = io.WriteString(w, `[`+v1GuestFormJSON+`]`)
		case "/api/v1/accounts/acc_1/guest-list-forms/form_1/rotate-token":
			_, _ = io.WriteString(w, strings.Replace(v1GuestFormJSON, `"TOKEN"`, `"TOKEN2"`, 1))
		case "/api/v1/accounts/acc_1/events/evt_1/guest-requests":
			_, _ = io.WriteString(w, `[`+v1GuestReqJSON+`]`)
		case "/api/v1/accounts/acc_1/guest-requests/req_1/approve":
			_, _ = io.WriteString(w, strings.Replace(v1GuestReqJSON, `"pending"`, `"approved"`, 1))
		case "/api/v1/accounts/acc_1/guest-requests/req_1/reject":
			_, _ = io.WriteString(w, strings.Replace(v1GuestReqJSON, `"pending"`, `"rejected"`, 1))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List forms + show form
	stdout, stderr, code := runCLI(t, []string{"events", "guest-list", "forms", "club-night", "--ids-only"}, "", env, nil)
	if code != 0 || stderr != "" || stdout != "form_1\n" {
		t.Fatalf("forms: %d %q %q", code, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "form", "club-night", "--form-id", "form_1", "--json"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, `"ticket_id": 42`) || !strings.Contains(stdout, `"remaining_capacity": 42`) {
		t.Fatalf("form: %d %s", code, stdout)
	}

	// Create form
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "create", "club-night", "--ticket-id", "42", "--name", "Press", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/guest-list-forms") || lastBody["ticket_type_id"] != "tt_42" || lastBody["title"] != "Press" {
		t.Fatalf("create: %d %v %#v %s", code, requests, lastBody, stdout)
	}

	// Rotate requires --yes
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "rotate", "club-night", "form_1", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "explicit confirmation") {
		t.Fatalf("rotate without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "rotate", "club-night", "form_1", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/guest-list-forms/form_1/rotate-token") {
		t.Fatalf("rotate: %d %v %s", code, requests, stdout)
	}

	// Requests list + approve + reject
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "requests", "club-night", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "req_1\n" {
		t.Fatalf("requests: %d %q", code, stdout)
	}
	for _, verb := range []string{"approve", "reject"} {
		requests = nil
		stdout, _, code = runCLI(t, []string{"events", "guest-list", verb, "club-night", "req_1", "--json"}, "", env, nil)
		if code != 1 || len(requests) != 0 {
			t.Fatalf("%s without --yes: %d %v", verb, code, requests)
		}
		stdout, _, code = runCLI(t, []string{"events", "guest-list", verb, "club-night", "req_1", "--yes", "--json"}, "", env, nil)
		if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/guest-requests/req_1/"+verb) {
			t.Fatalf("%s: %d %v %s", verb, code, requests, stdout)
		}
	}

	// Configure honestly reports waiting on Paket 10
	stdout, _, code = runCLI(t, []string{"events", "guest-list", "configure", "club-night", "--form-id", "form_1", "--enabled=false", "--json"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("configure should fail honestly: %d %s", code, stdout)
	}
}
