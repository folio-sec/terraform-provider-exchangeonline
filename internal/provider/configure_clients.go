package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/provider/shared"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Configure sets up the Exchange Online provider with the given configuration.
// It processes the provider schema, retrieves values from the configuration or
// environment variables, sets up authentication, and initializes the Exchange Online client.
func (p *ExchangeOnlineProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Exchange Online Provider")

	if p.unitTestMode {
		p.configureForUnitTest(ctx, resp)
		return
	}

	var config exchangeOnlineProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	data := setProviderConfiguration(config)

	validateProviderConfiguration(data, resp)
	if resp.Diagnostics.HasError() {
		return
	}

	ctx = tflog.SetField(ctx, "initial_domain", data.InitialDomain.ValueString())
	ctx = tflog.SetField(ctx, "tenant_id", data.TenantID.ValueString())
	ctx = tflog.SetField(ctx, "client_id", data.ClientID.ValueString())
	ctx = tflog.SetField(ctx, "client_secret", data.ClientSecret.ValueString())
	ctx = tflog.MaskFieldValuesWithFieldKeys(ctx, "client_secret")

	tflog.Debug(ctx, "Creating Exchange Online client")

	retryClient := retryablehttp.NewClient()
	httpClient := retryClient.StandardClient()

	azurePublic := environments.AzurePublic()

	enableOIDC := data.UseOIDC.ValueBool()
	enableCLI := data.UseCLI.ValueBool()

	oidcToken, err := getOIDCToken(data)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to read OIDC token",
			fmt.Sprintf("An error occurred when reading the OIDC token: %s", err.Error()),
		)
		return
	}

	certData, err := getClientCertificateData(data)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to decode client certificate",
			fmt.Sprintf("An error occurred when decoding the client certificate: %s", err.Error()),
		)
		return
	}

	hasClientSecret := data.ClientSecret.ValueString() != ""
	hasClientCertificate := len(certData) > 0 || data.ClientCertificatePath.ValueString() != ""

	credentials := auth.Credentials{
		Environment: *azurePublic,
		TenantID:    data.TenantID.ValueString(),
		ClientID:    data.ClientID.ValueString(),

		ClientSecret:                          data.ClientSecret.ValueString(),
		EnableAuthenticatingUsingClientSecret: hasClientSecret,

		ClientCertificateData:                      certData,
		ClientCertificatePassword:                  data.ClientCertificatePassword.ValueString(),
		ClientCertificatePath:                      data.ClientCertificatePath.ValueString(),
		EnableAuthenticatingUsingClientCertificate: hasClientCertificate,

		OIDCAssertionToken:                  oidcToken,
		OIDCTokenRequestURL:                 data.OIDCRequestURL.ValueString(),
		OIDCTokenRequestToken:               data.OIDCRequestToken.ValueString(),
		EnableAuthenticationUsingOIDC:       enableOIDC,
		EnableAuthenticationUsingGitHubOIDC: enableOIDC,

		EnableAuthenticatingUsingAzureCLI: enableCLI,
	}

	exchangeOnlineClient, err := exchange.NewExchangeOnlineClient(
		data.InitialDomain.ValueString(),
		credentials,
		exchange.WithExchangeOnlineHttpClient(httpClient),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create Exchange Online client",
			fmt.Sprintf("An unexpected error occurred when creating the Exchange Online client. Error: %s", err.Error()),
		)
		return
	}

	providerData := &shared.ProviderData{
		ExchangeOnlineClient: exchangeOnlineClient,
	}

	resp.DataSourceData = providerData
	resp.ResourceData = providerData

	tflog.Info(ctx, "Exchange Online Provider configured successfully")
}

// getOIDCToken resolves the OIDC assertion token from the provider configuration.
// It returns the token from oidc_token if set, otherwise reads from the file
// specified by oidc_token_file_path. Returns empty string if neither is set.
func getOIDCToken(data exchangeOnlineProviderModel) (string, error) {
	if token := data.OIDCToken.ValueString(); token != "" {
		return token, nil
	}

	if filePath := data.OIDCTokenFilePath.ValueString(); filePath != "" {
		tokenBytes, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("reading OIDC token file %q: %w", filePath, err)
		}
		return strings.TrimSpace(string(tokenBytes)), nil
	}

	return "", nil
}

// getClientCertificateData decodes the base64-encoded client certificate from
// the provider configuration. Returns nil if client_certificate is not set.
func getClientCertificateData(data exchangeOnlineProviderModel) ([]byte, error) {
	encodedCert := data.ClientCertificate.ValueString()
	if encodedCert == "" {
		return nil, nil
	}

	certData, err := base64.StdEncoding.DecodeString(encodedCert)
	if err != nil {
		return nil, fmt.Errorf("decoding base64 client certificate: %w", err)
	}
	return certData, nil
}

// configureForUnitTest sets up the provider with a mock client that uses
// http.DefaultClient (interceptable by httpmock) and a no-op authorizer.
func (p *ExchangeOnlineProvider) configureForUnitTest(ctx context.Context, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Exchange Online Provider in unit test mode")

	exchangeOnlineClient, err := exchange.NewExchangeOnlineClientForTest(http.DefaultClient)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create Exchange Online test client",
			fmt.Sprintf("Error: %s", err.Error()),
		)
		return
	}

	providerData := &shared.ProviderData{
		ExchangeOnlineClient: exchangeOnlineClient,
	}

	resp.DataSourceData = providerData
	resp.ResourceData = providerData

	tflog.Info(ctx, "Exchange Online Provider configured in unit test mode")
}

// validateProviderConfiguration validates that all required provider configuration values are set.
func validateProviderConfiguration(data exchangeOnlineProviderModel, resp *provider.ConfigureResponse) {
	enableCLI := data.UseCLI.ValueBool()

	if data.InitialDomain.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("initial_domain"),
			"Missing Initial Domain",
			"The provider cannot create the Exchange Online client as there is a missing or empty value for the initial domain. "+
				"Please set the value in provider configuration or the ENTRA_INITIAL_DOMAIN environment variable.",
		)
	}

	// When using Azure CLI, tenant_id and client_id are resolved from the CLI session.
	if !enableCLI {
		if data.TenantID.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("tenant_id"),
				"Missing Tenant ID",
				"The provider cannot create the Exchange Online client as there is a missing or empty value for the tenant ID. "+
					"Please set the value in provider configuration or the ENTRA_TENANT_ID environment variable.",
			)
		}

		if data.ClientID.ValueString() == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("client_id"),
				"Missing Client ID",
				"The provider cannot create the Exchange Online client as there is a missing or empty value for the client ID. "+
					"Please set the value in provider configuration or the ENTRA_CLIENT_ID environment variable.",
			)
		}
	}

	enableOIDC := data.UseOIDC.ValueBool()
	hasClientSecret := data.ClientSecret.ValueString() != ""
	hasClientCertificate := data.ClientCertificate.ValueString() != "" || data.ClientCertificatePath.ValueString() != ""

	if !enableOIDC && !enableCLI && !hasClientSecret && !hasClientCertificate {
		resp.Diagnostics.AddError(
			"Missing Authentication Configuration",
			"The provider requires at least one authentication method to be configured. "+
				"Please configure one of the following:\n"+
				"  - Client secret: set client_secret or the ENTRA_CLIENT_SECRET environment variable\n"+
				"  - Client certificate: set client_certificate or client_certificate_path\n"+
				"  - OIDC: set use_oidc = true or the ENTRA_USE_OIDC environment variable\n"+
				"  - Azure CLI: set use_cli = true or the ENTRA_USE_CLI environment variable",
		)
	}
}
