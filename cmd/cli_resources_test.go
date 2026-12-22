package cmd

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Command-level tests for the plan 003 command groups: each runs the real
// command in a child process against a fake API and checks what went on the
// wire and what came out on stdout.

const (
	uuidA = "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
	uuidB = "b2c3d4e5-f6a7-8901-bcde-f12345678901"
	uuidC = "c3d4e5f6-a7b8-9012-cdef-123456789012"
)

const (
	roleBody    = `{"data":{"id":"` + uuidA + `","name":"Store Manager","description":null,"status":"active","createdAt":"x","capabilities":[]}}`
	grantBody   = `{"data":{"id":"` + uuidA + `","membershipId":"` + uuidB + `","roleId":"` + uuidC + `","storeId":null,"createdAt":"x"}}`
	postingBody = `{"data":{"id":"` + uuidA + `","storeId":"` + uuidA + `","membershipId":"` + uuidB + `","status":"active","createdAt":"x"}}`
	linkBody    = `{"data":{"url":"https://files.example.test/x.pdf","expiresAt":"2026-12-01T09:35:00.000Z"}}`
	commentItem = `{"id":"` + uuidA + `","body":"@[` + uuidB + `] Please confirm","createdAt":"x","author":null,"mentions":[{"membershipId":"` + uuidB + `","name":null}]}`
	pagedList   = `{"data":[%s],"meta":{"pagination":{"page":1,"pageSize":20,"total":1,"totalPages":1}}}`
)

func reply(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}
}

// TestNewCommands_SendTheSpecRequest runs one call per new command and checks
// method, path, query, body, tenant header, and meta.
func TestNewCommands_SendTheSpecRequest(t *testing.T) {
	t.Parallel()
	list := func(item string) string { return strings.Replace(pagedList, "%s", item, 1) }

	tests := []struct {
		name         string
		args         []string
		reply        string
		method, path string
		query, body  string // body "" means none sent
		action       string // expected meta.action ("" = absent)
	}{
		{"capabilities list", []string{"capabilities", "list"}, `{"data":[]}`, "GET", "/api/capabilities", "", "", ""},
		{"members permissions me", []string{"members", "permissions", "me"}, `{"data":{"tenantWide":[],"byStore":[],"effectiveCapabilities":null}}`, "GET", "/api/members/me/permissions", "", "", ""},
		{"roles list", []string{"roles", "list", "--status", "inactive"}, list(roleBody[8 : len(roleBody)-1]), "GET", "/api/roles", "page=1&pageSize=20&status=inactive", "", ""},
		{"roles get", []string{"roles", "get", uuidA}, roleBody, "GET", "/api/roles/" + uuidA, "", "", ""},
		{"roles create", []string{"roles", "create", "--name", "Store Manager"}, roleBody, "POST", "/api/roles", "", `{"name":"Store Manager"}`, "created"},
		{"roles update clears description", []string{"roles", "update", uuidA, "--description", "", "--name", "X"}, roleBody, "PATCH", "/api/roles/" + uuidA, "", `{"description":null,"name":"X"}`, "updated"},
		{"role-assignments create store", []string{"role-assignments", "create", "--membership-id", uuidB, "--role-id", uuidC, "--store-id", uuidA}, grantBody, "POST", "/api/role-assignments", "", `{"membershipId":"` + uuidB + `","roleId":"` + uuidC + `","storeId":"` + uuidA + `"}`, "created"},
		{"role-assignments delete", []string{"role-assignments", "delete", uuidA, "--yes"}, grantBody, "DELETE", "/api/role-assignments/" + uuidA, "", "", "deleted"},
		{"stores list", []string{"stores", "list"}, list(`{"id":"` + uuidA + `","code":"S01","name":"Main","status":"active"}`), "GET", "/api/stores", "page=1&pageSize=20", "", ""},
		{"stores members add", []string{"stores", "members", "add", uuidA, "--membership-id", uuidB, "--role-id", uuidC, "--role-id", uuidA}, `{"data":{"id":"x","storeId":"x","membershipId":"x","status":"active","createdAt":"x","roleAssignments":[]}}`, "POST", "/api/stores/" + uuidA + "/members", "", `{"membershipId":"` + uuidB + `","roleIds":["` + uuidC + `","` + uuidA + `"]}`, "created"},
		{"stores members update", []string{"stores", "members", "update", uuidA, uuidB, "--status", "suspended"}, postingBody, "PATCH", "/api/stores/" + uuidA + "/members/" + uuidB, "", `{"status":"suspended"}`, "updated"},
		{"stores members remove", []string{"stores", "members", "remove", uuidA, uuidB, "--yes"}, postingBody, "DELETE", "/api/stores/" + uuidA + "/members/" + uuidB, "", "", "deleted"},
		{"orders list filters", []string{"orders", "list", "--status", "confirmed", "--status", "on_hold", "--store-id", uuidA, "--created-from", "2026-11-01", "--created-to", "2026-11-30", "--search", "OR1"}, list(""), "GET", "/api/orders", "createdFrom=2026-11-01&createdTo=2026-11-30&page=1&pageSize=20&q=OR1&status=confirmed&status=on_hold&storeId=" + uuidA, "", ""},
		{"orders list lifecycle, invoice, include", []string{"orders", "list",
			"--confirmed-from", "2026-11-01", "--confirmed-to", "2026-11-30", "--completed-from", "2026-11-02", "--completed-to", "2026-11-29",
			"--cancelled-from", "2026-11-03", "--cancelled-to", "2026-11-28", "--updated-from", "2026-11-04", "--updated-to", "2026-11-27",
			"--has-invoice-info", "--include", "lines,invoice", "--include", "lines"}, list(""), "GET", "/api/orders",
			"cancelledFrom=2026-11-03&cancelledTo=2026-11-28&completedFrom=2026-11-02&completedTo=2026-11-29&confirmedFrom=2026-11-01&confirmedTo=2026-11-30&hasInvoiceInfo=true&include=lines%2Cinvoice&page=1&pageSize=20&updatedFrom=2026-11-04&updatedTo=2026-11-27", "", ""},
		{"orders list issue day", []string{"orders", "list", "--issued-from", "2026-12-01", "--issued-to", "2026-12-15"}, list(""), "GET", "/api/orders",
			"issuedFrom=2026-12-01&issuedTo=2026-12-15&page=1&pageSize=20", "", ""},
		{"orders get", []string{"orders", "get", "OR1042"}, `{"data":{"id":"x","code":"OR1042","status":"confirmed","channel":"counter","goodsFlow":"pass_through","storeId":"s","currencyCode":"VND","note":null,"createdAt":"x","updatedAt":"x","confirmedAt":null,"completedAt":null,"cancelledAt":null,"cancelledReason":null,"customer":{},"destination":{},"payment":{},"lines":[],"money":{}}}`, "GET", "/api/orders/OR1042", "", "", ""},
		{"orders comments list", []string{"orders", "comments", "list", "OR1042", "--page", "2"}, list(commentItem), "GET", "/api/orders/OR1042/comments", "page=2&pageSize=20", "", ""},
		{"orders comments add", []string{"orders", "comments", "add", "OR1042", "--body", "Please confirm", "--mention", uuidB, "--mention", uuidC}, `{"data":` + commentItem + `}`, "POST", "/api/orders/OR1042/comments", "", `{"body":"Please confirm","mentions":["` + uuidB + `","` + uuidC + `"]}`, "created"},
		{"orders comments add bare", []string{"orders", "comments", "add", "OR1042", "--body", "Hi"}, `{"data":` + commentItem + `}`, "POST", "/api/orders/OR1042/comments", "", `{"body":"Hi"}`, "created"},
		{"vouchers list bare", []string{"vouchers", "list"}, list(`{"id":"x"}`), "GET", "/api/vouchers", "page=1&pageSize=20", "", ""},
		{"vouchers list filters", []string{"vouchers", "list", "--kind", "receipt", "--state", "posted", "--state", "draft", "--fund-id", uuidA,
			"--store-id", uuidB, "--category-id", uuidC, "--business-date-from", "2026-12-01", "--business-date-to", "2026-12-15", "--search", "RC"}, list(""), "GET", "/api/vouchers",
			"businessDateFrom=2026-12-01&businessDateTo=2026-12-15&categoryId=" + uuidC + "&fundId=" + uuidA + "&kind=receipt&page=1&pageSize=20&q=RC&state=posted&state=draft&storeId=" + uuidB, "", ""},
		{"vouchers get", []string{"vouchers", "get", "RC-1"}, `{"data":{"id":"x","code":"RC-1"}}`, "GET", "/api/vouchers/RC-1", "", "", ""},
		{"customers list bare", []string{"customers", "list"}, list(`{"id":"x"}`), "GET", "/api/customers", "page=1&pageSize=20", "", ""},
		{"customers list text filters", []string{"customers", "list", "--search", "Hoa", "--code", "C-1", "--phone", "0901234567", "--status", "active", "--status", "inactive",
			"--tag", "VIP, gold", "--tag", "b", "--buyer-state", "buyer", "--contact-name", "An", "--contact-phone", "0902", "--contact-email", "a@example.test", "--province-code", "01"}, list(""), "GET", "/api/customers",
			"buyerState=buyer&code=C-1&contactEmail=a%40example.test&contactName=An&contactPhone=0902&page=1&pageSize=20&phone=0901234567&provinceCode=01&q=Hoa&status=active&status=inactive&tag=VIP%2C+gold&tag=b", "", ""},
		{"customers list ids and days", []string{"customers", "list", "--stage-id", uuidA, "--stage-id", uuidB, "--not-placed", "--carer-membership-id", uuidC,
			"--price-group-id", uuidA, "--price-group-code", "PG", "--has-invoice-info=false", "--created-from", "2026-12-01", "--created-to", "2026-12-02",
			"--updated-from", "2026-12-03", "--updated-to", "2026-12-04", "--last-order-from", "2026-12-05", "--last-order-to", "2026-12-06"}, list(""), "GET", "/api/customers",
			"carerMembershipId=" + uuidC + "&createdFrom=2026-12-01&createdTo=2026-12-02&hasInvoiceInfo=false&lastOrderFrom=2026-12-05&lastOrderTo=2026-12-06&notPlaced=true&page=1&pageSize=20&priceGroupCode=PG&priceGroupId=" + uuidA + "&stageId=" + uuidA + "&stageId=" + uuidB + "&updatedFrom=2026-12-03&updatedTo=2026-12-04", "", ""},
		{"customers list negative filters", []string{"customers", "list", "--no-carer", "--no-price-group", "--has-invoice-info"}, list(""), "GET", "/api/customers",
			"hasInvoiceInfo=true&noCarer=true&noPriceGroup=true&page=1&pageSize=20", "", ""},
		{"customers get", []string{"customers", "get", uuidA}, `{"data":{"id":"x"}}`, "GET", "/api/customers/" + uuidA, "", "", ""},
		{"customers notes list", []string{"customers", "notes", "list", uuidA, "--page", "2"}, list(`{"id":"x"}`), "GET", "/api/customers/" + uuidA + "/notes", "page=2&pageSize=20", "", ""},
		{"delivery get", []string{"delivery", "get", "WB-1024"}, `{"data":{"id":"x","code":"WB-1024","orderCode":"OR1","outboundId":null,"direction":"outbound","type":"delivery","status":"x","feePayer":null,"codAmount":null,"declaredValue":null,"estimatedFee":null,"currencyCode":"VND","note":null,"sender":{"name":null,"phone":null,"address":null},"recipient":{"name":null,"phone":null,"address":null},"createdAt":"x","updatedAt":"x"}}`, "GET", "/api/delivery/WB-1024", "", "", ""},
		{"delivery label bare", []string{"delivery", "label", "WB-1024"}, linkBody, "POST", "/api/delivery/WB-1024/label/100x150", "", "", ""},
		{"delivery label fields", []string{"delivery", "label", "WB-1024", "--extra-field", "Kiện=1/3", "--extra-field", "Note=a=b", "--qr-value", "https://wms.example.test/t"}, linkBody, "POST", "/api/delivery/WB-1024/label/100x150", "", `{"extraFields":[{"label":"Kiện","value":"1/3"},{"label":"Note","value":"a=b"}],"qrValue":"https://wms.example.test/t"}`, ""},
		{"delivery slip", []string{"delivery", "slip", "WB-1024", "--extra-field", "Kiện=1/3"}, linkBody, "POST", "/api/delivery/WB-1024/slip/a4", "", `{"extraFields":[{"label":"Kiện","value":"1/3"}]}`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, reply(tt.reply))
			res := cliRun(t, "", okEnv(api), append(tt.args, "--tenant", "acme")...)
			if res.exit != 0 {
				t.Fatalf("exit %d\nstdout: %s\nstderr: %s", res.exit, res.stdout, res.stderr)
			}
			reqs := api.requests()
			if len(reqs) != 1 {
				t.Fatalf("requests = %d, want 1", len(reqs))
			}
			r := reqs[0]
			if r.method != tt.method || r.path != tt.path || r.rawQuery != tt.query {
				t.Errorf("sent %s %s?%s, want %s %s?%s", r.method, r.path, r.rawQuery, tt.method, tt.path, tt.query)
			}
			if r.header.Get("X-Tenant-Code") != "acme" {
				t.Errorf("X-Tenant-Code = %q", r.header.Get("X-Tenant-Code"))
			}
			if r.body != tt.body {
				t.Errorf("body = %q, want %q", r.body, tt.body)
			}
			meta := obj(t, res.doc(t), "meta")
			if meta["tenant"] != "acme" {
				t.Errorf("meta.tenant = %v", meta["tenant"])
			}
			if got, _ := meta["action"].(string); got != tt.action {
				t.Errorf("meta.action = %q, want %q", got, tt.action)
			}
		})
	}
}

// Each of these is refused locally: exit 5, the named code, and no request.
func TestNewCommands_LocalRefusalsSendNothing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		code string
	}{
		{"role-assignments delete without --yes", []string{"role-assignments", "delete", uuidA}, "CONFIRMATION_REQUIRED"},
		{"stores members remove without --yes", []string{"stores", "members", "remove", uuidA, uuidB}, "CONFIRMATION_REQUIRED"},
		{"set-capabilities without --yes", []string{"roles", "set-capabilities", uuidA, "--from-json", "-"}, "CONFIRMATION_REQUIRED"},
		{"set-capabilities without --from-json", []string{"roles", "set-capabilities", uuidA, "--yes"}, "VALIDATION_ERROR"},
		{"roles get bad id", []string{"roles", "get", "nope"}, "INVALID_ID"},
		{"permissions bad id", []string{"members", "permissions", "nope"}, "INVALID_ID"},
		{"role-assignments create bad role", []string{"role-assignments", "create", "--membership-id", uuidB, "--role-id", "x"}, "INVALID_ID"},
		{"stores members add bad role", []string{"stores", "members", "add", uuidA, "--membership-id", uuidB, "--role-id", "x"}, "INVALID_ID"},
		{"orders list bad store", []string{"orders", "list", "--store-id", "x"}, "INVALID_ID"},
		{"orders list unknown include", []string{"orders", "list", "--include", "lines,invoices"}, "VALIDATION_ERROR"},
		{"roles update with nothing", []string{"roles", "update", uuidA}, "VALIDATION_ERROR"},
		{"roles update bad status", []string{"roles", "update", uuidA, "--status", "on"}, "VALIDATION_ERROR"},
		{"stores members update bad status", []string{"stores", "members", "update", uuidA, uuidB, "--status", "inactive"}, "VALIDATION_ERROR"},
		{"extra field without =", []string{"delivery", "slip", "WB-1", "--extra-field", "nolabel"}, "VALIDATION_ERROR"},
		{"roles list page 0", []string{"roles", "list", "--page", "0"}, "VALIDATION_ERROR"},
		{"roles create without --name", []string{"roles", "create"}, "VALIDATION_ERROR"},
		{"comments add without --body", []string{"orders", "comments", "add", "OR1"}, "VALIDATION_ERROR"},
		{"comments add blank --body", []string{"orders", "comments", "add", "OR1", "--body", "  "}, "VALIDATION_ERROR"},
		{"comments add body too long", []string{"orders", "comments", "add", "OR1", "--body", strings.Repeat("x", 2001)}, "VALIDATION_ERROR"},
		{"comments add bad mention", []string{"orders", "comments", "add", "OR1", "--body", "x", "--mention", "u-1"}, "INVALID_ID"},
		{"comments add too many mentions", append([]string{"orders", "comments", "add", "OR1", "--body", "x"}, strings.Split(strings.Repeat("--mention,"+uuidA+",", 21), ",")[:42]...), "VALIDATION_ERROR"},
		{"comments add bad idempotency key", []string{"orders", "comments", "add", "OR1", "--body", "x", "--idempotency-key", "kh\u00f4ng"}, "VALIDATION_ERROR"},
		{"vouchers list bad fund", []string{"vouchers", "list", "--fund-id", "x"}, "INVALID_ID"},
		{"vouchers list bad store", []string{"vouchers", "list", "--store-id", "x"}, "INVALID_ID"},
		{"vouchers list bad category", []string{"vouchers", "list", "--category-id", "x"}, "INVALID_ID"},
		{"vouchers list empty state", []string{"vouchers", "list", "--state", ""}, "VALIDATION_ERROR"},
		{"vouchers get blank code", []string{"vouchers", "get", " "}, "VALIDATION_ERROR"},
		{"customers list empty code", []string{"customers", "list", "--code", ""}, "VALIDATION_ERROR"},
		{"customers list bad stage", []string{"customers", "list", "--stage-id", "x"}, "INVALID_ID"},
		{"customers list bad carer", []string{"customers", "list", "--carer-membership-id", "x"}, "INVALID_ID"},
		{"customers list bad price group", []string{"customers", "list", "--price-group-id", "x"}, "INVALID_ID"},
		{"customers list carer and none", []string{"customers", "list", "--no-carer", "--carer-membership-id", uuidA}, "VALIDATION_ERROR"},
		{"customers list price group and none", []string{"customers", "list", "--no-price-group", "--price-group-code", "PG"}, "VALIDATION_ERROR"},
		{"customers get by code", []string{"customers", "get", "C-ACME-75"}, "INVALID_ID"},
		{"customers notes by code", []string{"customers", "notes", "list", "C-ACME-75"}, "INVALID_ID"},
		{"comments list page 0", []string{"orders", "comments", "list", "OR1", "--page", "0"}, "VALIDATION_ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, reply(`{"data":{}}`))
			res := cliRun(t, "", okEnv(api), append(tt.args, "--tenant", "acme")...)
			if res.exit != 5 {
				t.Errorf("exit = %d, want 5\nstdout: %s", res.exit, res.stdout)
			}
			if n := len(api.requests()); n != 0 {
				t.Errorf("%d requests sent, want none", n)
			}
			if e := obj(t, res.doc(t), "error"); e["code"] != tt.code {
				t.Errorf("error.code = %v, want %s", e["code"], tt.code)
			}
		})
	}
}

func TestNewCommands_RequireATenant(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"capabilities", "list"}, {"roles", "list"}, {"stores", "list"}, {"orders", "get", "OR1"},
		{"delivery", "get", "WB-1"}, {"role-assignments", "delete", uuidA, "--yes"},
		{"vouchers", "list"}, {"vouchers", "get", "RC-1"},
		{"customers", "list"}, {"customers", "get", uuidA}, {"customers", "notes", "list", uuidA},
		{"orders", "comments", "list", "OR1"}, {"orders", "comments", "add", "OR1", "--body", "x"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, reply(`{"data":{}}`))
			res := cliRun(t, "", okEnv(api), args...)
			if res.exit != 5 || len(api.requests()) != 0 {
				t.Errorf("exit = %d, requests = %d; want 5 and none", res.exit, len(api.requests()))
			}
		})
	}
}

func TestRolesSetCapabilities_SendsTheFileVerbatim(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "caps.json")
	doc := `{
  "capabilities": [ { "key": "iam:members:view", "recordRange": "all" } ]
}`
	if err := os.WriteFile(file, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	api := newFakeAPI(t, reply(roleBody))
	res := cliRun(t, "", okEnv(api), "roles", "set-capabilities", uuidA, "--from-json", file, "--yes", "--tenant", "acme")
	if res.exit != 0 {
		t.Fatalf("exit %d: %s", res.exit, res.stdout)
	}
	r := api.requests()[0]
	if r.method != "PUT" || r.path != "/api/roles/"+uuidA+"/capabilities" {
		t.Errorf("sent %s %s", r.method, r.path)
	}
	if want := `{"capabilities":[{"key":"iam:members:view","recordRange":"all"}]}`; r.body != want {
		t.Errorf("body = %s, want %s", r.body, want)
	}
	if obj(t, res.doc(t), "meta")["action"] != "replaced" {
		t.Errorf("meta.action is not replaced: %s", res.stdout)
	}

	// A document without a capabilities array is refused before sending.
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte(`{"caps":[]}`), 0o600)
	api2 := newFakeAPI(t, reply(roleBody))
	res = cliRun(t, "", okEnv(api2), "roles", "set-capabilities", uuidA, "--from-json", bad, "--yes", "--tenant", "acme")
	if res.exit != 5 || len(api2.requests()) != 0 {
		t.Errorf("exit = %d, requests = %d; want 5 and none", res.exit, len(api2.requests()))
	}
}

// A refused write reports the server's answer and its exit code.
func TestRoleAssignmentsCreate_ConflictExitsEight(t *testing.T) {
	t.Parallel()
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":{"code":"E0409_CONFLICT","message":"grant exists"}}`))
	})
	res := cliRun(t, "", okEnv(api), "role-assignments", "create", "--membership-id", uuidB, "--role-id", uuidC, "--tenant", "acme")
	if res.exit != 8 {
		t.Errorf("exit = %d, want 8", res.exit)
	}
	if e := obj(t, res.doc(t), "error"); e["code"] != "E0409_CONFLICT" {
		t.Errorf("error = %v", e)
	}
}

func TestOrdersListAll_FetchesEveryPage(t *testing.T) {
	t.Parallel()
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("page")
		_, _ = w.Write([]byte(`{"data":[{"id":"` + p + `"}],"meta":{"pagination":{"page":` + p + `,"pageSize":100,"total":2,"totalPages":2}}}`))
	})
	res := cliRun(t, "", okEnv(api), "orders", "list", "--all", "--tenant", "acme")
	if res.exit != 0 {
		t.Fatalf("exit %d: %s", res.exit, res.stdout)
	}
	reqs := api.requests()
	if len(reqs) != 2 || !strings.Contains(reqs[0].rawQuery, "pageSize=100") {
		t.Errorf("requests = %v", reqs)
	}
	if data, _ := res.doc(t)["data"].([]any); len(data) != 2 {
		t.Errorf("data = %v", data)
	}
}

// With --include the API serves at most 50 rows a page: a larger --page-size
// is capped and --all pages by 50, rather than sending a request that is a 400.
func TestOrdersListInclude_CapsPageSizeAt50(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"orders", "list", "--include", "money", "--page-size", "100", "--tenant", "acme"},
		{"orders", "list", "--include", "money", "--all", "--tenant", "acme"},
	} {
		api := newFakeAPI(t, reply(`{"data":[],"meta":{"pagination":{"page":1,"pageSize":50,"total":0,"totalPages":1}}}`))
		res := cliRun(t, "", okEnv(api), args...)
		if res.exit != 0 {
			t.Fatalf("%v: exit %d: %s", args, res.exit, res.stdout)
		}
		if reqs := api.requests(); len(reqs) != 1 || !strings.Contains(reqs[0].rawQuery, "pageSize=50") {
			t.Errorf("%v: requests = %v", args, reqs)
		}
	}
}

// The fields the 2026-12-10 spec added reach stdout. A block that was not
// requested stays absent, and a requested invoiceInfo of null stays null.
func TestOrders_NewFieldsReachStdout(t *testing.T) {
	t.Parallel()
	row := `{"id":"a","code":"OR1","status":"cancelled","noInvoice":true,"updatedAt":"u","confirmedAt":"c","completedAt":null,"cancelledAt":"x"%s}`
	api := newFakeAPI(t, reply(strings.Replace(pagedList, "%s",
		strings.Replace(row, "%s", "", 1)+","+strings.Replace(row, "%s", `,"lines":[{"vatRate":"8"}],"invoiceInfo":null`, 1), 1)))
	res := cliRun(t, "", okEnv(api), "orders", "list", "--tenant", "acme")
	if res.exit != 0 {
		t.Fatalf("exit %d: %s", res.exit, res.stdout)
	}
	data, _ := res.doc(t)["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("data = %v", data)
	}
	plain, withBlocks := data[0].(map[string]any), data[1].(map[string]any)
	for _, k := range []string{"noInvoice", "updatedAt", "confirmedAt", "completedAt", "cancelledAt"} {
		if _, ok := plain[k]; !ok {
			t.Errorf("row lacks %q: %v", k, plain)
		}
	}
	for _, k := range []string{"lines", "money", "payment", "invoiceInfo"} {
		if _, ok := plain[k]; ok {
			t.Errorf("row without include carries %q", k)
		}
	}
	if v, ok := withBlocks["invoiceInfo"]; !ok || v != nil {
		t.Errorf("invoiceInfo = %v (present %v), want null", v, ok)
	}
	if _, ok := withBlocks["lines"]; !ok {
		t.Errorf("included lines dropped: %v", withBlocks)
	}

	api = newFakeAPI(t, reply(`{"data":{"id":"x","code":"OR1","storeCode":"S01","noInvoice":false,"invoiceInfo":{"taxCode":"0101"}}}`))
	res = cliRun(t, "", okEnv(api), "orders", "get", "OR1", "--tenant", "acme")
	d := obj(t, res.doc(t), "data")
	if d["storeCode"] != "S01" || d["noInvoice"] != false {
		t.Errorf("data = %v", d)
	}
	if inv, _ := d["invoiceInfo"].(map[string]any); inv["taxCode"] != "0101" {
		t.Errorf("invoiceInfo = %v", d["invoiceInfo"])
	}
}

// The fields the 2026-12-15 spec added reach stdout, and the nulls that carry
// a meaning (issuedAt, createdBy, goods) stay null instead of vanishing.
func TestOrders_IssueDayAndGoodsReachStdout(t *testing.T) {
	t.Parallel()
	api := newFakeAPI(t, reply(strings.Replace(pagedList, "%s", `{"id":"a","code":"OR1","issuedAt":"2026-12-03T08:00:00.000Z"}`, 1)))
	res := cliRun(t, "", okEnv(api), "orders", "list", "--tenant", "acme")
	data, _ := res.doc(t)["data"].([]any)
	if len(data) != 1 || data[0].(map[string]any)["issuedAt"] != "2026-12-03T08:00:00.000Z" {
		t.Fatalf("data = %v", data)
	}

	api = newFakeAPI(t, reply(`{"data":{"id":"x","code":"OR1","issuedAt":"i",`+
		`"createdBy":{"membershipId":"m","name":"An"},`+
		`"participants":[{"membershipId":"m","name":"An","relation":"sales"}],`+
		`"goods":{"allocationState":"allocated","girStatus":"in_progress","lines":[{"lineId":"l","ordered":10,"allocated":5,"issued":4,"unallocated":1}],"outbounds":[{"code":"OB-1","shipmentCode":null,"status":"packed"}]}}}`))
	res = cliRun(t, "", okEnv(api), "orders", "get", "OR1", "--tenant", "acme")
	d := obj(t, res.doc(t), "data")
	if d["issuedAt"] != "i" {
		t.Errorf("issuedAt = %v", d["issuedAt"])
	}
	if cb, _ := d["createdBy"].(map[string]any); cb["name"] != "An" {
		t.Errorf("createdBy = %v", d["createdBy"])
	}
	if ps, _ := d["participants"].([]any); len(ps) != 1 || ps[0].(map[string]any)["relation"] != "sales" {
		t.Errorf("participants = %v", d["participants"])
	}
	g, _ := d["goods"].(map[string]any)
	if gl, _ := g["lines"].([]any); len(gl) != 1 || gl[0].(map[string]any)["unallocated"] != float64(1) {
		t.Errorf("goods = %v", d["goods"])
	}
	if ob, _ := g["outbounds"].([]any); len(ob) != 1 || ob[0].(map[string]any)["shipmentCode"] != nil {
		t.Errorf("goods.outbounds = %v", g["outbounds"])
	}

	api = newFakeAPI(t, reply(`{"data":{"id":"x","code":"OR1","issuedAt":null,"createdBy":null,"participants":[],"goods":null}}`))
	res = cliRun(t, "", okEnv(api), "orders", "get", "OR1", "--tenant", "acme")
	d = obj(t, res.doc(t), "data")
	for _, k := range []string{"issuedAt", "createdBy", "goods"} {
		if v, ok := d[k]; !ok || v != nil {
			t.Errorf("%s = %v (present %v), want null", k, v, ok)
		}
	}
	if ps, ok := d["participants"].([]any); !ok || len(ps) != 0 {
		t.Errorf("participants = %v, want []", d["participants"])
	}
}

// The Idempotency-Key header goes out only when given, and a 200 replay is
// reported as meta.action "replayed" with the author's null kept on stdout.
func TestOrdersCommentsAdd_IdempotencyAndReplay(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name   string
		key    string
		status int
		action string
	}{
		{"first post", "k-1", http.StatusCreated, "created"},
		{"replay", "k-1", http.StatusOK, "replayed"},
		{"no key", "", http.StatusCreated, "created"},
		{"no key, 200", "", http.StatusOK, "created"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"data":` + commentItem + `}`))
			})
			args := []string{"orders", "comments", "add", "OR1042", "--body", "x", "--tenant", "acme"}
			if tt.key != "" {
				args = append(args, "--idempotency-key", tt.key)
			}
			res := cliRun(t, "", okEnv(api), args...)
			if res.exit != 0 {
				t.Fatalf("exit %d: %s", res.exit, res.stdout)
			}
			if got := api.requests()[0].header.Get("Idempotency-Key"); got != tt.key {
				t.Errorf("Idempotency-Key = %q, want %q", got, tt.key)
			}
			doc := res.doc(t)
			if a := obj(t, doc, "meta")["action"]; a != tt.action {
				t.Errorf("meta.action = %v, want %s", a, tt.action)
			}
			data := obj(t, doc, "data")
			if v, ok := data["author"]; !ok || v != nil {
				t.Errorf("author = %v (present %v), want null", v, ok)
			}
		})
	}
}

// Vouchers and customers are passed through verbatim: exact decimal strings,
// meaningful nulls, the tenant's own customFields, and a key this build has
// never heard of all reach stdout.
func TestVouchersAndCustomers_PassTheRecordThrough(t *testing.T) {
	t.Parallel()
	const record = `{"id":"x","amount":"1250000.50","destFund":null,"customFields":{"a":[1,null]},"notesTotal":34,"addedLater":true}`
	for _, args := range [][]string{
		{"vouchers", "list"}, {"vouchers", "get", "RC-1"},
		{"customers", "list"}, {"customers", "get", uuidA}, {"customers", "notes", "list", uuidA},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			isList := args[len(args)-1] == "list" || args[1] == "notes"
			body := `{"data":` + record + `}`
			if isList {
				body = strings.Replace(pagedList, "%s", record, 1)
			}
			res := cliRun(t, "", okEnv(newFakeAPI(t, reply(body))), append(args, "--tenant", "acme")...)
			if res.exit != 0 {
				t.Fatalf("exit %d: %s", res.exit, res.stdout)
			}
			got := res.doc(t)["data"]
			if isList {
				rows, _ := got.([]any)
				if len(rows) != 1 {
					t.Fatalf("rows = %v", got)
				}
				got = rows[0]
			}
			var want any
			if err := json.Unmarshal([]byte(record), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("data = %v, want %v", got, want)
			}
		})
	}
}

// A server failure is an error on stdout, never an empty list.
func TestCustomersList_ServerErrorIsNotAnEmptyList(t *testing.T) {
	t.Parallel()
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":"E0000_UNKNOWN","message":"Internal Server Error"}}`))
	})
	res := cliRun(t, "", okEnv(api), "customers", "list", "--tenant", "acme")
	doc := res.doc(t)
	if res.exit != 1 || obj(t, doc, "error")["code"] != "E0000_UNKNOWN" {
		t.Errorf("exit = %d, stdout: %s", res.exit, res.stdout)
	}
	if _, ok := doc["data"]; ok {
		t.Errorf("a failed list must carry no data key: %s", res.stdout)
	}
}
