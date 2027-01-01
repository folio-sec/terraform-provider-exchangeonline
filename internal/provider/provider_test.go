package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

func TestProvider_schemas(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	var s provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &s)
	require.False(t, s.Schema.ValidateImplementation(ctx).HasError())
	for _, name := range []string{"client_secret", "client_certificate", "client_certificate_password", "oidc_token", "oidc_request_token"} {
		require.True(t, s.Schema.Attributes[name].IsSensitive(), name)
	}
	for _, f := range p.Resources(ctx) {
		var s resource.SchemaResponse
		f().Schema(ctx, resource.SchemaRequest{}, &s)
		require.False(t, s.Schema.ValidateImplementation(ctx).HasError())
	}
	for _, f := range p.DataSources(ctx) {
		var s datasource.SchemaResponse
		f().Schema(ctx, datasource.SchemaRequest{}, &s)
		require.False(t, s.Schema.ValidateImplementation(ctx).HasError())
	}
}

func objectAttributes(ctx context.Context, s provider.SchemaResponse) map[string]tftypes.Type {
	return s.Schema.Type().TerraformType(ctx).(tftypes.Object).AttributeTypes
}

func TestProvider_configure(t *testing.T) {
	ctx := context.Background()
	p := New("test")()
	var s provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &s)

	for name := range objectAttributes(ctx, s) {
		t.Setenv("ENTRA_"+strings.ToUpper(name), "") // do not use the credentials of the developer
	}
	configure := func(tenantID string) provider.ConfigureResponse {
		values := map[string]tftypes.Value{}
		objectType := s.Schema.Type().TerraformType(ctx).(tftypes.Object)
		for name, attributeType := range objectType.AttributeTypes {
			values[name] = tftypes.NewValue(attributeType, nil)
		}
		values["tenant_id"] = tftypes.NewValue(tftypes.String, tenantID)
		var resp provider.ConfigureResponse
		p.Configure(ctx, provider.ConfigureRequest{Config: tfsdk.Config{Schema: s.Schema, Raw: tftypes.NewValue(objectType, values)}}, &resp)
		return resp
	}

	resp := configure(testTenantID)
	require.False(t, resp.Diagnostics.HasError())
	data, ok := resp.ResourceData.(*providerData)
	require.True(t, ok)
	require.NotNil(t, data.client.UnifiedGroup)
	require.Equal(t, defaultTiming, data.timing)
	require.Equal(t, resp.ResourceData, resp.DataSourceData)

	resp = configure("example.com")
	require.True(t, resp.Diagnostics.HasError())
	require.Nil(t, resp.ResourceData)
}

func TestProviderDataFrom(t *testing.T) {
	var diags diag.Diagnostics
	require.Nil(t, providerDataFrom(nil, &diags))
	require.False(t, diags.HasError())
	require.Nil(t, providerDataFrom("wrong", &diags))
	require.True(t, diags.HasError())
}
