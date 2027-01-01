package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

var _ provider.Provider = (*exchangeOnlineProvider)(nil)

type exchangeOnlineProvider struct {
	version string
	// data replaces the data built from the configuration in unit tests.
	data *providerData
}

// providerData is passed to resources and data sources.
type providerData struct {
	client *exchange.ExchangeOnlineClient
	timing timing
}

type providerModel struct {
	TenantID                  types.String `tfsdk:"tenant_id"`
	ClientID                  types.String `tfsdk:"client_id"`
	ClientSecret              types.String `tfsdk:"client_secret"`
	ClientCertificate         types.String `tfsdk:"client_certificate"`
	ClientCertificatePath     types.String `tfsdk:"client_certificate_path"`
	ClientCertificatePassword types.String `tfsdk:"client_certificate_password"`
	UseOIDC                   types.Bool   `tfsdk:"use_oidc"`
	OIDCToken                 types.String `tfsdk:"oidc_token"`
	OIDCRequestURL            types.String `tfsdk:"oidc_request_url"`
	OIDCRequestToken          types.String `tfsdk:"oidc_request_token"`
	UseCLI                    types.Bool   `tfsdk:"use_cli"`
}

// New returns a factory for the provider.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &exchangeOnlineProvider{version: version}
	}
}

func (p *exchangeOnlineProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "exchangeonline"
	resp.Version = p.version
}

func (p *exchangeOnlineProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages Exchange Online.\n\n" +
			"~> This provider uses the REST endpoint behind the Exchange Online PowerShell module (`adminapi/beta`). " +
			"Microsoft does not document it for direct use, so it can change without notice.\n\n" +
			"## Authentication\n\n" +
			"The first available credential is used, in this order: client certificate, client secret, OpenID Connect, Azure CLI. " +
			"If a certificate, a secret or OpenID Connect is set in the provider block, the environment variables of the client certificate and the client secret are ignored. " +
			"They are also ignored if `ENTRA_USE_OIDC` is `true`.",
		Attributes: map[string]schema.Attribute{
			"tenant_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the Entra tenant. Can also be set with `ENTRA_TENANT_ID`.",
				Optional:            true,
			},
			"client_id": schema.StringAttribute{
				MarkdownDescription: "The client ID of the service principal. Can also be set with `ENTRA_CLIENT_ID`.",
				Optional:            true,
			},
			"client_secret": schema.StringAttribute{
				MarkdownDescription: "The client secret of the service principal. Can also be set with `ENTRA_CLIENT_SECRET`.",
				Optional:            true,
				Sensitive:           true,
			},
			"client_certificate": schema.StringAttribute{
				MarkdownDescription: "A base64-encoded PKCS#12 bundle used to authenticate the service principal. Can also be set with `ENTRA_CLIENT_CERTIFICATE`.",
				Optional:            true,
				Sensitive:           true,
			},
			"client_certificate_path": schema.StringAttribute{
				MarkdownDescription: "The path to a PKCS#12 bundle used to authenticate the service principal. Can also be set with `ENTRA_CLIENT_CERTIFICATE_PATH`.",
				Optional:            true,
			},
			"client_certificate_password": schema.StringAttribute{
				MarkdownDescription: "The password of the PKCS#12 bundle. Can also be set with `ENTRA_CLIENT_CERTIFICATE_PASSWORD`.",
				Optional:            true,
				Sensitive:           true,
			},
			"use_oidc": schema.BoolAttribute{
				MarkdownDescription: "Whether to authenticate with OpenID Connect. Can also be set with `ENTRA_USE_OIDC`. Defaults to `false`.",
				Optional:            true,
			},
			"oidc_token": schema.StringAttribute{
				MarkdownDescription: "The ID token used for OpenID Connect. Can also be set with `ENTRA_OIDC_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
			"oidc_request_url": schema.StringAttribute{
				MarkdownDescription: "The URL from which to request an ID token. Can also be set with `ENTRA_OIDC_REQUEST_URL` or `ACTIONS_ID_TOKEN_REQUEST_URL`.",
				Optional:            true,
			},
			"oidc_request_token": schema.StringAttribute{
				MarkdownDescription: "The bearer token for the ID token request. Can also be set with `ENTRA_OIDC_REQUEST_TOKEN` or `ACTIONS_ID_TOKEN_REQUEST_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
			"use_cli": schema.BoolAttribute{
				MarkdownDescription: "Whether to fall back to the Azure CLI when no other credential is configured. Can also be set with `ENTRA_USE_CLI`. Defaults to `true`.",
				Optional:            true,
			},
		},
	}
}

func (p *exchangeOnlineProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	if p.data != nil {
		resp.ResourceData = p.data
		resp.DataSourceData = p.data
		return
	}

	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	credentials := config.credentials(os.Getenv, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := exchange.NewExchangeOnlineClient(credentials)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Exchange Online client", err.Error())
		return
	}

	data := &providerData{client: client, timing: defaultTiming}
	resp.ResourceData = data
	resp.DataSourceData = data
}

func (p *exchangeOnlineProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newUnifiedGroupSettingsResource,
	}
}

func (p *exchangeOnlineProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newUnifiedGroupDataSource,
	}
}

// providerDataFrom returns the data passed by Configure, or nil before the provider is configured.
func providerDataFrom(data any, diags *diag.Diagnostics) *providerData {
	if data == nil {
		return nil
	}
	result, ok := data.(*providerData)
	if !ok {
		diags.AddError("Unexpected provider data", "This is a bug in the provider.")
	}
	return result
}
