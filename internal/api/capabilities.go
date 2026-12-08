package api

import (
	"context"
)

// Capability is one entry of GET /api/capabilities: a capability key a role
// can carry, and how it is scoped.
type Capability struct {
	Key                 string `json:"key"`
	Cluster             string `json:"cluster"`
	IsClusterAdmin      bool   `json:"isClusterAdmin"`
	ScopeDimension      string `json:"scopeDimension"`
	SupportsRecordRange bool   `json:"supportsRecordRange"`
}

// ListCapabilities calls GET /api/capabilities. The list is not paginated; any
// meta the API sends is kept on the page. tenant must already be resolved:
// CapabilitiesRequiresTenant is true.
func (c *Client) ListCapabilities(ctx context.Context, tenant string) (*Page[Capability], error) {
	return listPage[Capability](ctx, c, "/api/capabilities", tenant)
}
