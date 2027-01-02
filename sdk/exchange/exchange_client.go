package exchange

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"
	"golang.org/x/oauth2"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/endpoint"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

// A domain name would authenticate as well, but breaks the routing, see anchorMailbox.
var tenantIDPattern = regexp.MustCompile(`^(?i)[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

type ExchangeOnlineClient struct {
	httpClient              *http.Client
	CommandClient           *command.Client
	DistributionGroup       *users_and_groups.DistributionGroupManager
	DistributionGroupMember *users_and_groups.DistributionGroupMemberManager
	UnifiedGroup            *users_and_groups.UnifiedGroupManager
}

// ExchangeOnlineClientOption allows setting custom parameters during construction.
type ExchangeOnlineClientOption func(*ExchangeOnlineClient)

// WithExchangeOnlineHttpClient allows overriding the default http.Client.
func WithExchangeOnlineHttpClient(httpClient *http.Client) ExchangeOnlineClientOption {
	return func(c *ExchangeOnlineClient) {
		c.httpClient = httpClient
	}
}

// anchorMailbox returns the anchor for routing requests. It has to reach the same server every time,
// because other servers do not see a change immediately. This was measured for APP with a tenant ID
// and for UPN with a domain. APP with a domain reaches varying servers, and UPN with a tenant ID
// reaches the wrong region.
func anchorMailbox(tenantID string) string {
	return fmt.Sprintf("APP:SystemMailbox{bb558c35-97f1-4cb9-8ff7-d53741dc928c}@%s", tenantID)
}

// NewExchangeOnlineClient creates a client for the tenant of the credentials.
func NewExchangeOnlineClient(credentials auth.Credentials, options ...ExchangeOnlineClientOption) (*ExchangeOnlineClient, error) {
	if credentials.EnableAuthenticatingUsingManagedIdentity {
		return nil, fmt.Errorf("authentication using Managed Identity is not supported for exchange online client")
	}

	if !tenantIDPattern.MatchString(credentials.TenantID) {
		return nil, fmt.Errorf("the tenant ID must be a UUID, got %q", credentials.TenantID)
	}

	client := &ExchangeOnlineClient{
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(client)
	}

	api := environments.NewApiEndpoint(
		"Exchange Online",
		"https://outlook.office365.com",
		nil,
	).WithResourceIdentifier("https://outlook.office365.com")

	endpointManager, err := endpoint.NewExchangeEndpointManager(api)
	if err != nil {
		return nil, fmt.Errorf("endpoint.NewExchangeEndpointManager(): %w", err)
	}

	commandClient, err := command.NewClient(
		anchorMailbox(credentials.TenantID),
		credentials,
		api,
		endpointManager,
		command.WithHttpClient(client.httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("rest.NewClient(): %w", err)
	}

	client.CommandClient = commandClient
	client.DistributionGroup = users_and_groups.NewDistributionGroupManager(commandClient)
	client.DistributionGroupMember = users_and_groups.NewDistributionGroupMemberManager(commandClient)
	client.UnifiedGroup = users_and_groups.NewUnifiedGroupManager(commandClient)

	return client, nil
}

// TestInvokeCommandURL is the fixed URL used for unit test mock interception.
const TestInvokeCommandURL = "https://outlook.office365.com/adminapi/beta/test-tenant-id/InvokeCommand"

// noopAuthorizer is an auth.Authorizer that returns a static test token.
type noopAuthorizer struct{}

func (a *noopAuthorizer) Token(_ context.Context, _ *http.Request) (*oauth2.Token, error) {
	return &oauth2.Token{AccessToken: "test-token"}, nil
}

func (a *noopAuthorizer) AuxiliaryTokens(_ context.Context, _ *http.Request) ([]*oauth2.Token, error) {
	return nil, nil
}

// NewExchangeOnlineClientForTest creates an ExchangeOnlineClient suitable for unit testing.
// It uses a no-op authorizer and a fixed base URL so that httpmock can intercept requests.
func NewExchangeOnlineClientForTest(httpClient *http.Client) (*ExchangeOnlineClient, error) {
	baseURL, err := url.Parse(TestInvokeCommandURL)
	if err != nil {
		return nil, fmt.Errorf("url.Parse(): %w", err)
	}

	api := environments.NewApiEndpoint(
		"Exchange Online",
		TestInvokeCommandURL,
		nil,
	).WithResourceIdentifier("https://outlook.office365.com")

	endpointManager, err := endpoint.NewExchangeEndpointManager(api)
	if err != nil {
		return nil, fmt.Errorf("endpoint.NewExchangeEndpointManager(): %w", err)
	}

	commandClient, err := command.NewClient(
		"UPN:test@test.onmicrosoft.com",
		auth.Credentials{TenantID: "test-tenant-id"},
		api,
		endpointManager,
		command.WithHttpClient(httpClient),
		command.WithAuthorizer(&noopAuthorizer{}),
		command.WithBaseURL(baseURL),
		command.WithRetryBaseDelay(time.Millisecond),
	)
	if err != nil {
		return nil, fmt.Errorf("command.NewClient(): %w", err)
	}

	return &ExchangeOnlineClient{
		httpClient:              httpClient,
		CommandClient:           commandClient,
		DistributionGroup:       users_and_groups.NewDistributionGroupManager(commandClient),
		DistributionGroupMember: users_and_groups.NewDistributionGroupMemberManager(commandClient),
		UnifiedGroup:            users_and_groups.NewUnifiedGroupManager(commandClient),
	}, nil
}
