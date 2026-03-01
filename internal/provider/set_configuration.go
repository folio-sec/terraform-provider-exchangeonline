package provider

import (
	"os"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// setProviderConfiguration populates the ExchangeOnlineProviderModel with values from the
// configuration or environment variables.
func setProviderConfiguration(config exchangeOnlineProviderModel) exchangeOnlineProviderModel {
	return exchangeOnlineProviderModel{
		InitialDomain: types.StringValue(getEnvString(config.InitialDomain, "ENTRA_INITIAL_DOMAIN")),
		TenantID:      types.StringValue(getEnvString(config.TenantID, "ENTRA_TENANT_ID")),
		ClientID:      types.StringValue(getEnvString(config.ClientID, "ENTRA_CLIENT_ID")),
		ClientSecret:  types.StringValue(getEnvString(config.ClientSecret, "ENTRA_CLIENT_SECRET")),

		ClientCertificate:         types.StringValue(getEnvString(config.ClientCertificate, "ENTRA_CLIENT_CERTIFICATE")),
		ClientCertificatePassword: types.StringValue(getEnvString(config.ClientCertificatePassword, "ENTRA_CLIENT_CERTIFICATE_PASSWORD")),
		ClientCertificatePath:     types.StringValue(getEnvString(config.ClientCertificatePath, "ENTRA_CLIENT_CERTIFICATE_PATH")),

		UseOIDC:           types.BoolValue(getEnvBool(config.UseOIDC, "ENTRA_USE_OIDC")),
		OIDCToken:         types.StringValue(getEnvString(config.OIDCToken, "ENTRA_OIDC_TOKEN")),
		OIDCTokenFilePath: types.StringValue(getEnvString(config.OIDCTokenFilePath, "ENTRA_OIDC_TOKEN_FILE_PATH")),
		OIDCRequestToken:  types.StringValue(getEnvString(config.OIDCRequestToken, "ENTRA_OIDC_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_TOKEN")),
		OIDCRequestURL:    types.StringValue(getEnvString(config.OIDCRequestURL, "ENTRA_OIDC_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_URL")),

		UseCLI: types.BoolValue(getEnvBool(config.UseCLI, "ENTRA_USE_CLI")),
	}
}

// getEnvString returns the config value if set, otherwise checks the given environment variable
// keys in order and returns the first non-empty value found.
func getEnvString(configValue types.String, envKeys ...string) string {
	if !configValue.IsNull() && !configValue.IsUnknown() {
		return configValue.ValueString()
	}
	for _, key := range envKeys {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return ""
}

// getEnvBool returns the config value if set, otherwise checks the given environment variable
// key and returns true if the value is "true" or "1".
func getEnvBool(configValue types.Bool, envKey string) bool {
	if !configValue.IsNull() && !configValue.IsUnknown() {
		return configValue.ValueBool()
	}
	v := os.Getenv(envKey)
	return v == "true" || v == "1"
}
