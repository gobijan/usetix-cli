package api

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
)

// Theme is one of Usetix's ready-made designs for a whole shop: a look, the
// designs for the home page and for all events' pages, and with some a few
// pages of the website. Setting one up makes it a design version that isn't
// live (CreateDesignVersion with shop_theme).
type Theme struct {
	Key          string             `json:"key"`
	Name         string             `json:"name"`
	Summary      *string            `json:"summary"`
	Categories   []string           `json:"categories"`
	Pages        []string           `json:"pages"`
	WebsitePages []ThemeWebsitePage `json:"website_pages"`
	Highlights   []ThemeHighlight   `json:"highlights"`
	Look         DesignVersionLook  `json:"look"`
	URL          string             `json:"url"`
}

// ThemeWebsitePage is a page of the website a theme brings along, made as a
// draft when the theme is set up.
type ThemeWebsitePage struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

type ThemeHighlight struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

type ThemesResponse struct {
	Themes []Theme `json:"themes"`
}

type v1ShopTheme struct {
	ID                  string   `json:"id"`
	Key                 string   `json:"key"`
	Name                string   `json:"name"`
	Categories          []string `json:"categories"`
	FeaturedAt          string   `json:"featured_at"`
	ListedAt            string   `json:"listed_at"`
	ReleasedAt          string   `json:"released_at"`
	LookJSON            string   `json:"look_json"`
	WordsByLanguageJSON string   `json:"words_by_language_json"`
	SummariesJSON       string   `json:"summaries_json"`
	HighlightsJSON      string   `json:"highlights_json"`
	PagesJSON           string   `json:"pages_json"`
}

func mapV1ShopTheme(raw v1ShopTheme) Theme {
	cats := raw.Categories
	if cats == nil {
		cats = []string{}
	}
	var summary *string
	var summaries map[string]string
	if err := json.Unmarshal([]byte(raw.SummariesJSON), &summaries); err == nil {
		if s := strings.TrimSpace(summaries["en"]); s != "" {
			summary = strPtr(s)
		} else if s := strings.TrimSpace(summaries["de"]); s != "" {
			summary = strPtr(s)
		} else {
			for _, v := range summaries {
				if strings.TrimSpace(v) != "" {
					summary = strPtr(strings.TrimSpace(v))
					break
				}
			}
		}
	}

	pages := []string{}
	websitePages := []ThemeWebsitePage{}
	var pagesMap map[string]any
	if err := json.Unmarshal([]byte(raw.PagesJSON), &pagesMap); err == nil {
		for k, val := range pagesMap {
			if k == "home" || k == "events" {
				pages = append(pages, k)
				continue
			}
			title := k
			if obj, ok := val.(map[string]any); ok {
				if t, ok := obj["title"].(string); ok && t != "" {
					title = t
				}
			}
			websitePages = append(websitePages, ThemeWebsitePage{Key: k, Title: title})
		}
	}
	if len(pages) == 0 {
		var pageSlice []string
		if err := json.Unmarshal([]byte(raw.PagesJSON), &pageSlice); err == nil {
			pages = pageSlice
		}
	}

	highlights := []ThemeHighlight{}
	var hlList []ThemeHighlight
	if err := json.Unmarshal([]byte(raw.HighlightsJSON), &hlList); err == nil {
		highlights = hlList
	} else {
		var hlByLang map[string][]ThemeHighlight
		if err := json.Unmarshal([]byte(raw.HighlightsJSON), &hlByLang); err == nil {
			if list := hlByLang["en"]; len(list) > 0 {
				highlights = list
			} else if list := hlByLang["de"]; len(list) > 0 {
				highlights = list
			}
		}
	}

	return Theme{
		Key:          raw.Key,
		Name:         raw.Name,
		Summary:      summary,
		Categories:   cats,
		Pages:        pages,
		WebsitePages: websitePages,
		Highlights:   highlights,
		Look:         parseDesignVersionLook(raw.LookJSON),
	}
}

// ListThemes lists the themes, or those made for one kind of organizer.
func (client *Client) ListThemes(ctx context.Context, category string) (ThemesResponse, error) {
	var raw []v1ShopTheme
	if err := client.get(ctx, "/api/v1/shop-themes", &raw); err != nil {
		return ThemesResponse{}, err
	}
	want := strings.ToLower(strings.TrimSpace(category))
	themes := make([]Theme, 0, len(raw))
	for _, t := range raw {
		mapped := mapV1ShopTheme(t)
		if want != "" && !slices.Contains(mapped.Categories, want) {
			continue
		}
		themes = append(themes, mapped)
	}
	return ThemesResponse{Themes: themes}, nil
}

func (client *Client) GetTheme(ctx context.Context, key string) (Theme, error) {
	var raw v1ShopTheme
	if err := client.get(ctx, "/api/v1/shop-themes/"+url.PathEscape(key), &raw); err != nil {
		return Theme{}, err
	}
	return mapV1ShopTheme(raw), nil
}
