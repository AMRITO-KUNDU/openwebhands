package stagehand

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"openwebhands/contracts"
)

// Extract fills a schema from the page.
//
// With a model this is Stagehand's extract: the model reads the page and returns
// the data. Without one, it is the half that can be done without judgement —
// each schema field is matched against the labels, names and values the page
// already shows, and everything that could not be matched is named in Missing
// rather than invented. The page's readable text comes back as Material, so the
// caller's own model can finish the job from the same look.
//
// Inventing a value to look complete is the one thing this will not do: a
// fabricated price is worse than an empty field.
func (s *Stagehand) Extract(ctx context.Context, instruction string, schema any, opts ...ExtractOptions) (*ExtractResult, error) {
	var o ExtractOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.readyLocked(); err != nil {
		return nil, err
	}
	ctx, cancel := s.deadline(ctx, o.TimeoutMS)
	defer cancel()

	instruction = expand(instruction, o.Variables)
	snap, err := s.look(ctx, contracts.SnapshotOptions{Root: o.Selector})
	if err != nil {
		return nil, fmt.Errorf("extract: %w", err)
	}

	res := &ExtractResult{
		Instruction: instruction,
		URL:         snap.URL,
		Title:       snap.Title,
		Data:        map[string]any{},
		Material:    snap.Text,
	}

	if s.opts.Model != nil {
		data, err := s.opts.Model.Extract(ctx, instruction, schema, snap)
		if err != nil {
			return nil, fmt.Errorf("extract: model: %w", err)
		}
		if data != nil {
			res.Data = data
		}
		return res, nil
	}

	for _, field := range schemaFields(schema) {
		if v, ok := matchField(snap, field); ok {
			res.Data[field] = v
			continue
		}
		res.Missing = append(res.Missing, field)
	}
	return res, nil
}

// schemaFields reads the field names out of whatever a caller passed: a map's
// keys, a struct's json tags, a list of names, or nothing at all.
func schemaFields(schema any) []string {
	if schema == nil {
		return []string{"value"}
	}
	switch v := schema.(type) {
	case []string:
		return v
	case map[string]any:
		out := make([]string, 0, len(v))
		for k := range v {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	case map[string]string:
		out := make([]string, 0, len(v))
		for k := range v {
			out = append(out, k)
		}
		sort.Strings(out)
		return out
	}

	rv := reflect.ValueOf(schema)
	for rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return []string{"value"}
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return []string{"value"}
	}
	t := rv.Type()
	out := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.PkgPath != "" {
			continue // unexported
		}
		name := f.Name
		if tag := f.Tag.Get("json"); tag != "" {
			n := strings.Split(tag, ",")[0]
			if n == "-" {
				continue // deliberately not part of the schema
			}
			if n != "" {
				name = n
			}
		}
		out = append(out, name)
	}
	if len(out) == 0 {
		return []string{"value"}
	}
	return out
}

// matchField finds the element that answers a field name, and returns what the
// page shows for it: the value if the element holds one, its name otherwise.
func matchField(snap contracts.Snapshot, field string) (string, bool) {
	words := tokens(strings.ReplaceAll(strings.ReplaceAll(field, "_", " "), "-", " "))
	if len(words) == 0 {
		words = []string{strings.ToLower(field)}
	}
	best := -1
	bestScore := 0
	var bestEl contracts.SnapshotElement
	for i, el := range snap.Elements {
		s := score(el, words, "")
		if s <= 0 {
			continue
		}
		if s > bestScore {
			bestScore, best, bestEl = s, i, el
		}
	}
	_ = best
	if bestScore == 0 {
		return "", false
	}
	if bestEl.Value != "" {
		return bestEl.Value, true
	}
	if bestEl.Name != "" {
		return bestEl.Name, true
	}
	return "", false
}
