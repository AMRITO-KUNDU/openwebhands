package contracts

import "time"

// Cookie is a transport-agnostic cookie, decoupled from any driver's types.
type Cookie struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Expires  float64 `json:"expires,omitempty"`
	HTTPOnly bool    `json:"httpOnly,omitempty"`
	Secure   bool    `json:"secure,omitempty"`
}

// StorageState is a persisted browser session: cookies plus the local storage of
// the current origin. Restoring it lets an agent resume an authenticated session
// instead of logging in again — the single biggest real-world reliability win.
type StorageState struct {
	URL          string            `json:"url"`
	Cookies      []Cookie          `json:"cookies"`
	LocalStorage map[string]string `json:"localStorage,omitempty"`
	SavedAt      time.Time         `json:"savedAt"`
}
