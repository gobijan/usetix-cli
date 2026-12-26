package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1SeatmapPayload = `{
  "event":{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","seatmap_configuration_id":"cfg_1"},
  "categories":[
    {"id":"cat_3","numeric_id":3,"ticket_type_id":"tt_1","name":"Parkett","color":"#2563EB"},
    {"id":"cat_4","numeric_id":4,"ticket_type_id":"tt_2","name":"Loge","color":"#16A34A"}
  ],
  "places":[
    {"id":"plc_1","numeric_id":5501,"place_key":"seat:9001","section_name":"Parkett","row_name":"5","seat_label":"3","kind":"seat","seat_category_id":"cat_3","status":"held","hold_id":"hld_41"},
    {"id":"plc_2","numeric_id":5502,"place_key":"seat:9002","section_name":"Parkett","row_name":"5","seat_label":"4","kind":"seat","seat_category_id":"cat_3","status":"held","hold_id":"hld_41"},
    {"id":"plc_3","numeric_id":5503,"place_key":"seat:9003","section_name":"Parkett","row_name":"5","seat_label":"5","kind":"seat","seat_category_id":"cat_3","status":"available"},
    {"id":"plc_4","numeric_id":5504,"place_key":"seat:9004","section_name":"Parkett","row_name":"5","seat_label":"6","kind":"seat","seat_category_id":"cat_3","status":"available"},
    {"id":"plc_5","numeric_id":5505,"place_key":"seat:9005","section_name":"Parkett","row_name":"5","seat_label":"7","kind":"seat","seat_category_id":"cat_3","status":"sold","order_id":"ord_1"},
    {"id":"plc_6","numeric_id":5506,"place_key":"seat:9006","section_name":"Parkett","row_name":"5","seat_label":"8","kind":"seat","seat_category_id":"","status":"blocked","hold_id":"hld_42"}
  ],
  "tables":[{"id":"tbl_310","numeric_id":310,"table_key":"table:77","section_name":"Loge","label":"Tisch 4","capacity":6,"seat_category_id":"cat_4","status":"available"}],
  "capacity_pools":[{"id":"pool_90","numeric_id":90,"area_key":"standing:12","label":"Stehplatz","capacity":200,"claimed_count":120,"blocked_count":10,"available_count":70}]
}`

const v1Hold41 = `{"id":"hld_41","numeric_id":41,"account_id":"acc_1","event_id":"evt_1","kind":"reservation","name":"Erika Muster","email":"erika@example.com","sales_point_id":"","token":"tok_41","color":"#9D174D","note":"Called on Monday","status":"open","expires_at":"2026-11-14T17:00:00Z","created_at":"2026-11-08T10:12:01Z"}`
const v1Hold42 = `{"id":"hld_42","numeric_id":42,"account_id":"acc_1","event_id":"evt_1","kind":"block","name":"Technik","email":"","sales_point_id":"","token":"","color":"#475569","note":"","status":"open","expires_at":"","created_at":"2026-11-08T10:15:00Z"}`

func TestOccupancyAndEventHoldsViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"spring-showcase","title":"Spring Showcase","seatmap_configuration_id":"cfg_1"}]`)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/seatmap":
			_, _ = io.WriteString(w, v1SeatmapPayload)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/holds":
			_, _ = io.WriteString(w, `[`+v1Hold41+`,`+v1Hold42+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/events/evt_1/holds":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, v1Hold41)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/holds/hld_41/release":
			_, _ = io.WriteString(w, strings.Replace(v1Hold41, `"status":"open"`, `"status":"released"`, 1))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/sales-points":
			_, _ = io.WriteString(w, `[]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Occupancy JSON + styled + ids-only + count
	stdout, stderr, code := runCLI(t, []string{"events", "occupancy", "spring-showcase", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/events/evt_1/seatmap") {
		t.Fatalf("occupancy json: %d %v %s %s", code, requests, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"events", "occupancy", "spring-showcase", "--state", "free", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "5503\n5504\n" {
		t.Fatalf("occupancy free ids: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--styled", "events", "occupancy", "spring-showcase"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Parkett") || !strings.Contains(stdout, "Erika Muster") {
		t.Fatalf("occupancy styled: %d %q", code, stdout)
	}

	// Holds list + show
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "holds", "list", "spring-showcase", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "41\n42\n" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/events/evt_1/holds") {
		t.Fatalf("holds list: %d %v %q", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--styled", "events", "holds", "show", "spring-showcase", "41"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "41  Erika Muster  reservation  open") || !strings.Contains(stdout, "Called on Monday") {
		t.Fatalf("holds show: %d %q", code, stdout)
	}

	// Hold create
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"events", "holds", "create", "spring-showcase", "--place", "5503,5504", "--name", "Erika Muster", "--email", "erika@example.com", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/holds") || lastBody["kind"] != "reservation" {
		t.Fatalf("hold create: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}

	// Hold release requires --yes
	requests = nil
	stdout, _, code = runCLI(t, []string{"events", "holds", "release", "spring-showcase", "41", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("release without --yes: %d %v %s", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"--styled", "events", "holds", "release", "spring-showcase", "41", "--yes"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/holds/hld_41/release") || !strings.Contains(stdout, "Released hold 41") {
		t.Fatalf("release: %d %v %q", code, requests, stdout)
	}

	// Unsupported Paket 10 hold mutations fail honestly
	for _, args := range [][]string{
		{"events", "holds", "update", "spring-showcase", "41", "--note", "New", "--json"},
		{"events", "holds", "add-places", "spring-showcase", "41", "--place", "5503", "--json"},
		{"events", "holds", "remove-places", "spring-showcase", "41", "--place", "5501", "--yes", "--json"},
		{"events", "holds", "send-link", "spring-showcase", "41", "--yes", "--json"},
		{"events", "holds", "release-places", "spring-showcase", "--place", "5501", "--yes", "--json"},
	} {
		stdout, _, code = runCLI(t, args, "", env, nil)
		if code == 0 || !strings.Contains(stdout, "not yet available on /api/v1") {
			t.Fatalf("%v should fail honestly: %d %s", args, code, stdout)
		}
	}
}
