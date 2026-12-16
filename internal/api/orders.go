package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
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
	UpdatedAt     string  `json:"updatedAt"`
	ConfirmedAt   *string `json:"confirmedAt"`
	IssuedAt      *string `json:"issuedAt"` // goods first left the warehouse; null until then
	CompletedAt   *string `json:"completedAt"`
	CancelledAt   *string `json:"cancelledAt"`
	NoInvoice     bool    `json:"noInvoice"`

	// The include blocks, present only when the list asked for them and passed
	// through as the API sent them (each is exactly the detail's block). A block
	// that was not requested stays absent; a requested invoiceInfo that is null
	// stays null, since a raw null is not empty.
	Lines       json.RawMessage `json:"lines,omitempty"`
	Money       json.RawMessage `json:"money,omitempty"`
	Payment     json.RawMessage `json:"payment,omitempty"`
	InvoiceInfo json.RawMessage `json:"invoiceInfo,omitempty"`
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
	StoreCode       *string         `json:"storeCode"`
	CurrencyCode    string          `json:"currencyCode"`
	Note            *string         `json:"note"`
	CreatedAt       string          `json:"createdAt"`
	UpdatedAt       string          `json:"updatedAt"`
	ConfirmedAt     *string         `json:"confirmedAt"`
	IssuedAt        *string         `json:"issuedAt"`
	CompletedAt     *string         `json:"completedAt"`
	CancelledAt     *string         `json:"cancelledAt"`
	CancelledReason *string         `json:"cancelledReason"`
	NoInvoice       bool            `json:"noInvoice"`
	InvoiceInfo     json.RawMessage `json:"invoiceInfo"`
	Customer        json.RawMessage `json:"customer"`
	Destination     json.RawMessage `json:"destination"`
	Payment         json.RawMessage `json:"payment"`
	Lines           json.RawMessage `json:"lines"`
	Money           json.RawMessage `json:"money"`

	// createdBy and goods are null with a meaning (a system write; not
	// confirmed, no goods card, or unreadable), so they carry no omitempty:
	// a raw null must reach stdout as null, not vanish.
	CreatedBy    json.RawMessage `json:"createdBy"`
	Participants json.RawMessage `json:"participants"`
	Goods        json.RawMessage `json:"goods"`
}

// ListOrdersParams are the GET /api/orders query parameters.
type ListOrdersParams struct {
	PageParams
	Status      []string // repeated: ?status=a&status=b
	StoreID     string
	CreatedFrom string
	CreatedTo   string
	Q           string

	// Inclusive YYYY-MM-DD bounds on the lifecycle days, in the tenant's timezone.
	ConfirmedFrom, ConfirmedTo string
	IssuedFrom, IssuedTo       string
	CompletedFrom, CompletedTo string
	CancelledFrom, CancelledTo string
	UpdatedFrom, UpdatedTo     string

	// HasInvoiceInfo sends hasInvoiceInfo=true; the API accepts no other value.
	HasInvoiceInfo bool
	// Include names the blocks to attach to each row (lines, money, payment,
	// invoice). It is sent as one comma-separated value: the spec declares the
	// parameter explode: false.
	Include []string
}

// OrdersIncludeBlocks are the values GET /api/orders accepts for include.
var OrdersIncludeBlocks = []string{"lines", "money", "payment", "invoice"}

// OrdersIncludeMaxPageSize is the largest pageSize GET /api/orders accepts
// when include is set; a larger one is a 400.
const OrdersIncludeMaxPageSize = 50

// ListOrders calls GET /api/orders.
func (c *Client) ListOrders(ctx context.Context, tenant string, p ListOrdersParams) (*Page[OrderSummary], error) {
	q := url.Values{}
	p.apply(q)
	for _, s := range p.Status {
		q.Add("status", s)
	}
	for k, v := range map[string]string{
		"storeId": p.StoreID, "createdFrom": p.CreatedFrom, "createdTo": p.CreatedTo, "q": p.Q,
		"confirmedFrom": p.ConfirmedFrom, "confirmedTo": p.ConfirmedTo,
		"issuedFrom": p.IssuedFrom, "issuedTo": p.IssuedTo,
		"completedFrom": p.CompletedFrom, "completedTo": p.CompletedTo,
		"cancelledFrom": p.CancelledFrom, "cancelledTo": p.CancelledTo,
		"updatedFrom": p.UpdatedFrom, "updatedTo": p.UpdatedTo,
	} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if p.HasInvoiceInfo {
		q.Set("hasInvoiceInfo", "true")
	}
	if len(p.Include) > 0 {
		q.Set("include", strings.Join(p.Include, ","))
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
