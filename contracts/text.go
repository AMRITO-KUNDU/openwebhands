package contracts

import (
	"encoding/json"
	"strings"
)

// TextPrefix marks a locator that resolves by the text a person reads, rather
// than by a selector.
//
// "Click Sign in" is how a person describes an element, and text is the only
// locator that matches the way a person does — the smallest element whose words
// are those words, not the div, not the span inside it.
const TextPrefix = "text:"

// TextQuery is a text locator: what to match, and whether the whole text must
// match.
type TextQuery struct {
	Text  string `json:"text"`
	Exact bool   `json:"exact,omitempty"`
}

// EncodeText renders a text query as a locator identifier.
func EncodeText(q TextQuery) string {
	b, _ := json.Marshal(q)
	return TextPrefix + string(b)
}

// DecodeText parses a text locator, reporting whether the identifier is one.
func DecodeText(identifier string) (TextQuery, bool) {
	if !strings.HasPrefix(identifier, TextPrefix) {
		return TextQuery{}, false
	}
	var q TextQuery
	if err := json.Unmarshal([]byte(strings.TrimPrefix(identifier, TextPrefix)), &q); err != nil {
		return TextQuery{}, false
	}
	return q, true
}

// ConsoleSubscriber is implemented by a driver that can push console messages as
// they happen. The page asks for it through a type assertion, so a driver without
// it still works — it just has no live feed.
type ConsoleSubscriber interface {
	SubscribeConsole(fn func(ConsoleMessage)) (unsubscribe func())
}

// ResponseSubscriber is implemented by a driver that can push network responses
// as they arrive.
type ResponseSubscriber interface {
	SubscribeResponses(fn func(ResponseInfo)) (unsubscribe func())
}
