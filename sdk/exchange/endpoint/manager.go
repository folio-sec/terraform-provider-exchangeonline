package endpoint

import "context"

type EndpointManager interface {
	GetApiEndpoint(ctx context.Context, token string) (string, error)
}
