package api

import (
	"context"
	"net/http"
	"net/url"
)

// Store is one entry of GET /api/stores.
type Store struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// ListStoresParams are the GET /api/stores query parameters.
type ListStoresParams struct {
	PageParams
	Status string
}

// ListStores calls GET /api/stores.
func (c *Client) ListStores(ctx context.Context, tenant string, p ListStoresParams) (*Page[Store], error) {
	q := url.Values{}
	p.apply(q)
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	return listPage[Store](ctx, c, withQuery("/api/stores", q), tenant)
}

// ListAllStores is ListStores over every page. See listAll.
func (c *Client) ListAllStores(ctx context.Context, tenant string, p ListStoresParams) (*Page[Store], error) {
	return listAll(func(page int) (*Page[Store], error) {
		p.Page = page
		return c.ListStores(ctx, tenant, p)
	})
}

// StorePosting is a member's posting at a store.
type StorePosting struct {
	ID           string `json:"id"`
	StoreID      string `json:"storeId"`
	MembershipID string `json:"membershipId"`
	Status       string `json:"status"`
	CreatedAt    string `json:"createdAt"`
}

// StorePostingWithGrants is the POST /api/stores/{storeId}/members reply: the
// posting and the grants made with it.
type StorePostingWithGrants struct {
	ID              string           `json:"id"`
	StoreID         string           `json:"storeId"`
	MembershipID    string           `json:"membershipId"`
	Status          string           `json:"status"`
	CreatedAt       string           `json:"createdAt"`
	RoleAssignments []RoleAssignment `json:"roleAssignments"`
}

// AddStoreMemberRequest is the POST /api/stores/{storeId}/members body.
type AddStoreMemberRequest struct {
	MembershipID string   `json:"membershipId"`
	RoleIDs      []string `json:"roleIds"`
}

// AddStoreMember calls POST /api/stores/{storeId}/members.
func (c *Client) AddStoreMember(ctx context.Context, tenant, storeID string, req AddStoreMemberRequest) (*StorePostingWithGrants, error) {
	return doItem[StorePostingWithGrants](ctx, c, http.MethodPost, "/api/stores/"+seg(storeID)+"/members", req, tenant)
}

// UpdateStoreMemberRequest is the PATCH /api/stores/{storeId}/members/{membershipId} body.
type UpdateStoreMemberRequest struct {
	Status string `json:"status"`
}

// UpdateStoreMember calls PATCH /api/stores/{storeId}/members/{membershipId}.
func (c *Client) UpdateStoreMember(ctx context.Context, tenant, storeID, membershipID string, req UpdateStoreMemberRequest) (*StorePosting, error) {
	return doItem[StorePosting](ctx, c, http.MethodPatch, "/api/stores/"+seg(storeID)+"/members/"+seg(membershipID), req, tenant)
}

// RemoveStoreMember calls DELETE /api/stores/{storeId}/members/{membershipId}.
// The reply is the posting that was removed.
func (c *Client) RemoveStoreMember(ctx context.Context, tenant, storeID, membershipID string) (*StorePosting, error) {
	return doItem[StorePosting](ctx, c, http.MethodDelete, "/api/stores/"+seg(storeID)+"/members/"+seg(membershipID), nil, tenant)
}
