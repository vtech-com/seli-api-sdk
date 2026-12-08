package api

import (
	"context"
	"encoding/json"
	"net/url"
)

// itemEnvelope is the `{ "data": … }` reply every single-record operation sends.
type itemEnvelope[T any] struct {
	Data T `json:"data"`
}

// doItem sends one request and decodes the single record at .data. body is
// JSON-encoded when non-nil; pass an untyped nil, not a typed nil pointer, for
// a request without a body.
func doItem[T any](ctx context.Context, c *Client, method, path string, body any, tenant string) (*T, error) {
	resp, err := c.Do(ctx, method, path, body, tenant)
	if err != nil {
		return nil, err
	}
	var env itemEnvelope[T]
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, malformedBody(resp, err)
	}
	return &env.Data, nil
}

// seg escapes one path segment.
func seg(s string) string { return url.PathEscape(s) }
