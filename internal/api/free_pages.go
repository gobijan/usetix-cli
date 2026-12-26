package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// FreePageTarget names one free page: an event's (Event, its slug), or one of
// the website's (Page: "home", "events" for the design every event's page
// wears, or a page's address). With Version, Page is that design version's
// own "home" or "events" instead of the live shop's.
type FreePageTarget struct {
	Event   string
	Page    string
	Version int64
}

// FreePage is a whole page in the organizer's own design.
type FreePage struct {
	Kind        string          `json:"kind"`
	Title       string          `json:"title"`
	State       string          `json:"state"`
	Shows       string          `json:"shows"`
	Held        bool            `json:"held"`
	Template    *string         `json:"template"`
	Stylesheet  *string         `json:"stylesheet"`
	FollowsLook bool            `json:"follows_look"`
	Files       []FreePageFile  `json:"files"`
	Parts       []FreePagePart  `json:"parts"`
	Check       *FreePageCheck  `json:"check"`
	DesignFee   *Money          `json:"design_fee"`
	Design      *FreePageDesign `json:"design"`
	URL         string          `json:"url"`
	UpdatedAt   *string         `json:"updated_at"`
}

type FreePageFile struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	ByteSize    int64  `json:"byte_size"`
}

type FreePagePart struct {
	Key     string           `json:"key"`
	Name    string           `json:"name"`
	Heading *string          `json:"heading"`
	Anchor  *string          `json:"anchor"`
	Hidden  bool             `json:"hidden"`
	Texts   []FreePageText   `json:"texts"`
	Media   []FreePageMedium `json:"media"`
	Items   []FreePageItem   `json:"items"`
	URL     string           `json:"url"`
}

type FreePageText struct {
	Key      string `json:"key"`
	Kind     string `json:"kind"`
	Original string `json:"original"`
	Text     string `json:"text"`
}

type FreePageMedium struct {
	Kind  string  `json:"kind"`
	File  string  `json:"file"`
	Still *string `json:"still"`
}

type FreePageItem struct {
	Number int      `json:"number"`
	Name   string   `json:"name"`
	Texts  []string `json:"texts"`
	Files  []string `json:"files"`
}

type FreePageCheck struct {
	Passed      bool               `json:"passed"`
	CheckedAt   string             `json:"checked_at"`
	Problems    []string           `json:"problems"`
	Violations  []map[string]any   `json:"violations"`
	Unjudged    []string           `json:"unjudged"`
	RenderError *string            `json:"render_error"`
	Pictures    map[string]*string `json:"pictures"`
}

type FreePageDesign struct {
	State       string  `json:"state"`
	Error       *string `json:"error"`
	RequestedAt string  `json:"requested_at"`
	Fee         Money   `json:"fee"`
}

type DesignVersion struct {
	ID               int64                   `json:"id"`
	Name             string                  `json:"name"`
	Live             bool                    `json:"live"`
	ShopTheme        *string                 `json:"shop_theme"`
	ShopThemeRenewed bool                    `json:"shop_theme_renewed"`
	PublishedAt      *string                 `json:"published_at"`
	Look             DesignVersionLook       `json:"look"`
	FreePages        []DesignVersionFreePage `json:"free_pages"`
	URL              string                  `json:"url"`
	CreatedAt        string                  `json:"created_at"`
	UpdatedAt        string                  `json:"updated_at"`
}

type DesignVersionLook struct {
	Theme           string         `json:"theme"`
	AccentColor     *string        `json:"accent_color"`
	ShopHeadingFont string         `json:"shop_heading_font"`
	ShopBodyFont    string         `json:"shop_body_font"`
	ShopPalette     map[string]any `json:"shop_palette"`
	ShopStyle       map[string]any `json:"shop_style"`
}

type DesignVersionFreePage struct {
	Kind  string `json:"kind"`
	State string `json:"state"`
	URL   string `json:"url"`
}

type DesignVersionsResponse struct {
	Versions []DesignVersion `json:"versions"`
}

type v1ShopVersion struct {
	ID              string `json:"id"`
	NumericID       int64  `json:"numeric_id"`
	AccountID       string `json:"account_id"`
	Name            string `json:"name"`
	Live            bool   `json:"live"`
	LookJSON        string `json:"look_json"`
	ShopTheme       string `json:"shop_theme"`
	ShopThemeDigest string `json:"shop_theme_digest"`
	PublishedAt     string `json:"published_at"`
	CreatorID       string `json:"creator_id"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type v1ShopVersionView struct {
	Version        v1ShopVersion `json:"version"`
	BeingDesigned  bool          `json:"being_designed"`
	ThemeRenewed   bool          `json:"theme_renewed"`
	HomeFreePage   string        `json:"home_free_page"`
	EventsFreePage string        `json:"events_free_page"`
	UnreadyPages   []string      `json:"unready_pages"`
	PreviewToken   string        `json:"preview_token"`
}

type v1FreePageSection struct {
	ID          string `json:"id"`
	Template    string `json:"template"`
	Stylesheet  string `json:"stylesheet"`
	LookAccent  string `json:"look_accent"`
	Held        bool   `json:"held"`
	CheckStatus string `json:"check_status"`
	CheckedAt   string `json:"checked_at"`
	UpdatedAt   string `json:"updated_at"`
}

type v1FreePageView struct {
	Kind        string             `json:"kind"`
	Title       string             `json:"title"`
	State       string             `json:"state"`
	Shows       string             `json:"shows"`
	Held        bool               `json:"held"`
	Discardable bool               `json:"discardable"`
	Designing   bool               `json:"designing"`
	DesignError string             `json:"design_error"`
	Repairing   bool               `json:"repairing"`
	Design      *v1FreePageSection `json:"design"`
	LiveDesign  *v1FreePageSection `json:"live_design"`
	CheckReport struct {
		Passed      bool   `json:"passed"`
		RenderError string `json:"render_error"`
		Violations  []struct {
			ID          string `json:"id"`
			Impact      string `json:"impact"`
			Help        string `json:"help"`
			Description string `json:"description"`
			Target      string `json:"target"`
		} `json:"violations"`
		Unjudged []string `json:"unjudged"`
	} `json:"check_report"`
	Files []struct {
		Name        string `json:"name"`
		StorageKey  string `json:"storage_key"`
		ContentType string `json:"content_type"`
		ByteSize    int64  `json:"byte_size"`
	} `json:"files"`
	Parts []struct {
		Key     string   `json:"key"`
		Name    string   `json:"name"`
		Hidden  bool     `json:"hidden"`
		Sources []string `json:"sources"`
		Texts   []struct {
			Key          string `json:"key"`
			DefaultValue string `json:"default_value"`
			Value        string `json:"value"`
		} `json:"texts"`
	} `json:"parts"`
	Guide string `json:"guide"`
}

type v1DesignFreePagePreview struct {
	FeeNetCents     int64  `json:"fee_net_cents"`
	FeeGrossCents   int64  `json:"fee_gross_cents"`
	Currency        string `json:"currency"`
	FirstPageFree   bool   `json:"first_page_free"`
	AvailableCents  int64  `json:"available_cents"`
	Affordable      bool   `json:"affordable"`
	TargetKind      string `json:"target_kind"`
	TargetTitle     string `json:"target_title"`
	WillHoldForLive bool   `json:"will_hold_for_live"`
}

type resolvedFreePageLocator struct {
	PageKey   string
	EventID   string
	VersionID string
}

func (client *Client) resolveFreePageLocator(ctx context.Context, accountID string, target FreePageTarget) (resolvedFreePageLocator, error) {
	loc := resolvedFreePageLocator{PageKey: target.Page}
	if target.Event != "" {
		ev, err := client.resolveEvent(ctx, accountID, target.Event)
		if err != nil {
			return resolvedFreePageLocator{}, err
		}
		loc.EventID = ev.ID
		loc.PageKey = ""
	}
	if target.Version > 0 {
		ver, err := client.resolveV1ShopVersion(ctx, accountID, target.Version)
		if err != nil {
			return resolvedFreePageLocator{}, err
		}
		loc.VersionID = ver.Version.ID
	}
	return loc, nil
}

func (loc resolvedFreePageLocator) queryParams() url.Values {
	values := url.Values{}
	if loc.PageKey != "" {
		values.Set("page_key", loc.PageKey)
	}
	if loc.EventID != "" {
		values.Set("event_id", loc.EventID)
	}
	if loc.VersionID != "" {
		values.Set("version_id", loc.VersionID)
	}
	return values
}

func (loc resolvedFreePageLocator) putInto(body map[string]any) {
	if loc.PageKey != "" {
		body["page_key"] = loc.PageKey
	}
	if loc.EventID != "" {
		body["event_id"] = loc.EventID
	}
	if loc.VersionID != "" {
		body["version_id"] = loc.VersionID
	}
}

func mapV1FreePage(raw v1FreePageView, designFee *Money, currency string) FreePage {
	files := make([]FreePageFile, 0, len(raw.Files))
	for _, f := range raw.Files {
		files = append(files, FreePageFile{
			Name:        f.Name,
			ContentType: f.ContentType,
			ByteSize:    f.ByteSize,
		})
	}
	parts := make([]FreePagePart, 0, len(raw.Parts))
	for _, p := range raw.Parts {
		texts := make([]FreePageText, 0, len(p.Texts))
		for _, t := range p.Texts {
			texts = append(texts, FreePageText{
				Key:      t.Key,
				Kind:     "text",
				Original: t.DefaultValue,
				Text:     t.Value,
			})
		}
		parts = append(parts, FreePagePart{
			Key:    p.Key,
			Name:   p.Name,
			Hidden: p.Hidden,
			Texts:  texts,
			Media:  []FreePageMedium{},
			Items:  []FreePageItem{},
		})
	}
	var template, stylesheet, updatedAt *string
	followsLook := false
	var check *FreePageCheck
	if raw.Design != nil {
		template = strPtr(raw.Design.Template)
		stylesheet = strPtr(raw.Design.Stylesheet)
		followsLook = raw.Design.LookAccent != ""
		updatedAt = strPtr(raw.Design.UpdatedAt)
		if raw.Design.CheckedAt != "" || raw.CheckReport.RenderError != "" || len(raw.CheckReport.Violations) > 0 || raw.CheckReport.Passed {
			problems := make([]string, 0, len(raw.CheckReport.Violations)+1)
			if raw.CheckReport.RenderError != "" {
				problems = append(problems, raw.CheckReport.RenderError)
			}
			violations := make([]map[string]any, 0, len(raw.CheckReport.Violations))
			for _, v := range raw.CheckReport.Violations {
				if v.Help != "" {
					problems = append(problems, v.Help)
				} else if v.Description != "" {
					problems = append(problems, v.Description)
				}
				violations = append(violations, map[string]any{
					"id":          v.ID,
					"impact":      v.Impact,
					"help":        v.Help,
					"description": v.Description,
					"target":      v.Target,
				})
			}
			unjudged := raw.CheckReport.Unjudged
			if unjudged == nil {
				unjudged = []string{}
			}
			check = &FreePageCheck{
				Passed:      raw.CheckReport.Passed,
				CheckedAt:   raw.Design.CheckedAt,
				Problems:    problems,
				Violations:  violations,
				Unjudged:    unjudged,
				RenderError: strPtr(raw.CheckReport.RenderError),
				Pictures:    map[string]*string{},
			}
		}
	}
	var aiDesign *FreePageDesign
	if raw.Designing {
		aiDesign = &FreePageDesign{
			State: "working",
			Fee:   formatCents(0, currency),
		}
	} else if raw.DesignError != "" {
		aiDesign = &FreePageDesign{
			State: "failed",
			Error: strPtr(raw.DesignError),
			Fee:   formatCents(0, currency),
		}
	}
	return FreePage{
		Kind:        raw.Kind,
		Title:       raw.Title,
		State:       raw.State,
		Shows:       raw.Shows,
		Held:        raw.Held,
		Template:    template,
		Stylesheet:  stylesheet,
		FollowsLook: followsLook,
		Files:       files,
		Parts:       parts,
		Check:       check,
		DesignFee:   designFee,
		Design:      aiDesign,
		UpdatedAt:   updatedAt,
	}
}

func (client *Client) GetFreePage(ctx context.Context, target FreePageTarget) (FreePage, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return FreePage{}, err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return FreePage{}, err
	}
	path := v1AccountPath(accountID, "/website/free-pages")
	if enc := loc.queryParams().Encode(); enc != "" {
		path += "?" + enc
	}
	var raw v1FreePageView
	if err := client.get(ctx, path, &raw); err != nil {
		return FreePage{}, err
	}
	var designFee *Money
	if target.Version == 0 {
		previewPath := v1AccountPath(accountID, "/website/designer/free-page-preview")
		if enc := loc.queryParams().Encode(); enc != "" {
			previewPath += "?" + enc
		}
		var prev v1DesignFreePagePreview
		if pErr := client.get(ctx, previewPath, &prev); pErr == nil {
			feeCents := prev.FeeNetCents
			if prev.FirstPageFree {
				feeCents = 0
			}
			m := formatCents(feeCents, prev.Currency)
			designFee = &m
		}
	}
	return mapV1FreePage(raw, designFee, client.accountCurrency(ctx)), nil
}

func (client *Client) SetFreePage(ctx context.Context, target FreePageTarget, attributes map[string]any) (FreePage, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return FreePage{}, err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return FreePage{}, err
	}
	body := map[string]any{}
	loc.putInto(body)
	if v, ok := attributes["template"]; ok {
		body["template"] = v
	}
	if v, ok := attributes["stylesheet"]; ok {
		body["stylesheet"] = v
	}
	if v, ok := attributes["hold"]; ok {
		body["hold"] = v
	}
	var raw v1FreePageView
	if err := client.put(ctx, v1AccountPath(accountID, "/website/free-pages"), body, &raw); err != nil {
		return FreePage{}, err
	}
	return mapV1FreePage(raw, nil, client.accountCurrency(ctx)), nil
}

func (client *Client) DeleteFreePage(ctx context.Context, target FreePageTarget) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return err
	}
	path := v1AccountPath(accountID, "/website/free-pages")
	if enc := loc.queryParams().Encode(); enc != "" {
		path += "?" + enc
	}
	return client.delete(ctx, path, nil)
}

func (client *Client) CheckFreePage(ctx context.Context, target FreePageTarget) (string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return "", err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return "", err
	}
	body := map[string]any{}
	loc.putInto(body)
	var raw v1FreePageView
	_, err = client.post(ctx, v1AccountPath(accountID, "/website/free-pages/check"), body, &raw)
	return "", err
}

func (client *Client) PublishFreePage(ctx context.Context, target FreePageTarget) (FreePage, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return FreePage{}, err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return FreePage{}, err
	}
	body := map[string]any{}
	loc.putInto(body)
	var raw v1FreePageView
	if _, err := client.post(ctx, v1AccountPath(accountID, "/website/free-pages/publish"), body, &raw); err != nil {
		return FreePage{}, err
	}
	return mapV1FreePage(raw, nil, client.accountCurrency(ctx)), nil
}

func (client *Client) DiscardFreePage(ctx context.Context, target FreePageTarget) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return err
	}
	body := map[string]any{}
	loc.putInto(body)
	var raw v1FreePageView
	_, err = client.post(ctx, v1AccountPath(accountID, "/website/free-pages/discard"), body, &raw)
	return err
}

func (client *Client) DesignFreePage(ctx context.Context, target FreePageTarget, prompt string, change bool) (string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return "", err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return "", err
	}
	body := map[string]any{
		"kind":              "free_page",
		"prompt":            prompt,
		"builds_on_current": change,
	}
	switch {
	case loc.EventID != "":
		body["event_id"] = loc.EventID
		body["placement"] = "canvas"
	case loc.PageKey == "events":
		body["placement"] = "events_canvas"
	case loc.PageKey == "" || loc.PageKey == "home":
		body["placement"] = "canvas"
	default:
		body["page_slug"] = loc.PageKey
		body["placement"] = "canvas"
	}
	if loc.VersionID != "" {
		body["version_id"] = loc.VersionID
	}
	var req map[string]any
	_, err = client.post(ctx, v1AccountPath(accountID, "/website/designer/requests"), body, &req)
	return "", err
}

func (client *Client) UpdateFreePagePart(ctx context.Context, target FreePageTarget, key string, attributes map[string]any) (FreePagePart, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return FreePagePart{}, err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return FreePagePart{}, err
	}
	var lastView v1FreePageView
	if hidden, hasHidden := attributes["hidden"]; hasHidden {
		body := map[string]any{"block_key": key, "hidden": hidden}
		loc.putInto(body)
		if err := client.patch(ctx, v1AccountPath(accountID, "/website/free-pages/blocks"), body, &lastView); err != nil {
			return FreePagePart{}, err
		}
	}
	if textsRaw, hasTexts := attributes["texts"].(map[string]any); hasTexts && len(textsRaw) > 0 {
		keys := make([]string, 0, len(textsRaw))
		for tk := range textsRaw {
			keys = append(keys, tk)
		}
		sort.Strings(keys)
		for _, tk := range keys {
			textVal, _ := textsRaw[tk].(string)
			body := map[string]any{"block_key": key, "text_key": tk, "text": textVal}
			loc.putInto(body)
			if err := client.patch(ctx, v1AccountPath(accountID, "/website/free-pages/blocks"), body, &lastView); err != nil {
				return FreePagePart{}, err
			}
		}
	}
	mapped := mapV1FreePage(lastView, nil, client.accountCurrency(ctx))
	for _, p := range mapped.Parts {
		if p.Key == key {
			return p, nil
		}
	}
	return FreePagePart{Key: key, Texts: []FreePageText{}, Media: []FreePageMedium{}, Items: []FreePageItem{}}, nil
}

func (client *Client) MoveFreePagePart(ctx context.Context, target FreePageTarget, key string, position int) ([]FreePagePart, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return nil, err
	}
	loc, err := client.resolveFreePageLocator(ctx, accountID, target)
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"block_key": key,
		"position":  position,
	}
	loc.putInto(body)
	var raw v1FreePageView
	if err := client.patch(ctx, v1AccountPath(accountID, "/website/free-pages/blocks"), body, &raw); err != nil {
		return nil, err
	}
	return mapV1FreePage(raw, nil, client.accountCurrency(ctx)).Parts, nil
}

func parseDesignVersionLook(rawJSON string) DesignVersionLook {
	m := parseJSONMap(rawJSON)
	look := DesignVersionLook{
		Theme:           "classic",
		ShopHeadingFont: "system",
		ShopBodyFont:    "system",
		ShopPalette:     map[string]any{},
		ShopStyle:       map[string]any{},
	}
	if v, ok := m["theme"].(string); ok && v != "" {
		look.Theme = v
	}
	if v, ok := m["accent_color"].(string); ok && v != "" {
		look.AccentColor = strPtr(v)
	}
	if v, ok := m["heading_font"].(string); ok && v != "" {
		look.ShopHeadingFont = v
	} else if v, ok := m["shop_heading_font"].(string); ok && v != "" {
		look.ShopHeadingFont = v
	}
	if v, ok := m["body_font"].(string); ok && v != "" {
		look.ShopBodyFont = v
	} else if v, ok := m["shop_body_font"].(string); ok && v != "" {
		look.ShopBodyFont = v
	}
	if v, ok := m["palette"].(map[string]any); ok {
		look.ShopPalette = v
	} else if v, ok := m["shop_palette"].(map[string]any); ok {
		look.ShopPalette = v
	}
	if v, ok := m["style"].(map[string]any); ok {
		look.ShopStyle = v
	} else if v, ok := m["shop_style"].(map[string]any); ok {
		look.ShopStyle = v
	}
	return look
}

func mapV1ShopVersionView(v v1ShopVersionView) DesignVersion {
	freePages := []DesignVersionFreePage{}
	if v.HomeFreePage != "" && v.HomeFreePage != "none" {
		freePages = append(freePages, DesignVersionFreePage{Kind: "home", State: v.HomeFreePage})
	}
	if v.EventsFreePage != "" && v.EventsFreePage != "none" {
		freePages = append(freePages, DesignVersionFreePage{Kind: "events", State: v.EventsFreePage})
	}
	return DesignVersion{
		ID:               v.Version.NumericID,
		Name:             v.Version.Name,
		Live:             v.Version.Live,
		ShopTheme:        strPtr(v.Version.ShopTheme),
		ShopThemeRenewed: v.ThemeRenewed,
		PublishedAt:      strPtr(v.Version.PublishedAt),
		Look:             parseDesignVersionLook(v.Version.LookJSON),
		FreePages:        freePages,
		CreatedAt:        v.Version.CreatedAt,
		UpdatedAt:        v.Version.UpdatedAt,
	}
}

func (client *Client) listV1ShopVersions(ctx context.Context, accountID string) ([]v1ShopVersionView, error) {
	var rows []v1ShopVersionView
	if err := client.get(ctx, v1AccountPath(accountID, "/website/versions"), &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (client *Client) resolveV1ShopVersion(ctx context.Context, accountID string, id int64) (v1ShopVersionView, error) {
	rows, err := client.listV1ShopVersions(ctx, accountID)
	if err != nil {
		return v1ShopVersionView{}, err
	}
	for _, r := range rows {
		if r.Version.NumericID == id {
			return r, nil
		}
	}
	return v1ShopVersionView{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("design version %d not found", id),
	}
}

func (client *Client) ListDesignVersions(ctx context.Context) (DesignVersionsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return DesignVersionsResponse{}, err
	}
	rows, err := client.listV1ShopVersions(ctx, accountID)
	if err != nil {
		return DesignVersionsResponse{}, err
	}
	versions := make([]DesignVersion, 0, len(rows))
	for _, r := range rows {
		versions = append(versions, mapV1ShopVersionView(r))
	}
	return DesignVersionsResponse{Versions: versions}, nil
}

func (client *Client) GetDesignVersion(ctx context.Context, id int64) (DesignVersion, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return DesignVersion{}, err
	}
	v, err := client.resolveV1ShopVersion(ctx, accountID, id)
	if err != nil {
		return DesignVersion{}, err
	}
	return mapV1ShopVersionView(v), nil
}

func (client *Client) CreateDesignVersion(ctx context.Context, attributes map[string]any) (DesignVersion, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return DesignVersion{}, "", err
	}
	body := map[string]any{}
	if name, ok := attributes["name"].(string); ok && name != "" {
		body["name"] = name
	}
	if theme, ok := attributes["shop_theme"].(string); ok && theme != "" {
		body["shop_theme_key"] = theme
	}
	if srcNum, ok := toInt64Attr(attributes["source_id"]); ok && srcNum > 0 {
		if src, sErr := client.resolveV1ShopVersion(ctx, accountID, srcNum); sErr == nil {
			body["source_version_id"] = src.Version.ID
		}
	}
	var created v1ShopVersionView
	if _, err := client.post(ctx, v1AccountPath(accountID, "/website/versions"), body, &created); err != nil {
		return DesignVersion{}, "", err
	}
	return mapV1ShopVersionView(created), "", nil
}

func (client *Client) RenameDesignVersion(ctx context.Context, id int64, name string) (DesignVersion, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return DesignVersion{}, err
	}
	v, err := client.resolveV1ShopVersion(ctx, accountID, id)
	if err != nil {
		return DesignVersion{}, err
	}
	var updated v1ShopVersionView
	if err := client.patch(ctx, v1AccountPath(accountID, "/website/versions/"+url.PathEscape(v.Version.ID)), map[string]any{"name": name}, &updated); err != nil {
		return DesignVersion{}, err
	}
	return mapV1ShopVersionView(updated), nil
}

func (client *Client) DeleteDesignVersion(ctx context.Context, id int64) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	v, err := client.resolveV1ShopVersion(ctx, accountID, id)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/website/versions/"+url.PathEscape(v.Version.ID)), nil)
}

func (client *Client) PublishDesignVersion(ctx context.Context, id int64) (DesignVersion, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return DesignVersion{}, err
	}
	v, err := client.resolveV1ShopVersion(ctx, accountID, id)
	if err != nil {
		return DesignVersion{}, err
	}
	var published v1ShopVersionView
	if _, err := client.post(ctx, v1AccountPath(accountID, "/website/versions/"+url.PathEscape(v.Version.ID)+"/publish"), nil, &published); err != nil {
		return DesignVersion{}, err
	}
	return mapV1ShopVersionView(published), nil
}

var _ = json.Unmarshal
var _ = strings.TrimSpace
