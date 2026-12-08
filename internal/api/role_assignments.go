package api

import (
	"context"
	"net/http"
)

// RoleAssignment is one grant of a role to a membership, tenant-wide (StoreID
// null) or pinned to a store.
type RoleAssignment struct {
	ID           string  `json:"id"`
	MembershipID string  `json:"membershipId"`
	RoleID       string  `json:"roleId"`
	StoreID      *string `json:"storeId"`
	CreatedAt    string  `json:"createdAt"`
}

// CreateRoleAssignmentRequest is the POST /api/role-assignments body.
type CreateRoleAssignmentRequest struct {
	MembershipID string  `json:"membershipId"`
	RoleID       string  `json:"roleId"`
	StoreID      *string `json:"storeId,omitempty"`
}

// CreateRoleAssignment calls POST /api/role-assignments.
func (c *Client) CreateRoleAssignment(ctx context.Context, tenant string, req CreateRoleAssignmentRequest) (*RoleAssignment, error) {
	return doItem[RoleAssignment](ctx, c, http.MethodPost, "/api/role-assignments", req, tenant)
}

// DeleteRoleAssignment calls DELETE /api/role-assignments/{id}. The reply is
// the grant that was removed.
func (c *Client) DeleteRoleAssignment(ctx context.Context, tenant, id string) (*RoleAssignment, error) {
	return doItem[RoleAssignment](ctx, c, http.MethodDelete, "/api/role-assignments/"+seg(id), nil, tenant)
}
