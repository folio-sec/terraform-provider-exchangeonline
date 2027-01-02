// Package providerdata holds what the provider passes to its resources and data sources.
package providerdata

import (
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

type Data struct {
	Exchange *exchange.ExchangeOnlineClient
	Groups   *graph.GroupManager
}

// From returns the data passed by Configure, or nil before the provider is configured.
func From(data any, diags *diag.Diagnostics) *Data {
	if data == nil {
		return nil
	}
	result, ok := data.(*Data)
	if !ok {
		diags.AddError("Unexpected provider data", "This is a bug in the provider.")
	}
	return result
}
