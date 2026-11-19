package browser

import (
	"context"
	"testing"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/cdp"
	"github.com/go-rod/rod/lib/proto"
)

type recordingCDPClient struct {
	lastContext context.Context
}

func (r *recordingCDPClient) Event() <-chan *cdp.Event { return nil }

func (r *recordingCDPClient) Call(ctx context.Context, _, _ string, _ interface{}) ([]byte, error) {
	r.lastContext = ctx
	return nil, nil
}

func TestPopupAttachContextBoundsSetupWithoutExpiringPage(t *testing.T) {
	root, cancelRoot := context.WithCancel(context.Background())
	defer cancelRoot()
	request, cancelRequest := context.WithTimeout(context.Background(), time.Minute)
	defer cancelRequest()

	attach := &popupAttachContext{Context: root, request: request}
	pageContext, cancelPage := context.WithCancel(attach)
	defer cancelPage()

	recorder := &recordingCDPClient{}
	client := &requestContextCDPClient{CDPClient: recorder}
	if _, err := client.Call(attach, "", "Target.attachToTarget", nil); err != nil {
		t.Fatal(err)
	}
	if recorder.lastContext != request {
		t.Fatal("popup setup call did not inherit the request context")
	}

	attach.clearRequest()
	cancelRequest()
	if err := pageContext.Err(); err != nil {
		t.Fatalf("request cancellation expired the retained page context: %v", err)
	}
	if _, ok := pageContext.Deadline(); ok {
		t.Fatal("request deadline leaked into the retained page context")
	}
	if _, err := client.Call(pageContext, "", "Page.enable", nil); err != nil {
		t.Fatal(err)
	}
	if recorder.lastContext != pageContext {
		t.Fatal("later page call did not use its own live context")
	}

	cancelRoot()
	if pageContext.Err() == nil {
		t.Fatal("browser-root cancellation did not expire the retained page context")
	}
}

func TestIsPopupCandidateRequiresMatchingOpenerAndContext(t *testing.T) {
	base := &proto.TargetTargetInfo{
		TargetID:         "new-page",
		Type:             proto.TargetTargetInfoTypePage,
		BrowserContextID: "context-a",
		OpenerID:         "source-page",
	}
	cases := []struct {
		name string
		info *proto.TargetTargetInfo
		seen map[string]bool
		want bool
	}{
		{name: "matching popup", info: base, want: true},
		{name: "different opener", info: &proto.TargetTargetInfo{TargetID: "new-page", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "context-a", OpenerID: "other-page"}},
		{name: "missing opener", info: &proto.TargetTargetInfo{TargetID: "new-page", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "context-a"}},
		{name: "different context", info: &proto.TargetTargetInfo{TargetID: "new-page", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "context-b", OpenerID: "source-page"}},
		{name: "already present", info: base, seen: map[string]bool{"new-page": true}},
		{name: "non-page target", info: &proto.TargetTargetInfo{TargetID: "new-page", Type: proto.TargetTargetInfoTypeServiceWorker, BrowserContextID: "context-a", OpenerID: "source-page"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isPopupCandidate(tc.info, "context-a", "source-page", tc.seen); got != tc.want {
				t.Fatalf("isPopupCandidate() = %v, want %v", got, tc.want)
			}
		})
	}
}

var _ rod.CDPClient = (*recordingCDPClient)(nil)
