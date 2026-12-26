package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1TicketUpgradeInsightsPayload = `{
  "totals":{"shown":120,"clicks":31,"purchases":12,"upgraded":15,"revenue_cents":6000,"fees_cents":450,"click_rate":26,"purchase_rate":10},
  "upgrades":[{
    "upgrade":{"id":"upg_7","numeric_id":7,"account_id":"acc_1","public_id":"tu_7","event_id":"evt_1","from_ticket_type_id":"tt_11","to_ticket_type_id":"tt_12","benefit":"No queue at the door","layout":"card","active":true,"shown_count":120,"click_count":31,"converted_count":15},
    "totals":{"shown":120,"clicks":31,"purchases":12,"upgraded":15,"revenue_cents":6000,"fees_cents":450,"click_rate":26,"purchase_rate":10}
  }],
  "suggestions":[{"from_ticket_type_id":"tt_12","to_ticket_type_id":"tt_15","from_name":"Fastlane","to_name":"VIP","price_difference_cents":2600}]
}`

func TestTicketUpgradesAndActivationViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	accJSON := v1AccountPayload
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, accJSON)
		case "/api/v1/accounts/acc_1/service-credit":
			_, _ = io.WriteString(w, `{"account":{"available_cents":2000,"currency":"EUR"}}`)
		case "/api/v1/accounts/acc_1/ticket-upgrades/activate":
			accJSON = strings.Replace(v1AccountPayload, `"ticket_upgrades_activated_at":""`, `"ticket_upgrades_activated_at":"2026-10-19T12:00:00Z"`, 1)
			_, _ = io.WriteString(w, accJSON)
		case "/api/v1/accounts/acc_1/ticket-upgrades/deactivate":
			accJSON = v1AccountPayload
			_, _ = io.WriteString(w, accJSON)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"summer-festival","title":"Summer Festival","currency":"EUR"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[
				{"id":"tt_11","numeric_id":11,"name":"Regular","price_cents":2000,"active":true,"state":"active"},
				{"id":"tt_12","numeric_id":12,"name":"Fastlane","price_cents":2400,"active":true,"state":"active"},
				{"id":"tt_15","numeric_id":15,"name":"VIP","price_cents":5000,"active":true,"state":"active"}
			]`)
		case "/api/v1/accounts/acc_1/events/evt_1/ticket-upgrades/insights":
			_, _ = io.WriteString(w, v1TicketUpgradeInsightsPayload)
		case "/api/v1/accounts/acc_1/events/evt_1/ticket-upgrades":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, `{"id":"upg_7","numeric_id":7,"event_id":"evt_1","from_ticket_type_id":"tt_11","to_ticket_type_id":"tt_12","benefit":"No queue at the door","layout":"compare","active":true}`)
				return
			}
			_, _ = io.WriteString(w, `[{"id":"upg_7","numeric_id":7,"event_id":"evt_1","from_ticket_type_id":"tt_11","to_ticket_type_id":"tt_12","benefit":"No queue at the door","layout":"card","active":true}]`)
		case "/api/v1/accounts/acc_1/ticket-upgrades/upg_7":
			if r.Method == http.MethodDelete {
				_, _ = io.WriteString(w, `{"status":"deleted"}`)
				return
			}
			_, _ = io.WriteString(w, `{"id":"upg_7","numeric_id":7,"event_id":"evt_1","from_ticket_type_id":"tt_11","to_ticket_type_id":"tt_12","benefit":"","layout":"compact","active":false}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Activation status, preview, activate, deactivate
	stdout, _, code := runCLI(t, []string{"--styled", "ticket-upgrades", "status"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Upgrades  off") || !strings.Contains(stdout, "EUR 0.30") {
		t.Fatalf("status: %d %q", code, stdout)
	}
	stdout, stderr, code := runCLI(t, []string{"--styled", "ticket-upgrades", "activate"}, "", env, nil)
	if code != 1 || !strings.Contains(stdout+stderr, "--yes") {
		t.Fatalf("activate preview: %d %q %q", code, stdout, stderr)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"ticket-upgrades", "activate", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/ticket-upgrades/activate") || !strings.Contains(stdout, `"activated": true`) {
		t.Fatalf("activate: %d %v %s", code, requests, stdout)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"ticket-upgrades", "deactivate", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/ticket-upgrades/deactivate") || !strings.Contains(stdout, `"activated": false`) {
		t.Fatalf("deactivate: %d %v %s", code, requests, stdout)
	}

	// Event upgrades list, offer, update, pause, resume, remove
	stdout, _, code = runCLI(t, []string{"events", "upgrades", "list", "summer-festival", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "7\n" {
		t.Fatalf("list ids: %d %q", code, stdout)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"events", "upgrades", "offer", "summer-festival", "--from", "11", "--to", "12", "--benefit", "No queue at the door", "--layout", "compare", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/ticket-upgrades") || lastBody["from_ticket_type_id"] != "tt_11" || lastBody["to_ticket_type_id"] != "tt_12" {
		t.Fatalf("offer: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"events", "upgrades", "update", "summer-festival", "7", "--layout", "compact", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/ticket-upgrades/upg_7") || lastBody["layout"] != "compact" {
		t.Fatalf("update: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"events", "upgrades", "pause", "summer-festival", "7", "--json"}, "", env, nil)
	if code != 0 || lastBody["active"] != false {
		t.Fatalf("pause: %d %#v", code, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"events", "upgrades", "resume", "summer-festival", "7", "--json"}, "", env, nil)
	if code != 0 || lastBody["active"] != true {
		t.Fatalf("resume: %d %#v", code, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"events", "upgrades", "remove", "summer-festival", "7", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/ticket-upgrades/upg_7") {
		t.Fatalf("remove: %d %v", code, requests)
	}
}
