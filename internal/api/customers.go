package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type Customer struct {
	ID                 int64   `json:"id"`
	Email              string  `json:"email"`
	Salutation         *string `json:"salutation"`
	Title              *string `json:"title"`
	Name               *string `json:"name"`
	Company            *string `json:"company"`
	Phone              *string `json:"phone"`
	TotalSpent         Money   `json:"total_spent"`
	MarketingConsent   bool    `json:"marketing_consent"`
	MarketingConsentAt *string `json:"marketing_consent_at"`
	CreatedAt          string  `json:"created_at"`
}

type CustomerDetail struct {
	Customer
	Orders []Order `json:"orders"`
}

type CustomersStats struct {
	CustomerCount int   `json:"customer_count"`
	TotalSpent    Money `json:"total_spent"`
}

type CustomersResponse struct {
	Customers  []Customer       `json:"customers"`
	Stats      CustomersStats   `json:"stats"`
	Pagination OrdersPagination `json:"pagination"`
}

type CustomersQuery struct {
	Period        string
	EventSlug     string
	Query         string
	MarketingOnly bool
	Limit         int
	Page          string
}

type v1Customer struct {
	ID               string   `json:"id"`
	NumericID        int64    `json:"numeric_id"`
	AccountID        string   `json:"account_id"`
	Email            string   `json:"email"`
	Salutation       string   `json:"salutation"`
	Title            string   `json:"title"`
	Name             string   `json:"name"`
	Company          string   `json:"company"`
	Phone            string   `json:"phone"`
	EmailMarketable  bool     `json:"email_marketable"`
	MarketingOptInAt string   `json:"marketing_opt_in_at"`
	Tags             []string `json:"tags"`
	Notes            string   `json:"notes"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`
}

type v1CustomerListing struct {
	Customer   v1Customer `json:"customer"`
	OrderCount int64      `json:"order_count"`
	SpentCents int64      `json:"spent_cents"`
}

type v1CustomerDirectory struct {
	Customers       []v1CustomerListing `json:"customers"`
	CustomerCount   int64               `json:"customer_count"`
	MarketableCount int64               `json:"marketable_count"`
	SpentCents      int64               `json:"spent_cents"`
	AnyCustomers    bool                `json:"any_customers"`
	Currency        string              `json:"currency"`
	Timezone        string              `json:"timezone"`
	Page            int32               `json:"page"`
	PageSize        int32               `json:"page_size"`
}

func mapV1Customer(c v1Customer, spentCents int64, currency string) Customer {
	return Customer{
		ID:                 c.NumericID,
		Email:              c.Email,
		Salutation:         strPtr(c.Salutation),
		Title:              strPtr(c.Title),
		Name:               strPtr(c.Name),
		Company:            strPtr(c.Company),
		Phone:              strPtr(c.Phone),
		TotalSpent:         formatCents(spentCents, currency),
		MarketingConsent:   c.EmailMarketable,
		MarketingConsentAt: strPtr(c.MarketingOptInAt),
		CreatedAt:          c.CreatedAt,
	}
}

func (client *Client) resolveCustomerByNumericID(ctx context.Context, accountID string, numericID int64) (v1Customer, error) {
	var list []v1Customer
	if err := client.get(ctx, v1AccountPath(accountID, "/customers?limit=500"), &list); err != nil {
		return v1Customer{}, err
	}
	for _, c := range list {
		if c.NumericID == numericID {
			return c, nil
		}
	}
	// If the account has more than 500 customers, walk paginated directory pages.
	if len(list) == 500 {
		for page := 1; page <= 100; page++ {
			var dir v1CustomerDirectory
			if err := client.get(ctx, v1AccountPath(accountID, fmt.Sprintf("/customers/search?page=%d&page_size=100", page)), &dir); err != nil {
				return v1Customer{}, err
			}
			for _, item := range dir.Customers {
				if item.Customer.NumericID == numericID {
					return item.Customer, nil
				}
			}
			if int64(page)*100 >= dir.CustomerCount || len(dir.Customers) == 0 {
				break
			}
		}
	}
	return v1Customer{}, &APIError{
		StatusCode: http.StatusNotFound,
		Message:    fmt.Sprintf("customer %d not found", numericID),
	}
}

func (client *Client) ListCustomers(ctx context.Context, query CustomersQuery) (CustomersResponse, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return CustomersResponse{}, err
	}
	page, err := decodePageCursor(query.Page)
	if err != nil {
		return CustomersResponse{}, err
	}

	values := url.Values{}
	if query.Period != "" {
		values.Set("period", query.Period)
	}
	if query.EventSlug != "" {
		ev, evErr := client.resolveEvent(ctx, accountID, query.EventSlug)
		if evErr != nil {
			return CustomersResponse{}, evErr
		}
		values.Set("event_id", ev.ID)
	}
	if query.Query != "" {
		values.Set("query", query.Query)
	}
	if query.MarketingOnly {
		values.Set("marketing_only", "true")
	}
	limit := query.Limit
	if limit <= 0 {
		limit = 50
	}
	values.Set("page", strconv.Itoa(page))
	values.Set("page_size", strconv.Itoa(limit))

	var dir v1CustomerDirectory
	if err := client.get(ctx, v1AccountPath(accountID, "/customers/search?"+values.Encode()), &dir); err != nil {
		return CustomersResponse{}, err
	}

	customers := make([]Customer, 0, len(dir.Customers))
	for _, item := range dir.Customers {
		customers = append(customers, mapV1Customer(item.Customer, item.SpentCents, dir.Currency))
	}
	pageSize := int(dir.PageSize)
	if pageSize <= 0 {
		pageSize = limit
	}
	var nextPage *string
	if int64(page)*int64(pageSize) < dir.CustomerCount {
		nextPage = strPtr(encodePageCursor(page + 1))
	}

	return CustomersResponse{
		Customers: customers,
		Stats: CustomersStats{
			CustomerCount: int(dir.CustomerCount),
			TotalSpent:    formatCents(dir.SpentCents, dir.Currency),
		},
		Pagination: OrdersPagination{
			TotalCount: int(dir.CustomerCount),
			Limit:      pageSize,
			NextPage:   nextPage,
		},
	}, nil
}

func (client *Client) ListAllCustomers(ctx context.Context, query CustomersQuery) (CustomersResponse, error) {
	response, err := client.ListCustomers(ctx, query)
	if err != nil {
		return CustomersResponse{}, err
	}

	seen := map[string]struct{}{}
	for response.Pagination.NextPage != nil {
		cursor := *response.Pagination.NextPage
		if _, exists := seen[cursor]; exists {
			return CustomersResponse{}, fmt.Errorf("Usetix API returned a repeated customers pagination cursor")
		}
		seen[cursor] = struct{}{}

		query.Page = cursor
		next, err := client.ListCustomers(ctx, query)
		if err != nil {
			return CustomersResponse{}, err
		}
		response.Customers = append(response.Customers, next.Customers...)
		response.Pagination = next.Pagination
	}

	response.Pagination.TotalCount = response.Stats.CustomerCount
	return response, nil
}

func (client *Client) GetCustomer(ctx context.Context, customerID int64) (CustomerDetail, error) {
	info, err := client.accountInfo(ctx)
	if err != nil {
		return CustomerDetail{}, err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, info.ID, customerID)
	if err != nil {
		return CustomerDetail{}, err
	}

	var listing v1CustomerListing
	if err := client.get(ctx, v1AccountPath(info.ID, "/customers/"+url.PathEscape(cust.ID)+"/listing"), &listing); err != nil {
		return CustomerDetail{}, err
	}

	var orderDir v1OrderDirectory
	_ = client.get(ctx, v1AccountPath(info.ID, "/orders/search?customer_id="+url.QueryEscape(cust.ID)+"&page_size=100"), &orderDir)

	currency := orderDir.Currency
	if currency == "" {
		currency = client.accountCurrency(ctx)
	}
	shopBase := client.shopBaseURL(info.Slug)
	orders := make([]Order, 0, len(orderDir.Orders))
	for _, o := range orderDir.Orders {
		orders = append(orders, mapV1OrderListing(o, shopBase))
	}

	return CustomerDetail{
		Customer: mapV1Customer(listing.Customer, listing.SpentCents, currency),
		Orders:   orders,
	}, nil
}

// UpdateCustomerInput preserves omitted fields in a partial update; an empty
// string clears a field.
type UpdateCustomerInput struct {
	Salutation *string `json:"salutation,omitempty"`
	Title      *string `json:"title,omitempty"`
	Name       *string `json:"name,omitempty"`
	Company    *string `json:"company,omitempty"`
	Phone      *string `json:"phone,omitempty"`
}

func (client *Client) UpdateCustomer(ctx context.Context, customerID int64, input UpdateCustomerInput) (Customer, error) {
	accountID, err := client.AccountID(ctx)
	if err != nil {
		return Customer{}, err
	}
	cust, err := client.resolveCustomerByNumericID(ctx, accountID, customerID)
	if err != nil {
		return Customer{}, err
	}

	var updated v1Customer
	if err := client.put(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)), input, &updated); err != nil {
		return Customer{}, err
	}
	var spentCents int64
	if listing := (v1CustomerListing{}); client.get(ctx, v1AccountPath(accountID, "/customers/"+url.PathEscape(cust.ID)+"/listing"), &listing) == nil {
		spentCents = listing.SpentCents
	}
	return mapV1Customer(updated, spentCents, client.accountCurrency(ctx)), nil
}
