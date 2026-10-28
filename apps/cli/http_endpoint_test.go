package main

import "testing"

func TestHTTPEndpoint(t *testing.T) {
	for _, tc := range []struct {
		scheme string
		addr   string
		want   string
	}{
		{"http", "127.0.0.1:8080", "http://127.0.0.1:8080"},
		{"http", ":8080", "http://127.0.0.1:8080"},
		{"https", "localhost:9000", "https://localhost:9000"},
		{"http", "[::1]:8080", "http://[::1]:8080"},
	} {
		if got := httpEndpoint(tc.scheme, tc.addr); got != tc.want {
			t.Errorf("httpEndpoint(%q, %q) = %q, want %q", tc.scheme, tc.addr, got, tc.want)
		}
	}
}
