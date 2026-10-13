package mapper

import (
	"context"
	"fmt"
	"strings"
	"github.com/chromedp/chromedp"
	browser "agentbrowser/plugins/browser-chromedp"
	"agentbrowser/contracts"
)

var interactiveRoles = map[string]bool{
	"button": true, "link": true, "textbox": true, "checkbox": true,
	"radio": true, "combobox": true, "menuitem": true, "tab": true,
	"switch": true, "slider": true, "searchbox": true,
}

type ZeroDOMMapper struct {
	HandleMap map[string]int64
}

func NewZeroDOMMapper() *ZeroDOMMapper {
	return &ZeroDOMMapper{HandleMap: make(map[string]int64)}
}

// ElementResult represents an element from the JavaScript evaluation
type ElementResult struct {
	Role   string `json:"role"`
	Name   string `json:"name"`
	Handle string `json:"handle"`
}

func (m *ZeroDOMMapper) Map(ctx context.Context, tab contracts.Tab) (contracts.PageState, error) {
	ct := tab.(*browser.ChromedpTab)

	var url string
	url, err := chromedp.Run(ct.Ctx, chromedp.Location())
	if err != nil {
		return contracts.PageState{}, err
	}

	// Use JavaScript to get interactive elements
	var elements []ElementResult
	script := `
		function getInteractiveElements() {
			const interactiveTags = ['BUTTON', 'A', 'INPUT', 'TEXTAREA', 'SELECT'];
			const elements = [];
			const allElements = document.querySelectorAll('*');
			let handle = 0;
			
			allElements.forEach(el => {
				const tagName = el.tagName.toUpperCase();
				if (!interactiveTags.includes(tagName)) return;
				
				// Skip hidden elements
				if (el.offsetParent === null || el.style.display === 'none' || el.style.visibility === 'hidden') return;
				
				handle++;
				const role = el.getAttribute('role') || tagName.toLowerCase();
				const name = el.getAttribute('name') || el.getAttribute('aria-label') || el.getAttribute('placeholder') || el.textContent.trim() || '';
				
				if (name) {
					elements.push({
						role: role,
						name: name,
						handle: handle.toString()
					});
				}
			});
			
			return elements;
		}
		getInteractiveElements();
	`

	_, err = chromedp.Run(ct.Ctx, chromedp.Evaluate[[]ElementResult](script, chromedp.EvalIgnoreExceptions))
	if err != nil || elements == nil {
		// Return empty state if there's an error
		_ = err
	}

	m.HandleMap = make(map[string]int64)
	var contractElements []contracts.Element

	for i, e := range elements {
		m.HandleMap[e.Handle] = int64(i + 1)
		contractElements = append(contractElements, contracts.Element{
			Handle: e.Handle,
			Role:   e.Role,
			Name:   e.Name,
		})
	}

	var sb strings.Builder
	for _, e := range contractElements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}

	return contracts.PageState{
		URL:      url,
		Elements: contractElements,
		Tokens:   len(sb.String()) / 4,
	}, nil
}

func (m *ZeroDOMMapper) Diff(before, after contracts.PageState) contracts.PageDelta {
	beforeSet := map[string]contracts.Element{}
	for _, e := range before.Elements { beforeSet[e.Handle] = e }
	afterSet := map[string]contracts.Element{}
	for _, e := range after.Elements { afterSet[e.Handle] = e }

	var delta contracts.PageDelta
	for h, e := range afterSet {
		if _, ok := beforeSet[h]; !ok { delta.Added = append(delta.Added, e) }
	}
	for h, e := range beforeSet {
		if _, ok := afterSet[h]; !ok { delta.Removed = append(delta.Removed, e) }
	}
	return delta
}
