package mcphttp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"openwebhands/contracts"
)

// A session recorder: the timeline of what the browser did, kept as frames, so a
// run can be replayed instead of guessed at.
//
// browserbase leads on this and it is a real gap — a failed login or a stuck click
// is something you want to watch rather than reconstruct from logs. This is that,
// with nothing to sign up for: the frames are files on the machine the daemon
// already runs on.
//
// It is time-based rather than action-based on purpose. Hooking every action would
// mean the transport parsing MCP bodies to learn what a call was, which is the kind
// of coupling that breaks silently. A frame every two seconds is a timeline anyone
// can read, and it needs no knowledge of what the caller was doing.

const (
	recordInterval = 2 * time.Second
	// Keep the most recent frames. Ten minutes at one frame per two seconds. A
	// recorder that grows without bound is a disk leak with a nice name.
	maxFrames = 300
)

type frame struct {
	N    int    `json:"n"`
	At   string `json:"at"`
	Secs int    `json:"secs"`
}

type recorder struct {
	mu     sync.Mutex
	frames []frame
	dir    string
	stop   chan struct{}
	once   sync.Once
	tab    contracts.Tab
}

// watch points the recorder at the browser a tenant is actually using.
//
// Without this it films the default tab, which is blank while an agent works in its
// own workspace — the same mistake the live view made, and the same fix: the tenant
// is known at the moment a request is authenticated, so that is where to look.
func (r *recorder) watch(tab contracts.Tab) {
	if tab == nil {
		return
	}
	r.mu.Lock()
	r.tab = tab
	r.mu.Unlock()
}

// startRecorder begins capturing frames of the current page.
func (h *Protocol) startRecorder() {
	if !h.cfg.Record || h.deps.Tab == nil {
		return
	}
	h.recorderFor("", h.deps.Tab)
}

// recorderFor returns or creates the isolated frame stream for one owner.
func (h *Protocol) recorderFor(owner string, tab contracts.Tab) *recorder {
	if !h.cfg.Record {
		return nil
	}
	h.recMu.Lock()
	if r := h.recorders[owner]; r != nil {
		h.recMu.Unlock()
		r.watch(tab)
		return r
	}
	dir, err := os.MkdirTemp("", "openwebhands-replay-")
	if err != nil {
		h.recMu.Unlock()
		return nil
	}
	r := &recorder{dir: dir, stop: make(chan struct{}), tab: tab}
	if h.recorders == nil {
		h.recorders = make(map[string]*recorder)
	}
	h.recorders[owner] = r
	h.recMu.Unlock()
	go r.run()
	return r
}

func (h *Protocol) recorderForOwner(owner string) *recorder {
	h.recMu.Lock()
	defer h.recMu.Unlock()
	return h.recorders[owner]
}

func (r *recorder) run() {
	tick := time.NewTicker(recordInterval)
	defer tick.Stop()
	start := time.Now()
	for {
		select {
		case <-r.stop:
			return
		case <-tick.C:
			r.mu.Lock()
			tab := r.tab
			r.mu.Unlock()
			if tab == nil {
				continue
			}
			pngBytes, err := tab.Screenshot(context.Background(), false)
			if err != nil {
				continue
			}
			src, err := png.Decode(bytes.NewReader(pngBytes))
			if err != nil {
				continue
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 60}); err != nil {
				continue
			}
			r.mu.Lock()
			n := len(r.frames) + 1
			if len(r.frames) >= maxFrames {
				// drop the oldest, file and all
				old := r.frames[0]
				_ = os.Remove(filepath.Join(r.dir, fmt.Sprintf("%d.jpg", old.N)))
				r.frames = r.frames[1:]
			}
			name := filepath.Join(r.dir, fmt.Sprintf("%d.jpg", n))
			r.mu.Unlock()
			if err := os.WriteFile(name, buf.Bytes(), 0o600); err != nil {
				continue
			}
			r.mu.Lock()
			r.frames = append(r.frames, frame{N: n, At: time.Now().Format("15:04:05"),
				Secs: int(time.Since(start).Seconds())})
			r.mu.Unlock()
		}
	}
}

func (r *recorder) stopNow() {
	r.once.Do(func() { close(r.stop) })
}

// --- the replay view -------------------------------------------------------

func (h *Protocol) handleReplay(w http.ResponseWriter, r *http.Request) {
	rec := h.recorderForOwner(contracts.ClientID(r.Context()))
	if rec == nil {
		http.Error(w, "this server is not recording — set record: true in the config", http.StatusNotFound)
		return
	}
	switch {
	case r.URL.Path == "/replay":
		h.replayPage(w, r)
	case r.URL.Path == "/replay/frames.json":
		rec.mu.Lock()
		frames := append([]frame{}, rec.frames...)
		rec.mu.Unlock()
		b, _ := json.Marshal(frames)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	case strings.HasPrefix(r.URL.Path, "/replay/frame/"):
		name := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/replay/frame/"), ".jpg")
		if _, err := strconv.Atoi(name); err != nil {
			http.Error(w, "bad frame", http.StatusBadRequest)
			return
		}
		http.ServeFile(w, r, filepath.Join(rec.dir, name+".jpg"))
	default:
		http.NotFound(w, r)
	}
}

func (h *Protocol) replayPage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	q := ""
	if token != "" {
		q = "?token=" + url.QueryEscape(token)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>replay</title>
<style>
 body{font:15px system-ui;margin:0;background:#0d1117;color:#e6edf3}
 header{padding:14px 22px;border-bottom:1px solid #21262d;display:flex;gap:16px;align-items:baseline}
 h1{font-size:16px;margin:0;font-weight:600}
 main{padding:22px}
 img{width:100%%;max-width:1000px;border:1px solid #30363d;border-radius:8px;background:#161b22}
 input{flex:1;max-width:520px}
 .meta{color:#8b949e;margin:10px 0}
 code{background:#161b22;padding:2px 6px;border-radius:4px}
</style></head><body>
<header><h1>session replay</h1><span style="color:#8b949e">frames of what the browser did</span></header>
<main>
  <div class="meta" id="meta">loading…</div>
  <input type="range" id="scrub" min="0" max="0" value="0">
  <p><button id="play">play</button> <span class="meta" id="clock"></span></p>
  <img id="shot" alt="session frame">
  <p class="meta">Frames are files on this machine. Nothing is uploaded anywhere.</p>
</main>
<script>
const base = "/replay", q = %q;
let frames = [], i = 0, timer = null;
fetch(base + "/frames.json" + q).then(r => r.json()).then(f => {
  frames = f || [];
  const s = document.getElementById("scrub");
  s.max = Math.max(0, frames.length - 1);
  document.getElementById("meta").textContent =
    frames.length ? frames.length + " frames, every 2s" : "nothing recorded yet";
  show(0);
  s.oninput = () => { show(+s.value); };
  document.getElementById("play").onclick = () => {
    if (timer) { clearInterval(timer); timer = null; document.getElementById("play").textContent = "play"; return; }
    document.getElementById("play").textContent = "pause";
    timer = setInterval(() => { i = (i + 1) %% Math.max(1, frames.length); show(i); }, 400);
  };
});
function show(n) {
  if (!frames.length) return;
  i = n;
  const f = frames[n];
  document.getElementById("shot").src = base + "/frame/" + f.n + ".jpg" + q;
  document.getElementById("scrub").value = n;
  document.getElementById("clock").textContent = f.at + "  (+" + f.secs + "s)";
}
</script>
</body></html>`, q)
}
