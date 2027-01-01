package command

import (
	"context"
	"fmt"
	"net/http"
)

// Result is the output of a cmdlet.
type Result[R any] struct {
	Value    []R
	Warnings []string
}

// Invoke runs a cmdlet. It fails instead of silently returning a partial result
// when the service splits the output into several pages.
func Invoke[P, R any](ctx context.Context, c *Client, cmdletName string, parameters P) (*Result[R], error) {
	var data struct {
		Value    []R      `json:"value"`
		Warnings []string `json:"@adminapi.warnings"`
		NextLink string   `json:"@odata.nextLink"`
	}

	err := c.Request(ctx, http.MethodPost, RequestPayload[P]{
		CmdletInput: RequestPayloadCmdletInput[P]{
			CmdletName: cmdletName,
			Parameters: parameters,
		},
	}, &data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", cmdletName, err)
	}
	// Requests for the second page always failed with status 400 when this was tested.
	if data.NextLink != "" {
		return nil, fmt.Errorf("%s: the result has more than one page, which is not supported", cmdletName)
	}

	return &Result[R]{Value: data.Value, Warnings: data.Warnings}, nil
}
