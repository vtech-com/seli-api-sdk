package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// RoleCapability is one capability a role carries.
type RoleCapability struct {
	Key            string  `json:"key"`
	RecordRange    string  `json:"recordRange"`
	ScopeDimension *string `json:"scopeDimension"`
}

// Role is a tenant role, as every /api/roles operation returns it.
type Role struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Description  *string          `json:"description"`
	Status       string           `json:"status"`
	CreatedAt    string           `json:"createdAt"`
	Capabilities []RoleCapability `json:"capabilities"`
}

// ListRolesParams are the GET /api/roles query parameters.
type ListRolesParams struct {
	PageParams
	Status string
}

// ListRoles calls GET /api/roles.
func (c *Client) ListRoles(ctx context.Context, tenant string, p ListRolesParams) (*Page[Role], error) {
	q := url.Values{}
	p.apply(q)
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	return listPage[Role](ctx, c, withQuery("/api/roles", q), tenant)
}

// ListAllRoles is ListRoles over every page. See listAll.
func (c *Client) ListAllRoles(ctx context.Context, tenant string, p ListRolesParams) (*Page[Role], error) {
	return listAll(func(page int) (*Page[Role], error) {
		p.Page = page
		return c.ListRoles(ctx, tenant, p)
	})
}

// GetRole calls GET /api/roles/{id}.
func (c *Client) GetRole(ctx context.Context, tenant, id string) (*Role, error) {
	return doItem[Role](ctx, c, http.MethodGet, "/api/roles/"+seg(id), nil, tenant)
}

// CreateRoleRequest is the POST /api/roles body.
type CreateRoleRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// CreateRole calls POST /api/roles.
func (c *Client) CreateRole(ctx context.Context, tenant string, req CreateRoleRequest) (*Role, error) {
	return doItem[Role](ctx, c, http.MethodPost, "/api/roles", req, tenant)
}

// UpdateRoleRequest is the PATCH /api/roles/{id} body. A nil field is omitted
// (left unchanged); ClearDescription sends "description": null, which clears it.
type UpdateRoleRequest struct {
	Name             *string
	Description      *string
	ClearDescription bool
	Status           *string
}

// Empty reports whether the request would change nothing.
func (r UpdateRoleRequest) Empty() bool {
	return r.Name == nil && r.Description == nil && !r.ClearDescription && r.Status == nil
}

// MarshalJSON writes only the keys the caller set, so omission and null stay
// two different instructions.
func (r UpdateRoleRequest) MarshalJSON() ([]byte, error) {
	m := map[string]any{}
	if r.Name != nil {
		m["name"] = *r.Name
	}
	if r.ClearDescription {
		m["description"] = nil
	} else if r.Description != nil {
		m["description"] = *r.Description
	}
	if r.Status != nil {
		m["status"] = *r.Status
	}
	return json.Marshal(m)
}

// UpdateRole calls PATCH /api/roles/{id}.
func (c *Client) UpdateRole(ctx context.Context, tenant, id string, req UpdateRoleRequest) (*Role, error) {
	return doItem[Role](ctx, c, http.MethodPatch, "/api/roles/"+seg(id), req, tenant)
}

// SetRoleCapabilities calls PUT /api/roles/{id}/capabilities with body, the
// whole request document ({"capabilities": [...]}) as the caller wrote it.
func (c *Client) SetRoleCapabilities(ctx context.Context, tenant, id string, body json.RawMessage) (*Role, error) {
	return doItem[Role](ctx, c, http.MethodPut, "/api/roles/"+seg(id)+"/capabilities", body, tenant)
}
