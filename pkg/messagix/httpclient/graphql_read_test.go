package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestBoundedGraphQLReadDoesNotFollowRedirect(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Redirect(w, r, "/checkpoint", http.StatusFound)
	}))
	defer server.Close()
	client := HTTPClient{HTTP: server.Client()}
	response, body, err := client.makeBoundedGraphQLRequest(context.Background(), server.URL, make(http.Header), []byte("fixture"))
	if err != nil || response == nil || response.StatusCode != http.StatusFound || len(body) != 0 || requests.Load() != 1 {
		t.Fatalf("bounded read did not stop at redirect: status=%v, error=%v, requests=%d", response != nil, err, requests.Load())
	}
}
