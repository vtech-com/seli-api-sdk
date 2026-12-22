package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

// Pagination mirrors a list response's meta.pagination block. Every Seli list
// (members, roles, stores, orders) sends the same four keys.
type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// Page is one page of a paginated list.
type Page[T any] struct {
	Items []T
	// Pagination is meta.pagination decoded, for the loop that pages. It is the
	// zero value when the response carried none; hasPagination tells the two apart.
	Pagination Pagination
	// Meta is the API's own meta object, verbatim. The command prints it, so a
	// key the API adds to meta reaches the caller without a release here.
	Meta json.RawMessage

	hasPagination bool      // meta.pagination was present and not null
	resp          *Response // the reply this page was decoded from, for error reporting
}

// maxAllPages is the most pages a --all sweep will fetch: 1000 pages of 100 is
// 100000 records. It trusts the server's totalPages to know when to stop, and a
// server (or a bug) that reports an enormous one must not make a command an
// unbounded loop.
const maxAllPages = 1000

// PageParams are the query parameters every list shares. Zero values mean
// "omit": the server applies its own defaults (page=1, pageSize=20).
type PageParams struct {
	Page     int
	PageSize int
}

func (p PageParams) apply(q url.Values) {
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.PageSize > 0 {
		q.Set("pageSize", strconv.Itoa(p.PageSize))
	}
}

type listEnvelope[T any] struct {
	Data []T             `json:"data"`
	Meta json.RawMessage `json:"meta"`
}

type listMeta struct {
	// A pointer, so an absent or null pagination is not mistaken for a real
	// {page: 0, totalPages: 0}, which would read as "that was the last page".
	Pagination *Pagination `json:"pagination"`
}

// addAll sets a repeated parameter: ?key=a&key=b.
func addAll(q url.Values, key string, values []string) {
	for _, v := range values {
		q.Add(key, v)
	}
}

// setNonEmpty sets each parameter that has a value; an empty one means "omit".
func setNonEmpty(q url.Values, params map[string]string) {
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
}

// withQuery appends q to path when it holds anything.
func withQuery(path string, q url.Values) string {
	if len(q) > 0 {
		return path + "?" + q.Encode()
	}
	return path
}

// listPage GETs one page of a list and decodes it.
func listPage[T any](ctx context.Context, c *Client, path, tenant string) (*Page[T], error) {
	resp, err := c.Do(ctx, http.MethodGet, path, nil, tenant)
	if err != nil {
		return nil, err
	}
	var env listEnvelope[T]
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, malformedBody(resp, err)
	}
	page := &Page[T]{Items: env.Data, Meta: env.Meta, resp: resp}
	if len(env.Meta) > 0 {
		var meta listMeta
		if err := json.Unmarshal(env.Meta, &meta); err != nil {
			return nil, malformedBody(resp, err)
		}
		if meta.Pagination != nil {
			page.Pagination = *meta.Pagination
			page.hasPagination = true
		}
	}
	return page, nil
}

// listAll calls fetch for page 1, 2, … until the last page meta.pagination
// reports. The result holds every record fetched, and the meta and pagination
// of the last page.
//
// It is the one place a request loop is allowed: it exists because the caller
// asked for --all, it stops at totalPages, and it never fetches more than
// maxAllPages pages. A failure after at least one page returns the pages fetched
// so far together with the error, so the caller can show what it has instead of
// discarding it; a failure on page 1 returns a nil page.
//
// Two conditions are errors, not quiet stops, because stopping would pass a
// prefix off as the whole list: a response with no meta.pagination (the loop
// cannot tell where the last page is), and a list longer than the page cap.
func listAll[T any](fetch func(page int) (*Page[T], error)) (*Page[T], error) {
	var all *Page[T]
	for page := 1; ; page++ {
		p, err := fetch(page)
		if err != nil {
			return all, err
		}
		if all == nil {
			all = p
		} else {
			all.Items = append(all.Items, p.Items...)
			all.Pagination = p.Pagination
			all.Meta = p.Meta
			all.hasPagination = p.hasPagination
			all.resp = p.resp
		}
		if !p.hasPagination {
			return all, noPaginationError(p.resp)
		}
		if page >= p.Pagination.TotalPages {
			return all, nil
		}
		if page >= maxAllPages {
			return all, pageCapError(p.resp, p.Pagination)
		}
	}
}

// noPaginationError is the error for a list reply that has no meta.pagination
// during a sweep, which needs it to know when to stop.
func noPaginationError(resp *Response) *APIError {
	return &APIError{
		Code:       ErrNetwork,
		Message:    "malformed response body: it has no meta.pagination, so --all cannot tell where the last page is; the rows fetched so far are returned",
		RequestID:  resp.RequestID,
		HTTPStatus: resp.StatusCode,
		RawBody:    resp.Body,
	}
}

// pageCapError is the error for a sweep that reached maxAllPages with pages
// still to go.
func pageCapError(resp *Response, last Pagination) *APIError {
	return &APIError{
		Code: ErrPageLimit,
		Message: fmt.Sprintf("stopped after %d pages: the API reports %d pages (%d records in all). The rows fetched so far are returned; narrow the list with its filter flags, or read further pages with --page",
			maxAllPages, last.TotalPages, last.Total),
		RequestID: resp.RequestID,
	}
}
