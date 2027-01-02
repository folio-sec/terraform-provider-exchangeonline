package provider

import (
	"encoding/base64"
	"fmt"
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

const testTenantID = "00000000-0000-0000-0000-00000000000a"

// complete adds what the credentials of a service principal need in addition.
func complete(env map[string]string) func(string) string {
	return func(key string) string {
		if value, ok := env[key]; ok {
			return value
		}
		return map[string]string{
			"ENTRA_CLIENT_ID":                "client",
			"ACTIONS_ID_TOKEN_REQUEST_URL":   "https://example.com/default",
			"ACTIONS_ID_TOKEN_REQUEST_TOKEN": "request-token",
		}[key]
	}
}

func TestProviderCredentials(t *testing.T) {
	str := types.StringValue
	tests := map[string]struct {
		env    map[string]string
		config providerModel
		check  func(t *testing.T, secret, certificatePath string, certificate []byte, oidc, cli bool)
		err    string
	}{
		"environment": {
			env: map[string]string{"ENTRA_TENANT_ID": testTenantID, "ENTRA_CLIENT_SECRET": "env"},
			check: func(t *testing.T, secret, _ string, _ []byte, oidc, cli bool) {
				require.Equal(t, "env", secret)
				require.False(t, oidc)
				require.True(t, cli)
			},
		},
		"configured secret ignores the certificate of the environment": {
			env:    map[string]string{"ENTRA_CLIENT_CERTIFICATE": "Zm9v", "ENTRA_CLIENT_CERTIFICATE_PATH": "/env", "ENTRA_USE_OIDC": "true"},
			config: providerModel{TenantID: str(testTenantID), ClientSecret: str("config")},
			check: func(t *testing.T, secret, path string, certificate []byte, oidc, _ bool) {
				require.Equal(t, "config", secret)
				require.Empty(t, path)
				require.Empty(t, certificate)
				require.False(t, oidc)
			},
		},
		"configured OIDC ignores the secret of the environment": {
			env:    map[string]string{"ENTRA_CLIENT_SECRET": "env"},
			config: providerModel{TenantID: str(testTenantID), UseOIDC: types.BoolValue(true)},
			check: func(t *testing.T, secret, _ string, _ []byte, oidc, _ bool) {
				require.Empty(t, secret)
				require.True(t, oidc)
			},
		},
		"configured certificate": {
			config: providerModel{TenantID: str(testTenantID), ClientCertificate: str("Zm9v"), UseCLI: types.BoolValue(false)},
			check: func(t *testing.T, _, _ string, certificate []byte, _, cli bool) {
				require.Equal(t, "foo", string(certificate))
				require.False(t, cli)
			},
		},
		"domain as tenant":    {config: providerModel{TenantID: str("example.onmicrosoft.com")}, err: "must be a UUID"},
		"missing tenant":      {err: "Set tenant_id"},
		"invalid certificate": {config: providerModel{TenantID: str(testTenantID), ClientCertificate: str("?")}, err: "base64"},
		"invalid boolean":     {env: map[string]string{"ENTRA_USE_CLI": "maybe"}, config: providerModel{TenantID: str(testTenantID)}, err: "must be a boolean"},
		"unknown tenant":      {config: providerModel{TenantID: types.StringUnknown()}, err: "must be known"},
		"unknown secret":      {config: providerModel{TenantID: str(testTenantID), ClientSecret: types.StringUnknown()}, err: "must be known"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			c := tt.config.credentials(complete(tt.env), &diags)
			if tt.err != "" {
				require.True(t, diags.HasError())
				require.Contains(t, diags.Errors()[0].Detail(), tt.err)
				return
			}
			require.False(t, diags.HasError(), diags)
			require.Equal(t, testTenantID, c.TenantID)
			tt.check(t, c.ClientSecret, c.ClientCertificatePath, c.ClientCertificateData, c.EnableAuthenticationUsingOIDC, c.EnableAuthenticatingUsingAzureCLI)
		})
	}
}

// The Azure SDK prefers certificates and secrets, so they have to be disabled for OIDC.
func TestProviderCredentials_oidcInEnvironment(t *testing.T) {
	env := map[string]string{"ENTRA_TENANT_ID": testTenantID, "ENTRA_CLIENT_SECRET": "s", "ENTRA_USE_OIDC": "true", "ACTIONS_ID_TOKEN_REQUEST_URL": "https://example.com/token?a=b"}
	var diags diag.Diagnostics
	c := providerModel{}.credentials(complete(env), &diags)
	require.False(t, diags.HasError())
	require.True(t, c.EnableAuthenticationUsingOIDC)
	require.False(t, c.EnableAuthenticatingUsingClientSecret)
	require.False(t, c.EnableAuthenticatingUsingClientCertificate)
	require.Equal(t, "https://example.com/token?a=b", c.OIDCTokenRequestURL)

	// A certificate that is not used must not cause an error.
	env["ENTRA_CLIENT_CERTIFICATE"] = "?"
	providerModel{}.credentials(complete(env), &diags)
	require.False(t, diags.HasError(), diags)

	c = providerModel{ClientSecret: types.StringValue("s")}.credentials(complete(env), &diags)
	require.True(t, c.EnableAuthenticatingUsingClientSecret)
	require.False(t, c.EnableAuthenticationUsingOIDC)
}

func TestProviderCredentials_oidcRequestURL(t *testing.T) {
	str, useOIDC := types.StringValue, types.BoolValue(true)
	const insecure = "http://example.com/token"
	for name, tt := range map[string]struct {
		env    string
		config providerModel
		valid  bool
	}{
		"HTTPS":                        {"", providerModel{UseOIDC: useOIDC, OIDCRequestURL: str("HTTPS://example.com/token")}, true},
		"HTTP":                         {"", providerModel{UseOIDC: useOIDC, OIDCRequestURL: str(insecure)}, false},
		"HTTP in the environment":      {insecure, providerModel{UseOIDC: useOIDC}, false},
		"no scheme":                    {"", providerModel{UseOIDC: useOIDC, OIDCRequestURL: str("example.com/token")}, false},
		"no host":                      {"", providerModel{UseOIDC: useOIDC, OIDCRequestURL: str("https:///token")}, false},
		"not a URL":                    {"", providerModel{UseOIDC: useOIDC, OIDCRequestURL: str("https://%")}, false},
		"not used because of a token":  {insecure, providerModel{OIDCToken: str("t")}, true},
		"not used because of a secret": {insecure, providerModel{ClientSecret: str("s")}, true},
	} {
		t.Run(name, func(t *testing.T) {
			tt.config.TenantID = str(testTenantID)
			var diags diag.Diagnostics
			tt.config.credentials(complete(map[string]string{"ACTIONS_ID_TOKEN_REQUEST_URL": tt.env}), &diags)
			if tt.valid {
				require.False(t, diags.HasError(), diags)
				return
			}
			require.Len(t, diags.Errors(), 1)
			require.Contains(t, diags.Errors()[0].Detail(), "must be an HTTPS URL")
		})
	}
}

func TestProviderCredentials_methods(t *testing.T) {
	str := types.StringValue
	allEnv := map[string]string{
		"ENTRA_TENANT_ID": testTenantID, "ENTRA_CLIENT_ID": "env-client", "ENTRA_CLIENT_SECRET": "env-secret",
		"ENTRA_CLIENT_CERTIFICATE_PATH": "env-path", "ENTRA_CLIENT_CERTIFICATE_PASSWORD": "env-password",
	}
	type result struct {
		secret, path, password, token string
		useSecret, useCert, useOIDC   bool
	}
	for name, tt := range map[string]struct {
		config providerModel
		want   result
	}{
		"environment":                         {providerModel{}, result{"env-secret", "env-path", "env-password", "", true, true, false}},
		"empty strings are not configured":    {providerModel{ClientSecret: str(""), ClientCertificate: str(""), ClientCertificatePath: str(""), OIDCToken: str("")}, result{"env-secret", "env-path", "env-password", "", true, true, false}},
		"token enables OIDC":                  {providerModel{OIDCToken: str("t")}, result{"", "", "env-password", "t", false, false, true}},
		"token with OIDC disabled is ignored": {providerModel{OIDCToken: str("t"), UseOIDC: types.BoolValue(false)}, result{"env-secret", "env-path", "env-password", "t", true, true, false}},
		"certificate path":                    {providerModel{ClientCertificatePath: str("p"), ClientCertificatePassword: str("w")}, result{"", "p", "w", "", true, true, false}},
		"OIDC and certificate":                {providerModel{ClientCertificatePath: str("p"), UseOIDC: types.BoolValue(true)}, result{"", "p", "env-password", "", false, true, true}},
	} {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			c := tt.config.credentials(complete(allEnv), &diags)
			require.False(t, diags.HasError(), diags)
			require.Equal(t, "env-client", c.ClientID)
			require.Equal(t, tt.want, result{
				c.ClientSecret, c.ClientCertificatePath, c.ClientCertificatePassword, c.OIDCAssertionToken,
				c.EnableAuthenticatingUsingClientSecret, c.EnableAuthenticatingUsingClientCertificate, c.EnableAuthenticationUsingOIDC,
			})
			require.Equal(t, tt.want.useOIDC, c.EnableAuthenticationUsingGitHubOIDC)
		})
	}

	var diags diag.Diagnostics
	providerModel{UseOIDC: types.BoolUnknown()}.credentials(complete(allEnv), &diags)
	require.True(t, diags.HasError())
}

// The Azure SDK would skip these credentials and use the Azure CLI.
func TestProviderCredentials_incomplete(t *testing.T) {
	str, useOIDC := types.StringValue, types.BoolValue(true)
	id, url, token := str("client"), str("https://example.com"), str("token")
	for name, tt := range map[string]struct {
		config providerModel
		err    string
	}{
		"CLI":                            {providerModel{}, ""},
		"secret without client":          {providerModel{ClientSecret: str("s")}, "Set client_id"},
		"certificate without client":     {providerModel{ClientCertificate: str("Zm9v")}, "Set client_id"},
		"path without client":            {providerModel{ClientCertificatePath: str("p")}, "Set client_id"},
		"token without client":           {providerModel{OIDCToken: token}, "Set client_id"},
		"OIDC without request":           {providerModel{ClientID: id, UseOIDC: useOIDC}, "id-token: write"},
		"OIDC without request token":     {providerModel{ClientID: id, UseOIDC: useOIDC, OIDCRequestURL: url}, "id-token: write"},
		"OIDC without request URL":       {providerModel{ClientID: id, UseOIDC: useOIDC, OIDCRequestToken: token}, "id-token: write"},
		"OIDC":                           {providerModel{ClientID: id, UseOIDC: useOIDC, OIDCRequestURL: url, OIDCRequestToken: token}, ""},
		"OIDC is not used with a secret": {providerModel{ClientID: id, UseOIDC: useOIDC, ClientSecret: str("s")}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			tt.config.TenantID = str(testTenantID)
			var diags diag.Diagnostics
			tt.config.credentials(func(string) string { return "" }, &diags)
			if tt.err == "" {
				require.False(t, diags.HasError(), diags)
				return
			}
			require.Len(t, diags.Errors(), 1)
			require.Contains(t, diags.Errors()[0].Detail(), tt.err)
		})
	}
}

func TestProviderCredentials_tokenEnablesOIDC(t *testing.T) {
	str := types.StringValue
	for name, tt := range map[string]struct {
		env    map[string]string
		config providerModel
		want   bool
	}{
		"token":                      {map[string]string{"ENTRA_OIDC_TOKEN": "t"}, providerModel{}, true},
		"request":                    {map[string]string{"ENTRA_OIDC_REQUEST_URL": "https://example.com", "ENTRA_OIDC_REQUEST_TOKEN": "t"}, providerModel{}, true},
		"configured request":         {nil, providerModel{OIDCRequestURL: str("https://example.com"), OIDCRequestToken: str("t")}, true},
		"disabled":                   {map[string]string{"ENTRA_OIDC_TOKEN": "t", "ENTRA_USE_OIDC": "false"}, providerModel{}, false},
		"disabled in the block":      {map[string]string{"ENTRA_OIDC_TOKEN": "t"}, providerModel{UseOIDC: types.BoolValue(false)}, false},
		"secret":                     {map[string]string{"ENTRA_OIDC_TOKEN": "t", "ENTRA_CLIENT_SECRET": "s"}, providerModel{}, false},
		"only variables from GitHub": {nil, providerModel{}, false},
	} {
		t.Run(name, func(t *testing.T) {
			tt.config.TenantID = str(testTenantID)
			var diags diag.Diagnostics
			c := tt.config.credentials(complete(tt.env), &diags)
			require.False(t, diags.HasError(), diags)
			require.Equal(t, tt.want, c.EnableAuthenticationUsingOIDC)
		})
	}
}

func TestProviderCredentials_blank(t *testing.T) {
	str := types.StringValue
	for name, tt := range map[string]struct {
		env    map[string]string
		config providerModel
		source string
	}{
		"secret":      {nil, providerModel{ClientSecret: str(" \n")}, "client_secret"},
		"client":      {nil, providerModel{ClientID: str(" "), ClientSecret: str("s")}, "client_id"},
		"certificate": {nil, providerModel{ClientCertificate: str("\n")}, "client_certificate"},
		"environment": {map[string]string{"ENTRA_CLIENT_SECRET": "\n"}, providerModel{}, "ENTRA_CLIENT_SECRET"},
	} {
		t.Run(name, func(t *testing.T) {
			tt.config.TenantID = str(testTenantID)
			var diags diag.Diagnostics
			tt.config.credentials(complete(tt.env), &diags)
			require.Len(t, diags.Errors(), 1)
			require.Equal(t, tt.source+" contains only white space.", diags.Errors()[0].Detail())
		})
	}
}

// The names are part of the documentation, and a wrong one would only be noticed by users.
func TestProviderCredentials_environmentNames(t *testing.T) {
	for name, field := range map[string]func(auth.Credentials) any{
		"ENTRA_TENANT_ID":                   func(c auth.Credentials) any { return c.TenantID },
		"ENTRA_CLIENT_ID":                   func(c auth.Credentials) any { return c.ClientID },
		"ENTRA_CLIENT_SECRET":               func(c auth.Credentials) any { return c.ClientSecret },
		"ENTRA_CLIENT_CERTIFICATE":          func(c auth.Credentials) any { return base64.StdEncoding.EncodeToString(c.ClientCertificateData) },
		"ENTRA_CLIENT_CERTIFICATE_PATH":     func(c auth.Credentials) any { return c.ClientCertificatePath },
		"ENTRA_CLIENT_CERTIFICATE_PASSWORD": func(c auth.Credentials) any { return c.ClientCertificatePassword },
		"ENTRA_OIDC_TOKEN":                  func(c auth.Credentials) any { return c.OIDCAssertionToken },
		"ENTRA_OIDC_REQUEST_URL":            func(c auth.Credentials) any { return c.OIDCTokenRequestURL },
		"ACTIONS_ID_TOKEN_REQUEST_URL":      func(c auth.Credentials) any { return c.OIDCTokenRequestURL },
		"ENTRA_OIDC_REQUEST_TOKEN":          func(c auth.Credentials) any { return c.OIDCTokenRequestToken },
		"ACTIONS_ID_TOKEN_REQUEST_TOKEN":    func(c auth.Credentials) any { return c.OIDCTokenRequestToken },
		"ENTRA_USE_OIDC":                    func(c auth.Credentials) any { return fmt.Sprint(c.EnableAuthenticationUsingGitHubOIDC) },
	} {
		t.Run(name, func(t *testing.T) {
			value := map[string]string{"ENTRA_USE_OIDC": "true"}[name]
			if value == "" {
				value = "Zm9v"
			}
			var diags diag.Diagnostics
			c := providerModel{}.credentials(func(key string) string { return map[string]string{name: value}[key] }, &diags)
			require.Equal(t, value, field(c))
		})
	}

	var diags diag.Diagnostics
	c := providerModel{}.credentials(func(key string) string { return map[string]string{"ENTRA_USE_CLI": "false"}[key] }, &diags)
	require.False(t, c.EnableAuthenticatingUsingAzureCLI)
}
