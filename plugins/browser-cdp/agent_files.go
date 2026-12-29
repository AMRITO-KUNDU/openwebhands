package browser

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod/lib/proto"
)

const agentDownloadLimit = 64 << 20

// Download owns a temporary directory and waits for the browser's actual
// completion event. The untrusted suggested filename is never used as a path.
func (t *CDPTab) AgentDownload(ctx context.Context, selector string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	el, err := t.resolveRod(ctx, selector)
	if err != nil {
		return nil, err
	}
	frame := el.Page().FrameID
	browser := el.Page().Browser().Context(ctx)
	dir, err := os.MkdirTemp("", "owh-download-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	restore := proto.BrowserSetDownloadBehavior{Behavior: proto.BrowserSetDownloadBehaviorBehaviorDefault, BrowserContextID: browser.BrowserContextID}
	if err := (proto.BrowserSetDownloadBehavior{Behavior: proto.BrowserSetDownloadBehaviorBehaviorAllowAndName, BrowserContextID: browser.BrowserContextID, DownloadPath: dir, EventsEnabled: true}).Call(browser); err != nil {
		return nil, err
	}
	defer func() {
		stop, c := context.WithTimeout(context.Background(), 2*time.Second)
		defer c()
		_ = restore.Call(browser.Context(stop))
	}()
	var guid string
	var outcome proto.BrowserDownloadProgressState
	tooLarge := false
	wait := browser.EachEvent(func(e *proto.BrowserDownloadWillBegin) {
		if e.FrameID == frame && guid == "" {
			guid = e.GUID
		}
	}, func(e *proto.BrowserDownloadProgress) bool {
		if guid == "" || guid != e.GUID {
			return false
		}
		if e.ReceivedBytes > agentDownloadLimit || e.TotalBytes > agentDownloadLimit {
			tooLarge = true
			return true
		}
		outcome = e.State
		return outcome == proto.BrowserDownloadProgressStateCompleted || outcome == proto.BrowserDownloadProgressStateCanceled
	})
	if err := t.Act(ctx, selector, func(el contracts.Actable) error { return el.Click(ctx) }); err != nil {
		cancel()
		wait()
		return nil, err
	}
	wait()
	if tooLarge {
		_ = (proto.BrowserCancelDownload{GUID: guid, BrowserContextID: browser.BrowserContextID}).Call(browser)
		return nil, fmt.Errorf("download exceeds 64 MiB")
	}
	if ctx.Err() != nil {
		return nil, fmt.Errorf("download timed out")
	}
	if outcome != proto.BrowserDownloadProgressStateCompleted || guid == "" || filepath.Base(guid) != guid {
		return nil, fmt.Errorf("browser did not complete a download")
	}
	path := filepath.Join(dir, guid)
	stat, err := os.Lstat(path)
	if err != nil || !stat.Mode().IsRegular() {
		return nil, fmt.Errorf("completed download file unavailable")
	}
	if stat.Size() > agentDownloadLimit {
		return nil, fmt.Errorf("download exceeds 64 MiB")
	}
	return os.ReadFile(path)
}

// AgentDrag deliberately limits the first implementation to two interactable
// nodes in the same top document. It refuses missing/covered/offscreen targets.
func (t *CDPTab) AgentDrag(ctx context.Context, source, dest string) error {
	ctx, cancel := context.WithTimeout(ctx, defaultActionTimeout)
	defer cancel()
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	a, err := t.resolveRod(ctx, source)
	if err != nil {
		return err
	}
	b, err := t.resolveRod(ctx, dest)
	if err != nil {
		return err
	}
	if a.Page().FrameID != t.Page.FrameID || b.Page().FrameID != t.Page.FrameID {
		return fmt.Errorf("drag across frames is unsupported")
	}
	if err := a.ScrollIntoView(); err != nil {
		return err
	}
	if err := b.ScrollIntoView(); err != nil {
		return err
	}
	from, err := a.Interactable()
	if err != nil {
		return fmt.Errorf("drag source not interactable: %w", err)
	}
	to, err := b.Interactable()
	if err != nil {
		return fmt.Errorf("drag destination not interactable: %w", err)
	}
	page := t.Page.Context(ctx)
	if err := page.Mouse.MoveTo(*from); err != nil {
		return err
	}
	if err := page.Mouse.Down(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}
	released := false
	defer func() {
		if !released {
			c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			_ = t.Page.Context(c).Mouse.Up(proto.InputMouseButtonLeft, 1)
		}
	}()
	for i := 1; i <= 10; i++ {
		f := float64(i) / 10
		if err := page.Mouse.MoveTo(proto.Point{X: from.X + (to.X-from.X)*f, Y: from.Y + (to.Y-from.Y)*f}); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Millisecond):
		}
	}
	if err := page.Mouse.Up(proto.InputMouseButtonLeft, 1); err != nil {
		return err
	}
	released = true
	return nil
}
