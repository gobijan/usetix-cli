package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1BoxOfficeOrderJSON = `{"order":{"id":"ord_bx1","account_id":"acc_1","public_id":"bx7Qm2Lk9Pz4Vt8R","order_code":"3MDQ7K2P","display_number":"3MDQ-7K2P","status":"paid","buyer_name":"Lumivo GmbH","buyer_email":"einkauf@lumivo.example","currency":"EUR","subtotal_cents":4200,"fee_cents":0,"tax_cents":275,"total_cents":4200,"tax_rate_bps":700,"sales_channel":"box_office","outside_payment_method":"bank_transfer","outside_payment_reference":"RE-2026-17","sales_point_id":"","payment_provider":"outside","paid_at":"2026-11-09T10:00:00Z","created_at":"2026-11-09T10:00:00Z"},"lines":[{"id":"line1","product_id":"tt_101","product_kind":"ticket","event_id":"evt_42","description":"Parkett","quantity":2,"unit_price_cents":2100,"subtotal_cents":4200,"fee_cents":0,"tax_cents":275,"total_cents":4200,"tax_rate_bps":700}],"admissions":[{"id":"adm_1","order_id":"ord_bx1","event_id":"evt_42","ticket_type_id":"tt_101","code":"9M5V2H8C","public_id":"item1","attendee_name":"","status":"valid","place_label":"Parkett · Reihe 5 · Platz 3"},{"id":"adm_2","order_id":"ord_bx1","event_id":"evt_42","ticket_type_id":"tt_101","code":"4K8T6R1W","public_id":"item2","attendee_name":"","status":"valid","place_label":"Parkett · Reihe 5 · Platz 4"}],"invoices":[],"checkout_url":"","marketing_purchase_eligible":false}`

func TestBoxOfficeOrderShowsWhereItWasPaid(t *testing.T) {
	order := v1BoxOfficeOrderJSON
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/orders/3MDQ-7K2P":
			_, _ = io.WriteString(w, order)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_42","numeric_id":42,"slug":"spring-showcase","title":"Spring Showcase"}]`)
		case "/api/v1/accounts/acc_1/sales-points":
			_, _ = io.WriteString(w, `[{"id":"sp_1","public_id":"u4Nq8sKdW2xZ7bLm3pRt9vYc","name":"Ticketshop Altstadt","active":true}]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, _, code := runCLI(t, []string{"--styled", "orders", "show", "3MDQ-7K2P"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Origin    box_office") || !strings.Contains(stdout, "Paid      outside Usetix, by bank transfer · RE-2026-17") || strings.Contains(stdout, "Sold at") {
		t.Fatalf("styled: %d %q", code, stdout)
	}

	stdout, _, code = runCLI(t, []string{"orders", "show", "3MDQ-7K2P", "--json"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, `"method": "bank_transfer"`) || !strings.Contains(stdout, `"sales_point": null`) {
		t.Fatalf("json: %d %s", code, stdout)
	}

	order = strings.NewReplacer(
		`"outside_payment_method":"bank_transfer","outside_payment_reference":"RE-2026-17","sales_point_id":""`,
		`"outside_payment_method":"sales_point","outside_payment_reference":"","sales_point_id":"sp_1"`,
	).Replace(v1BoxOfficeOrderJSON)
	stdout, _, code = runCLI(t, []string{"--styled", "orders", "show", "3MDQ-7K2P"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "Paid      outside Usetix, at the sales point\n") || !strings.Contains(stdout, "Sold at   Ticketshop Altstadt (sales point)") {
		t.Fatalf("sales point sale: %d %q", code, stdout)
	}
}

func TestTeamListNamesTheSalesPointOfItsSellers(t *testing.T) {
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/members":
			if r.URL.Query().Get("removed") == "true" {
				_, _ = io.WriteString(w, `[]`)
				return
			}
			_, _ = io.WriteString(w, `[{"id":"mem_51","numeric_id":51,"user_id":"usr_9","user_numeric_id":9,"role":"sales_point","sales_point_id":"sp_1","active":true,"user_name":"Counter","user_email":"counter@altstadt.example","created_at":"2026-11-02T09:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/invitations":
			_, _ = io.WriteString(w, `[{"id":"inv_82","numeric_id":82,"email":"kasse@altstadt.example","role":"sales_point","sales_point_id":"sp_1","created_at":"2026-11-03T09:00:00Z"}]`)
		case "/api/v1/accounts/acc_1/sales-points":
			_, _ = io.WriteString(w, `[{"id":"sp_1","public_id":"u4Nq8sKdW2xZ7bLm3pRt9vYc","name":"Ticketshop Altstadt","active":true}]`)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	stdout, _, code := runCLI(t, []string{"--styled", "team", "list"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "51  Counter <counter@altstadt.example>  sales_point (Ticketshop Altstadt)  active") ||
		!strings.Contains(stdout, "Invitation 82  kasse@altstadt.example  sales_point (Ticketshop Altstadt)") {
		t.Fatalf("team list: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"team", "list", "--json"}, "", env, nil)
	if code != 0 || strings.Count(stdout, `"name": "Ticketshop Altstadt"`) != 2 {
		t.Fatalf("team list json: %d %s", code, stdout)
	}
}

func TestEventsBookByTicketQuantitiesAndPlaces(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if received != nil {
			lastBody = received
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[
				{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night"},
				{"id":"evt_42","numeric_id":42,"slug":"spring-showcase","title":"Spring Showcase"}
			]`)
		case "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[{"id":"tt_12","numeric_id":12,"name":"GA","price_cents":2000},{"id":"tt_13","numeric_id":13,"name":"VIP","price_cents":5000}]`)
		case "/api/v1/accounts/acc_1/events/evt_42/tickets":
			_, _ = io.WriteString(w, `[{"id":"tt_101","numeric_id":101,"name":"Parkett","price_cents":2100},{"id":"tt_102","numeric_id":102,"name":"Loge","price_cents":4000},{"id":"tt_104","numeric_id":104,"name":"Guest","price_cents":0},{"id":"tt_105","numeric_id":105,"name":"Standing","price_cents":1500}]`)
		case "/api/v1/accounts/acc_1/events/evt_42/seatmap":
			_, _ = io.WriteString(w, `{
				"event":{"id":"evt_42","numeric_id":42,"slug":"spring-showcase"},
				"categories":[{"id":"cat_3","numeric_id":3,"ticket_type_id":"tt_101","name":"Parkett"},{"id":"cat_4","numeric_id":4,"ticket_type_id":"tt_102","name":"Loge"}],
				"places":[{"id":"plc_5501","numeric_id":5501,"seat_category_id":"cat_3","status":"available"},{"id":"plc_5502","numeric_id":5502,"seat_category_id":"cat_3","status":"available"},{"id":"plc_5503","numeric_id":5503,"seat_category_id":"cat_3","status":"available"}],
				"tables":[{"id":"tbl_310","numeric_id":310,"seat_category_id":"cat_4","capacity":6,"status":"available"}],
				"capacity_pools":[{"id":"pool_90","numeric_id":90,"label":"Stehplatz","capacity":200}]
			}`)
		case "/api/v1/accounts/acc_1/box-office/orders":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("expected Idempotency-Key on box-office order")
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, v1BoxOfficeOrderJSON)
		case "/api/v1/accounts/acc_1/events/evt_1/guest-parties", "/api/v1/accounts/acc_1/events/evt_42/guest-parties":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("expected Idempotency-Key on guest-parties")
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"order_id":"ord_bx1","public_id":"bx7Qm2Lk9Pz4Vt8R"}`)
		case "/api/v1/accounts/acc_1/orders/ord_bx1":
			_, _ = io.WriteString(w, v1BoxOfficeOrderJSON)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	})

	// Paid box office by tickets
	stdout, stderr, code := runCLI(t, []string{"events", "book", "club-night", "--ticket", "12=2", "--ticket", "13=1", "--payment", "till", "--reference", "K-0042", "--yes", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/box-office/orders") {
		t.Fatalf("book: %d %v %s %s", code, requests, stdout, stderr)
	}
	if lastBody["outside_payment_method"] != "till" || lastBody["payment_reference"] != "K-0042" {
		t.Fatalf("body: %#v", lastBody)
	}

	// Paid box office with places & table
	requests = nil
	_, _, code = runCLI(t, []string{"events", "book", "spring-showcase", "--place", "5501,5502", "--table", "310", "--category", "3=101", "--category", "4=102",
		"--payment", "bank_transfer", "--reference", "RE-2026-17", "--name", "Lumivo GmbH", "--email", "einkauf@lumivo.example", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/box-office/orders") || lastBody["outside_payment_method"] != "bank_transfer" {
		t.Fatalf("places book: %d %v %#v", code, requests, lastBody)
	}

	// Paid box office with standing area
	requests = nil
	_, _, code = runCLI(t, []string{"events", "book", "spring-showcase", "--standing-area", "90", "--standing-ticket", "105", "--quantity", "4", "--payment", "other", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/box-office/orders") || lastBody["outside_payment_method"] != "other" {
		t.Fatalf("standing book: %d %v %#v", code, requests, lastBody)
	}

	// Free complimentary booking -> guest-parties
	requests = nil
	_, _, code = runCLI(t, []string{"events", "book", "club-night", "--ticket", "12=3", "--payment", "complimentary", "--name", "Lumivo Crew", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_1/guest-parties") || lastBody["name"] != "Lumivo Crew" || lastBody["party_size"] != float64(3) {
		t.Fatalf("free ticket book: %d %v %#v", code, requests, lastBody)
	}

	// Free complimentary seated booking -> guest-parties with place_ids
	requests = nil
	_, _, code = runCLI(t, []string{"events", "book", "spring-showcase", "--place", "5503", "--category", "3=104", "--payment", "complimentary", "--name", "Erika Muster", "--email", "erika@example.com", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/events/evt_42/guest-parties") || lastBody["delivery_email"] != "erika@example.com" {
		t.Fatalf("free seat book: %d %v %#v", code, requests, lastBody)
	}
}

func TestEventsBookRequiresConfirmationAndAClearSelection(t *testing.T) {
	var requests []string
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		_, _ = io.WriteString(w, v1BoxOfficeOrderJSON)
	})

	_, stderr, code := runCLI(t, []string{"--styled", "events", "book", "club-night", "--ticket", "12=2", "--payment", "invoice"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stderr, "booking tickets requires explicit confirmation") {
		t.Fatalf("unconfirmed paid: %d %v %q", code, requests, stderr)
	}
	_, stderr, code = runCLI(t, []string{"--styled", "events", "book", "spring-showcase", "--place", "5503", "--category", "3=104", "--payment", "complimentary", "--name", "Erika Muster", "--email", "erika@example.com"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stderr, "Books the tickets free") {
		t.Fatalf("unconfirmed free: %d %v %q", code, requests, stderr)
	}

	for _, check := range []struct {
		args []string
		want string
	}{
		{[]string{"--ticket", "12=2", "--yes"}, `required flag(s) \"payment\" not set`},
		{[]string{"--ticket", "12=2", "--payment", "cash", "--yes"}, "--payment must be complimentary, till, bank_transfer, invoice, or other"},
		{[]string{"--payment", "till", "--yes"}, "nothing to book"},
		{[]string{"--ticket", "12=2", "--payment", "complimentary", "--yes"}, "a free booking needs --name"},
		{[]string{"--table", "310", "--category", "4=102", "--payment", "complimentary", "--name", "Lumivo Crew", "--yes"}, "whole tables are booked as paid only"},
	} {
		stdout, _, code := runCLI(t, append([]string{"events", "book", "spring-showcase", "--json"}, check.args...), "", env, nil)
		if code != 1 || len(requests) != 0 || !strings.Contains(stdout, check.want) {
			t.Fatalf("%v: %d %v %s", check.args, code, requests, stdout)
		}
	}
}

func TestEventsBookReportsMissingCreditAndForbiddenPaidBookings(t *testing.T) {
	status := http.StatusBadRequest
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"club-night","title":"Club Night"}]`)
		case "/api/v1/accounts/acc_1/events/evt_1/tickets":
			_, _ = io.WriteString(w, `[{"id":"tt_12","numeric_id":12,"name":"GA","price_cents":2000}]`)
		case "/api/v1/accounts/acc_1/box-office/orders":
			w.WriteHeader(status)
			if status == http.StatusBadRequest {
				_, _ = io.WriteString(w, `{"name":"invalid_input","message":"Your Usetix Credit doesn't cover the Usetix fee of €1.20 for these tickets."}`)
			}
		}
	})

	stdout, _, code := runCLI(t, []string{"events", "book", "club-night", "--ticket", "12=2", "--payment", "till", "--yes", "--json"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, `"code": "validation"`) || !strings.Contains(stdout, "doesn't cover the Usetix fee of €1.20") {
		t.Fatalf("credit: %d %s", code, stdout)
	}

	status = http.StatusForbidden
	stdout, _, code = runCLI(t, []string{"events", "book", "club-night", "--ticket", "12=2", "--payment", "till", "--yes", "--json"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, `"code": "forbidden"`) || !strings.Contains(stdout, "Personal co-organizer tokens book free tickets.") {
		t.Fatalf("forbidden: %d %s", code, stdout)
	}
}
