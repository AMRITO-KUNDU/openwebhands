package openwebhands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Response is the main-document network response of a navigation.
//
// Client returns nil when a navigation produced no main-document response, and
// so does this. Unlike the first version of this file, the body and the headers
// are real: the driver keeps the response the page received, so Body() asks
// Chrome for exactly the bytes that arrived, not for the rendered DOM.
type Response struct {
	info contracts.ResponseInfo
	tab  contracts.Tab
}

// newResponse wraps a captured response, or returns nil when there is none.
func newResponse(tab contracts.Tab, info contracts.ResponseInfo, ok bool) *Response {
	if !ok || info.Status <= 0 {
		return nil
	}
	return &Response{info: info, tab: tab}
}

// URL is the final response URL.
func (r *Response) URL() string { return r.info.URL }

// Status is the HTTP status code.
func (r *Response) Status() int { return r.info.Status }

// StatusText is the HTTP status text, filled in when the server sent none.
func (r *Response) StatusText() string {
	if r.info.StatusText != "" {
		return r.info.StatusText
	}
	return http.StatusText(r.info.Status)
}

// OK reports whether the status is in the 2xx range.
func (r *Response) OK() bool { return r.info.Status >= 200 && r.info.Status <= 299 }

// FromServiceWorker reports whether a service worker produced the response.
func (r *Response) FromServiceWorker() bool { return r.info.FromServiceWorker }

// MimeType is the response content type.
func (r *Response) MimeType() string { return r.info.MimeType }

// Headers is a copy of the response headers.
func (r *Response) Headers() map[string]string { return copyHeaders(r.info.Headers) }

// AllHeaders is Headers, named the way Client names it.
func (r *Response) AllHeaders(ctx context.Context) (map[string]string, error) {
	return copyHeaders(r.info.Headers), nil
}

// Body fetches the response body from the browser.
//
// It is only available while the page that made the request is still open: the
// body lives in Chrome's network cache, not in this process.
func (r *Response) Body(ctx context.Context) ([]byte, error) {
	if r.tab == nil {
		return nil, errors.New("response body: this response is not attached to a page")
	}
	// A response event arrives before the body has finished streaming, so reading
	// it immediately gives an empty string that looks like an empty page.
	if waiter, ok := r.tab.(contracts.ResponseWaiter); ok {
		_ = waiter.WaitResponseDone(ctx, r.info.RequestID, 5*time.Second)
	}
	body, err := r.tab.ResponseBody(ctx, r.info.RequestID)
	if err != nil {
		return nil, fmt.Errorf("response body: %w", err)
	}
	return body, nil
}

// Text is the body as UTF-8 text.
func (r *Response) Text(ctx context.Context) (string, error) {
	body, err := r.Body(ctx)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// JSON decodes the body into destination.
func (r *Response) JSON(ctx context.Context, destination any) error {
	body, err := r.Body(ctx)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, destination); err != nil {
		return fmt.Errorf("decode response body as JSON: %w", err)
	}
	return nil
}

// Finished reports whether the response finished loading. The navigation this
// wraps has already finished, so it is always nil.
func (r *Response) Finished(ctx context.Context) error { return nil }

func copyHeaders(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
