package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// PermissionGrant is one role grant in GET /api/members/{id}/permissions.
type PermissionGrant struct {
	ID              string  `json:"id"`
	RoleID          string  `json:"roleId"`
	RoleName        string  `json:"roleName"`
	RoleDescription *string `json:"roleDescription"`
	RoleStatus      string  `json:"roleStatus"`
	StoreID         *string `json:"storeId"`
	GrantedAt       string  `json:"grantedAt"`
	// UnconfinedCapabilities is passed through as the API sent it.
	UnconfinedCapabilities json.RawMessage `json:"unconfinedCapabilities"`
}

// StorePermissions groups the grants a member holds at one store.
type StorePermissions struct {
	StoreID   string            `json:"storeId"`
	StoreCode *string           `json:"storeCode"`
	StoreName *string           `json:"storeName"`
	Grants    []PermissionGrant `json:"grants"`
}

// MemberPermissions is the GET /api/members/{id}/permissions reply.
type MemberPermissions struct {
	TenantWide []PermissionGrant  `json:"tenantWide"`
	ByStore    []StorePermissions `json:"byStore"`
	// EffectiveCapabilities is an array or null, passed through untouched: null
	// and [] are different answers and the CLI does not merge them.
	EffectiveCapabilities json.RawMessage `json:"effectiveCapabilities"`
}

// GetMemberPermissions calls GET /api/members/{id}/permissions. id is a
// membership UUID or the literal "me".
func (c *Client) GetMemberPermissions(ctx context.Context, tenant, id string) (*MemberPermissions, error) {
	return doItem[MemberPermissions](ctx, c, http.MethodGet, "/api/members/"+seg(id)+"/permissions", nil, tenant)
}
