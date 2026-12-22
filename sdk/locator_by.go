package openwebhands

import "github.com/AMRITO-KUNDU/openwebhands/contracts"

// The two ways a person names a control: by the role and name the browser computed,
// and by the words on it. Everything else is a selector, which is what you use when
// you already know the page.

// GetByRole finds a control by its role and accessible name.
func (p *Page) GetByRole(role string, options *GetByRoleOptions) *PageLocator {
	query := contracts.AXQuery{Role: role}
	if options != nil {
		query.Name = options.Name
		query.Exact = options.Exact
		query.Nth = options.Nth
		query.Checked = options.Checked
		query.Pressed = options.Pressed
		query.Selected = options.Selected
		query.Expanded = options.Expanded
		query.Disabled = options.Disabled
		query.Level = options.Level
	}
	return p.Locator(contracts.EncodeAXQuery(query))
}

// GetByText finds the smallest element whose words are these words.
func (p *Page) GetByText(text string, options *GetByTextOptions) *PageLocator {
	exact := options != nil && options.Exact
	return p.Locator(contracts.EncodeText(contracts.TextQuery{Text: text, Exact: exact}))
}

// GetByRoleOptions narrows a role match.
type GetByRoleOptions struct {
	// Name is the accessible name to match. Omit to match by role alone.
	Name string `json:"name,omitempty"`
	// Exact requires the whole name, case-sensitively. Default is a case-insensitive
	// substring match.
	Exact bool `json:"exact,omitempty"`
	// Nth picks the nth match, 1-based. Zero is the first.
	Nth int `json:"nth,omitempty"`
	// The states below are read from the browser's accessibility tree. An absent
	// state does not match false — a control that never reports "checked" is not a
	// checked control — except Disabled, where an absent value means enabled.
	Checked  *bool `json:"checked,omitempty"`
	Pressed  *bool `json:"pressed,omitempty"`
	Selected *bool `json:"selected,omitempty"`
	Expanded *bool `json:"expanded,omitempty"`
	Disabled *bool `json:"disabled,omitempty"`
	// Level matches a heading's level, or a listitem's, row's or treeitem's.
	Level *int `json:"level,omitempty"`
}

// GetByTextOptions narrows a text match.
type GetByTextOptions struct {
	// Exact requires the whole text, case-sensitively. Default is a case-insensitive
	// substring match.
	Exact bool `json:"exact,omitempty"`
}
