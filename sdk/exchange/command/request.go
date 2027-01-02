package command

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type RequestOption interface {
	apply(*http.Request, url.Values)
}

type requestOption struct {
	applyFn func(r *http.Request, b url.Values)
}

func newRequestOption(fn func(r *http.Request, b url.Values)) *requestOption {
	return &requestOption{applyFn: fn}
}

func (o *requestOption) apply(r *http.Request, b url.Values) {
	o.applyFn(r, b)
}

func Header(key, value string) RequestOption {
	return newRequestOption(func(r *http.Request, _ url.Values) {
		r.Header.Set(key, value)
	})
}

func (c *Client) NewRequest(
	ctx context.Context,
	method string,
	payload any,
	options ...RequestOption,
) (*http.Request, error) {
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return nil, fmt.Errorf("json.Encoder.Encode(): %w", err)
		}
	}

	endpoint, ok := c.api.Endpoint()
	if !ok {
		return nil, fmt.Errorf("the endpoint must be set")
	}

	request, err := http.NewRequestWithContext(ctx, method, *endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("http.NewRequestWithContext(): %w", err)
	}

	request.Header.Add("Content-Type", "application/json")
	request.Header.Add("X-ResponseFormat", "json")
	request.Header.Set("User-Agent", "terraform-provider-exchangeonline")

	authorizer, err := c.Authorizer(ctx)
	if err != nil {
		return nil, fmt.Errorf("c.Authorizer(): %w", err)
	}
	token, err := authorizer.Token(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("c.authorizer.Token(): %w", err)
	}
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token.AccessToken))
	request.Header.Set("X-AnchorMailbox", c.anchor)

	for _, option := range options {
		option.apply(request, nil)
	}

	// Overwrite the base URL with the one from the endpoint manager
	baseURL, err := c.BaseURL(ctx, token.AccessToken)
	if err != nil {
		return nil, fmt.Errorf("c.BaseURL(): %w", err)
	}
	requestURL := *baseURL
	request.URL = &requestURL
	request.Host = baseURL.Hostname()

	return request, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	response, err := c.httpClient.Do(req)
	if err != nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return nil, fmt.Errorf("http.Client.Do(): %w", err)
		}
	}

	return response, nil
}

// Request sends a command and decodes its response into resp, which can be nil
// to ignore the response. Transient errors are retried; commands that are not idempotent are retried only when throttled.
func (c *Client) Request(ctx context.Context, method string, payload any, resp any, opts ...RequestOption) error {
	idempotent := isIdempotent(payload)

	for attempt := 0; ; attempt++ {
		retryAfter, err := c.requestOnce(ctx, method, payload, resp, opts...)
		if err == nil {
			return nil
		}
		if ctxErr := ctx.Err(); ctxErr != nil && errors.Is(err, ctxErr) {
			return err
		}
		if attempt >= maxRetries || !shouldRetry(err, idempotent) {
			return err
		}
		if sleepErr := sleep(ctx, retryDelay(c.retryBaseDelay, attempt, retryAfter)); sleepErr != nil {
			return fmt.Errorf("%w (last error: %w)", sleepErr, err)
		}
	}
}

func (c *Client) requestOnce(ctx context.Context, method string, payload any, resp any, opts ...RequestOption) (string, error) {
	request, err := c.NewRequest(ctx, method, payload, opts...)
	if err != nil {
		return "", fmt.Errorf("c.NewRequest(): %w", err)
	}

	response, err := c.do(request)
	if err != nil {
		return "", transportError{fmt.Errorf("c.do(): %w", err)}
	}
	defer func() { _ = response.Body.Close() }()

	responseBody, err := io.ReadAll(response.Body)
	if response.StatusCode >= http.StatusBadRequest {
		return response.Header.Get("Retry-After"), newAPIError(response, responseBody)
	}
	if err != nil {
		return "", transportError{fmt.Errorf("io.ReadAll(): %w", err)}
	}

	if resp != nil && len(responseBody) > 0 && string(responseBody) != "{}" {
		if err := json.Unmarshal(responseBody, resp); err != nil {
			return "", fmt.Errorf("json.Unmarshal(): %w, body: %s", err, string(responseBody))
		}
	}

	return "", nil
}
