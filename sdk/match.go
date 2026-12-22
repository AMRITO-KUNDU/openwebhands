package openwebhands

import (
	"sort"
	"strings"
	"unicode"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// Choosing an element without a model.
//
// Client asks an LLM which element an instruction means. With no model in the
// process, the honest alternative is a scored match over the words the page
// actually uses: the instruction's nouns against each element's name, role and
// type, with the instruction's verb deciding which methods are even eligible.
//
// It is not as good as a model on an ambiguous page — "the one on the right" is
// beyond it — but it is deterministic, instant, free, and it fails visibly
// instead of confidently. When nothing scores, the caller is told so.

// stopwords are the words that appear in every instruction and distinguish
// nothing. "Click the button" must not rank a button over the input next to it
// because the instruction happened to contain the word button.
var stopwords = map[string]bool{
	"the": true, "a": true, "an": true, "this": true, "that": true, "these": true,
	"on": true, "in": true, "into": true, "to": true, "of": true, "for": true,
	"at": true, "by": true, "with": true, "from": true, "and": true, "then": true,
	"please": true, "it": true, "its": true, "is": true, "are": true, "be": true,
	"click": true, "tap": true, "press": true, "type": true, "fill": true,
	"enter": true, "write": true, "set": true, "select": true, "choose": true,
	"pick": true, "button": true, "link": true, "field": true, "input": true,
	"box": true, "element": true, "form": true, "page": true, "now": true,
}

// intent returns the methods an instruction's verb allows. An empty set means
// the instruction named no verb, and every action is eligible.
func intent(instruction string) map[string]bool {
	words := strings.Fields(strings.ToLower(instruction))
	out := map[string]bool{}
	for _, w := range words {
		w = strings.Trim(w, ".,:;!?\"'")
		switch w {
		case "click", "tap", "hit", "submit", "toggle":
			out["click"] = true
			out["check"] = true
		case "type", "fill", "enter", "write", "input", "set", "paste":
			out["fill"] = true
			out["type"] = true
		case "select", "choose", "pick", "dropdown":
			out["select"] = true
		case "check", "tick", "uncheck", "untick":
			out["check"] = true
		case "hover":
			out["hover"] = true
		case "upload", "attach":
			out["upload"] = true
		case "scroll":
			out["scroll"] = true
		case "go", "open", "navigate", "visit":
			out["goto"] = true
		case "drag":
			out["drag"] = true
		}
	}
	return out
}

// tokens are the words that carry meaning in an instruction.
func tokens(s string) []string {
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		w := strings.ToLower(cur.String())
		cur.Reset()
		if len(w) < 2 || stopwords[w] {
			return
		}
		out = append(out, w)
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
			continue
		}
		flush()
	}
	flush()
	return out
}

// score rates one element against the instruction's words. Higher is better; a
// zero means the instruction says nothing about this element.
func score(el contracts.SnapshotElement, words []string, instruction string) int {
	if len(words) == 0 && instruction == "" {
		return 0
	}
	name := strings.ToLower(el.Name)
	desc := strings.ToLower(el.Description)
	role := strings.ToLower(el.Role)
	tag := strings.ToLower(el.Tag)
	typ := strings.ToLower(el.Type)
	value := strings.ToLower(el.Value)

	total := 0
	// A name that appears verbatim in the instruction is the strongest signal
	// there is, and the one that separates "Sign in" from "Sign up": both share
	// the word sign, only one is in the sentence.
	if name != "" && instruction != "" && strings.Contains(instruction, name) {
		total += 6
	}
	for _, w := range words {
		switch {
		case name == w:
			total += 8
		case strings.Contains(name, w):
			total += 5
		}
		if strings.Contains(desc, w) && !strings.Contains(name, w) {
			total += 2
		}
		if role == w || tag == w || typ == w {
			total += 3
		}
		if value != "" && strings.Contains(value, w) {
			total += 2
		}
	}
	if el.Disabled {
		total -= 3
	}
	return total
}

// methodFor picks the verb to run: the instruction's, when the element supports
// it, and otherwise the element's own primary verb.
func methodFor(el contracts.SnapshotElement, want map[string]bool) string {
	for _, m := range el.Methods {
		if want[m] {
			return m
		}
	}
	if len(el.Methods) > 0 {
		return el.Methods[0]
	}
	return ""
}

// rank orders a snapshot's actions by how well they match an instruction.
//
// Stable on DOM order for equal scores, because a page's own order is a better
// tie-break than nothing: the header's "Sign in" comes before the footer's.
func rank(instruction string, snap contracts.Snapshot, limit int) []contracts.Action {
	words := tokens(instruction)
	want := intent(instruction)

	type scored struct {
		el    contracts.SnapshotElement
		score int
		order int
	}
	cands := make([]scored, 0, len(snap.Elements))
	for i, el := range snap.Elements {
		method := methodFor(el, want)
		if method == "" {
			continue
		}
		if len(want) > 0 {
			// The instruction named a verb this element cannot do. Skipping is
			// what stops "type the email" from filling a button.
			ok := false
			for _, m := range el.Methods {
				if want[m] {
					ok = true
					break
				}
			}
			if !ok {
				continue
			}
		}
		s := score(el, words, strings.ToLower(instruction))
		if len(words) > 0 && s <= 0 {
			continue
		}
		cands = append(cands, scored{el: el, score: s, order: i})
	}

	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].order < cands[j].order
	})

	if limit <= 0 || limit > len(cands) {
		limit = len(cands)
	}
	out := make([]contracts.Action, 0, limit)
	for _, c := range cands[:limit] {
		out = append(out, contracts.Action{
			Selector:    c.el.Selector,
			Description: c.el.Description,
			Method:      methodFor(c.el, want),
			Arguments:   []string{},
		})
	}
	return out
}
