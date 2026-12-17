package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// OrderComment is one comment on an order, as GET and POST
// /api/orders/{code}/comments return it. Body is the stored text: a mention is
// the markup @[<membershipId>] inside it, and Mentions names each member.
// Author and Mentions are passed through as the API sent them, so a null
// author (no membership in the tenant) reaches stdout as null.
type OrderComment struct {
	ID        string          `json:"id"`
	Body      string          `json:"body"`
	CreatedAt string          `json:"createdAt"`
	Author    json.RawMessage `json:"author"`
	Mentions  json.RawMessage `json:"mentions"`
}

// OrderCommentsMaxMentions and OrderCommentMaxBody are the POST limits the
// spec states; the server enforces them, the CLI only refuses early.
const (
	OrderCommentsMaxMentions = 20
	OrderCommentMaxBody      = 2000
	IdempotencyKeyMaxLen     = 255
)

// ListOrderComments calls GET /api/orders/{code}/comments.
func (c *Client) ListOrderComments(ctx context.Context, tenant, code string, p PageParams) (*Page[OrderComment], error) {
	q := url.Values{}
	p.apply(q)
	return listPage[OrderComment](ctx, c, withQuery("/api/orders/"+seg(code)+"/comments", q), tenant)
}

// ListAllOrderComments is ListOrderComments over every page. See listAll.
func (c *Client) ListAllOrderComments(ctx context.Context, tenant, code string, p PageParams) (*Page[OrderComment], error) {
	return listAll(func(page int) (*Page[OrderComment], error) {
		p.Page = page
		return c.ListOrderComments(ctx, tenant, code, p)
	})
}

// PostOrderCommentRequest is the POST /api/orders/{code}/comments body.
type PostOrderCommentRequest struct {
	Body     string   `json:"body"`
	Mentions []string `json:"mentions,omitempty"`
}

// PostOrderComment calls POST /api/orders/{code}/comments. idempotencyKey is
// sent as the Idempotency-Key header when non-empty. replayed is true when a
// key was sent and the server answered 200 rather than 201: the key was used
// before on this order by this key owner, nothing was posted, and the comment
// is the original one.
func (c *Client) PostOrderComment(ctx context.Context, tenant, code string, req PostOrderCommentRequest, idempotencyKey string) (comment *OrderComment, replayed bool, err error) {
	var headers map[string]string
	if idempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": idempotencyKey}
	}
	resp, err := c.DoWithHeaders(ctx, http.MethodPost, "/api/orders/"+seg(code)+"/comments", req, tenant, headers)
	if err != nil {
		return nil, false, err
	}
	var env itemEnvelope[OrderComment]
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, false, malformedBody(resp, err)
	}
	return &env.Data, idempotencyKey != "" && resp.StatusCode == http.StatusOK, nil
}
