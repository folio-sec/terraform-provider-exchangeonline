package endpoint

import (
	"context"
	"fmt"

	"github.com/hashicorp/go-azure-sdk/sdk/environments"
)

type ExchangeEndpointManager struct {
	authApi environments.Api
}

func NewExchangeEndpointManager(authApi environments.Api) (*ExchangeEndpointManager, error) {
	client := ExchangeEndpointManager{
		authApi: authApi,
	}
	return &client, nil
}

func (c *ExchangeEndpointManager) GetApiEndpoint(_ context.Context, _ string) (string, error) {
	endpoint, ok := c.authApi.Endpoint()
	if !ok {
		return "", fmt.Errorf("failed to get exchange endpoint")
	}
	return *endpoint, nil
}
