package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testAccountID = "acc_1"

const v1MePayload = `{"user":{"id":"usr_1","name":"Sam Organizer","email":"sam@example.com"},"accounts":[{"id":"acc_1","slug":"klangwerk","name":"Klangwerk","role":"owner"}],"token_scope":"write","webhook_events":["order.paid","order.refunded","ticket.redeemed"]}`

const v1AccountPayload = `{"id":"acc_1","slug":"klangwerk","name":"Klangwerk","currency":"EUR","timezone":"Europe/Berlin","voucher_on_site_redemption":false,"ticket_upgrades_activated_at":"","ticket_upgrade_fee_cents":30,"lounge_booking_fee_cents":800,"platform_vat_rate_bps":1900,"shop_look_json":"{}"}`

// v1TestServer wraps httptest.NewServer with automatic /api/v1/integrations/me
// discovery and Bearer token verification, recording every /api/v1 request.
func v1TestServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request, body map[string]any)) (*httptest.Server, map[string]string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("missing or wrong bearer token on %s %s", r.Method, r.URL.Path)
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v1/integrations/me" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, v1MePayload)
			return
		}
		var body map[string]any
		if r.Body != nil {
			payload, _ := io.ReadAll(r.Body)
			if len(payload) > 0 && strings.HasPrefix(strings.TrimSpace(string(payload)), "{") {
				_ = json.Unmarshal(payload, &body)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		handler(w, r, body)
	}))
	t.Cleanup(server.Close)
	return server, map[string]string{
		"USETIX_TOKEN":      "test-token",
		"USETIX_API_URL":    server.URL,
		"USETIX_NO_KEYRING": "1",
	}
}

func hasRequest(requests []string, want string) bool {
	for _, r := range requests {
		if r == want {
			return true
		}
	}
	return false
}
