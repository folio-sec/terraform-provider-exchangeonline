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

// configReader reads values from the configuration, or from the environment if they are not configured.
type configReader struct {
	getenv func(string) string
	diags  *diag.Diagnostics
}

func (r configReader) str(v types.String, name string, envs ...string) string {
	if v.IsUnknown() {
		r.addUnknown(name)
		return ""
	}
	if v.ValueString() != "" {
		return r.notBlank(v.ValueString(), name, name)
	}
	for _, env := range envs {
		if s := r.getenv(env); s != "" {
			return r.notBlank(s, name, env)
		}
	}
	return ""
}

// notBlank rejects white space. The Azure SDK would skip the credential and use the next method.
func (r configReader) notBlank(value, name, source string) string {
	if strings.TrimSpace(value) == "" {
		r.diags.AddAttributeError(path.Root(name), "Invalid provider configuration", source+" contains only white space.")
	}
	return value
}

func (r configReader) boolean(v types.Bool, name, env string, fallback bool) bool {
	if v.IsUnknown() {
		r.addUnknown(name)
		return fallback
	}
	if !v.IsNull() {
		return v.ValueBool()
	}
	s := r.getenv(env)
	if s == "" {
		return fallback
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		r.diags.AddAttributeError(path.Root(name), "Invalid provider configuration", env+" must be a boolean: "+err.Error())
		return fallback
	}
	return b
}

func (r configReader) decode(value, name string) []byte {
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		r.diags.AddAttributeError(path.Root(name), "Invalid provider configuration", name+" must be base64-encoded: "+err.Error())
	}
	return data
}

func (r configReader) addUnknown(name string) {
	r.diags.AddAttributeError(path.Root(name), "Unknown provider configuration",
		"The value of "+name+" must be known when the provider is configured.")
}

// onlyOIDCInEnvironment makes a token enable OIDC, as in the provider block. Otherwise
// it would be ignored and the Azure CLI used. The variables that GitHub sets do
// not count, because the job can need them for another purpose.
func onlyOIDCInEnvironment(getenv func(string) string) bool {
	static := getenv("ENTRA_CLIENT_SECRET") + getenv("ENTRA_CLIENT_CERTIFICATE") + getenv("ENTRA_CLIENT_CERTIFICATE_PATH")
	token := getenv("ENTRA_OIDC_TOKEN") + getenv("ENTRA_OIDC_REQUEST_URL") + getenv("ENTRA_OIDC_REQUEST_TOKEN")
	return static == "" && token != ""
}

func (m providerModel) credentials(getenv func(string) string, diags *diag.Diagnostics) auth.Credentials {
	r := configReader{getenv: getenv, diags: diags}

	// The Azure SDK prefers certificates and secrets. Without this, a variable that
	// is left in the environment would win over the configured credential.
	// An empty string, for example from a variable with an empty default, counts as not configured.
	configured := func(v types.String) bool { return v.IsUnknown() || v.ValueString() != "" }
	oidcDisabled := !m.UseOIDC.IsNull() && !m.UseOIDC.IsUnknown() && !m.UseOIDC.ValueBool()
	oidcConfigured := m.UseOIDC.ValueBool() || (configured(m.OIDCToken) || configured(m.OIDCRequestURL) || configured(m.OIDCRequestToken)) && !oidcDisabled
	explicit := configured(m.ClientSecret) || configured(m.ClientCertificate) || configured(m.ClientCertificatePath) ||
		oidcConfigured
	credential := func(v types.String, name, env string) string {
		if explicit {
			return r.str(v, name)
		}
		return r.str(v, name, env)
	}

	useOIDC := oidcConfigured
	if !explicit || m.UseOIDC.IsUnknown() {
		useOIDC = r.boolean(m.UseOIDC, "use_oidc", "ENTRA_USE_OIDC", onlyOIDCInEnvironment(getenv))
	}
	credentials := auth.Credentials{
		Environment:               *environments.AzurePublic(),
		TenantID:                  r.str(m.TenantID, "tenant_id", "ENTRA_TENANT_ID"),
		ClientID:                  r.str(m.ClientID, "client_id", "ENTRA_CLIENT_ID"),
		ClientSecret:              credential(m.ClientSecret, "client_secret", "ENTRA_CLIENT_SECRET"),
		ClientCertificatePath:     credential(m.ClientCertificatePath, "client_certificate_path", "ENTRA_CLIENT_CERTIFICATE_PATH"),
		ClientCertificatePassword: r.str(m.ClientCertificatePassword, "client_certificate_password", "ENTRA_CLIENT_CERTIFICATE_PASSWORD"),
		OIDCAssertionToken:        r.str(m.OIDCToken, "oidc_token", "ENTRA_OIDC_TOKEN"),
		OIDCTokenRequestURL:       r.str(m.OIDCRequestURL, "oidc_request_url", "ENTRA_OIDC_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_URL"),
		OIDCTokenRequestToken:     r.str(m.OIDCRequestToken, "oidc_request_token", "ENTRA_OIDC_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_TOKEN"),

		EnableAuthenticatingUsingClientCertificate: !useOIDC || configured(m.ClientCertificate) || configured(m.ClientCertificatePath),
		EnableAuthenticatingUsingClientSecret:      !useOIDC || configured(m.ClientSecret),
		EnableAuthenticationUsingOIDC:              useOIDC,
		EnableAuthenticationUsingGitHubOIDC:        useOIDC,
		EnableAuthenticatingUsingAzureCLI:          r.boolean(m.UseCLI, "use_cli", "ENTRA_USE_CLI", true),
	}

	if credentials.EnableAuthenticatingUsingClientCertificate {
		credentials.ClientCertificateData = r.decode(credential(m.ClientCertificate, "client_certificate", "ENTRA_CLIENT_CERTIFICATE"), "client_certificate")
	}

	if !diags.HasError() {
		validateCredentials(credentials, diags)
	}
	return credentials
}

// validateCredentials also rejects incomplete credentials. The Azure SDK skips
// them and would use the Azure CLI, which can be signed in with another identity.
func validateCredentials(credentials auth.Credentials, diags *diag.Diagnostics) {
	secret := credentials.EnableAuthenticatingUsingClientSecret && credentials.ClientSecret != ""
	certificate := credentials.EnableAuthenticatingUsingClientCertificate &&
		(credentials.ClientCertificatePath != "" || len(credentials.ClientCertificateData) > 0)
	oidc := credentials.EnableAuthenticationUsingOIDC && !secret && !certificate

	if credentials.ClientID == "" && (secret || certificate || oidc) {
		diags.AddAttributeError(path.Root("client_id"), "Missing provider configuration",
			"Set client_id or the ENTRA_CLIENT_ID environment variable. It is required for a service principal.")
	}
	if oidc && credentials.OIDCAssertionToken == "" {
		validateOIDCRequest(credentials, diags)
	}

	if credentials.TenantID == "" {
		diags.AddAttributeError(path.Root("tenant_id"), "Missing provider configuration",
			"Set tenant_id or the ENTRA_TENANT_ID environment variable.")
	} else if !validate.IsUUID(strings.ToLower(credentials.TenantID)) {
		diags.AddAttributeError(path.Root("tenant_id"), "Invalid provider configuration",
			"The tenant ID must be a UUID. A domain name is not supported.")
	}
}

func validateOIDCRequest(credentials auth.Credentials, diags *diag.Diagnostics) {
	if credentials.OIDCTokenRequestURL == "" || credentials.OIDCTokenRequestToken == "" {
		diags.AddAttributeError(path.Root("use_oidc"), "Missing provider configuration",
			"OpenID Connect needs oidc_token, or both oidc_request_url and oidc_request_token. In GitHub Actions, they are set if the job has the permission id-token: write.")
		return
	}
	// The request carries a bearer token, for which RFC 6750 requires TLS. The Azure SDK does not check it.
	if u, err := url.Parse(credentials.OIDCTokenRequestURL); err != nil || u.Scheme != "https" || u.Host == "" {
		diags.AddAttributeError(path.Root("oidc_request_url"), "Invalid provider configuration", "The OIDC request URL must be an HTTPS URL.")
	}
}
