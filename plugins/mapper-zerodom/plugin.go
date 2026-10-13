package mapper

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"github.com/go-rod/rod"
	browser "agentbrowser/plugins/browser-lightpanda"
	"agentbrowser/contracts"
)

// interactiveRoles defines which element roles/tags are considered interactive
var interactiveRoles = map[string]bool{
	"button": true, "link": true, "textbox": true, "checkbox": true,
	"radio": true, "combobox": true, "menuitem": true, "tab": true,
	"switch": true, "slider": true, "searchbox": true,
	"a": true, "input": true, "textarea": true, "select": true,
}

// pinchtabElement represents an element from PinchTab's /snapshot endpoint
type pinchtabElement struct {
	Ref     string `json:"ref"`
	Role    string `json:"role"`
	Name    string `json:"name"`
	Text    string `json:"text"`
	Tag     string `json:"tag"`
	Checked bool   `json:"checked"`
	Value   string `json:"value"`
}

// pinchtabSnapshotResponse represents the response from PinchTab /snapshot endpoint
type pinchtabSnapshotResponse struct {
	URL      string           `json:"url"`
	Title    string           `json:"title"`
	Elements []pinchtabElement `json:"elements"`
}

// ZeroDOMMapper implements contracts.PageMapper
type ZeroDOMMapper struct {
	PinchTabURL string
	HandleMap   map[string]string
	PinchtabRefs map[string]bool
	httpClient  *http.Client
}

// NewZeroDOMMapper creates a new ZeroDOMMapper
func NewZeroDOMMapper(pinchtabURL string) *ZeroDOMMapper {
	return &ZeroDOMMapper{
		PinchTabURL: pinchtabURL,
		HandleMap:   make(map[string]string),
		PinchtabRefs: make(map[string]bool),
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// callPinchTab calls the PinchTab /snapshot endpoint
func (m *ZeroDOMMapper) callPinchTab(ctx context.Context, filter string, format string) (*pinchtabSnapshotResponse, error) {
	url := fmt.Sprintf("%s/snapshot?filter=%s&format=%s", m.PinchTabURL, filter, format)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pinchtab returned status %d", resp.StatusCode)
	}
	var result pinchtabSnapshotResponse
	_ = result
	return nil, fmt.Errorf("pinchtab not yet integrated - using rod fallback")
}

// Map gets interactive elements and applies ZeroDOM filtering
func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
	lightpandaTab, ok := tab.(*browser.LightpandaTab)
	if !ok {
		return contracts.PageState{}, fmt.Errorf("tab is not a LightpandaTab")
	}

	snapshot, err := m.callPinchTab(ctx, "interactive", "compact")
	if err == nil && snapshot != nil {
		m.HandleMap = make(map[string]string)
		m.PinchtabRefs = make(map[string]bool)
		var contractElements []contracts.Element
		handle := 0
		for _, el := range snapshot.Elements {
			if !interactiveRoles[el.Role] && !interactiveRoles[el.Tag] {
				continue
			}
			name := el.Name
			if name == "" {
				name = el.Text
			}
			if name == "" {
				name = el.Value
			}
			if name == "" {
				continue
			}
			handle++
			handleStr := fmt.Sprintf("%d", handle)
			m.HandleMap[handleStr] = el.Ref
			m.PinchtabRefs[el.Ref] = true
			contractElements = append(contractElements, contracts.Element{
				Handle: handleStr,
				Role:   el.Role,
				Name:   name,
				Attrs:  map[string]string{"ref": el.Ref},
			})
		}
		var sb strings.Builder
		for _, e := range contractElements {
			sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
		}
		return contracts.PageState{
			URL:      snapshot.URL,
			Title:    snapshot.Title,
			Elements: contractElements,
			Tokens:   len(sb.String()) / 4,
		}, nil
	}
	return m.mapWithRod(ctx, lightpandaTab)
}

// mapWithRod uses rod to extract elements as a fallback
func (m *ZeroDOMMapper) mapWithRod(ctx context.Context, lightpandaTab *browser.LightpandaTab) (contracts.PageState, error) {
	m.HandleMap = make(map[string]string)
	m.PinchtabRefs = make(map[string]bool)

	url, err := lightpandaTab.URL(ctx)
	if err != nil {
		return contracts.PageState{}, err
	}
	info := lightpandaTab.Page.MustInfo()
	title := info.Title

	elements, err := lightpandaTab.Page.Elements("*")
	if err != nil {
		return contracts.PageState{}, err
	}

	var contractElements []contracts.Element
	handle := 0

	for _, el := range elements {
		node, err := el.Describe(0, true)
		if err != nil {
			continue
		}
		role := node.NodeName
		tag := node.LocalName
		if !interactiveRoles[role] && !interactiveRoles[tag] {
			continue
		}
		name := getElementName(el)
		if name == "" {
			continue
		}
		xpath := el.MustGetXPath(true)
		handle++
		handleStr := fmt.Sprintf("%d", handle)
		m.HandleMap[handleStr] = xpath
		m.PinchtabRefs[handleStr] = true

		contractElements = append(contractElements, contracts.Element{
			Handle: handleStr,
			Role:   role,
			Name:   name,
			Value:  node.NodeValue,
			Attrs:  map[string]string{"xpath": xpath},
		})
	}

	var sb strings.Builder
	for _, e := range contractElements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}

	return contracts.PageState{
		URL:      url,
		Title:    title,
		Elements: contractElements,
		Tokens:   len(sb.String()) / 4,
	}, nil
}

// getElementName extracts a human-readable name from an element
func getElementName(el *rod.Element) string {
	if name, err := el.Attribute("name"); err == nil && name != nil && *name != "" {
		return *name
	}
	if name, err := el.Attribute("aria-label"); err == nil && name != nil && *name != "" {
		return *name
	}
	if name, err := el.Attribute("placeholder"); err == nil && name != nil && *name != "" {
		return *name
	}
	if name, err := el.Attribute("value"); err == nil && name != nil && *name != "" {
		return *name
	}
	if name, err := el.Attribute("title"); err == nil && name != nil && *name != "" {
		return *name
	}
	if text, err := el.Text(); err == nil && text != "" {
		return text
	}
	if html, err := el.HTML(); err == nil && html != "" {
		return html
	}
	return ""
}

// Diff computes the difference between two page states
func (m *ZeroDOMMapper) Diff(before, after contracts.PageState) contracts.PageDelta {
	beforeSet := map[string]contracts.Element{}
	for _, e := range before.Elements {
		beforeSet[e.Handle] = e
	}
	afterSet := map[string]contracts.Element{}
	for _, e := range after.Elements {
		afterSet[e.Handle] = e
	}
	var delta contracts.PageDelta
	for h, e := range afterSet {
		if _, ok := beforeSet[h]; !ok {
			delta.Added = append(delta.Added, e)
		}
	}
	for h, e := range beforeSet {
		if _, ok := afterSet[h]; !ok {
			delta.Removed = append(delta.Removed, e)
		}
	}
	return delta
}

// GetPinchtabRef returns the PinchTab reference or XPath for a given handle
func (m *ZeroDOMMapper) GetPinchtabRef(handle string) (string, bool) {
	ref, ok := m.HandleMap[handle]
	return ref, ok
}
