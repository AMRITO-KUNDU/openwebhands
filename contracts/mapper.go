package contracts

import "context"

type PageMapper interface {
	Map(ctx context.Context, tab Tab) (PageState, error)
	Diff(before, after PageState) PageDelta
}

type PageState struct {
	URL      string
	Title    string
	Elements []Element
	Tokens   int
}

type Element struct {
	Handle string
	Role   string
	Name   string
	Value  string
	Attrs  map[string]string
}

type PageDelta struct {
	Added   []Element
	Removed []Element
	Changed []Element
}
