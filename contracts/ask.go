package contracts

import (
	"time"
)

// An Ask is something the agent needs from a person before it can carry on: a
// code to scan, a one-time code, or an approval. It carries a live
// picture of the part of the page that needs attention, so the person can see
// what they are being asked about instead of being told about it.
type Ask struct {
	ID      string    `json:"id"`
	Kind    string    `json:"kind"`   // qr, code, approval or other
	Detail  string    `json:"detail"` // what the page says it wants
	Field   string    `json:"field"`  // where an answer goes, when it goes into a field
	AskedAt time.Time `json:"asked_at"`
	// Owner scopes the ask to the authenticated tenant. It is not exposed in
	// responses; callers supply their own identity when reading or answering.
	Owner string `json:"-"`
	// Image is a live crop of the area that needs attention, PNG. It is not
	// serialised into the ask itself — it is served as its own picture.
	Image []byte `json:"-"`
}
