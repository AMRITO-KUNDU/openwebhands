package browser

import (
	"context"
	"strings"
	"testing"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

func TestLaunchRejectsProxyPools(t *testing.T) {
	b := NewCDPBrowser("")
	err := b.Launch(context.Background(), contracts.LaunchConfig{
		Proxy: "http://proxy-a.example:8080,http://proxy-b.example:8080",
	})
	if err == nil || !strings.Contains(err.Error(), "proxy pools are not supported") {
		t.Fatalf("Launch() error = %v, want proxy-pool rejection", err)
	}
}

func TestLaunchAcceptsOneFixedProxy(t *testing.T) {
	b := NewCDPBrowser("")
	if err := b.Launch(context.Background(), contracts.LaunchConfig{Proxy: " http://proxy.example:8080 "}); err != nil {
		t.Fatalf("Launch() error = %v", err)
	}
	if b.proxy != "http://proxy.example:8080" {
		t.Fatalf("configured proxy = %q, want trimmed fixed proxy", b.proxy)
	}
}
