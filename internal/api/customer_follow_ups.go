package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type OpenAnswersQuery struct {
	Status string
	Query  string
	Page   int
}

type OpenAnswersEvent struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type OpenAnswersStats struct {
	Buyers      int `json:"buyers"`
	Answers     int `json:"answers"`
	Uncontacted int `json:"uncontacted"`
	Locked      int `json:"locked"`
}

type NumberedPagination struct {
	Page       int `json:"page"`
	Pages      int `json:"pages"`
	PerPage    int `json:"per_page"`
	TotalCount int `json:"total_count"`
}

type OpenAnswersCustomer struct {
	ID    *int64 `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type MissingAnswer struct {
	CustomFieldID int64   `json:"custom_field_id"`
	Label         string  `json:"label"`
	Per           string  `json:"per"`
	OrderItemID   *string `json:"order_item_id"`
	AttendeeName  *string `json:"attendee_name"`
	Deadline      string  `json:"deadline"`
	Locked        bool    `json:"locked"`
}

type OpenAnswersGroup struct {
	OrderID        string              `json:"order_id"`
	OrderNumber    string              `json:"order_number"`
	Customer       OpenAnswersCustomer `json:"customer"`
	Contacted      bool                `json:"contacted"`
	Locked         bool                `json:"locked"`
	FullyLocked    bool                `json:"fully_locked"`
	LastContactAt  *string             `json:"last_contact_at"`
	MissingAnswers []MissingAnswer     `json:"missing_answers"`
}

type OpenAnswersResponse struct {
	Event      OpenAnswersEvent   `json:"event"`
	Stats      OpenAnswersStats   `json:"stats"`
	Pagination NumberedPagination `json:"pagination"`
	Groups     []OpenAnswersGroup `json:"groups"`
}

type v1EventOpenAnswers struct {
	BuyerCount    int32 `json:"buyer_count"`
	AnswerCount   int32 `json:"answer_count"`
	FilteredCount int32 `json:"filtered_count"`
	Page          int32 `json:"page"`
	PageCount     int32 `json:"page_count"`
	Counts        struct {
		All         int32 `json:"all"`
		Uncontacted int32 `json:"uncontacted"`
		Contacted   int32 `json:"contacted"`
		Locked      int32 `json:"locked"`
	} `json:"counts"`
	Groups []struct {
		OrderID       string `json:"order_id"`
		OrderPublicID string `json:"order_public_id"`
		DisplayNumber string `json:"display_number"`
		BuyerEmail    string `json:"buyer_email"`
		BuyerName     string `json:"buyer_name"`
		Locked        bool   `json:"locked"`
		FullyLocked   bool   `json:"fully_locked"`
		Contacted     bool   `json:"contacted"`
		LastContactAt string `json:"last_contact_at"`
		MissingFields []struct {
			FieldKey     string `json:"field_key"`
			FieldLabel   string `json:"field_label"`
			Scope        string `json:"scope"`
			AdmissionID  string `json:"admission_id"`
			AttendeeName string `json:"attendee_name"`
			Locked       bool   `json:"locked"`
			Deadline     string `json:"deadline"`
		} `json:"missing_fields"`
	} `json:"groups"`
}

func (client *Client) ListOpenAnswers(ctx context.Context, slug string, query OpenAnswersQuery) (OpenAnswersResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return OpenAnswersResponse{}, err
	}
	ev, err := client.resolveEvent(ctx, accountID, slug)
	if err != nil {
		return OpenAnswersResponse{}, err
	}
	values := url.Values{}
	if query.Status != "" {
		values.Set("status", query.Status)
	}
	if query.Query != "" {
		values.Set("query", query.Query)
	}
	if query.Page > 0 {
		values.Set("page", strconv.Itoa(query.Page))
	}
	path := v1AccountPath(accountID, "/events/"+url.PathEscape(ev.ID)+"/open-answers")
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var raw v1EventOpenAnswers
	if err := client.get(ctx, path, &raw); err != nil {
		return OpenAnswersResponse{}, err
	}

	customerIDByEmail := map[string]int64{}
	var custs []v1Customer
	if err := client.get(ctx, v1AccountPath(accountID, "/customers?limit=500"), &custs); err == nil {
		for _, c := range custs {
			if c.NumericID > 0 {
				customerIDByEmail[strings.ToLower(c.Email)] = c.NumericID
			}
		}
	}

	groups := make([]OpenAnswersGroup, 0, len(raw.Groups))
	for _, g := range raw.Groups {
		var custID *int64
		if id, ok := customerIDByEmail[strings.ToLower(g.BuyerEmail)]; ok {
			custID = int64Ptr(id)
		}
		missing := make([]MissingAnswer, 0, len(g.MissingFields))
		for _, f := range g.MissingFields {
			missing = append(missing, MissingAnswer{
				Label:        f.FieldLabel,
				Per:          f.Scope,
				OrderItemID:  strPtr(f.AdmissionID),
				AttendeeName: strPtr(f.AttendeeName),
				Deadline:     f.Deadline,
				Locked:       f.Locked,
			})
		}
		ordPub := g.OrderPublicID
		if ordPub == "" {
			ordPub = g.OrderID
		}
		groups = append(groups, OpenAnswersGroup{
			OrderID:     ordPub,
			OrderNumber: g.DisplayNumber,
			Customer: OpenAnswersCustomer{
				ID:    custID,
				Name:  g.BuyerName,
				Email: g.BuyerEmail,
			},
			Contacted:      g.Contacted,
			Locked:         g.Locked,
			FullyLocked:    g.FullyLocked,
			LastContactAt:  strPtr(g.LastContactAt),
			MissingAnswers: missing,
		})
	}

	return OpenAnswersResponse{
		Event: OpenAnswersEvent{ID: ev.Slug, Title: ev.Title},
		Stats: OpenAnswersStats{
			Buyers:      int(raw.BuyerCount),
			Answers:     int(raw.AnswerCount),
			Uncontacted: int(raw.Counts.Uncontacted),
			Locked:      int(raw.Counts.Locked),
		},
		Pagination: NumberedPagination{
			Page:       int(raw.Page),
			Pages:      int(raw.PageCount),
			PerPage:    25,
			TotalCount: int(raw.FilteredCount),
		},
		Groups: groups,
	}, nil
}

type CustomerContactCreator struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CustomerContact struct {
	ID         int64                   `json:"id"`
	CustomerID int64                   `json:"customer_id"`
	EventSlug  *string                 `json:"event_slug"`
	OrderID    *string                 `json:"order_id"`
	Kind       string                  `json:"kind"`
	Note       string                  `json:"note"`
	OccurredAt string                  `json:"occurred_at"`
	Creator    *CustomerContactCreator `json:"creator"`
	CreatedAt  string                  `json:"created_at"`
	UpdatedAt  string                  `json:"updated_at"`
	Editable   bool                    `json:"editable"`
}

type CustomerContactsPagination struct {
	TotalCount int     `json:"total_count"`
	Limit      int     `json:"limit"`
	NextPage   *string `json:"next_page"`
}

type CustomerContactsResponse struct {
	Contacts   []CustomerContact          `json:"contacts"`
	Pagination CustomerContactsPagination `json:"pagination"`
}

type CustomerContactsQuery struct {
	Limit int
	Page  string
}

type v1CustomerContact struct {
	ID                    string `json:"id"`
	NumericID             int64  `json:"numeric_id"`
	AccountID             string `json:"account_id"`
	CustomerID            string `json:"customer_id"`
	EventID               string `json:"event_id"`
	OrderID               string `json:"order_id"`
	CreatorUserID         string `json:"creator_user_id"`
	Kind                  string `json:"kind"`
	Note                  string `json:"note"`
	OccurredAt            string `json:"occurred_at"`
	AutomaticallyRecorded bool   `json:"automatically_recorded"`
	Editable              bool   `json:"editable"`
	Edited                bool   `json:"edited"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
}

type v1CustomerContactsPage struct {
	Contacts   []v1CustomerContact `json:"contacts"`
	TotalCount int64               `json:"total_count"`
}

func (client *Client) mapV1CustomerContact(c v1CustomerContact, customerNumericID int64, eventSlugs map[string]string, creators map[string]CustomerContactCreator) CustomerContact {
	var eventSlug *string
	if slug, ok := eventSlugs[c.EventID]; ok && slug != "" {
		eventSlug = strPtr(slug)
	}
	var creator *CustomerContactCreator
	if cr, ok := creators[c.CreatorUserID]; ok {
		copyCr := cr
		creator = &copyCr
	}
	return CustomerContact{
		ID:         c.NumericID,
		CustomerID: customerNumericID,
		EventSlug:  eventSlug,
		OrderID:    strPtr(c.OrderID),
		Kind:       c.Kind,
		Note:       c.Note,
		OccurredAt: c.OccurredAt,
		Creator:    creator,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
		Editable:   c.Editable,
	}
}

func (client *Client) contactLookupMaps(ctx context.Context, accountID string) (map[string]string, map[string]CustomerContactCreator) {
	eventSlugs := map[string]string{}
	if events, err := client.listV1Events(ctx, accountID, true); err == nil {
		for _, ev := range events {
			eventSlugs[ev.ID] = ev.Slug
		}
	}
	creators := map[string]CustomerContactCreator{}
	if members, err := client.listV1Members(ctx, accountID, false); err == nil {
		for _, m := range members {
			creators[m.UserID] = CustomerContactCreator{ID: m.UserNumericID, Name: m.UserName}
		}
	}
	return eventSlugs, creators
}

func (client *Client) ListCustomerContacts(ctx context.Context, customerID int64, query CustomerContactsQuery) (CustomerContactsResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return CustomerContactsResponse{}, err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return CustomerContactsResponse{}, err
	}
	page, err := decodePageCursor(query.Page)
	if err != nil {
		return CustomerContactsResponse{}, err
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 25
	}
	offset := (page - 1) * limit
	values := url.Values{
		"limit":  {strconv.Itoa(limit)},
		"offset": {strconv.Itoa(offset)},
	}

	var raw v1CustomerContactsPage
	if err := client.get(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/contacts/search?"+values.Encode()), &raw); err != nil {
		return CustomerContactsResponse{}, err
	}

	eventSlugs, creators := client.contactLookupMaps(ctx, accountID)
	contacts := make([]CustomerContact, 0, len(raw.Contacts))
	for _, c := range raw.Contacts {
		contacts = append(contacts, client.mapV1CustomerContact(c, customerID, eventSlugs, creators))
	}
	var nextPage *string
	if int64(offset+len(contacts)) < raw.TotalCount {
		nextPage = strPtr(encodePageCursor(page + 1))
	}
	return CustomerContactsResponse{
		Contacts: contacts,
		Pagination: CustomerContactsPagination{
			TotalCount: int(raw.TotalCount),
			Limit:      limit,
			NextPage:   nextPage,
		},
	}, nil
}

func (client *Client) resolveCustomerContactByNumericID(ctx context.Context, accountID, customerUUID string, contactID int64, eventID string) (v1CustomerContact, error) {
	for offset := 0; offset < 10000; offset += 100 {
		values := url.Values{
			"limit":  {"100"},
			"offset": {strconv.Itoa(offset)},
		}
		if eventID != "" {
			values.Set("event_id", eventID)
		}
		var page v1CustomerContactsPage
		if err := client.get(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(customerUUID)+"/contacts/search?"+values.Encode()), &page); err != nil {
			return v1CustomerContact{}, err
		}
		for _, c := range page.Contacts {
			if c.NumericID == contactID {
				return c, nil
			}
		}
		if int64(offset+len(page.Contacts)) >= page.TotalCount || len(page.Contacts) == 0 {
			break
		}
	}
	return v1CustomerContact{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("customer interaction %d not found", contactID),
	}
}

func (client *Client) GetCustomerContact(ctx context.Context, customerID, contactID int64) (CustomerContact, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return CustomerContact{}, err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return CustomerContact{}, err
	}
	raw, err := client.resolveCustomerContactByNumericID(ctx, accountID, cust.ID, contactID, "")
	if err != nil {
		return CustomerContact{}, err
	}
	eventSlugs, creators := client.contactLookupMaps(ctx, accountID)
	return client.mapV1CustomerContact(raw, customerID, eventSlugs, creators), nil
}

type CreateCustomerContactInput struct {
	EventSlug     string
	OrderPublicID string
	Kind          string
	Note          string
	OccurredAt    string
}

func (client *Client) CreateCustomerContact(ctx context.Context, customerID int64, input CreateCustomerContactInput) (CustomerContact, string, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return CustomerContact{}, "", err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return CustomerContact{}, "", err
	}
	payload := map[string]any{
		"kind": input.Kind,
		"note": input.Note,
	}
	if input.EventSlug != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, input.EventSlug)
		if evErr != nil {
			return CustomerContact{}, "", evErr
		}
		payload["event_id"] = ev.ID
	}
	if input.OrderPublicID != "" {
		payload["order_id"] = input.OrderPublicID
	}
	if input.OccurredAt != "" {
		payload["occurred_at"] = input.OccurredAt
	}

	var created v1CustomerContact
	_, err = client.post(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/contacts"), payload, &created)
	if err != nil {
		return CustomerContact{}, "", err
	}
	eventSlugs, creators := client.contactLookupMaps(ctx, accountID)
	location := v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/contacts/"+url.PathEscape(created.ID))
	return client.mapV1CustomerContact(created, customerID, eventSlugs, creators), location, nil
}

type CustomerContactContext struct {
	EventSlug     string
	OrderPublicID string
}

// UpdateCustomerContactInput preserves omitted fields in a partial update.
type UpdateCustomerContactInput struct {
	Kind       *string `json:"kind,omitempty"`
	Note       *string `json:"note,omitempty"`
	OccurredAt *string `json:"occurred_at,omitempty"`
}

func (client *Client) UpdateCustomerContact(ctx context.Context, customerID, contactID int64, input UpdateCustomerContactInput, scope CustomerContactContext) (CustomerContact, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return CustomerContact{}, err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return CustomerContact{}, err
	}
	eventID := ""
	if scope.EventSlug != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, scope.EventSlug)
		if evErr != nil {
			return CustomerContact{}, evErr
		}
		eventID = ev.ID
	}
	existing, err := client.resolveCustomerContactByNumericID(ctx, accountID, cust.ID, contactID, eventID)
	if err != nil {
		return CustomerContact{}, err
	}

	var updated v1CustomerContact
	if err := client.patch(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/contacts/"+url.PathEscape(existing.ID)), input, &updated); err != nil {
		return CustomerContact{}, err
	}
	eventSlugs, creators := client.contactLookupMaps(ctx, accountID)
	return client.mapV1CustomerContact(updated, customerID, eventSlugs, creators), nil
}

func (client *Client) DeleteCustomerContact(ctx context.Context, customerID, contactID int64, scope CustomerContactContext) error {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return err
	}
	eventID := ""
	if scope.EventSlug != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, scope.EventSlug)
		if evErr != nil {
			return evErr
		}
		eventID = ev.ID
	}
	existing, err := client.resolveCustomerContactByNumericID(ctx, accountID, cust.ID, contactID, eventID)
	if err != nil {
		return err
	}
	return client.delete(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/contacts/"+url.PathEscape(existing.ID)), nil)
}
