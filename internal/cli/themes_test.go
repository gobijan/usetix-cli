package cli

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

const v1ThemeLimelight = `{
  "id":"thm_1","key":"limelight","name":"Limelight",
  "categories":["theater","comedy"],
  "look_json":"{\"theme\":\"custom\",\"accent_color\":\"#E0105A\",\"heading_font\":\"sora\",\"body_font\":\"work_sans\"}",
  "summaries_json":"{\"en\":\"Big pictures, clean edges, the events right at the top.\"}",
  "highlights_json":"[{\"key\":\"events\",\"title\":\"The programme as a poster wall\",\"text\":\"Every event with flyer, date and price in a row to browse.\"}]",
  "pages_json":"{\"home\":{},\"events\":{},\"gallery\":{\"title\":\"Gallery\"}}"
}`

const v1ThemeBokeh = `{
  "id":"thm_2","key":"bokeh","name":"Bokeh",
  "categories":["club"],
  "look_json":"{\"theme\":\"dark\",\"heading_font\":\"poppins\",\"body_font\":\"poppins\"}",
  "summaries_json":"{}",
  "highlights_json":"[]",
  "pages_json":"{\"home\":{},\"events\":{}}"
}`

func TestThemesListAndShowViaV1(t *testing.T) {
	var requests []string
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, _ map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/shop-themes":
			_, _ = io.WriteString(w, `[`+v1ThemeLimelight+`,`+v1ThemeBokeh+`]`)
		case "/api/v1/shop-themes/limelight":
			_, _ = io.WriteString(w, v1ThemeLimelight)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"themes", "list", "--ids-only"}, "", env, nil)
	if code != 0 || stderr != "" || stdout != "limelight\nbokeh\n" || !hasRequest(requests, "GET /api/v1/shop-themes") {
		t.Fatalf("list ids: %d %v %q %q", code, requests, stdout, stderr)
	}
	stdout, _, code = runCLI(t, []string{"--styled", "themes", "list", "--category", "theater"}, "", env, nil)
	if code != 0 || !strings.Contains(stdout, "limelight  Limelight") || strings.Contains(stdout, "bokeh") {
		t.Fatalf("category filter: %d %q", code, stdout)
	}

	requests = nil
	stdout, stderr, code = runCLI(t, []string{"--styled", "themes", "show", "limelight"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "GET /api/v1/shop-themes/limelight") || !strings.Contains(stdout, "The programme as a poster wall") {
		t.Fatalf("show: %d %v %q %q", code, requests, stdout, stderr)
	}

	stdout, _, code = runCLI(t, []string{"themes", "show", "nowhere", "--json"}, "", env, nil)
	if code == 0 || !strings.Contains(stdout, `"code": "not_found"`) {
		t.Fatalf("missing theme: %d %s", code, stdout)
	}
}

func TestDesignVersionsCreateStartsAsAThemeViaV1(t *testing.T) {
	var requests []string
	var lastBody map[string]any
	themed := strings.Replace(v1DraftShopVersion, `"shop_theme":""`, `"shop_theme":"limelight"`, 1)
	_, env := v1TestServer(t, func(w http.ResponseWriter, r *http.Request, body map[string]any) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if body != nil {
			lastBody = body
		}
		switch r.URL.Path {
		case "/api/v1/accounts/acc_1/website/versions":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
				_, _ = io.WriteString(w, themed)
				return
			}
			_, _ = io.WriteString(w, `[`+themed+`]`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	stdout, stderr, code := runCLI(t, []string{"design-versions", "create", "--theme", "limelight", "--name", "Spring programme", "--json"}, "", env, nil)
	if code != 0 || stderr != "" || !hasRequest(requests, "POST /api/v1/accounts/acc_1/website/versions") || lastBody["shop_theme_key"] != "limelight" {
		t.Fatalf("create theme version: %d %v %#v %s %s", code, requests, lastBody, stdout, stderr)
	}
}
