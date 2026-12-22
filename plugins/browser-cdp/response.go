package browser

// The main document response, and the body of any request the network saw.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"strings"
)

func (t *CDPTab) DocumentResponse(ctx context.Context) (contracts.ResponseInfo, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.lastResponse == nil {
		return contracts.ResponseInfo{}, false
	}
	info := *t.lastResponse
	if info.Headers != nil {
		headers := make(map[string]string, len(info.Headers))
		for k, v := range info.Headers {
			headers[k] = v
		}
		info.Headers = headers
	}
	return info, true
}

// ResponseBody fetches a response body by its request id.

func (t *CDPTab) ResponseBody(ctx context.Context, requestID string) ([]byte, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, fmt.Errorf("no request id: the response is not known")
	}
	raw, err := t.CallCDP(ctx, "Network.getResponseBody", map[string]any{"requestId": requestID})
	if err != nil {
		return nil, fmt.Errorf("response body: %w", err)
	}
	var out struct {
		Body          string `json:"body"`
		Base64Encoded bool   `json:"base64Encoded"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("response body: %w", err)
	}
	if out.Base64Encoded {
		body, err := base64.StdEncoding.DecodeString(out.Body)
		if err != nil {
			return nil, fmt.Errorf("response body: decode: %w", err)
		}
		return body, nil
	}
	return []byte(out.Body), nil
}

// ClearCookies removes every cookie the browser holds.
//
// It runs against a page session rather than the browser target: Network is a
// per-target domain, and asking the browser itself for it fails with
// "Network.clearBrowserCookies wasn't found".
