package exchange_test

import (
	"testing"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
)

func TestNewExchangeOnlineClient(t *testing.T) {
	const tenantID = "00000000-0000-0000-0000-00000000000A"
	client, err := exchange.NewExchangeOnlineClient(auth.Credentials{TenantID: tenantID})
	require.NoError(t, err)
	require.NotNil(t, client.DistributionGroup)
	require.NotNil(t, client.DistributionGroupMember)
	require.NotNil(t, client.UnifiedGroup)

	for _, tenant := range []string{"", "example.onmicrosoft.com", "{00000000-0000-0000-0000-00000000000a}", "0000000000000000000000000000000a"} {
		_, err = exchange.NewExchangeOnlineClient(auth.Credentials{TenantID: tenant})
		require.ErrorContains(t, err, "must be a UUID")
	}
	_, err = exchange.NewExchangeOnlineClient(auth.Credentials{TenantID: tenantID, EnableAuthenticatingUsingManagedIdentity: true})
	require.ErrorContains(t, err, "Managed Identity")
}
