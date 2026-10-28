package browser

import (
	"context"
	"reflect"
	"testing"

	"github.com/go-rod/rod/lib/proto"
)

func TestNewIsolatedTabIsMarkedForPrivateContext(t *testing.T) {
	b := &CDPBrowser{}
	got, err := b.NewIsolatedTab(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tab := got.(*CDPTab)
	if !tab.isolated {
		t.Fatal("tenant tab was not marked for an isolated browser context")
	}
	if tab.contextBrowser != nil {
		t.Fatal("isolated browser context should be created lazily")
	}
	if len(b.tabs) != 1 || b.current != tab {
		t.Fatalf("tab was not registered with browser: tabs=%d current=%v", len(b.tabs), b.current)
	}
}

func TestClosedIsolatedTabCannotRecreateContext(t *testing.T) {
	b := &CDPBrowser{}
	got, err := b.NewIsolatedTab(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tab := got.(*CDPTab)
	if err := tab.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := tab.Ensure(context.Background()); err == nil {
		t.Fatal("closed tab unexpectedly reconnected and created a browser context")
	}
}

func TestBrowserCloseClosesUninitializedTenantTabs(t *testing.T) {
	b := &CDPBrowser{}
	got, err := b.NewIsolatedTab(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	tab := got.(*CDPTab)
	if err := b.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !tab.closed {
		t.Fatal("browser shutdown did not close the isolated tenant tab")
	}
}

func TestPageTargetsInContextExcludesOtherTenants(t *testing.T) {
	targets := []*proto.TargetTargetInfo{
		{TargetID: "default-tab", Type: proto.TargetTargetInfoTypePage},
		{TargetID: "tenant-a-tab", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "tenant-a"},
		{TargetID: "tenant-a-popup", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "tenant-a"},
		{TargetID: "tenant-b-tab", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "tenant-b"},
		{TargetID: "tenant-a-worker", Type: proto.TargetTargetInfoTypeSharedWorker, BrowserContextID: "tenant-a"},
	}

	got := pageTargetsInContext(targets, "tenant-a")
	ids := make([]string, 0, len(got))
	for _, target := range got {
		ids = append(ids, string(target.TargetID))
	}
	want := []string{"tenant-a-tab", "tenant-a-popup"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("page targets = %v, want %v", ids, want)
	}
}

func TestPageTargetsInDefaultContextExcludesTenantPages(t *testing.T) {
	targets := []*proto.TargetTargetInfo{
		{TargetID: "default-tab", Type: proto.TargetTargetInfoTypePage},
		{TargetID: "tenant-tab", Type: proto.TargetTargetInfoTypePage, BrowserContextID: "tenant"},
	}
	got := pageTargetsInContext(targets, "")
	if len(got) != 1 || string(got[0].TargetID) != "default-tab" {
		t.Fatalf("default page targets = %+v, want only default-tab", got)
	}
}
