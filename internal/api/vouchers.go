package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Voucher is one receipt, disbursement or transfer, exactly as the API sent
// it. It stays raw JSON because the CLI reads no field of it: every amount is
// an exact decimal string, several nulls carry a meaning (an unreadable fund's
// name, a missing order code), and a key the API adds reaches stdout without a
// release here.
type Voucher = json.RawMessage

// ListVouchersParams are the GET /api/vouchers query parameters.
type ListVouchersParams struct {
	PageParams
	Kind             string
	State            []string // repeated: ?state=a&state=b
	FundID           string
	StoreID          string
	CategoryID       string
	BusinessDateFrom string
	BusinessDateTo   string
	Q                string
}

// ListVouchers calls GET /api/vouchers.
func (c *Client) ListVouchers(ctx context.Context, tenant string, p ListVouchersParams) (*Page[Voucher], error) {
	q := url.Values{}
	p.apply(q)
	addAll(q, "state", p.State)
	setNonEmpty(q, map[string]string{
		"kind": p.Kind, "fundId": p.FundID, "storeId": p.StoreID, "categoryId": p.CategoryID,
		"businessDateFrom": p.BusinessDateFrom, "businessDateTo": p.BusinessDateTo, "q": p.Q,
	})
	return listPage[Voucher](ctx, c, withQuery("/api/vouchers", q), tenant)
}

// ListAllVouchers is ListVouchers over every page. See listAll.
func (c *Client) ListAllVouchers(ctx context.Context, tenant string, p ListVouchersParams) (*Page[Voucher], error) {
	return listAll(func(page int) (*Page[Voucher], error) {
		p.Page = page
		return c.ListVouchers(ctx, tenant, p)
	})
}

// GetVoucher calls GET /api/vouchers/{code}.
func (c *Client) GetVoucher(ctx context.Context, tenant, code string) (*Voucher, error) {
	return doItem[Voucher](ctx, c, http.MethodGet, "/api/vouchers/"+seg(code), nil, tenant)
}
