package contracts

import "testing"

func TestFormatObservation(t *testing.T) {
	c := FormatConsole([]ConsoleMessage{{Level: "error", Text: "boom"}, {Level: "log", Text: "hi"}})
	if c != "[error] boom\n[log] hi" {
		t.Errorf("FormatConsole = %q", c)
	}

	n := FormatNetwork([]NetworkEvent{{Method: "GET", URL: "https://a"}, {Method: "POST", URL: "https://b"}})
	if n != "GET https://a\nPOST https://b" {
		t.Errorf("FormatNetwork = %q", n)
	}

	d := FormatDialogs([]Dialog{{Type: "alert", Message: "x", Handled: true}, {Type: "confirm", Message: "y"}})
	if d != "[alert] x (auto-dismissed)\n[confirm] y (shown)" {
		t.Errorf("FormatDialogs = %q", d)
	}
}
