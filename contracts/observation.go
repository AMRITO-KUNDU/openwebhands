package contracts

import (
	"fmt"
	"strings"
	"time"
)

// ConsoleMessage is one console.* call captured from the page.
type ConsoleMessage struct {
	Level string    `json:"level"`
	Text  string    `json:"text"`
	Time  time.Time `json:"time"`
}

// NetworkEvent is one request observed by the page.
type NetworkEvent struct {
	Method string    `json:"method"`
	URL    string    `json:"url"`
	Type   string    `json:"type,omitempty"`
	Time   time.Time `json:"time"`
}

// Dialog is a JavaScript dialog (alert/confirm/prompt/beforeunload).
type Dialog struct {
	Type    string    `json:"type"`
	Message string    `json:"message"`
	Handled bool      `json:"handled"`
	Time    time.Time `json:"time"`
}

// Observer exposes what the page did — console output, network activity and
// dialogs. This is the "watchdog" surface: the framework records these so the
// agent never has to notice them itself, and so a blocking dialog cannot hang a
// run.
type Observer interface {
	Console() []ConsoleMessage
	Network() []NetworkEvent
	Dialogs() []Dialog
	ClearEvents()
}

// FormatConsole renders console messages compactly.
func FormatConsole(ms []ConsoleMessage) string {
	var sb strings.Builder
	for _, m := range ms {
		fmt.Fprintf(&sb, "[%s] %s\n", m.Level, m.Text)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// FormatNetwork renders network events compactly.
func FormatNetwork(es []NetworkEvent) string {
	var sb strings.Builder
	for _, e := range es {
		fmt.Fprintf(&sb, "%s %s\n", e.Method, e.URL)
	}
	return strings.TrimRight(sb.String(), "\n")
}

// FormatDialogs renders dialogs compactly.
func FormatDialogs(ds []Dialog) string {
	var sb strings.Builder
	for _, d := range ds {
		state := "shown"
		if d.Handled {
			state = "auto-dismissed"
		}
		fmt.Fprintf(&sb, "[%s] %s (%s)\n", d.Type, d.Message, state)
	}
	return strings.TrimRight(sb.String(), "\n")
}
