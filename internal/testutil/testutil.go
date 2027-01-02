// Package testutil runs resources through Terraform against fakes of Exchange Online and Microsoft Graph.
package testutil

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/providerdata"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

// Cmdlets answers a cmdlet with an HTTP status and a response body. It has to be safe for concurrent use.
type Cmdlets func(name string, parameters map[string]any) (int, map[string]any)

func (c Cmdlets) RoundTrip(r *http.Request) (*http.Response, error) {
	var body struct {
		CmdletInput struct {
			CmdletName string
			Parameters map[string]any
		}
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	status, response := c(body.CmdletInput.CmdletName, body.CmdletInput.Parameters)
	data, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(data))), Request: r}, nil
}

// CmdletError is the response body of a failed cmdlet.
func CmdletError(exception, message string) map[string]any {
	return map[string]any{"error": map[string]any{"message": "Error executing cmdlet", "details": []any{map[string]any{"message": "|" + exception + "|" + message}}}}
}

// Factories serves the given resources and data sources. The real provider is
// not used, because it imports the packages under test.
func Factories(t *testing.T, cmdlets Cmdlets, graphAPI http.RoundTripper, resources []func() resource.Resource, dataSources []func() datasource.DataSource) map[string]func() (tfprotov6.ProviderServer, error) {
	t.Helper()
	client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: cmdlets})
	require.NoError(t, err)
	groups, err := graph.NewGroupManagerForTest(graphAPI)
	require.NoError(t, err)
	return map[string]func() (tfprotov6.ProviderServer, error){
		"exchangeonline": providerserver.NewProtocol6WithError(&testProvider{
			data: &providerdata.Data{Exchange: client, Groups: groups}, resources: resources, dataSources: dataSources,
		}),
	}
}

type testProvider struct {
	data        *providerdata.Data
	resources   []func() resource.Resource
	dataSources []func() datasource.DataSource
}

func (p *testProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "exchangeonline"
}

func (p *testProvider) Schema(context.Context, provider.SchemaRequest, *provider.SchemaResponse) {}

func (p *testProvider) Configure(_ context.Context, _ provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	resp.ResourceData, resp.DataSourceData = p.data, p.data
}

func (p *testProvider) Resources(context.Context) []func() resource.Resource { return p.resources }

func (p *testProvider) DataSources(context.Context) []func() datasource.DataSource {
	return p.dataSources
}
