package command

// Copyright (c) DFDS
// https://github.com/dfds/aad-aws-sync/blob/main/LICENSE

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/hashicorp/go-azure-sdk/sdk/auth"
	"github.com/hashicorp/go-azure-sdk/sdk/environments"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/endpoint"
)

type Client struct {
	authorizer      auth.Authorizer
	httpClient      *http.Client
	endpointManager endpoint.EndpointManager
	anchor          string
	credentials     auth.Credentials
	api             environments.Api
	baseURL         *url.URL
	mutex           sync.Mutex
	retryBaseDelay  time.Duration
}

func NewClient(anchor string, credentials auth.Credentials, api environments.Api, endpointManager endpoint.EndpointManager, options ...ClientOption) (*Client, error) {
	client := &Client{
		httpClient:      http.DefaultClient,
		anchor:          anchor,
		endpointManager: endpointManager,
		credentials:     credentials,
		api:             api,
		retryBaseDelay:  defaultRetryBaseDelay,
	}

	for _, option := range options {
		option(client)
	}

	return client, nil
}

func (c *Client) Authorizer(ctx context.Context) (auth.Authorizer, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.authorizer != nil {
		return c.authorizer, nil
	}

	authorizer, err := auth.NewAuthorizerFromCredentials(ctx, c.credentials, c.api)
	if err != nil {
		return nil, fmt.Errorf("auth.NewAuthorizerFromCredentials(): %w", err)
	}
	c.authorizer = authorizer

	return c.authorizer, nil
}

func (c *Client) BaseURL(ctx context.Context, token string) (*url.URL, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.baseURL != nil {
		return c.baseURL, nil
	}

	endpoint, err := c.endpointManager.GetApiEndpoint(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("c.endpointManager.GetApiEndpoint(): %w", err)
	}

	u, err := url.Parse(fmt.Sprintf("%s/adminapi/beta/%s/InvokeCommand", endpoint, c.credentials.TenantID))
	if err != nil {
		return nil, fmt.Errorf("url.Parse(): %w", err)
	}
	c.baseURL = u

	return u, nil
}
