package contracts

// ResponseInfo is one network response the driver saw, kept so a caller can ask
// what the page actually returned rather than what it rendered.
//
// It is the main-document response of the last navigation: status, headers, MIME
// type, and the request id needed to fetch the body while the page is still open.
type ResponseInfo struct {
	URL               string            `json:"url"`
	Status            int               `json:"status"`
	StatusText        string            `json:"status_text,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	MimeType          string            `json:"mime_type,omitempty"`
	FromServiceWorker bool              `json:"from_service_worker,omitempty"`
	// RequestID is the CDP request id. It is how the body is fetched, and it is
	// only valid while the page that made the request is still open.
	RequestID string `json:"-"`
}
