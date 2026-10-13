package mcp

type MapInput struct{}

type MapOutput struct {
	Elements string `json:"elements" jsonschema:"numbered list of interactive elements"`
}

type FillInput struct {
	Handle string `json:"handle" jsonschema:"element handle from browser_map, e.g. '3'"`
	Value  string `json:"value" jsonschema:"text to fill into the element"`
}

type FillOutput struct {
	Result string `json:"result"`
	Delta  string `json:"delta"`
}

type ClickInput struct {
	Handle string `json:"handle" jsonschema:"element handle from browser_map"`
}

type ClickOutput struct {
	Result string `json:"result"`
	Delta  string `json:"delta"`
}

type NavigateInput struct {
	URL string `json:"url" jsonschema:"URL to navigate to"`
}

type NavigateOutput struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}
