package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testV1MeJSON = `{"user":{"id":"usr_1","name":"Owner","email":"owner@example.com"},"accounts":[{"id":"acc_1","slug":"demo","name":"Demo","role":"owner"}],"token_scope":"write","webhook_events":["order.paid"]}`

func TestListEvents(t *testing.T) {
	t.Helper()

	meCalls := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer secret" {
			t.Fatalf("authorization header was not set")
		}
		if request.Header.Get("Accept") != "application/json" {
			t.Fatalf("accept header was not set")
		}
		if request.Header.Get("User-Agent") != "usetix-cli/test" {
			t.Fatalf("user agent = %q", request.Header.Get("User-Agent"))
		}
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/api/v1/integrations/me":
			meCalls++
			_, _ = writer.Write([]byte(testV1MeJSON))
		case "/api/v1/accounts/acc_1/events":
			_, _ = writer.Write([]byte(`[{"id":"evt_1","numeric_id":1,"slug":"summer","title":"Summer","starts_at":"2029-09-01T18:00:00Z","published":true,"listed":true,"currency":"EUR"}]`))
		case "/api/v1/accounts/acc_1/venues":
			_, _ = writer.Write([]byte(`[]`))
		case "/api/v1/accounts/acc_1/event-directory":
			_, _ = writer.Write([]byte(`{"has_events":true,"upcoming_count":1,"tickets_sold":2,"revenue_cents":4200,"currency":"EUR","result_count":1,"page":1,"page_size":25,"events":[]}`))
		default:
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}

	response, err := client.ListEvents(context.Background(), "", false)
	if err != nil {
		t.Fatal(err)
	}
	if meCalls != 1 {
		t.Fatalf("meCalls = %d, want 1", meCalls)
	}
	if len(response.UpcomingEvents) != 1 {
		t.Fatalf("upcoming events = %d, want 1", len(response.UpcomingEvents))
	}
	if response.UpcomingEvents[0].Slug != "summer" {
		t.Fatalf("slug = %q, want summer", response.UpcomingEvents[0].Slug)
	}
	if response.Stats.Revenue.Amount != "42.00" || response.Stats.TicketsSold != 2 {
		t.Fatalf("stats = %#v", response.Stats)
	}
}

func TestListOrdersPaginatesThroughSearchEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/api/v1/integrations/me":
			_, _ = writer.Write([]byte(testV1MeJSON))
		case "/api/v1/accounts/acc_1/orders/search":
			if request.URL.Query().Get("page_size") != "50" {
				t.Fatalf("request URL = %q", request.URL.String())
			}
			_, _ = writer.Write([]byte(`{"orders":[],"totals":{"order_count":12,"ticket_count":12,"net_revenue_cents":4200,"result_count":12,"result_revenue_cents":4200},"any_orders":true,"currency":"EUR","timezone":"Europe/Berlin","page":1,"page_size":50}`))
		default:
			t.Fatalf("unexpected path %q", request.URL.Path)
		}
	}))
	defer server.Close()

	client, err := New(server.URL, "token", "test")
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.ListOrders(context.Background(), OrdersQuery{Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if response.Pagination.TotalCount != 12 || response.Pagination.Limit != 50 || response.Pagination.NextPage != nil {
		t.Fatalf("pagination = %#v", response.Pagination)
	}
}

func TestCheckUsesIntegrationsMe(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet || request.URL.Path != "/api/v1/integrations/me" {
			t.Fatalf("request = %s %s, want GET /api/v1/integrations/me", request.Method, request.URL.Path)
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(testV1MeJSON))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	accID, err := client.AccountID(context.Background())
	if err != nil || accID != "acc_1" {
		t.Fatalf("AccountID = %q, %v", accID, err)
	}
}

func TestReadOnlyTokenWrite403MapsTo401(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if request.URL.Path == "/api/v1/integrations/me" {
			_, _ = writer.Write([]byte(strings.Replace(testV1MeJSON, `"token_scope":"write"`, `"token_scope":"read"`, 1)))
			return
		}
		writer.WriteHeader(http.StatusForbidden)
		_, _ = writer.Write([]byte(`{"name":"forbidden","message":"read-only token cannot perform write operations"}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), http.MethodPost, "/api/v1/accounts/acc_1/events", map[string]any{"title": "Test"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("err = %#v, want 401 APIError", err)
	}
}

func TestRequestSendsJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPut {
			t.Fatalf("method = %q, want PUT", request.Method)
		}
		if request.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("content type = %q", request.Header.Get("Content-Type"))
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"updated":true}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Request(context.Background(), http.MethodPut, "/api/v1/accounts/acc_1/events/evt_1", map[string]any{"listed": true})
	if err != nil {
		t.Fatal(err)
	}
	if response.Data.(map[string]any)["updated"] != true {
		t.Fatalf("response = %#v", response)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", response.StatusCode)
	}
}

func TestRequestPreservesLargeIntegerIDs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"id":9223372036854775807}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Request(context.Background(), http.MethodGet, "/api/v1/accounts/acc_1/events/evt_1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := response.Data.(map[string]any)["id"]; got != json.Number("9223372036854775807") {
		t.Fatalf("id = %#v", got)
	}
}

func TestRequestCapturesResponseMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Location", "/api/v1/accounts/acc_1/events/evt_1")
		writer.Header().Set("ETag", `"event-1"`)
		writer.Header().Set("Link", `</api/v1/accounts/acc_1/events?page=2>; rel="next"`)
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusCreated)
		_, _ = writer.Write([]byte(`{"slug":"summer"}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Request(context.Background(), http.MethodPost, "/api/v1/accounts/acc_1/events", map[string]any{"title": "Summer"})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated || response.Location != "/api/v1/accounts/acc_1/events/evt_1" || response.ETag != `"event-1"` || response.Link == "" {
		t.Fatalf("response metadata = %#v", response)
	}
}

func TestRequestAcceptsEmptySuccessBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Request(context.Background(), http.MethodGet, "/api/v1/integrations/me", nil); err != nil {
		t.Fatal(err)
	}
}

func TestListEventsReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	client, err := New(server.URL, "invalid", "test")
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.ListEvents(context.Background(), "", false)
	apiError, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error = %T, want *APIError", err)
	}
	if apiError.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", apiError.StatusCode)
	}
}

func TestAPIErrorCapturesRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Retry-After", "12")
		http.Error(writer, "slow down", http.StatusTooManyRequests)
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ListEvents(context.Background(), "", false)
	var apiError *APIError
	if !errors.As(err, &apiError) {
		t.Fatalf("error = %T, want *APIError", err)
	}
	if apiError.RetryAfter != 12 {
		t.Fatalf("retry after = %d, want 12", apiError.RetryAfter)
	}
}

func TestAPIErrorFlattensValidationAndGoaErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(request.URL.Path, "/goa") {
			writer.WriteHeader(http.StatusBadRequest)
			_, _ = writer.Write([]byte(`{"name":"invalid_input","message":"title must be 2..160 characters"}`))
			return
		}
		writer.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = writer.Write([]byte(`{"errors":{"title":["can't be blank"],"base":["something failed"]}}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), http.MethodPost, "/api/v1/accounts/acc_1/events", map[string]any{})
	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.Error() != "something failed; title: can't be blank" {
		t.Fatalf("rails error = %v", err)
	}
	_, err = client.Request(context.Background(), http.MethodPost, "/api/v1/accounts/acc_1/events/goa", map[string]any{})
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusBadRequest || apiError.Error() != "title must be 2..160 characters" {
		t.Fatalf("goa error = %v", err)
	}
}

func TestRetryAfterParsesHTTPDate(t *testing.T) {
	if got := retryAfterSeconds("12"); got != 12 {
		t.Fatalf("seconds = %d, want 12", got)
	}
	future := time.Now().Add(90 * time.Second).UTC().Format(http.TimeFormat)
	if got := retryAfterSeconds(future); got < 80 || got > 91 {
		t.Fatalf("seconds = %d, want ~90", got)
	}
	if got := retryAfterSeconds("not a date"); got != 0 {
		t.Fatalf("seconds = %d, want 0", got)
	}
}

func TestDownloadStreamsRawBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Accept") != "*/*" {
			t.Fatalf("accept = %q", request.Header.Get("Accept"))
		}
		writer.Header().Set("Content-Type", "text/csv")
		_, _ = writer.Write([]byte("code,customer\nA1,Jane\n"))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	var buffer strings.Builder
	response, written, err := client.Download(context.Background(), http.MethodGet, "/api/v1/accounts/acc_1/orders.csv", &buffer)
	if err != nil {
		t.Fatal(err)
	}
	if written != int64(buffer.Len()) || buffer.String() != "code,customer\nA1,Jane\n" {
		t.Fatalf("body = %q, written = %d", buffer.String(), written)
	}
	if response.ContentType != "text/csv" {
		t.Fatalf("content type = %q", response.ContentType)
	}
}

func TestResponseOverLimitFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"padding":"`))
		padding := strings.Repeat("x", maxResponseSize)
		_, _ = writer.Write([]byte(padding))
		_, _ = writer.Write([]byte(`"}`))
	}))
	defer server.Close()

	client, err := New(server.URL, "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), http.MethodGet, "/api/v1/integrations/me", nil)
	if err == nil || !strings.Contains(err.Error(), "exceeds the 10 MiB limit") {
		t.Fatalf("error = %v", err)
	}
}

func TestRequestRejectsAbsolutePath(t *testing.T) {
	client, err := New("https://app.usetix.io", "secret", "test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Request(context.Background(), http.MethodGet, "https://example.com/api/v1/integrations/me", nil)
	if err == nil || !strings.Contains(err.Error(), "start with /") {
		t.Fatalf("error = %v", err)
	}
}
