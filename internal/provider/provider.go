package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
)

var _ provider.Provider = &ExchangeOnlineProvider{}

// ExchangeOnlineProvider defines the provider implementation.
type ExchangeOnlineProvider struct {
	version      string
	unitTestMode bool
}

func (p *ExchangeOnlineProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "exchangeonline"
	resp.Version = p.version
}

func (p *ExchangeOnlineProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: `The Exchange Online provider is used to manage Exchange Online resources via the Exchange Online PowerShell REST API.

## Authentication

The provider authenticates using Entra ID (formerly Azure AD) credentials.
The following authentication methods are supported:

- **Client Secret** – Using a client ID and secret (client credentials flow).
- **Client Certificate** – Using a PKCS#12 certificate bundle.
- **OpenID Connect (OIDC)** – Using an OIDC token, for example via GitHub Actions federated credentials.
- **Azure CLI** – Using the credentials from an authenticated Azure CLI session.

Credentials can be provided via provider configuration or environment variables.

### Client Secret Example

` + "```hcl" + `
provider "exchangeonline" {
  initial_domain = "contoso.onmicrosoft.com"
  tenant_id      = "00000000-0000-0000-0000-000000000000"
  client_id      = "00000000-0000-0000-0000-000000000000"
  client_secret  = "your-client-secret"
}
` + "```" + `

### Client Certificate Example

` + "```hcl" + `
provider "exchangeonline" {
  initial_domain          = "contoso.onmicrosoft.com"
  tenant_id               = "00000000-0000-0000-0000-000000000000"
  client_id               = "00000000-0000-0000-0000-000000000000"
  client_certificate_path = "/path/to/certificate.pfx"
}
` + "```" + `

### OIDC Example (e.g. GitHub Actions)

` + "```hcl" + `
provider "exchangeonline" {
  initial_domain = "contoso.onmicrosoft.com"
  tenant_id      = "00000000-0000-0000-0000-000000000000"
  client_id      = "00000000-0000-0000-0000-000000000000"
  use_oidc       = true
}
` + "```" + `

### Azure CLI Example

` + "```hcl" + `
provider "exchangeonline" {
  initial_domain = "contoso.onmicrosoft.com"
  use_cli        = true
}
` + "```" + `
`,
		Attributes: ProviderSchema(),
	}
}

// ProviderSchema returns the provider schema attributes.
func ProviderSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"initial_domain": schema.StringAttribute{
			MarkdownDescription: "The initial domain of the Exchange Online tenant (e.g. `contoso.onmicrosoft.com`). " +
				"This is used to construct the anchor mailbox for the Exchange Online REST API.\n\n" +
				"Can also be set using the `ENTRA_INITIAL_DOMAIN` environment variable.",
			Optional: true,
		},
		"tenant_id": schema.StringAttribute{
			MarkdownDescription: "The Entra ID (formerly Azure AD) tenant ID.\n\n" +
				"Can also be set using the `ENTRA_TENANT_ID` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"client_id": schema.StringAttribute{
			MarkdownDescription: "The client ID of the Entra ID application registration " +
				"used for authenticating with Exchange Online.\n\n" +
				"Can also be set using the `ENTRA_CLIENT_ID` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"client_secret": schema.StringAttribute{
			MarkdownDescription: "The client secret of the Entra ID application registration.\n\n" +
				"Can also be set using the `ENTRA_CLIENT_SECRET` environment variable.",
			Optional:  true,
			Sensitive: true,
		},

		"client_certificate": schema.StringAttribute{
			MarkdownDescription: "A base64-encoded PKCS#12 certificate bundle to use when authenticating " +
				"as a service principal using a client certificate.\n\n" +
				"Can also be set using the `ENTRA_CLIENT_CERTIFICATE` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"client_certificate_password": schema.StringAttribute{
			MarkdownDescription: "The password to decrypt the client certificate. " +
				"For use when authenticating as a service principal using a client certificate.\n\n" +
				"Can also be set using the `ENTRA_CLIENT_CERTIFICATE_PASSWORD` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"client_certificate_path": schema.StringAttribute{
			MarkdownDescription: "The path to the PKCS#12 client certificate associated with the service principal " +
				"for use when authenticating as a service principal using a client certificate.\n\n" +
				"Can also be set using the `ENTRA_CLIENT_CERTIFICATE_PATH` environment variable.",
			Optional: true,
		},

		"use_oidc": schema.BoolAttribute{
			MarkdownDescription: "Allow OpenID Connect (OIDC) to be used for authentication. " +
				"When enabled, the provider can authenticate using an OIDC token (e.g. from GitHub Actions " +
				"federated credentials).\n\n" +
				"Can also be set using the `ENTRA_USE_OIDC` environment variable.",
			Optional: true,
		},
		"oidc_token": schema.StringAttribute{
			MarkdownDescription: "The OIDC ID token for use when authenticating as a service principal using OpenID Connect.\n\n" +
				"Can also be set using the `ENTRA_OIDC_TOKEN` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"oidc_token_file_path": schema.StringAttribute{
			MarkdownDescription: "The path to a file containing an OIDC ID token for use when authenticating " +
				"as a service principal using OpenID Connect.\n\n" +
				"Can also be set using the `ENTRA_OIDC_TOKEN_FILE_PATH` environment variable.",
			Optional: true,
		},
		"oidc_request_token": schema.StringAttribute{
			MarkdownDescription: "The bearer token for the request to the OIDC provider. " +
				"For use when authenticating as a service principal using OpenID Connect.\n\n" +
				"Can also be set using the `ENTRA_OIDC_REQUEST_TOKEN` or `ACTIONS_ID_TOKEN_REQUEST_TOKEN` environment variable.",
			Optional:  true,
			Sensitive: true,
		},
		"oidc_request_url": schema.StringAttribute{
			MarkdownDescription: "The URL for the OIDC provider from which to request an ID token. " +
				"For use when authenticating as a service principal using OpenID Connect.\n\n" +
				"Can also be set using the `ENTRA_OIDC_REQUEST_URL` or `ACTIONS_ID_TOKEN_REQUEST_URL` environment variable.",
			Optional: true,
		},

		"use_cli": schema.BoolAttribute{
			MarkdownDescription: "Allow Azure CLI to be used for authentication.\n\n" +
				"Can also be set using the `ENTRA_USE_CLI` environment variable.",
			Optional: true,
		},
	}
}

// NewExchangeOnlineProvider returns a function that creates a new instance of the Exchange Online provider.
// When unitTestMode is true, the provider skips real authentication and uses
// http.DefaultClient (which can be intercepted by httpmock) for API calls.
func NewExchangeOnlineProvider(version string, unitTestMode bool) func() provider.Provider {
	return func() provider.Provider {
		return &ExchangeOnlineProvider{
			version:      version,
			unitTestMode: unitTestMode,
		}
	}
}
