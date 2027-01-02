package exchange

import (
	"fmt"
	"net/http"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/endpoint"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
)

type Client struct {
	httpClient                  *http.Client
	CommandClient               *command.Client
	DlpCompliancePolicy         *policyandcompliancedlp.DlpCompliancePolicyManager
	DlpComplianceRule           *policyandcompliancedlp.DlpComplianceRuleManager
	DlpEdmSchema                *policyandcompliancedlp.DlpEdmSchemaManager
	DlpFingerprint              *policyandcompliancedlp.DlpFingerprintManager
	DlpKeywordDictionary        *policyandcompliancedlp.DlpKeywordDictionaryManager
	DlpSensitiveInformationType *policyandcompliancedlp.DlpSensitiveInformationTypeManager
}

// ClientOption allows setting custom parameters during construction.
type ClientOption func(*Client)

type HttpRequestDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// WithHttpClient allows overriding the default http.Client, which is
// automatically created using http.Client. This is useful for tests.
func WithHttpClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func NewComplianceClient(initialDomain string, credentials auth.Credentials, options ...ClientOption) (*Client, error) {
	if credentials.EnableAuthenticatingUsingAzureCLI {
		return nil, fmt.Errorf("authentication using Azure CLI is not supported for compliance client")
	}

	client := &Client{
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(client)
	}

	api := environments.NewApiEndpoint(
		"Security/Compliance",
		"https://ps.compliance.protection.outlook.com",
		nil,
	).WithResourceIdentifier("https://ps.compliance.protection.outlook.com")

	mailboxGuid := "bb558c35-97f1-4cb9-8ff7-d53741dc928c" // This is known as an organization mailbox.
	anchor := fmt.Sprintf("UPN:SystemMailbox{%s}@%s", mailboxGuid, initialDomain)

	endpointManager, err := endpoint.NewComplianceEndpointManager(credentials.TenantID, anchor, api, endpoint.WithHttpClient(client.httpClient))
	if err != nil {
		return nil, fmt.Errorf("endpoint.NewComplianceEndpointManager(): %w", err)
	}

	commandClient, err := command.NewClient(
		anchor,
		credentials,
		api,
		endpointManager,
		command.WithHttpClient(client.httpClient),
	)
	if err != nil {
		return nil, fmt.Errorf("rest.NewClient(): %w", err)
	}

	client.CommandClient = commandClient
	client.DlpCompliancePolicy = policyandcompliancedlp.NewDlpCompliancePolicyManager(commandClient)
	client.DlpComplianceRule = policyandcompliancedlp.NewDlpComplianceRuleManager(commandClient)
	client.DlpEdmSchema = policyandcompliancedlp.NewDlpEdmSchemaManager(commandClient)
	client.DlpFingerprint = policyandcompliancedlp.NewDlpFingerprintManager(commandClient)
	client.DlpKeywordDictionary = policyandcompliancedlp.NewDlpKeywordDictionaryManager(commandClient)
	client.DlpSensitiveInformationType = policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(commandClient)

	return client, nil
}
