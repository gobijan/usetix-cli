package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1LiveShopVersion = `{
  "version":{"id":"ver_1","numeric_id":1,"account_id":"acc_1","name":"Live","live":true,"look_json":"{\"theme\":\"light\",\"accent_color\":\"#111111\",\"heading_font\":\"geist\",\"body_font\":\"geist\"}","shop_theme":"","shop_theme_digest":"","published_at":"2026-11-01T09:00:00Z","creator_id":"usr_1","created_at":"2026-11-01T09:00:00Z","updated_at":"2026-11-01T09:00:00Z"},
  "being_designed":false,"theme_renewed":false,"home_free_page":"live","events_free_page":"none","unready_pages":[],"preview_token":""
}`

const v1DraftShopVersion = `{
  "version":{"id":"ver_4","numeric_id":4,"account_id":"acc_1","name":"Sommer 2027","live":false,"look_json":"{\"theme\":\"custom\",\"heading_font\":\"syne\",\"body_font\":\"geist\",\"palette\":{\"page\":\"#101014\"},\"style\":{\"corners\":\"sharp\"}}","shop_theme":"","shop_theme_digest":"","published_at":"","creator_id":"usr_1","created_at":"2026-11-18T09:00:00Z","updated_at":"2026-11-19T09:00:00Z"},
  "being_designed":false,"theme_renewed":false,"home_free_page":"ready","events_free_page":"none","unready_pages":[],"preview_token":""
}`

func TestDesignVersionsListShowCreateRenameDeleteAndPublish(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	draft := v1DraftShopVersion
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if received != nil {
			lastBody = received
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/accounts/acc_1/website/versions":
			_, _ = io.WriteString(w, `[`+v1LiveShopVersion+`,`+draft+`]`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/website/versions":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, draft)
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/accounts/acc_1/website/versions/ver_4":
			_, _ = io.WriteString(w, strings.Replace(draft, `"name":"Sommer 2027"`, `"name":"Sommer"`, 1))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/website/versions/ver_4":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/accounts/acc_1/website/versions/ver_1":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"name":"invalid_input","message":"The live version cannot be deleted."}`)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/accounts/acc_1/website/versions/ver_4/publish":
			_, _ = io.WriteString(w, strings.Replace(draft, `"live":false`, `"live":true`, 1))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// List
	stdout, stderr, code := runCLI(t, []string{"design-versions", "list", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/accounts/acc_1/website/versions") || !strings.Contains(stdout, `"versions"`) {
		t.Fatalf("list: %d %v %s %s", code, requests, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"design-versions", "list", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "1\n4\n" {
		t.Fatalf("ids: %d %q", code, stdout)
	}
	stdout, _, code = runCLI(t, []string{"design-versions", "list", "--count"}, "", env, nil)
	if code != 0 || stdout != "2\n" {
		t.Fatalf("count: %d %q", code, stdout)
	}

	// Show
	stdout, _, code = runCLI(t, []string{"--styled", "design-versions", "show", "4"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "4  Sommer 2027  not live") || !strings.Contains(stdout, "custom, syne / geist") {
		t.Fatalf("show: %d %q", code, stdout)
	}

	// Create
	requests = nil
	stdout, _, code = runCLI(t, []string{"design-versions", "create", "--name", "Sommer 2027", "--from", "1", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/versions") || lastBody["source_version_id"] != "ver_1" {
		t.Fatalf("create: %d %v %#v %s", code, requests, lastBody, stdout)
	}

	// Rename
	requests = nil
	stdout, _, code = runCLI(t, []string{"--styled", "design-versions", "rename", "4", "Sommer"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PATCH /api/v1/accounts/acc_1/website/versions/ver_4") || lastBody["name"] != "Sommer" {
		t.Fatalf("rename: %d %v %#v %q", code, requests, lastBody, stdout)
	}

	// Delete confirmation + live rejection
	requests = nil
	stdout, _, code = runCLI(t, []string{"design-versions", "delete", "4", "--json"}, "", env, nil)
	if code != 1 || len(requests) != 0 || !strings.Contains(stdout, "--yes") {
		t.Fatalf("unconfirmed delete: %d %v %s", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"design-versions", "delete", "4", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/website/versions/ver_4") {
		t.Fatalf("delete: %d %v %s", code, requests, stdout)
	}
	stdout, _, code = runCLI(t, []string{"design-versions", "delete", "1", "--yes", "--json"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, `"code": "validation"`) || !strings.Contains(stdout, "The live version cannot be deleted.") {
		t.Fatalf("live delete: %d %s", code, stdout)
	}

	// Publish preview + confirmed publish
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"--styled", "design-versions", "publish", "4"}, "", env, nil)
	if code != 1 || !strings.Contains(stdout+stderr, "--yes") || !strings.Contains(stdout+stderr, "Sommer 2027") {
		t.Fatalf("publish preview: %d %q %q", code, stdout, stderr)
	}
	requests = nil
	stdout, _, code = runCLI(t, []string{"design-versions", "publish", "4", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/versions/ver_4/publish") || !strings.Contains(stdout, `"live": true`) {
		t.Fatalf("publish: %d %v %s", code, requests, stdout)
	}
}
