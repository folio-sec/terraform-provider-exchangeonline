package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/providerdata"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/services/users_and_groups/unified_group"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

var _ provider.Provider = (*exchangeOnlineProvider)(nil)

type exchangeOnlineProvider struct {
	version string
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
		MarkdownDescription: "Manages Exchange Online resources.",
		Attributes: map[string]schema.Attribute{
			"tenant_id": schema.StringAttribute{
				MarkdownDescription: "The ID of the Entra tenant. Domain names are not supported. Can also be set with `ENTRA_TENANT_ID`.",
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
				MarkdownDescription: "Whether to authenticate with OpenID Connect. Can also be set with `ENTRA_USE_OIDC`. Defaults to `true` if `oidc_token`, `oidc_request_url` or `oidc_request_token` is configured, otherwise to `false`.",
				Optional:            true,
			},
			"oidc_token": schema.StringAttribute{
				MarkdownDescription: "The ID token used for OpenID Connect. Can also be set with `ENTRA_OIDC_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
			"oidc_request_url": schema.StringAttribute{
				MarkdownDescription: "The HTTPS URL from which to request an ID token. Can also be set with `ENTRA_OIDC_REQUEST_URL` or `ACTIONS_ID_TOKEN_REQUEST_URL`.",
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

	groups, err := graph.NewGroupManager(credentials)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Microsoft Graph client", err.Error())
		return
	}

	data := &providerdata.Data{Exchange: client, Groups: groups}
	resp.ResourceData = data
	resp.DataSourceData = data
}

func (p *exchangeOnlineProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		unified_group.NewResource,
		unified_group.NewSettingsResource,
	}
}

func (p *exchangeOnlineProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		unified_group.NewDataSource,
	}
}
