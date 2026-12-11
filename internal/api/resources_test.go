package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"testing"
)

const (
	tID  = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	tID2 = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
)

// seen is what the server received for one call.
type seen struct {
	method, path, rawQuery, tenant, body string
	hasBody                              bool
}

// capture answers every request with reply and records it.
func capture(t *testing.T, status int, reply string) (*Client, *seen) {
	t.Helper()
	s := &seen{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*s = seen{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("X-Tenant-Code"), string(b), len(b) > 0}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, reply)
	})
	return c, s
}

func ptr(s string) *string { return &s }

func TestResourceCalls_MethodPathQueryAndBody(t *testing.T) {
	ctx := context.Background()
	role := `{"data":{"id":"` + tID + `","name":"Store Manager","description":null,"status":"active","createdAt":"2026-12-01T00:00:00Z","capabilities":[{"key":"iam:members:view","recordRange":"all","scopeDimension":"tenant"}]}}`
	grant := `{"data":{"id":"` + tID + `","membershipId":"` + tID2 + `","roleId":"` + tID + `","storeId":null,"createdAt":"2026-12-01T00:00:00Z"}}`
	posting := `{"data":{"id":"` + tID + `","storeId":"` + tID + `","membershipId":"` + tID2 + `","status":"suspended","createdAt":"2026-12-01T00:00:00Z"}}`
	link := `{"data":{"url":"https://files.example.test/x.pdf","expiresAt":"2026-12-01T00:05:00Z"}}`
	list := func(item string) string {
		return `{"data":[` + item + `],"meta":{"pagination":{"page":1,"pageSize":20,"total":1,"totalPages":1}}}`
	}

	cases := []struct {
		name                string
		reply               string
		call                func(c *Client) error
		method, path, query string
		body                string // "" means no body must be sent
	}{
		{"capabilities", `{"data":[{"key":"iam:members:view","cluster":"iam","isClusterAdmin":false,"scopeDimension":"tenant","supportsRecordRange":true}]}`,
			func(c *Client) error { p, err := c.ListCapabilities(ctx, "acme"); expectLen(t, p, err, 1); return err },
			"GET", "/api/capabilities", "", ""},
		{"permissions me", `{"data":{"tenantWide":[],"byStore":[],"effectiveCapabilities":null}}`,
			func(c *Client) error {
				p, err := c.GetMemberPermissions(ctx, "acme", "me")
				if err == nil && string(p.EffectiveCapabilities) != "null" {
					t.Errorf("effectiveCapabilities null must survive, got %s", p.EffectiveCapabilities)
				}
				return err
			},
			"GET", "/api/members/me/permissions", "", ""},
		{"roles list", list(role[8 : len(role)-1]),
			func(c *Client) error {
				p, err := c.ListRoles(ctx, "acme", ListRolesParams{PageParams{2, 50}, "active"})
				expectLen(t, p, err, 1)
				return err
			},
			"GET", "/api/roles", "page=2&pageSize=50&status=active", ""},
		{"roles get", role, func(c *Client) error { _, err := c.GetRole(ctx, "acme", tID); return err },
			"GET", "/api/roles/" + tID, "", ""},
		{"roles create", role,
			func(c *Client) error {
				_, err := c.CreateRole(ctx, "acme", CreateRoleRequest{Name: "Store Manager"})
				return err
			},
			"POST", "/api/roles", "", `{"name":"Store Manager"}`},
		{"roles update clears description", role,
			func(c *Client) error {
				_, err := c.UpdateRole(ctx, "acme", tID, UpdateRoleRequest{ClearDescription: true, Status: ptr("inactive")})
				return err
			},
			"PATCH", "/api/roles/" + tID, "", `{"description":null,"status":"inactive"}`},
		{"roles set-capabilities", role,
			func(c *Client) error {
				_, err := c.SetRoleCapabilities(ctx, "acme", tID, json.RawMessage(`{"capabilities":[]}`))
				return err
			},
			"PUT", "/api/roles/" + tID + "/capabilities", "", `{"capabilities":[]}`},
		{"role-assignments create", grant,
			func(c *Client) error {
				_, err := c.CreateRoleAssignment(ctx, "acme", CreateRoleAssignmentRequest{MembershipID: tID2, RoleID: tID})
				return err
			},
			"POST", "/api/role-assignments", "", `{"membershipId":"` + tID2 + `","roleId":"` + tID + `"}`},
		{"role-assignments delete", grant,
			func(c *Client) error { _, err := c.DeleteRoleAssignment(ctx, "acme", tID); return err },
			"DELETE", "/api/role-assignments/" + tID, "", ""},
		{"stores list", list(`{"id":"` + tID + `","code":"S01","name":"Main","status":"active"}`),
			func(c *Client) error {
				p, err := c.ListStores(ctx, "acme", ListStoresParams{Status: "inactive"})
				expectLen(t, p, err, 1)
				return err
			},
			"GET", "/api/stores", "status=inactive", ""},
		{"stores members add", `{"data":{"id":"` + tID + `","storeId":"` + tID + `","membershipId":"` + tID2 + `","status":"active","createdAt":"x","roleAssignments":[]}}`,
			func(c *Client) error {
				_, err := c.AddStoreMember(ctx, "acme", tID, AddStoreMemberRequest{MembershipID: tID2, RoleIDs: []string{tID}})
				return err
			},
			"POST", "/api/stores/" + tID + "/members", "", `{"membershipId":"` + tID2 + `","roleIds":["` + tID + `"]}`},
		{"stores members update", posting,
			func(c *Client) error {
				_, err := c.UpdateStoreMember(ctx, "acme", tID, tID2, UpdateStoreMemberRequest{Status: "suspended"})
				return err
			},
			"PATCH", "/api/stores/" + tID + "/members/" + tID2, "", `{"status":"suspended"}`},
		{"stores members remove", posting,
			func(c *Client) error { _, err := c.RemoveStoreMember(ctx, "acme", tID, tID2); return err },
			"DELETE", "/api/stores/" + tID + "/members/" + tID2, "", ""},
		{"orders list", list(`{"id":"x","code":"OR1","status":"confirmed","channel":"counter","goodsFlow":"pass_through","storeId":"s","storeCode":null,"customerId":null,"customerCode":null,"customerName":null,"customerPhone":null,"lineCount":2,"total":"10.5","createdAt":"x"}`),
			func(c *Client) error {
				p, err := c.ListOrders(ctx, "acme", ListOrdersParams{Status: []string{"confirmed", "on_hold"}, StoreID: tID, CreatedFrom: "2026-11-01", CreatedTo: "2026-11-30", Q: "OR1"})
				expectLen(t, p, err, 1)
				return err
			},
			"GET", "/api/orders", "createdFrom=2026-11-01&createdTo=2026-11-30&q=OR1&status=confirmed&status=on_hold&storeId=" + tID, ""},
		{"orders list lifecycle, invoice, include", list(`{"id":"x","code":"OR1","noInvoice":false,"invoiceInfo":null,"lines":[]}`),
			func(c *Client) error {
				p, err := c.ListOrders(ctx, "acme", ListOrdersParams{ConfirmedFrom: "2026-11-01", UpdatedTo: "2026-11-30",
					HasInvoiceInfo: true, Include: []string{"lines", "invoice"}})
				expectLen(t, p, err, 1)
				if err == nil && (string(p.Items[0].InvoiceInfo) != "null" || p.Items[0].Lines == nil || p.Items[0].Money != nil) {
					t.Errorf("row = %+v", p.Items[0])
				}
				return err
			},
			"GET", "/api/orders", "confirmedFrom=2026-11-01&hasInvoiceInfo=true&include=lines%2Cinvoice&updatedTo=2026-11-30", ""},
		{"orders get", `{"data":{"id":"x","code":"OR1","status":"confirmed","channel":"counter","goodsFlow":"pass_through","storeId":"s","currencyCode":"VND","note":null,"createdAt":"x","updatedAt":"x","confirmedAt":null,"completedAt":null,"cancelledAt":null,"cancelledReason":null,"customer":{"id":"c","code":null,"name":null,"phone":null},"destination":{},"payment":{"status":null,"paid":"0","remaining":"10.5"},"lines":[],"money":{"total":"10.5"}}}`,
			func(c *Client) error {
				o, err := c.GetOrder(ctx, "acme", "OR1")
				if err == nil && string(o.Payment) != `{"status":null,"paid":"0","remaining":"10.5"}` {
					t.Errorf("payment must pass through byte for byte, got %s", o.Payment)
				}
				return err
			},
			"GET", "/api/orders/OR1", "", ""},
		{"delivery get", `{"data":{"id":"x","code":"WB-1","orderCode":"OR1","outboundId":null,"direction":"outbound","type":"delivery","status":"x","feePayer":null,"codAmount":null,"declaredValue":null,"estimatedFee":null,"currencyCode":"VND","note":null,"sender":{"name":null,"phone":null,"address":null},"recipient":{"name":null,"phone":null,"address":null},"createdAt":"x","updatedAt":"x"}}`,
			func(c *Client) error { _, err := c.GetWaybill(ctx, "acme", "WB-1"); return err },
			"GET", "/api/delivery/WB-1", "", ""},
		{"label without body", link,
			func(c *Client) error { _, err := c.IssueLabel(ctx, "acme", "WB-1", nil); return err },
			"POST", "/api/delivery/WB-1/label/100x150", "", ""},
		{"label with fields and qr", link,
			func(c *Client) error {
				_, err := c.IssueLabel(ctx, "acme", "WB-1", &DeliveryDocumentRequest{ExtraFields: []ExtraField{{"Kiện", "1/3"}}, QRValue: ptr("q")})
				return err
			},
			"POST", "/api/delivery/WB-1/label/100x150", "", `{"extraFields":[{"label":"Kiện","value":"1/3"}],"qrValue":"q"}`},
		{"slip", link,
			func(c *Client) error {
				_, err := c.IssueSlip(ctx, "acme", "WB-1", &DeliveryDocumentRequest{ExtraFields: []ExtraField{{"a", "b"}}})
				return err
			},
			"POST", "/api/delivery/WB-1/slip/a4", "", `{"extraFields":[{"label":"a","value":"b"}]}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, s := capture(t, 200, tc.reply)
			if err := tc.call(c); err != nil {
				t.Fatalf("call: %v", err)
			}
			if s.method != tc.method || s.path != tc.path || s.rawQuery != tc.query {
				t.Errorf("sent %s %s?%s, want %s %s?%s", s.method, s.path, s.rawQuery, tc.method, tc.path, tc.query)
			}
			if s.tenant != "acme" {
				t.Errorf("X-Tenant-Code = %q, want acme", s.tenant)
			}
			if tc.body == "" && s.hasBody {
				t.Errorf("sent a body %s, want none", s.body)
			}
			if tc.body != "" && s.body != tc.body {
				t.Errorf("body = %s, want %s", s.body, tc.body)
			}
		})
	}
}

func expectLen[T any](t *testing.T, p *Page[T], err error, n int) {
	t.Helper()
	if err == nil && len(p.Items) != n {
		t.Errorf("items = %d, want %d", len(p.Items), n)
	}
}

func TestResourceCalls_ErrorsMapToTheirExitCodes(t *testing.T) {
	for _, tc := range []struct {
		status, exit int
	}{{403, 3}, {404, 4}, {409, 8}, {400, 5}} {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			c, _ := capture(t, tc.status, `{"error":{"code":"X","message":"m"}}`)
			_, err := c.DeleteRoleAssignment(context.Background(), "acme", tID)
			if got := ExitCodeFor(err); got != tc.exit {
				t.Errorf("exit = %d, want %d (err %v)", got, tc.exit, err)
			}
		})
	}
}

func TestResourceCalls_MalformedBodyIsAnError(t *testing.T) {
	c, _ := capture(t, 200, `{"data":`)
	_, err := c.GetRole(context.Background(), "acme", tID)
	if asAPIError(t, err).Code != ErrNetwork {
		t.Errorf("code = %v, want %s", err, ErrNetwork)
	}
}

func TestListAllStores_FollowsTotalPages(t *testing.T) {
	var pages []string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("page")
		pages = append(pages, p)
		_, _ = fmt.Fprintf(w, `{"data":[{"id":"%s","code":"c","name":"n","status":"active"}],"meta":{"pagination":{"page":%s,"pageSize":1,"total":3,"totalPages":3}}}`, p, p)
	})
	page, err := c.ListAllStores(context.Background(), "acme", ListStoresParams{PageParams: PageParams{Page: 7, PageSize: 1}})
	if err != nil {
		t.Fatalf("ListAllStores: %v", err)
	}
	if len(page.Items) != 3 || fmt.Sprint(pages) != "[1 2 3]" {
		t.Errorf("items = %d, pages requested = %v", len(page.Items), pages)
	}
}
