package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1SalesPointAltstadt = `{"id":"sp_1","public_id":"u4Nq8sKdW2xZ7bLm3pRt9vYc","account_id":"acc_1","name":"Ticketshop Altstadt","commission_bps":0,"active":true,"sells_open_inventory":true,"contact_name":"Anna Weber","email":"info@altstadt.example","phone":"+49 6441 000000","note":"Pays on Mondays","all_events":false,"event_ids":["evt_42","evt_57"],"open_statement":{"sales_point_id":"sp_1","period_start":"2026-11-12T09:30:00Z","period_end":"2026-11-15T12:00:00Z","order_count":3,"ticket_count":5,"gross_cents":12500,"refunded_cents":2500,"commission_cents":0,"net_payout_cents":10000,"usetix_fee_cents":450},"created_at":"2026-11-01T08:00:00Z","updated_at":"2026-11-01T08:00:00Z"}`
const v1SalesPointLumivo = `{"id":"sp_2","public_id":"zP3kL8mQ2wX9vR4tN7bY1cDf","account_id":"acc_1","name":"Lumivo","commission_bps":0,"active":true,"sells_open_inventory":false,"contact_name":"","email":"","phone":"","note":"","all_events":true,"event_ids":[],"created_at":"2026-11-05T12:00:00Z","updated_at":"2026-11-05T12:00:00Z"}`
const v1Settlement7 = `{"id":"set_7","numeric_id":7,"account_id":"acc_1","sales_point_id":"sp_1","period_start":"2026-11-01T08:00:00Z","period_end":"2026-11-12T09:30:00Z","order_count":18,"ticket_count":24,"gross_cents":172200,"refunded_cents":4200,"commission_cents":0,"net_payout_cents":168000,"usetix_fee_cents":1200,"note":"Cash handover","status":"settled","reversed_at":"","created_at":"2026-11-12T09:30:00Z"}`

func TestSalesPointsLifecycleViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if received != nil {
			lastBody = received
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[
				{"id":"evt_42","numeric_id":42,"slug":"spring-showcase","title":"Spring Showcase"},
				{"id":"evt_57","numeric_id":57,"slug":"club-night","title":"Club Night"}
			]`)
		case "/api/v1/accounts/acc_1/sales-points":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1SalesPointAltstadt)
				return
			}
			_, _ = io.WriteString(w, `[`+v1SalesPointAltstadt+`,`+v1SalesPointLumivo+`]`)
		case "/api/v1/accounts/acc_1/sales-points/sp_1":
			_, _ = io.WriteString(w, v1SalesPointAltstadt)
		case "/api/v1/accounts/acc_1/sales-points/sp_1/settlements":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, v1Settlement7)
				return
			}
			_, _ = io.WriteString(w, `[`+v1Settlement7+`]`)
		case "/api/v1/accounts/acc_1/sales-points/sp_1/sales.csv":
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			_, _ = io.WriteString(w, "sold_at,order,event,tickets,total,refunded,currency,buyer\n2026-11-14T10:00:00+01:00,AB12-CD34,Spring Showcase,2,50.00,0.00,EUR,Ada\n")
		case "/api/v1/accounts/acc_1/sales-point-settlements/set_7/reverse":
			_, _ = io.WriteString(w, strings.Replace(v1Settlement7, `"status":"settled"`, `"status":"reversed"`, 1))
		case "/api/v1/accounts/acc_1/invitations":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"invitation":{"id":"inv_82","numeric_id":82,"email":"counter@altstadt.example","role":"sales_point","sales_point_id":"sp_1","created_at":"2026-11-09T10:00:00Z"},"token":"tok"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List, ids-only, count
	stdout, stderr, code := runCLI(t, []string{"sales-points", "list", "--ids-only"}, "", env, nil)
	if code != 0 || stderr != "" || stdout != "u4Nq8sKdW2xZ7bLm3pRt9vYc\nzP3kL8mQ2wX9vR4tN7bY1cDf\n" {
		t.Fatalf("list ids: %d %q %q", code, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"sales-points", "list", "--count"}, "", env, nil)
	if code != 0 || stdout != "2\n" {
		t.Fatalf("list count: %d %q", code, stdout)
	}

	// Show + settlements
	stdout, _, code = runCLI(t, []string{"--styled", "sales-points", "show", "u4Nq8sKdW2xZ7bLm3pRt9vYc"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Ticketshop Altstadt") || !strings.Contains(stdout, "Anna Weber") {
		t.Fatalf("show: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"sales-points", "settlements", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "7\n" {
		t.Fatalf("settlements: %d %q", code, stdout)
	}

	// Create + update + archive
	requests = nil
	_, _, code = runCLI(t, []string{"sales-points", "create", "--name", "Ticketshop Altstadt", "--event", "spring-showcase", "--event", "club-night", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/sales-points") || lastBody["all_events"] != false {
		t.Fatalf("create: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"sales-points", "update", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "--all-events", "--phone", "", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/sales-points/sp_1") || lastBody["all_events"] != true {
		t.Fatalf("update: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"sales-points", "archive", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/sales-points/sp_1") || lastBody["active"] != false {
		t.Fatalf("archive: %d %v %#v", code, requests, lastBody)
	}

	// Invite
	requests = nil
	stdout, _, code = runCLI(t, []string{"--styled", "sales-points", "invite", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "counter@altstadt.example"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/invitations") || !strings.Contains(stdout, "Invited counter@altstadt.example") {
		t.Fatalf("invite: %d %v %q", code, requests, stdout)
	}

	// Settle (with note) + unsettle
	requests = nil
	stdout, _, code = runCLI(t, []string{"sales-points", "settle", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "--note", "Cash handover", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/sales-points/sp_1/settlements") || lastBody["note"] != "Cash handover" || !strings.Contains(stdout, `"ticket_count": 24`) {
		t.Fatalf("settle: %d %v %#v %s", code, requests, lastBody, stdout)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"sales-points", "unsettle", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "7", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/sales-point-settlements/set_7/reverse") {
		t.Fatalf("unsettle: %d %v %s", code, requests, stdout)
	}

	// Export downloads per-sales-point CSV via /api/v1/accounts/{account_id}/sales-points/{id}/sales.csv
	requests = nil
	outFile := filepath.Join(t.TempDir(), "sales.csv")
	stdout, stderr, code = runCLI(t, []string{"sales-points", "export", "u4Nq8sKdW2xZ7bLm3pRt9vYc", "--output", outFile, "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/sales-points/sp_1/sales.csv") || !strings.Contains(stdout, `"content_type": "text/csv; charset=utf-8"`) {
		t.Fatalf("export: code=%d requests=%v stdout=%s stderr=%s", code, requests, stdout, stderr)
	}
	rawCSV, err := os.ReadFile(outFile)
	if err != nil || !strings.Contains(string(rawCSV), "AB12-CD34,Spring Showcase,2,50.00") {
		t.Fatalf("exported CSV: err=%v body=%q", err, string(rawCSV))
	}
}
