package provider

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/validate"
)

func (m providerModel) credentials(getenv func(string) string, diags *diag.Diagnostics) auth.Credentials {
	str := func(v types.String, name string, envs ...string) string {
		if v.IsUnknown() {
			diags.AddAttributeError(path.Root(name), "Unknown provider configuration",
				"The value of "+name+" must be known when the provider is configured.")
			return ""
		}
		if v.ValueString() != "" {
			return v.ValueString()
		}
		for _, env := range envs {
			if s := getenv(env); s != "" {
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
		s := getenv(env)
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

	// The Azure SDK prefers certificates and secrets. Without this, a variable that
	// is left in the environment would win over the configured credential.
	// An empty string, for example from a variable with an empty default, counts as not configured.
	configured := func(v types.String) bool { return v.IsUnknown() || v.ValueString() != "" }
	oidcDisabled := !m.UseOIDC.IsNull() && !m.UseOIDC.IsUnknown() && !m.UseOIDC.ValueBool()
	oidcConfigured := m.UseOIDC.ValueBool() || configured(m.OIDCToken) && !oidcDisabled
	explicit := configured(m.ClientSecret) || configured(m.ClientCertificate) || configured(m.ClientCertificatePath) ||
		oidcConfigured
	credential := func(v types.String, name, env string) string {
		if explicit {
			return str(v, name)
		}
		return str(v, name, env)
	}

	useOIDC := oidcConfigured
	if !explicit || m.UseOIDC.IsUnknown() {
		useOIDC = boolean(m.UseOIDC, "use_oidc", "ENTRA_USE_OIDC", false)
	}
	credentials := auth.Credentials{
		Environment:               *environments.AzurePublic(),
		TenantID:                  str(m.TenantID, "tenant_id", "ENTRA_TENANT_ID"),
		ClientID:                  str(m.ClientID, "client_id", "ENTRA_CLIENT_ID"),
		ClientSecret:              credential(m.ClientSecret, "client_secret", "ENTRA_CLIENT_SECRET"),
		ClientCertificatePath:     credential(m.ClientCertificatePath, "client_certificate_path", "ENTRA_CLIENT_CERTIFICATE_PATH"),
		ClientCertificatePassword: str(m.ClientCertificatePassword, "client_certificate_password", "ENTRA_CLIENT_CERTIFICATE_PASSWORD"),
		OIDCAssertionToken:        str(m.OIDCToken, "oidc_token", "ENTRA_OIDC_TOKEN"),
		OIDCTokenRequestURL:       str(m.OIDCRequestURL, "oidc_request_url", "ENTRA_OIDC_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_URL"),
		OIDCTokenRequestToken:     str(m.OIDCRequestToken, "oidc_request_token", "ENTRA_OIDC_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_TOKEN"),

		EnableAuthenticatingUsingClientCertificate: !useOIDC || configured(m.ClientCertificate) || configured(m.ClientCertificatePath),
		EnableAuthenticatingUsingClientSecret:      !useOIDC || configured(m.ClientSecret),
		EnableAuthenticationUsingOIDC:              useOIDC,
		EnableAuthenticationUsingGitHubOIDC:        useOIDC,
		EnableAuthenticatingUsingAzureCLI:          boolean(m.UseCLI, "use_cli", "ENTRA_USE_CLI", true),
	}

	if certificate := credential(m.ClientCertificate, "client_certificate", "ENTRA_CLIENT_CERTIFICATE"); certificate != "" && credentials.EnableAuthenticatingUsingClientCertificate {
		data, err := base64.StdEncoding.DecodeString(certificate)
		if err != nil {
			diags.AddAttributeError(path.Root("client_certificate"), "Invalid provider configuration", "client_certificate must be base64-encoded: "+err.Error())
		}
		credentials.ClientCertificateData = data
	}

	// The request carries a bearer token, for which RFC 6750 requires TLS. The Azure SDK does not check it.
	// With an ID token, no request is made.
	if useOIDC && credentials.OIDCAssertionToken == "" && credentials.OIDCTokenRequestURL != "" {
		if u, err := url.Parse(credentials.OIDCTokenRequestURL); err != nil || u.Scheme != "https" || u.Host == "" {
			diags.AddAttributeError(path.Root("oidc_request_url"), "Invalid provider configuration", "The OIDC request URL must be an HTTPS URL.")
		}
	}

	if diags.HasError() {
		return credentials
	}
	if credentials.TenantID == "" {
		diags.AddAttributeError(path.Root("tenant_id"), "Missing provider configuration",
			"Set tenant_id or the ENTRA_TENANT_ID environment variable.")
	} else if !validate.UUIDPattern.MatchString(strings.ToLower(credentials.TenantID)) {
		diags.AddAttributeError(path.Root("tenant_id"), "Invalid provider configuration",
			"The tenant ID must be a UUID. A domain name is not supported.")
	}
	return credentials
}
