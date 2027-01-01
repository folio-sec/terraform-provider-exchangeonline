package provider

import (
	"context"
	"encoding/base64"
	"os"
	"strconv"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

var _ provider.Provider = (*exchangeOnlineProvider)(nil)

type exchangeOnlineProvider struct {
	version string
	// client replaces the client built from the configuration in unit tests.
	client *exchange.ExchangeOnlineClient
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
			"Microsoft does not document it for direct use, so it can change without notice.",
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
	if p.client != nil {
		resp.ResourceData = p.client
		resp.DataSourceData = p.client
		return
	}

	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	credentials := config.credentials(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	client, err := exchange.NewExchangeOnlineClient(credentials)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create the Exchange Online client", err.Error())
		return
	}

	resp.ResourceData = client
	resp.DataSourceData = client
}

func (m providerModel) credentials(diags *diag.Diagnostics) auth.Credentials {
	str := func(v types.String, name string, envs ...string) string {
		if v.IsUnknown() {
			diags.AddAttributeError(path.Root(name), "Unknown provider configuration",
				"The value of "+name+" must be known when the provider is configured.")
			return ""
		}
		if !v.IsNull() {
			return v.ValueString()
		}
		for _, env := range envs {
			if s := os.Getenv(env); s != "" {
				return s
			}
		}
		return ""
	}
	boolean := func(v types.Bool, name, env string, fallback bool) bool {
		if v.IsUnknown() {
			diags.AddAttributeError(path.Root(name), "Unknown provider configuration",
				"The value of "+name+" must be known when the provider is configured.")
			return fallback
		}
		if !v.IsNull() {
			return v.ValueBool()
		}
		s := os.Getenv(env)
		if s == "" {
			return fallback
		}
		b, err := strconv.ParseBool(s)
		if err != nil {
			diags.AddAttributeError(path.Root(name), "Invalid provider configuration", env+" must be a boolean: "+err.Error())
			return fallback
		}
		return b
	}

	useOIDC := boolean(m.UseOIDC, "use_oidc", "ENTRA_USE_OIDC", false)
	credentials := auth.Credentials{
		Environment:               *environments.AzurePublic(),
		TenantID:                  str(m.TenantID, "tenant_id", "ENTRA_TENANT_ID"),
		ClientID:                  str(m.ClientID, "client_id", "ENTRA_CLIENT_ID"),
		ClientSecret:              str(m.ClientSecret, "client_secret", "ENTRA_CLIENT_SECRET"),
		ClientCertificatePath:     str(m.ClientCertificatePath, "client_certificate_path", "ENTRA_CLIENT_CERTIFICATE_PATH"),
		ClientCertificatePassword: str(m.ClientCertificatePassword, "client_certificate_password", "ENTRA_CLIENT_CERTIFICATE_PASSWORD"),
		OIDCAssertionToken:        str(m.OIDCToken, "oidc_token", "ENTRA_OIDC_TOKEN"),
		OIDCTokenRequestURL:       str(m.OIDCRequestURL, "oidc_request_url", "ENTRA_OIDC_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_URL"),
		OIDCTokenRequestToken:     str(m.OIDCRequestToken, "oidc_request_token", "ENTRA_OIDC_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_TOKEN"),

		EnableAuthenticatingUsingClientCertificate: true,
		EnableAuthenticatingUsingClientSecret:      true,
		EnableAuthenticationUsingOIDC:              useOIDC,
		EnableAuthenticationUsingGitHubOIDC:        useOIDC,
		EnableAuthenticatingUsingAzureCLI:          boolean(m.UseCLI, "use_cli", "ENTRA_USE_CLI", true),
	}

	if certificate := str(m.ClientCertificate, "client_certificate", "ENTRA_CLIENT_CERTIFICATE"); certificate != "" {
		data, err := base64.StdEncoding.DecodeString(certificate)
		if err != nil {
			diags.AddAttributeError(path.Root("client_certificate"), "Invalid provider configuration", "client_certificate must be base64-encoded: "+err.Error())
		}
		credentials.ClientCertificateData = data
	}

	if credentials.TenantID == "" && !diags.HasError() {
		diags.AddAttributeError(path.Root("tenant_id"), "Missing provider configuration",
			"Set tenant_id or the ENTRA_TENANT_ID environment variable.")
	}
	return credentials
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

// clientFromProviderData extracts the client passed by Configure. It returns
// nil before the provider is configured.
func clientFromProviderData(data any, diags *diag.Diagnostics) *exchange.ExchangeOnlineClient {
	if data == nil {
		return nil
	}
	client, ok := data.(*exchange.ExchangeOnlineClient)
	if !ok {
		diags.AddError("Unexpected provider data", "This is a bug in the provider.")
	}
	return client
}
