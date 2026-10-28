package main

import "testing"

func TestHTTPResourceLimitsHaveSafeDefaults(t *testing.T) {
	cfg := defaults()
	if cfg.MaxWorkspaces <= 0 {
		t.Fatal("MaxWorkspaces default must be bounded")
	}
	if cfg.MaxRequestsPerMinute <= 0 {
		t.Fatal("MaxRequestsPerMinute default must be bounded")
	}
	if cfg.MaxConcurrent <= 0 {
		t.Fatal("MaxConcurrent default must be bounded")
	}
}
