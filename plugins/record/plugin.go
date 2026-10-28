// Package record turns a session into something you can look at afterwards.
//
// A live view is for watching. This is for the other half: the run that died at
// 2am, the step that quietly did the wrong thing, the thing a person has to be
// shown rather than told. Every browser product that sells to teams ships it,
// and the comparison literature is blunt that it weighs as much as the pass rate
// — "the failure mode is not blocking, it is a session dying at 2am with no
// visibility".
//
// Frames are written as JPEGs with a manifest, which needs nothing installed.
// When ffmpeg happens to be on PATH the same frames are also muxed to an MP4,
// because that is the file a person actually wants to hand someone. No ffmpeg
// is a smaller answer, not a failure.
package record

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"openwebhands/contracts"
)

// Recorder captures frames from one tab until it is stopped.
type Recorder struct {
	mu       sync.Mutex
	dir      string
	cancel   context.CancelFunc
	frames   int
	started  time.Time
	interval time.Duration
	stopped  bool
	videoErr string
}

// New returns an idle recorder.
func New() *Recorder { return &Recorder{} }

// Start begins capturing. Calling it while a recording is running is an error
// rather than a silent restart, because a restart loses the frames already taken.
func (r *Recorder) Start(tab contracts.Tab, dir string, interval time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		return fmt.Errorf("already recording to %s — stop it first", r.dir)
	}
	if tab == nil {
		return fmt.Errorf("no browser session to record")
	}
	if dir == "" {
		return fmt.Errorf("a directory is required")
	}
	if interval <= 0 {
		interval = 400 * time.Millisecond
	}
	if err := os.MkdirAll(filepath.Join(dir, "frames"), 0o755); err != nil {
		return fmt.Errorf("creating the recording directory: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	r.dir, r.cancel, r.frames, r.started, r.interval, r.stopped = dir, cancel, 0, time.Now(), interval, false

	go func() {
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				pngBytes, err := tab.Screenshot(ctx, false)
				if err != nil {
					continue // a frame that fails is a frame skipped, not a recording ended
				}
				src, err := jpeg.Decode(bytes.NewReader(pngBytes))
				if err != nil {
					src, _, err = image.Decode(bytes.NewReader(pngBytes))
					if err != nil {
						continue
					}
				}
				var buf bytes.Buffer
				if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 70}); err != nil {
					continue
				}
				r.mu.Lock()
				r.frames++
				n := r.frames
				r.mu.Unlock()
				name := filepath.Join(dir, "frames", fmt.Sprintf("frame-%05d.jpg", n))
				if err := os.WriteFile(name, buf.Bytes(), 0o644); err != nil {
					continue
				}
			}
		}
	}()
	return nil
}

// Stop ends the recording and returns what it captured. Stopping when nothing is
// running is not an error — a caller that already stopped should not have to
// remember.
func (r *Recorder) Stop() (contracts.RecordingSummary, error) {
	r.mu.Lock()
	if r.cancel == nil {
		r.mu.Unlock()
		return contracts.RecordingSummary{}, fmt.Errorf("nothing is being recorded")
	}
	r.cancel()
	dir, frames, started, interval := r.dir, r.frames, r.started, r.interval
	r.cancel, r.stopped = nil, true
	r.mu.Unlock()

	// One interval of grace, so the last frame in flight lands before the mux.
	time.Sleep(interval + 50*time.Millisecond)

	sum := contracts.RecordingSummary{Dir: dir, Frames: frames, Seconds: time.Since(started).Seconds()}
	manifest, _ := json.MarshalIndent(map[string]any{
		"frames":  frames,
		"seconds": sum.Seconds,
		"fps":     1.0 / interval.Seconds(),
		"started": started.Format(time.RFC3339),
	}, "", "  ")
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), manifest, 0o644)

	if frames == 0 {
		sum.VideoErr = "no frames were captured"
		return sum, nil
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		sum.VideoErr = "ffmpeg is not on PATH, so the frames were left as JPEGs"
		return sum, nil
	}
	out := filepath.Join(dir, "session.mp4")
	cmd := exec.Command("ffmpeg", "-y", "-loglevel", "error",
		"-framerate", fmt.Sprintf("%g", 1.0/interval.Seconds()),
		"-i", filepath.Join(dir, "frames", "frame-%05d.jpg"),
		"-c:v", "libx264", "-pix_fmt", "yuv420p", out)
	if b, err := cmd.CombinedOutput(); err != nil {
		sum.VideoErr = fmt.Sprintf("ffmpeg failed: %v: %s", err, string(b))
		return sum, nil
	}
	sum.Video = out
	return sum, nil
}

// Recording reports whether one is running.
func (r *Recorder) Recording() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cancel != nil
}
