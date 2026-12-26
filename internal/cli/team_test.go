package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestTeamCommandsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/members":
			if r.URL.Query().Get("removed") == "true" {
				_, _ = io.WriteString(w, `[{"id":"mem_42","numeric_id":42,"user_id":"usr_3","user_numeric_id":3,"role":"co_organizer","active":false,"user_name":"Guest","user_email":"guest@example.org"}]`)
				return
			}
			_, _ = io.WriteString(w, `[{"id":"mem_42","numeric_id":42,"user_id":"usr_3","user_numeric_id":3,"role":"co_organizer","active":true,"user_name":"Guest","user_email":"guest@example.org"}]`)
		case "/api/v1/accounts/acc_1/members/usr_3/events":
			_, _ = io.WriteString(w, `{"event_ids":["evt_7"]}`)
		case "/api/v1/accounts/acc_1/members/usr_3":
			if r.Method == http.MethodDelete {
				_, _ = io.WriteString(w, `{"status":"deleted"}`)
				return
			}
			_, _ = io.WriteString(w, `{"id":"mem_42","numeric_id":42,"user_id":"usr_3","user_numeric_id":3,"role":"co_organizer","active":true,"user_name":"Guest","user_email":"guest@example.org"}`)
		case "/api/v1/accounts/acc_1/members/usr_3/reactivation":
			_, _ = io.WriteString(w, `{"id":"mem_42","numeric_id":42,"user_id":"usr_3","user_numeric_id":3,"role":"co_organizer","active":true,"user_name":"Guest","user_email":"guest@example.org"}`)
		case "/api/v1/accounts/acc_1/invitations":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, `{"invitation":{"id":"inv_81","numeric_id":81,"email":"guest@example.org","role":"co_organizer","created_at":"2026-09-09T10:00:00Z"},"token":"tok"}`)
				return
			}
			_, _ = io.WriteString(w, `[{"id":"inv_81","numeric_id":81,"email":"guest@example.org","role":"co_organizer","created_at":"2026-09-09T10:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/invitations/inv_81":
			_, _ = io.WriteString(w, `{"status":"deleted"}`)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_7","numeric_id":7,"slug":"friday","title":"Friday"}]`)
		case "/api/v1/accounts/acc_1/events/evt_7/duplicate":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"evt_8","numeric_id":8,"slug":"copy-of-friday","title":"Copy of Friday","published":false}`)
		case "/api/v1/accounts/acc_1/sales-points":
			_, _ = io.WriteString(w, `[]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	cases := []struct {
		args     []string
		wantReq  string
		contains string
	}{
		{[]string{"team", "list"}, "GET /api/v1/accounts/acc_1/members", `"co_organizer"`},
		{[]string{"team", "invite", "guest@example.org", "--event", "friday"}, "POST /api/v1/accounts/acc_1/invitations", `"co_organizer"`},
		{[]string{"events", "invite-co-organizer", "friday", "guest@example.org"}, "POST /api/v1/accounts/acc_1/invitations", `"co_organizer"`},
		{[]string{"team", "access", "42", "--event", "friday"}, "PUT /api/v1/accounts/acc_1/members/usr_3/events", `"id": 42`},
		{[]string{"team", "access", "42", "--clear-events", "--yes"}, "PUT /api/v1/accounts/acc_1/members/usr_3/events", `"state": "active"`},
		{[]string{"team", "deactivate", "42", "--yes"}, "DELETE /api/v1/accounts/acc_1/members/usr_3", `"id": 42`},
		{[]string{"team", "reactivate", "42"}, "POST /api/v1/accounts/acc_1/members/usr_3/reactivation", `"state": "active"`},
		{[]string{"team", "invitations", "revoke", "81", "--yes"}, "DELETE /api/v1/accounts/acc_1/invitations/inv_81", `"id": 81`},
		{[]string{"events", "duplicate", "friday"}, "POST /api/v1/accounts/acc_1/events/evt_7/duplicate", `"copy-of-friday"`},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			requests = nil
			stdout, stderr, code := runCLI(t, append([]string{"--json"}, tc.args...), "", env, nil)
			if code != 0 || stderr != "" || !strings.Contains(stdout, tc.contains) || !hasRequest(requests, tc.wantReq) {
				t.Fatalf("code=%d requests=%v stdout=%s stderr=%s", code, requests, stdout, stderr)
			}
			_ = lastBody
		})
	}

	// Resend invitation honestly reports waiting on Paket 6
	stdout, _, code := runCLI(t, []string{"--json", "team", "invitations", "resend", "81"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
		t.Fatalf("resend should fail honestly: %d %s", code, stdout)
	}
}

func TestTeamInvalidOrUnconfirmedChangesDoNotCallAPI(t *testing.T) {
	_, env := v1TestServer(t, func(_ http.ResponseWriter, r *http.Request, _ map[string]any) {
		t.Errorf("unexpected API request %s %s", r.Method, r.URL.Path)
	})
	cases := [][]string{
		{"team", "invite", "guest@example.org"},
		{"team", "invite", "guest@example.org", "--role", "owner"},
		{"team", "invite", "guest@example.org", "--role", "manager", "--event", "friday"},
		{"team", "access", "42"},
		{"team", "access", "42", "--clear-events"},
		{"team", "access", "42", "--clear-events", "--yes", "--event", "friday"},
		{"team", "deactivate", "42"},
		{"team", "invitations", "revoke", "81"},
		{"team", "reactivate", "0"},
	}
	for _, args := range cases {
		_, _, code := runCLI(t, append([]string{"--json"}, args...), "", env, nil)
		if code != 1 {
			t.Errorf("%v exit=%d", args, code)
		}
	}
}
