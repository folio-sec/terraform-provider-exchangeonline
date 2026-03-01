package users_and_groups_test

import (
	"os"
	"testing"
	"time"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"github.com/hashicorp/go-retryablehttp"
)

var exchangeClient *exchange.ExchangeOnlineClient

func setup(t *testing.T) {
	t.Log("Start setup()")

	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = 2
	retryClient.RetryWaitMin = 5 * time.Second
	retryClient.ErrorHandler = retryablehttp.PassthroughErrorHandler
	azurePublic := environments.AzurePublic()

	credentials := auth.Credentials{
		Environment: *azurePublic,
		TenantID:    os.Getenv("ENTRA_TENANT_ID"),
		ClientID:    os.Getenv("ENTRA_CLIENT_ID"),
	}

	useOIDC := os.Getenv("ENTRA_USE_OIDC") == "true" || os.Getenv("ENTRA_USE_OIDC") == "1"
	if useOIDC {
		credentials.EnableAuthenticationUsingOIDC = true
		credentials.EnableAuthenticationUsingGitHubOIDC = true
		credentials.OIDCTokenRequestToken = envWithFallback("ENTRA_OIDC_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_TOKEN")
		credentials.OIDCTokenRequestURL = envWithFallback("ENTRA_OIDC_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_URL")
	} else {
		credentials.ClientSecret = os.Getenv("ENTRA_CLIENT_SECRET")
		credentials.EnableAuthenticatingUsingClientSecret = true
	}

	var err error
	exchangeClient, err = exchange.NewExchangeOnlineClient(os.Getenv("ENTRA_INITIAL_DOMAIN"), credentials, exchange.WithExchangeOnlineHttpClient(retryClient.StandardClient()))
	if err != nil {
		t.Fatalf("failed to create exchange online client: %v", err)
	}

	t.Log("End setup()")
}

func envWithFallback(keys ...string) string {
	for _, key := range keys {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return ""
}
