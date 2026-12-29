package httpapi

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

type screenshotBaseline struct {
	PNG      []byte
	Revision int
}

func (s *Server) handleVisualDelta(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Full      bool    `json:"full"`
		Threshold float64 `json:"threshold"`
	}
	if err := decode(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if math.IsNaN(body.Threshold) || math.IsInf(body.Threshold, 0) || body.Threshold < 0 || body.Threshold > 1 {
		writeError(w, fmt.Errorf("%w: invalid screenshot threshold", errBadRequest))
		return
	}
	current, err := s.sessionFor(r, "")
	if err != nil {
		writeError(w, err)
		return
	}
	current.mu.Lock()
	defer current.mu.Unlock()
	ctx, cancel := withTimeout(r, 60*time.Second)
	defer cancel()
	page, err := current.page(ctx)
	if err != nil {
		writeError(w, err)
		return
	}
	png, err := page.Screenshot(ctx, &openwebhands.ScreenshotOptions{FullPage: &body.Full})
	if err != nil {
		writeError(w, err)
		return
	}
	if len(png) > 12<<20 {
		writeError(w, fmt.Errorf("conditional screenshot exceeds 12 MiB; use ordinary screenshot"))
		return
	}
	key := fmt.Sprintf("%s/%t", page.PageID(), body.Full)
	if current.visual == nil {
		current.visual = map[string]screenshotBaseline{}
	}
	prior, exists := current.visual[key]
	ratio := 1.0
	if exists {
		ratio, err = page.CompareScreenshots(prior.PNG, png)
		if err != nil {
			writeError(w, err)
			return
		}
	}
	changed := !exists || ratio > body.Threshold
	revision := prior.Revision
	out := map[string]any{"changed": changed, "pixelChangeRatio": ratio, "threshold": body.Threshold}
	if changed {
		revision++
		if len(current.visual) >= 4 && !exists {
			for k := range current.visual {
				delete(current.visual, k)
				break
			}
		}
		current.visual[key] = screenshotBaseline{PNG: png, Revision: revision}
		out["png"] = png
	}
	out["revision"] = revision
	writeJSON(w, http.StatusOK, out)
}
