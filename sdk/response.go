package stagehand

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// Response is the main-document network response of a navigation.
//
// Stagehand returns nil when the navigation produced no main-document response,
// and so does this. What differs is what can be filled in afterwards: this build
// reads the status from the navigation timing entry the page itself reports, so
// URL, Status and StatusText are real. Headers and body are not captured — there
// is no network interceptor in this build — and asking for them returns an error
// rather than an empty string that looks like an empty body.
type Response struct {
	url        string
	status     int
	statusText string
}

func newResponse(url string, status int) *Response {
	if status <= 0 {
		return nil
	}
	return &Response{url: url, status: status, statusText: http.StatusText(status)}
}

// URL returns the final response URL.
func (r *Response) URL() string { return r.url }

// Status returns the HTTP response status code.
func (r *Response) Status() int { return r.status }

// StatusText returns the HTTP response status text.
func (r *Response) StatusText() string { return r.statusText }

// OK reports whether the status is in the 2xx range.
func (r *Response) OK() bool { return r.status >= 200 && r.status <= 299 }

// Headers returns the response headers. None are captured in this build.
func (r *Response) Headers() map[string]string { return nil }

// AllHeaders returns the response headers. None are captured in this build.
func (r *Response) AllHeaders(ctx context.Context) (map[string]string, error) {
	return nil, errors.New("response headers are not captured by this build")
}

// Body returns the raw response body. Not captured by this build.
func (r *Response) Body(ctx context.Context) ([]byte, error) {
	return nil, errors.New("response bodies are not captured by this build; read the document with Page.Evaluate or Page.Locator")
}

// Text returns the response body as text. Not captured by this build.
func (r *Response) Text(ctx context.Context) (string, error) {
	body, err := r.Body(ctx)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// JSON decodes the response body into destination. Not captured by this build.
func (r *Response) JSON(ctx context.Context, destination any) error {
	body, err := r.Body(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, destination)
}

// Finished reports whether the response finished loading. The navigation this
// wraps has already finished, so it is a no-op that keeps ported code compiling.
func (r *Response) Finished(ctx context.Context) error { return nil }
