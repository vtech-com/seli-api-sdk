package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Customer and CustomerNote are passed through exactly as the API sent them,
// for the reasons given on Voucher. customFields in particular is the tenant's
// own object, whose shape no model here could know.
type (
	Customer     = json.RawMessage
	CustomerNote = json.RawMessage
)

// ListCustomersParams are the GET /api/customers query parameters.
type ListCustomersParams struct {
	PageParams
	Q                 string
	Code              string
	Phone             string
	Status            []string // repeated; matches any
	Tag               []string // repeated; the customer must carry every one
	StageID           []string // repeated; matches any
	CarerMembershipID []string // repeated; matches any
	BuyerState        string
	ContactName       string
	ContactPhone      string
	ContactEmail      string
	PriceGroupID      string
	PriceGroupCode    string
	ProvinceCode      string

	// The API defines "false" as no filter for these three, so only true is sent.
	NotPlaced    bool
	NoCarer      bool
	NoPriceGroup bool
	// HasInvoiceInfo filters both ways, so nil (not asked) differs from false.
	HasInvoiceInfo *bool

	// Inclusive YYYY-MM-DD bounds in the tenant's timezone.
	CreatedFrom, CreatedTo     string
	UpdatedFrom, UpdatedTo     string
	LastOrderFrom, LastOrderTo string
}

// ListCustomers calls GET /api/customers.
func (c *Client) ListCustomers(ctx context.Context, tenant string, p ListCustomersParams) (*Page[Customer], error) {
	q := url.Values{}
	p.apply(q)
	addAll(q, "status", p.Status)
	addAll(q, "tag", p.Tag)
	addAll(q, "stageId", p.StageID)
	addAll(q, "carerMembershipId", p.CarerMembershipID)
	setNonEmpty(q, map[string]string{
		"q": p.Q, "code": p.Code, "phone": p.Phone, "buyerState": p.BuyerState,
		"contactName": p.ContactName, "contactPhone": p.ContactPhone, "contactEmail": p.ContactEmail,
		"priceGroupId": p.PriceGroupID, "priceGroupCode": p.PriceGroupCode, "provinceCode": p.ProvinceCode,
		"createdFrom": p.CreatedFrom, "createdTo": p.CreatedTo,
		"updatedFrom": p.UpdatedFrom, "updatedTo": p.UpdatedTo,
		"lastOrderFrom": p.LastOrderFrom, "lastOrderTo": p.LastOrderTo,
	})
	for k, on := range map[string]bool{"notPlaced": p.NotPlaced, "noCarer": p.NoCarer, "noPriceGroup": p.NoPriceGroup} {
		if on {
			q.Set(k, "true")
		}
	}
	if p.HasInvoiceInfo != nil {
		q.Set("hasInvoiceInfo", strconv.FormatBool(*p.HasInvoiceInfo))
	}
	return listPage[Customer](ctx, c, withQuery("/api/customers", q), tenant)
}

// ListAllCustomers is ListCustomers over every page. See listAll.
func (c *Client) ListAllCustomers(ctx context.Context, tenant string, p ListCustomersParams) (*Page[Customer], error) {
	return listAll(func(page int) (*Page[Customer], error) {
		p.Page = page
		return c.ListCustomers(ctx, tenant, p)
	})
}

// GetCustomer calls GET /api/customers/{id}.
func (c *Client) GetCustomer(ctx context.Context, tenant, id string) (*Customer, error) {
	return doItem[Customer](ctx, c, http.MethodGet, "/api/customers/"+seg(id), nil, tenant)
}

// ListCustomerNotes calls GET /api/customers/{id}/notes.
func (c *Client) ListCustomerNotes(ctx context.Context, tenant, id string, p PageParams) (*Page[CustomerNote], error) {
	q := url.Values{}
	p.apply(q)
	return listPage[CustomerNote](ctx, c, withQuery("/api/customers/"+seg(id)+"/notes", q), tenant)
}

// ListAllCustomerNotes is ListCustomerNotes over every page. See listAll.
func (c *Client) ListAllCustomerNotes(ctx context.Context, tenant, id string, p PageParams) (*Page[CustomerNote], error) {
	return listAll(func(page int) (*Page[CustomerNote], error) {
		p.Page = page
		return c.ListCustomerNotes(ctx, tenant, id, p)
	})
}
