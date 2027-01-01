package browser

import (
	"github.com/go-rod/rod/lib/proto"
	"testing"
)

func TestAttachableUserTarget(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want bool
	}{{"https://example.test", true}, {"about:blank", true}, {"file:///tmp/demo.html", true}, {"chrome://settings", false}, {"chrome-extension://id/page", false}, {"devtools://devtools/", false}} {
		if got := attachableUserTarget(&proto.TargetTargetInfo{Type: proto.TargetTargetInfoTypePage, URL: tc.url}); got != tc.want {
			t.Fatalf("%s: %v", tc.url, got)
		}
	}
	if attachableUserTarget(nil) {
		t.Fatal("nil target")
	}
}
