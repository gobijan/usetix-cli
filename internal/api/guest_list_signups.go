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

type GuestListForm struct {
	PublicID            *string `json:"public_id"`
	Name                *string `json:"name"`
	Enabled             bool    `json:"enabled"`
	ApprovalMode        string  `json:"approval_mode"`
	TicketID            *int64  `json:"ticket_id"`
	EventCapacityPoolID *int64  `json:"event_capacity_pool_id"`
	MaxCompanions       int     `json:"max_companions"`
	Capacity            int     `json:"capacity"`
	CompanyField        string  `json:"company_field,omitempty"`
	PhoneField          string  `json:"phone_field,omitempty"`
	CompanionNamesField string  `json:"companion_names_field,omitempty"`
	AsksQuestions       *bool   `json:"asks_questions,omitempty"`
	AdmissionCount      int     `json:"admission_count"`
	RemainingCapacity   int     `json:"remaining_capacity"`
	PublicURL           *string `json:"public_url"`
}

type GuestListFormsResponse struct {
	Forms []GuestListForm `json:"forms"`
}

type GuestRequest struct {
	FormID          string                       `json:"form_id"`
	PublicID        string                       `json:"public_id"`
	Name            string                       `json:"name"`
	Email           string                       `json:"email"`
	Company         *string                      `json:"company"`
	Phone           *string                      `json:"phone"`
	Companions      int                          `json:"companions"`
	CompanionNames  []string                     `json:"companion_names"`
	Answers         []GuestRequestAnswer         `json:"answers"`
	PartySize       int                          `json:"party_size"`
	TotalPartySize  int                          `json:"total_party_size,omitempty"`
	Status          string                       `json:"status"`
	CreatedAt       string                       `json:"created_at"`
	ReviewedAt      *string                      `json:"reviewed_at"`
	OrderPublicID   *string                      `json:"order_public_id"`
	PendingAddition *GuestRequestPendingAddition `json:"pending_addition"`
	Additions       []GuestRequestAddition       `json:"additions"`
}

type GuestRequestAnswer struct {
	ID    int64           `json:"id"`
	Label string          `json:"label"`
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value"`
}

type GuestRequestPendingAddition struct {
	Companions     int      `json:"companions"`
	CompanionNames []string `json:"companion_names"`
	CreatedAt      string   `json:"created_at"`
}

type GuestRequestAddition struct {
	Companions    int     `json:"companions"`
	OrderPublicID *string `json:"order_public_id"`
}

type GuestRequestsResponse struct {
	Status       string         `json:"status"`
	PendingCount int            `json:"pending_count"`
	NextPage     *int           `json:"next_page"`
	Requests     []GuestRequest `json:"requests"`
}

type v1GuestListForm struct {
	ID             string `json:"id"`
	AccountID      string `json:"account_id"`
	EventID        string `json:"event_id"`
	TicketTypeID   string `json:"ticket_type_id"`
	Title          string `json:"title"`
	PublicToken    string `json:"public_token"`
	AutoApprove    bool   `json:"auto_approve"`
	MaxCompanions  int32  `json:"max_companions"`
	Capacity       int32  `json:"capacity"`
	AdmissionCount int32  `json:"admission_count"`
	Active         bool   `json:"active"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type v1GuestRequest struct {
	ID              string `json:"id"`
	AccountID       string `json:"account_id"`
	FormID          string `json:"form_id"`
	EventID         string `json:"event_id"`
	Email           string `json:"email"`
	Name            string `json:"name"`
	CompanionsCount int32  `json:"companions_count"`
	Status          string `json:"status"`
	OrderID         string `json:"order_id"`
	Note            string `json:"note"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

func (client *Client) mapV1GuestListForm(f v1GuestListForm, ticketNumByUUID map[string]int64) GuestListForm {
	mode := "manual"
	if f.AutoApprove {
		mode = "automatic"
	}
	var ticketID *int64
	if n, ok := ticketNumByUUID[f.TicketTypeID]; ok && n > 0 {
		ticketID = int64Ptr(n)
	}
	rem := max(int(f.Capacity)-int(f.AdmissionCount), 0)
	var publicURL *string
	if client.baseURL != nil && f.PublicToken != "" {
		u := strings.TrimRight(client.baseURL.String(), "/") + "/guest-lists/" + url.PathEscape(f.PublicToken)
		publicURL = &u
	}
	return GuestListForm{
		PublicID:          strPtr(f.ID),
		Name:              strPtr(f.Title),
		Enabled:           f.Active,
		ApprovalMode:      mode,
		TicketID:          ticketID,
		MaxCompanions:     int(f.MaxCompanions),
		Capacity:          int(f.Capacity),
		AdmissionCount:    int(f.AdmissionCount),
		RemainingCapacity: rem,
		PublicURL:         publicURL,
	}
}

func mapV1GuestRequest(r v1GuestRequest) GuestRequest {
	partySize := 1 + int(r.CompanionsCount)
	var reviewedAt *string
	if r.Status != "pending" && r.UpdatedAt != "" {
		reviewedAt = strPtr(r.UpdatedAt)
	}
	return GuestRequest{
		FormID:         r.FormID,
		PublicID:       r.ID,
		Name:           r.Name,
		Email:          r.Email,
		Companions:     int(r.CompanionsCount),
		CompanionNames: []string{},
		Answers:        []GuestRequestAnswer{},
		PartySize:      partySize,
		TotalPartySize: partySize,
		Status:         r.Status,
		CreatedAt:      r.CreatedAt,
		ReviewedAt:     reviewedAt,
		OrderPublicID:  strPtr(r.OrderID),
		Additions:      []GuestRequestAddition{},
	}
}

func (client *Client) ticketNumericMap(ctx context.Context, accountID, eventID string) map[string]int64 {
	out := map[string]int64{}
	var tickets []v1TicketType
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(eventID)+"/tickets"), &tickets); err == nil {
		for _, t := range tickets {
			out[t.ID] = t.NumericID
		}
	}
	return out
}

func (client *Client) GetGuestListForm(ctx context.Context, slug string, formIDs ...string) (GuestListForm, error) {
	formsResp, err := client.ListGuestListForms(ctx, slug)
	if err != nil {
		return GuestListForm{}, err
	}
	if len(formIDs) > 0 && formIDs[0] != "" {
		want := formIDs[0]
		for _, f := range formsResp.Forms {
			if f.PublicID != nil && *f.PublicID == want {
				return f, nil
			}
		}
		return GuestListForm{}, &APIError{StatusCode: http.StatusNotFound, Message: fmt.Sprintf("guest-list form %q not found", want)}
	}
	if len(formsResp.Forms) == 0 {
		return GuestListForm{}, &APIError{StatusCode: http.StatusNotFound, Message: "no guest-list form configured for this event"}
	}
	if len(formsResp.Forms) > 1 {
		return GuestListForm{}, &APIError{StatusCode: http.StatusUnprocessableEntity, Message: "multiple guest-list forms exist; pass --form-id"}
	}
	return formsResp.Forms[0], nil
}

func (client *Client) ConfigureGuestListForm(_ context.Context, _ string, _ map[string]any, _ ...string) (GuestListForm, error) {
	return GuestListForm{}, notMigratedError("events guest-list configure", "Paket 12b / Guest list — update guest-list form endpoint not yet in /api/v1")
}

func (client *Client) ListGuestRequests(ctx context.Context, slug, status string, page int, formIDs ...string) (GuestRequestsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return GuestRequestsResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return GuestRequestsResponse{}, err
	}
	var raw []v1GuestRequest
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/guest-requests"), &raw); err != nil {
		return GuestRequestsResponse{}, err
	}
	formFilter := ""
	if len(formIDs) > 0 {
		formFilter = formIDs[0]
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].CreatedAt > raw[j].CreatedAt })

	pendingCount := 0
	var filtered []GuestRequest
	for _, r := range raw {
		if formFilter != "" && r.FormID != formFilter {
			continue
		}
		if r.Status == "pending" {
			pendingCount++
		}
		if status != "" && r.Status != status {
			continue
		}
		filtered = append(filtered, mapV1GuestRequest(r))
	}
	if page < 1 {
		page = 1
	}
	const pageSize = 25
	start := (page - 1) * pageSize
	var pageItems []GuestRequest
	var nextPage *int
	if start < len(filtered) {
		end := min(start+pageSize, len(filtered))
		pageItems = filtered[start:end]
		if end < len(filtered) {
			nextPage = intPtr(page + 1)
		}
	} else {
		pageItems = []GuestRequest{}
	}
	return GuestRequestsResponse{
		Status:       status,
		PendingCount: pendingCount,
		NextPage:     nextPage,
		Requests:     pageItems,
	}, nil
}

func (client *Client) ApproveGuestRequest(ctx context.Context, slug, requestID string) (GuestRequest, error) {
	return client.reviewGuestRequest(ctx, slug, requestID, "approve")
}

func (client *Client) RejectGuestRequest(ctx context.Context, slug, requestID string) (GuestRequest, error) {
	return client.reviewGuestRequest(ctx, slug, requestID, "reject")
}

func (client *Client) reviewGuestRequest(ctx context.Context, _, requestID, action string) (GuestRequest, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return GuestRequest{}, err
	}
	var updated v1GuestRequest
	_, err = client.post(ctx, v1AccountPath(accountID, "/guest-requests/"+url.PathEscape(requestID)+"/"+action), nil, &updated)
	if err != nil {
		return GuestRequest{}, err
	}
	return mapV1GuestRequest(updated), nil
}

func (client *Client) ListGuestListForms(ctx context.Context, slug string) (GuestListFormsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return GuestListFormsResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return GuestListFormsResponse{}, err
	}
	var raw []v1GuestListForm
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/guest-list-forms"), &raw); err != nil {
		return GuestListFormsResponse{}, err
	}
	ticketNums := client.ticketNumericMap(ctx, accountID, ev.ID)
	forms := make([]GuestListForm, 0, len(raw))
	for _, f := range raw {
		forms = append(forms, client.mapV1GuestListForm(f, ticketNums))
	}
	return GuestListFormsResponse{Forms: forms}, nil
}

func (client *Client) CreateGuestListForm(ctx context.Context, slug string, attributes map[string]any) (GuestListForm, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return GuestListForm{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return GuestListForm{}, err
	}
	var tickets []v1TicketType
	if err := client.get(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/tickets"), &tickets); err != nil {
		return GuestListForm{}, err
	}
	ticketUUID := ""
	ticketNums := map[string]int64{}
	for _, t := range tickets {
		ticketNums[t.ID] = t.NumericID
		if rawID, ok := toInt64Attr(attributes["ticket_id"]); ok && t.NumericID == rawID {
			ticketUUID = t.ID
		}
	}
	if ticketUUID == "" {
		return GuestListForm{}, &APIError{StatusCode: http.StatusNotFound, Message: "ticket not found on event"}
	}
	title, _ := attributes["name"].(string)
	if strings.TrimSpace(title) == "" {
		title = "Guest list"
	}
	payload := map[string]any{
		"ticket_type_id": ticketUUID,
		"title":          title,
		"auto_approve":   attributes["approval_mode"] == "automatic",
	}
	if v, ok := toInt64Attr(attributes["max_companions"]); ok {
		payload["max_companions"] = int32(v)
	}
	if v, ok := toInt64Attr(attributes["capacity"]); ok && v > 0 {
		payload["capacity"] = int32(v)
	}
	var created v1GuestListForm
	_, err = client.post(ctx, v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/guest-list-forms"), payload, &created)
	if err != nil {
		return GuestListForm{}, err
	}
	return client.mapV1GuestListForm(created, ticketNums), nil
}

func (client *Client) RotateGuestListForm(ctx context.Context, slug, formID string) (GuestListForm, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return GuestListForm{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return GuestListForm{}, err
	}
	var rotated v1GuestListForm
	_, err = client.post(ctx, v1AccountPath(accountID, "/guest-list-forms/"+url.PathEscape(formID)+"/rotate-token"), nil, &rotated)
	if err != nil {
		return GuestListForm{}, err
	}
	return client.mapV1GuestListForm(rotated, client.ticketNumericMap(ctx, accountID, ev.ID)), nil
}
