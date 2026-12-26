package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const v1FreePageLive = `{
  "kind":"home","title":"Usetix Club","state":"live","shows":"free_page","held":false,"discardable":false,"designing":false,"design_error":"","repairing":false,
  "design":{"id":"sec_1","template":"<main><h1>{{ shop.name }}</h1></main>","stylesheet":"h1 { color: red; }","look_accent":"#111111","held":false,"check_status":"passed","checked_at":"2026-11-17T12:00:00Z","updated_at":"2026-11-17T12:00:04Z"},
  "check_report":{"passed":true,"render_error":"","violations":[],"unjudged":[]},
  "files":[{"name":"poster.jpg","storage_key":"media/1","content_type":"image/jpeg","byte_size":184220}],
  "parts":[
    {"key":"3f9a1c0b7d2e","name":"Hero","hidden":false,"sources":[],"texts":[{"key":"a81c4e02f6b9","default_value":"Summer Night","value":"Summer Night"}]},
    {"key":"77b0c2d4e6f8","name":"Videos","hidden":true,"sources":[],"texts":[{"key":"c0ffee112233","default_value":"Friday","value":"Freitag"}]}
  ],
  "guide":""
}`

const v1DesignPreview = `{"fee_net_cents":300,"fee_gross_cents":357,"currency":"EUR","first_page_free":false,"available_cents":2000,"affordable":true,"target_kind":"home","target_title":"Usetix Club","will_hold_for_live":true}`

func TestFreePagesAndBlocksViaV1(t *testing.T) {
	dir := t.TempDir()
	tplPath := filepath.Join(dir, "home.liquid")
	cssPath := filepath.Join(dir, "home.css")
	_ = os.WriteFile(tplPath, []byte("<main><h1>{{ shop.name }}</h1></main>\n"), 0o600)
	_ = os.WriteFile(cssPath, []byte("h1 { color: red; }\n"), 0o600)

	var requests []string
	var lastBody map[string]any
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, received map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.RequestURI())
		if received != nil {
			lastBody = received
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1":
			_, _ = io.WriteString(w, v1AccountPayload)
		case "/api/v1/accounts/acc_1/events":
			_, _ = io.WriteString(w, `[{"id":"evt_1","numeric_id":1,"slug":"summer-night","title":"Summer Night"}]`)
		case "/api/v1/accounts/acc_1/website/versions":
			_, _ = io.WriteString(w, `[`+v1LiveShopVersion+`,`+v1DraftShopVersion+`]`)
		case "/api/v1/accounts/acc_1/website/free-pages":
			if r.Method == http.MethodDelete {
				_, _ = io.WriteString(w, `{"status":"ok"}`)
				return
			}
			_, _ = io.WriteString(w, v1FreePageLive)
		case "/api/v1/accounts/acc_1/website/designer/free-page-preview":
			_, _ = io.WriteString(w, v1DesignPreview)
		case "/api/v1/accounts/acc_1/website/free-pages/check",
			"/api/v1/accounts/acc_1/website/free-pages/publish",
			"/api/v1/accounts/acc_1/website/free-pages/discard",
			"/api/v1/accounts/acc_1/website/free-pages/blocks":
			_, _ = io.WriteString(w, v1FreePageLive)
		case "/api/v1/accounts/acc_1/website/designer/requests":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"req_1","kind":"free_page","state":"pending"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	// Show home, event, version
	stdout, stderr, code := runCLI(t, []string{"--styled", "free-pages", "show", "home"}, "", env, nil)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Usetix Club (home page)") || !strings.Contains(stdout, "3.00 EUR") {
		t.Fatalf("show home: %d %q %q", code, stdout, stderr)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "show", "--event", "summer-night", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "GET /api/v1/accounts/acc_1/website/free-pages?event_id=evt_1") {
		t.Fatalf("show event: %d %v", code, requests)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "show", "home", "--version", "4", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "GET /api/v1/accounts/acc_1/website/free-pages?page_key=home&version_id=ver_4") {
		t.Fatalf("show version: %d %v", code, requests)
	}

	// Set
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "set", "home", "--template", tplPath, "--stylesheet", cssPath, "--hold", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PUT /api/v1/accounts/acc_1/website/free-pages") || lastBody["hold"] != true || lastBody["page_key"] != "home" {
		t.Fatalf("set: %d %v %#v", code, requests, lastBody)
	}

	// Check
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "check", "home", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/free-pages/check") {
		t.Fatalf("check: %d %v", code, requests)
	}

	// Publish, discard, remove
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "publish", "home", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/free-pages/publish") {
		t.Fatalf("publish: %d %v", code, requests)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "discard", "home", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/free-pages/discard") {
		t.Fatalf("discard: %d %v", code, requests)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "remove", "home", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "DELETE /api/v1/accounts/acc_1/website/free-pages?page_key=home") {
		t.Fatalf("remove: %d %v", code, requests)
	}

	// Design preview + confirmed request
	requests = nil
	stdout, stderr, code = runCLI(t, []string{"--styled", "free-pages", "design", "home", "--prompt", "Dark and classy"}, "", env, nil)
	if code != 1 || !strings.Contains(stdout+stderr, "3.00 EUR") || !strings.Contains(stdout+stderr, "--yes") {
		t.Fatalf("design preview: %d %q %q", code, stdout, stderr)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "design", "home", "--prompt", "Dark and classy", "--yes", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/designer/requests") || lastBody["prompt"] != "Dark and classy" {
		t.Fatalf("design: %d %v %#v", code, requests, lastBody)
	}

	// Blocks list, hide, reword, move
	stdout, _, code = runCLI(t, []string{"free-pages", "blocks", "list", "home", "--ids-only"}, "", env, nil)
	if code != 0 || stdout != "3f9a1c0b7d2e\n77b0c2d4e6f8\n" {
		t.Fatalf("blocks list: %d %q", code, stdout)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "blocks", "hide", "home", "77b0c2d4e6f8", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PATCH /api/v1/accounts/acc_1/website/free-pages/blocks") || lastBody["hidden"] != true {
		t.Fatalf("blocks hide: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "blocks", "reword", "home", "77b0c2d4e6f8", "--text", "c0ffee112233=Freitag", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PATCH /api/v1/accounts/acc_1/website/free-pages/blocks") || lastBody["text_key"] != "c0ffee112233" {
		t.Fatalf("blocks reword: %d %v %#v", code, requests, lastBody)
	}
	requests = nil
	_, _, code = runCLI(t, []string{"free-pages", "blocks", "move", "home", "77b0c2d4e6f8", "--position", "1", "--json"}, "", env, nil)
	if code != 0 || !hasRequest(requests, "PATCH /api/v1/accounts/acc_1/website/free-pages/blocks") || lastBody["position"] != float64(1) {
		t.Fatalf("blocks move: %d %v %#v", code, requests, lastBody)
	}
}
