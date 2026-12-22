package cmd

import (
	"context"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/vtech-com/seli-api-sdk/internal/api"
	"github.com/vtech-com/seli-api-sdk/internal/output"
)

const (
	listMaxPageSize = 100 // the API's maximum pageSize
	listAllPageSize = 100 // --all fetches pages this big unless --page-size says otherwise
)

// listFlags are the paging flags every paginated list command shares:
// --page, --page-size and --all.
type listFlags struct {
	page, pageSize int
	all            bool
	// maxPageSize lowers the page-size ceiling for one run, for an endpoint
	// whose limit depends on its other parameters. Zero means listMaxPageSize.
	maxPageSize int
}

// ceiling is the largest page size this run may request.
func (f *listFlags) ceiling() int {
	if f.maxPageSize > 0 && f.maxPageSize < listMaxPageSize {
		return f.maxPageSize
	}
	return listMaxPageSize
}

func (f *listFlags) register(c *cobra.Command) {
	c.Flags().IntVar(&f.page, "page", 1, "page number (1-based)")
	c.Flags().IntVar(&f.pageSize, "page-size", 20, "items per page (1-100)")
	c.Flags().BoolVar(&f.all, "all", false, "auto-paginate until the last page")
}

// validate refuses a zero or negative page or page size while nothing has been
// sent. Zero is not "use the default": the client omits it, so --page 0 would
// silently read page 1.
func (f *listFlags) validate() {
	if f.page < 1 {
		failValidation("--page must be at least 1, got %d", f.page)
	}
	if f.pageSize < 1 {
		failValidation("--page-size must be between 1 and %d, got %d", f.ceiling(), f.pageSize)
	}
}

// params is the page and page size to request: --all asks for pages of 100
// unless --page-size was given, and anything above the ceiling (100, or less
// where the command lowers it) is capped.
func (f *listFlags) params(cmd *cobra.Command) api.PageParams {
	size := f.pageSize
	if f.all && !cmd.Flags().Changed("page-size") {
		size = listAllPageSize
	}
	if limit := f.ceiling(); size > limit {
		size = limit
	}
	return api.PageParams{Page: f.page, PageSize: size}
}

// requireFilterValues refuses a filter flag that was passed an empty value. The
// client omits an empty parameter, so --code "$UNSET" would otherwise list
// every record and look like an answer to the filter.
func requireFilterValues(cmd *cobra.Command) {
	cmd.Flags().Visit(func(f *pflag.Flag) {
		if cmd.InheritedFlags().Lookup(f.Name) != nil {
			return // a global such as --tenant has its own rules
		}
		values := []string{f.Value.String()}
		if s, ok := f.Value.(pflag.SliceValue); ok {
			values = s.GetSlice()
		}
		for _, v := range values {
			requireNonEmpty("--"+f.Name, v)
		}
	})
}

// tenantClient builds the client and resolves the tenant, failing locally when
// the operation requires a tenant and none resolves.
func tenantClient(requiresTenant bool) (*api.Client, string, string) {
	client, cfg, err := buildClient()
	if err != nil {
		_ = handleErr(err)
	}
	t, source := resolveTenant(cfg)
	if requiresTenant {
		requireTenant(t)
	}
	return client, t, source
}

// runList prints one page, or with --all every page, of a list. A --all sweep
// that fails after fetching rows prints them with the error above them.
func runList[T any](cmd *cobra.Command, f *listFlags, requiresTenant bool,
	one, all func(ctx context.Context, c *api.Client, tenant string, pp api.PageParams) (*api.Page[T], error),
) error {
	f.validate()
	client, t, source := tenantClient(requiresTenant)
	pp := f.params(cmd)

	fetch := one
	if f.all {
		fetch = all
	}
	page, err := fetch(cmd.Context(), client, t, pp)
	if err != nil {
		if f.all && page != nil {
			return failWithData(err, page.Items, listMeta(t, source, page.Meta))
		}
		return handleErr(err)
	}
	return output.Write(os.Stdout, page.Items, listMeta(t, source, page.Meta))
}

// listFlagsHelp is the FLAGS text for --page, --page-size and --all, shared by
// every paginated list page so the contract is worded once.
const listFlagsHelp = `  --page N
      Page number, 1-based. Default 1. Exit 5 if below 1.

  --page-size N
      Items per page, 1-100. Default 20 (100 with --all); values above 100
      are capped before the request is sent. Exit 5 if below 1.

  --all
      Auto-paginate: repeat the request until page == meta.pagination.totalPages,
      concatenating results. --page is ignored when --all is set. It stops
      with an error after 1000 pages (PAGE_LIMIT_EXCEEDED; narrow the list
      with a filter flag), and fails if a reply carries no meta.pagination,
      since it could not tell where the last page is.`

// listOutputTail is the OUTPUT text on pagination and partial results.
const listOutputTail = `  meta.pagination.total is the count across every page, not the number of
  rows in .data. With --all, meta.pagination reflects the last page fetched.

  If --all fails after at least one page was fetched, or stops at the page cap,
  stdout still holds one document: the rows fetched so far at .data, and an
  "error" key above them. The exit code is non-zero, so test for the error key
  before trusting the rows as complete.`
