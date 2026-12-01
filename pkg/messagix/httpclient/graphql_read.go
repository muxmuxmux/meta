package httpclient

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"go.mau.fi/mautrix-meta/pkg/messagix/types"
)

var ErrGraphQLReadBodyTooLarge = errors.New("GraphQL read body too large")

// makeBoundedGraphQLRead performs one read operation without redirect, retries,
// proxy rotation, response logging or cookie updates.
func (c *HTTPClient) makeBoundedGraphQLRead(ctx context.Context, endpoint string, headers http.Header, payload []byte) (*http.Response, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, nil, errors.New("invalid GraphQL read request")
	}
	req.Header = headers
	req.Header.Set("content-type", string(types.FORM))
	client := *c.HTTP
	client.Jar = nil
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, errors.New("GraphQL read transport failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return resp, nil, nil
	}
	const limit = 4 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if len(body) > limit {
		return resp, nil, ErrGraphQLReadBodyTooLarge
	}
	if err != nil {
		return resp, nil, errors.New("GraphQL read response unavailable")
	}
	return resp, bytes.TrimPrefix(body, AntiJSPrefix), nil
}
