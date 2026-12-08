package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// OrderSummary is one entry of GET /api/orders. Total is the exact, unrounded
// order total as a decimal string.
type OrderSummary struct {
	ID            string  `json:"id"`
	Code          string  `json:"code"`
	Status        string  `json:"status"`
	Channel       string  `json:"channel"`
	GoodsFlow     string  `json:"goodsFlow"`
	StoreID       string  `json:"storeId"`
	StoreCode     *string `json:"storeCode"`
	CustomerID    *string `json:"customerId"`
	CustomerCode  *string `json:"customerCode"`
	CustomerName  *string `json:"customerName"`
	CustomerPhone *string `json:"customerPhone"`
	LineCount     int     `json:"lineCount"`
	Total         string  `json:"total"`
	CreatedAt     string  `json:"createdAt"`
}

// Order is the GET /api/orders/{code} reply. The nested objects are passed
// through as the API sent them: every money figure in them is an exact decimal
// string and a missing price is null, and re-encoding them through a model of
// ours is how a key or a null gets lost.
type Order struct {
	ID              string          `json:"id"`
	Code            string          `json:"code"`
	Status          string          `json:"status"`
	Channel         string          `json:"channel"`
	GoodsFlow       string          `json:"goodsFlow"`
	StoreID         string          `json:"storeId"`
	CurrencyCode    string          `json:"currencyCode"`
	Note            *string         `json:"note"`
	CreatedAt       string          `json:"createdAt"`
	UpdatedAt       string          `json:"updatedAt"`
	ConfirmedAt     *string         `json:"confirmedAt"`
	CompletedAt     *string         `json:"completedAt"`
	CancelledAt     *string         `json:"cancelledAt"`
	CancelledReason *string         `json:"cancelledReason"`
	Customer        json.RawMessage `json:"customer"`
	Destination     json.RawMessage `json:"destination"`
	Payment         json.RawMessage `json:"payment"`
	Lines           json.RawMessage `json:"lines"`
	Money           json.RawMessage `json:"money"`
}

// ListOrdersParams are the GET /api/orders query parameters.
type ListOrdersParams struct {
	PageParams
	Status      []string // repeated: ?status=a&status=b
	StoreID     string
	CreatedFrom string
	CreatedTo   string
	Q           string
}

// ListOrders calls GET /api/orders.
func (c *Client) ListOrders(ctx context.Context, tenant string, p ListOrdersParams) (*Page[OrderSummary], error) {
	q := url.Values{}
	p.apply(q)
	for _, s := range p.Status {
		q.Add("status", s)
	}
	for k, v := range map[string]string{"storeId": p.StoreID, "createdFrom": p.CreatedFrom, "createdTo": p.CreatedTo, "q": p.Q} {
		if v != "" {
			q.Set(k, v)
		}
	}
	return listPage[OrderSummary](ctx, c, withQuery("/api/orders", q), tenant)
}

// ListAllOrders is ListOrders over every page. See listAll.
func (c *Client) ListAllOrders(ctx context.Context, tenant string, p ListOrdersParams) (*Page[OrderSummary], error) {
	return listAll(func(page int) (*Page[OrderSummary], error) {
		p.Page = page
		return c.ListOrders(ctx, tenant, p)
	})
}

// GetOrder calls GET /api/orders/{code}.
func (c *Client) GetOrder(ctx context.Context, tenant, code string) (*Order, error) {
	return doItem[Order](ctx, c, http.MethodGet, "/api/orders/"+seg(code), nil, tenant)
}
