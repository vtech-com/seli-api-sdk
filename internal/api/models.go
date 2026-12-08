package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Health is the GET /api/health response body — an auth-path canary.
type Health struct {
	OK        bool   `json:"ok"`
	Timestamp string `json:"timestamp"`
}

// Member is a tenant membership record. JSON tags match api/openapi.json's
// camelCase field names exactly: the command marshals this struct directly
// for CLI output, there is no separate display-model layer in this repo.
//
// The six pointer fields are in the schema's required[] but typed
// ["string","null"] — the key is always present, the value may be null.
type Member struct {
	ID           string  `json:"id"`
	UserID       string  `json:"userId"`
	Level        string  `json:"level"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"createdAt"`
	DisplayName  *string `json:"displayName"`
	AvatarURL    *string `json:"avatarUrl"`
	ContactEmail *string `json:"contactEmail"`
	ContactPhone *string `json:"contactPhone"`
	JobTitle     *string `json:"jobTitle"`
	Department   *string `json:"department"`
	MemberCode   *string `json:"memberCode"`
}

// MembersPage is one page of GET /api/members.
type MembersPage = Page[Member]

type healthEnvelope struct {
	Data Health `json:"data"`
}

// GetHealth calls GET /api/health. tenant must already be resolved by the
// caller — HealthRequiresTenant is true.
func (c *Client) GetHealth(ctx context.Context, tenant string) (*Health, error) {
	resp, err := c.Do(ctx, http.MethodGet, "/api/health", nil, tenant)
	if err != nil {
		return nil, err
	}
	var env healthEnvelope
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, malformedBody(resp, err)
	}
	return &env.Data, nil
}

type memberEnvelope struct {
	Data Member `json:"data"`
}

// ListMembersParams are the GET /api/members query parameters. Zero values
// mean "omit": the server applies its own defaults (page=1, pageSize=20).
type ListMembersParams struct {
	Page     int
	PageSize int
	Status   string
}

// ListMembers calls GET /api/members. tenant must already be resolved by the
// caller: MembersRequiresTenant is true.
func (c *Client) ListMembers(ctx context.Context, tenant string, params ListMembersParams) (*MembersPage, error) {
	q := url.Values{}
	PageParams{params.Page, params.PageSize}.apply(q)
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	return listPage[Member](ctx, c, withQuery("/api/members", q), tenant)
}

// ListAllMembers is ListMembers repeated from page 1 until the last page
// (params.Page is ignored). See listAll for the partial-result contract.
func (c *Client) ListAllMembers(ctx context.Context, tenant string, params ListMembersParams) (*MembersPage, error) {
	return listAll(func(page int) (*MembersPage, error) {
		params.Page = page
		return c.ListMembers(ctx, tenant, params)
	})
}

// GetMember calls GET /api/members/{id}. tenant must already be resolved by
// the caller — MembersRequiresTenant is true.
func (c *Client) GetMember(ctx context.Context, tenant, id string) (*Member, error) {
	resp, err := c.Do(ctx, http.MethodGet, "/api/members/"+url.PathEscape(id), nil, tenant)
	if err != nil {
		return nil, err
	}
	var env memberEnvelope
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, malformedBody(resp, err)
	}
	return &env.Data, nil
}

// malformedBody is the error for a 2xx whose body is not the JSON the spec
// promises. It keeps the request id and the body, so the failure can be
// correlated and shown without re-running with --verbose.
func malformedBody(resp *Response, err error) *APIError {
	return &APIError{
		Code:       ErrNetwork,
		Message:    "malformed response body: " + err.Error(),
		RequestID:  resp.RequestID,
		HTTPStatus: resp.StatusCode,
		RawBody:    resp.Body,
		cause:      err,
	}
}
