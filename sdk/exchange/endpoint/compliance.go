package endpoint

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/hashicorp/go-azure-sdk/sdk/environments"
)

type ComplianceEndpointManager struct {
	anchor     string
	tenantID   string
	authApi    environments.Api
	httpClient *http.Client
	endpoint   string
	mutex      sync.Mutex
}

func NewComplianceEndpointManager(tenantID string, anchor string, authApi environments.Api, options ...ComplianceEndpointManagerOption) (*ComplianceEndpointManager, error) {
	client := ComplianceEndpointManager{
		tenantID:   tenantID,
		anchor:     anchor,
		authApi:    authApi,
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(&client)
	}

	return &client, nil
}

func (c *ComplianceEndpointManager) GetApiEndpoint(ctx context.Context, token string) (string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.endpoint != "" {
		return c.endpoint, nil
	}

	authEndpoint, _ := c.authApi.Endpoint()
	baseURL, err := url.Parse(*authEndpoint)
	if err != nil {
		return "", fmt.Errorf("url.Parse(): %w", err)
	}

	endpoint, err := url.JoinPath(baseURL.String(), "adminapi/v1.0", url.PathEscape(c.tenantID))
	if err != nil {
		return "", fmt.Errorf("url.JoinPath(): %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Add("X-AnchorMailbox", c.anchor)

	response, err := c.doWithoutRedirect(req)
	if err != nil {
		return "", fmt.Errorf("failed to look up the compliance endpoint: %w", err)
	}
	defer func() { _ = response.Body.Close() }()

	location, err := url.Parse(response.Header.Get("Location"))
	// The token is sent to the result, so a redirect to another service, such as a sign-in page, must not be used.
	if err != nil || response.StatusCode < 300 || response.StatusCode > 399 || !strings.HasSuffix(location.Hostname(), "."+baseURL.Hostname()) {
		responseBody, _ := io.ReadAll(response.Body)
		return "", fmt.Errorf("invalid location header %q, status code: %d, body: %s", response.Header.Get("Location"), response.StatusCode, responseBody)
	}

	parts := strings.Split(location.Hostname(), ".")
	c.endpoint = fmt.Sprintf("https://%s.%s", parts[0], baseURL.Hostname())

	return c.endpoint, nil
}

// doWithoutRedirect uses a copy of the client, because the original can be in use by other requests.
func (c *ComplianceEndpointManager) doWithoutRedirect(req *http.Request) (*http.Response, error) {
	client := *c.httpClient
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http.Client.Do(): %w", err)
	}
	return response, nil
}
