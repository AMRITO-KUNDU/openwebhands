package mapper

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"openwebhands/contracts"
)

// TestRefsAreStableButNeverReusedAcrossPages locks in the ref model: refs remain
// stable on a page, while an old page's handle cannot alias a new page's control.
func TestRefsAreStableButNeverReusedAcrossPages(t *testing.T) {
	m := NewZeroDOMMapper("")
	m.syncPage("https://a")

	if got := m.refFor("username"); got != "1" {
		t.Fatalf("first ref = %q, want 1", got)
	}
	if got := m.refFor("password"); got != "2" {
		t.Fatalf("second ref = %q, want 2", got)
	}
	// Same page: refs persist.
	m.syncPage("https://a")
	if got := m.refFor("username"); got != "1" {
		t.Fatalf("ref after same-URL sync = %q, want 1 (stable)", got)
	}
	// New page: old handles leave the active map, and new handles get new numbers.
	m.HandleMap["1"] = "old-page-locator"
	m.syncPage("https://b")
	if _, ok := m.HandleMap["1"]; ok {
		t.Fatal("old page handle 1 is still in the action map after navigation")
	}
	if _, ok := m.Locator("1"); ok {
		t.Fatal("old page handle 1 is still active after navigation")
	}
	if got := m.refFor("username"); got != "3" {
		t.Fatalf("ref after new-URL sync = %q, want 3 (not recycled)", got)
	}
	if got := m.refFor("password"); got != "4" {
		t.Fatalf("second ref after new page = %q, want 4", got)
	}
}

// TestDiffByRoleName covers the delta keying used by delta-only responses.
func TestDiffByRoleName(t *testing.T) {
	m := NewZeroDOMMapper("")
	before := []contracts.Element{
		{Handle: "1", Role: "button", Name: "Go"},
		{Handle: "2", Role: "textbox", Name: "Email", Value: ""},
	}
	after := []contracts.Element{
		{Handle: "1", Role: "textbox", Name: "Email", Value: "x"},
		{Handle: "2", Role: "button", Name: "Submit"},
	}
	d := m.Diff(
		contracts.PageState{URL: "https://a", Elements: before},
		contracts.PageState{URL: "https://b", Elements: after},
	)
	if len(d.Added) != 1 || d.Added[0].Name != "Submit" {
		t.Errorf("Added = %+v, want one 'Submit'", d.Added)
	}
	if len(d.Removed) != 1 || d.Removed[0].Name != "Go" {
		t.Errorf("Removed = %+v, want one 'Go'", d.Removed)
	}
	if len(d.Changed) != 1 || d.Changed[0].Value != "x" {
		t.Errorf("Changed = %+v, want one with value x", d.Changed)
	}
	if d.FromURL != "https://a" || d.ToURL != "https://b" {
		t.Errorf("URLs = %q -> %q", d.FromURL, d.ToURL)
	}
}

type deepScanTestTab struct {
	contracts.Tab
	elements []contracts.DeepElement
}

func (t *deepScanTestTab) DeepScan(context.Context) ([]contracts.DeepElement, error) {
	return t.elements, nil
}

func deepLink(name, contextName, selector string) contracts.DeepElement {
	return contracts.DeepElement{
		Role: "link", Name: name, Context: contextName,
		Path: contracts.DeepPath{Steps: []contracts.DeepStep{{T: "e", S: selector}}},
	}
}

func TestFindReturnsAllMatchesBeyondFormerLimit(t *testing.T) {
	elements := make([]contracts.DeepElement, 40)
	for i := range elements {
		elements[i] = deepLink(fmt.Sprintf("Continue %02d", i), "Main", fmt.Sprintf("#continue-%02d", i))
	}
	tab := &deepScanTestTab{elements: elements}
	got, err := NewZeroDOMMapper("").Find(context.Background(), tab, "Continue", "text")
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(got) != len(elements) {
		t.Fatalf("Find returned %d matches, want all %d so ambiguity remains visible", len(got), len(elements))
	}
}

func TestFindMatchesAccessibleNamesInMultipleScripts(t *testing.T) {
	elements := []contracts.DeepElement{
		deepLink("次へ進む", "購入手続き", "#next-ja"),
		deepLink("जारी रखें", "चेकआउट", "#next-hi"),
		deepLink("إرسال الطلب", "الدفع", "#submit-ar"),
	}
	tab := &deepScanTestTab{elements: elements}
	for _, tc := range []struct{ query, want string }{
		{"次へ", "次へ進む"},
		{"जारी", "जारी रखें"},
		{"إرسال", "إرسال الطلب"},
	} {
		got, err := NewZeroDOMMapper("").Find(context.Background(), tab, tc.query, "text")
		if err != nil {
			t.Fatalf("Find(%q): %v", tc.query, err)
		}
		if len(got) != 1 || got[0].Name != tc.want {
			t.Errorf("Find(%q) = %+v, want one match named %q", tc.query, got, tc.want)
		}
	}
}

func TestResolvePrefersExactCurrentLookNameOverSubstringMatches(t *testing.T) {
	const target = "Saturday, November 14, 2026"
	m := NewZeroDOMMapper("")
	m.lastLook = map[string]contracts.Element{
		"date-cell":    {Handle: "date-cell", Role: "gridcell", Name: target},
		"date-14":      {Handle: "date-14", Role: "button", Name: target},
		"date-generic": {Handle: "date-generic", Role: "generic", Name: target},
	}
	elements := make([]contracts.DeepElement, 13)
	for i := range elements {
		elements[i] = deepLink("14", "Date picker", fmt.Sprintf("#day-14-%02d", i))
		elements[i].Role = "button"
	}
	elements = append(elements, deepLink("Dekeling Hotel ₹2,214", "Results", "#hotel-price"))
	got, err := m.Resolve(context.Background(), &deepScanTestTab{elements: elements}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 1 || got[0].Handle != "date-14" {
		t.Fatalf("Resolve(%q) = %+v, want the one exact currently observed button", target, got)
	}
}

func TestResolveKeepsDuplicateExactActionableNamesAmbiguous(t *testing.T) {
	const target = "Done"
	m := NewZeroDOMMapper("")
	m.lastLook = map[string]contracts.Element{
		"done-1": {Handle: "done-1", Role: "button", Name: target},
		"done-2": {Handle: "done-2", Role: "button", Name: target},
	}
	got, err := m.Resolve(context.Background(), &deepScanTestTab{}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 2 {
		t.Fatalf("Resolve(%q) = %+v, want both exact buttons so the caller can refuse an ambiguity", target, got)
	}
}

func TestResolvePrefersDeepPathForObservedGenericClickTarget(t *testing.T) {
	const target = "Close"
	m := NewZeroDOMMapper("")
	m.lastLook = map[string]contracts.Element{
		"ax-close": {Handle: "ax-close", Role: "generic", Name: target},
	}
	deep := deepLink(target, "Modal", "#modal-footer > p")
	deep.Role = "p"
	tab := &deepScanTestTab{elements: []contracts.DeepElement{deep}}

	got, err := m.Resolve(context.Background(), tab, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 1 || got[0].Handle == "ax-close" {
		t.Fatalf("Resolve(%q) = %+v, want one deep DOM target rather than an AX generic locator", target, got)
	}
	locator, ok := m.Locator(got[0].Handle)
	if !ok || !strings.HasPrefix(locator, contracts.DeepPrefix) || !strings.Contains(locator, "#modal-footer") {
		t.Fatalf("locator = %q, found=%v; want a deep locator for the modal footer", locator, ok)
	}
}

func TestResolveKeepsDuplicateDeepGenericClickTargetsAmbiguous(t *testing.T) {
	const target = "Close"
	m := NewZeroDOMMapper("")
	m.lastLook = map[string]contracts.Element{
		"ax-close": {Handle: "ax-close", Role: "generic", Name: target},
	}
	one := deepLink(target, "Dialog one", "#dialog-one .close")
	one.Role = "p"
	two := deepLink(target, "Dialog two", "#dialog-two .close")
	two.Role = "p"
	tab := &deepScanTestTab{elements: []contracts.DeepElement{one, two}}

	got, err := m.Resolve(context.Background(), tab, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 2 {
		t.Fatalf("Resolve(%q) = %+v, want both deep targets so the caller can refuse ambiguity", target, got)
	}
}

func TestResolveDoesNotUseSingleSharedWordForLongMissingTarget(t *testing.T) {
	const target = "Netaji Subhash Chandra Bose International Airport"
	m := NewZeroDOMMapper("")
	distractor := deepLink("International sites", "Footer", "#international-sites")
	distractor.Role = "button"
	m.lastLook = map[string]contracts.Element{
		"international-sites": {Handle: "international-sites", Role: "button", Name: distractor.Name},
	}

	got, err := m.Resolve(context.Background(), &deepScanTestTab{elements: []contracts.DeepElement{distractor}}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 0 {
		t.Fatalf("Resolve(%q) = %+v, want no match rather than an unrelated control sharing only 'International'", target, got)
	}
}

func TestResolveStillMatchesShortDescriptionFallback(t *testing.T) {
	const target = "the Email field"
	m := NewZeroDOMMapper("")
	field := deepLink("Email", "Form", "#email")
	field.Role = "textbox"
	got, err := m.Resolve(context.Background(), &deepScanTestTab{elements: []contracts.DeepElement{field}}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 1 || got[0].Name != "Email" {
		t.Fatalf("Resolve(%q) = %+v, want the one described email field", target, got)
	}
}

func TestHealUsesContextAndRefusesAmbiguity(t *testing.T) {
	old := contracts.Element{Handle: "old", Role: "link", Name: "Continue", Attrs: map[string]string{"context": "Main"}}
	m := NewZeroDOMMapper("")
	m.remember([]contracts.Element{old})

	// Identically named footer controls are not interchangeable with the one in
	// the Main landmark, so the role+context pair must select the right target.
	tab := &deepScanTestTab{elements: []contracts.DeepElement{
		deepLink("Continue", "Footer", "#footer-continue"),
		deepLink("Continue", "Main", "#main-continue"),
	}}
	h, ok := m.Heal(context.Background(), tab, "old")
	if !ok || h == "" {
		t.Fatalf("Heal() = (%q, %v), want unique context match", h, ok)
	}
	locator, found := m.Locator(h)
	if !found || !strings.Contains(locator, "#main-continue") {
		t.Fatalf("healed locator = %q, found=%v; want Main target", locator, found)
	}

	// Two matches in the same context are still ambiguous: recovery must not
	// choose whichever item happened to occur first in the scan.
	m2 := NewZeroDOMMapper("")
	m2.remember([]contracts.Element{old})
	tab.elements = []contracts.DeepElement{
		deepLink("Continue", "Main", "#main-one"),
		deepLink("Continue", "Main", "#main-two"),
	}
	if h, ok := m2.Heal(context.Background(), tab, "old"); ok {
		t.Fatalf("Heal() = (%q, true), want refusal for ambiguous matches", h)
	}
}

func TestSyncPageClearsOldRecoveryMetadata(t *testing.T) {
	m := NewZeroDOMMapper("")
	m.lastURL = "https://example.test/old"
	m.remember([]contracts.Element{{Handle: "1", Role: "link", Name: "Old page link"}})
	m.syncPage("https://example.test/new")
	if _, ok := m.refMeta["1"]; ok {
		t.Fatal("old-page recovery metadata survived navigation")
	}
}
