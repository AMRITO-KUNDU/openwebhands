package mapper

import (
	"context"
	"testing"

	"openwebhands/contracts"
)

func TestResolvePrefersExactActionableARIAOptionOverWrapper(t *testing.T) {
	const target = "Netaji Subhash Chandra Bose International Airport CCU"
	m := NewZeroDOMMapper("")
	m.lastLook = map[string]contracts.Element{
		"airport-option": {Handle: "airport-option", Role: "option", Name: target},
		"option-wrapper": {Handle: "option-wrapper", Role: "generic", Name: target},
	}

	got, err := m.Resolve(context.Background(), &deepScanTestTab{}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 1 || got[0].Handle != "airport-option" {
		t.Fatalf("Resolve(%q) = %+v, want the exact actionable option, not its wrapper", target, got)
	}
}

func TestResolveFindsExactARIAOptionBeforeSharedWordDistractors(t *testing.T) {
	const target = "Netaji Subhash Chandra Bose International Airport"
	m := NewZeroDOMMapper("")
	flightTab := deepLink("International flights from India", "Main", "#flight-tab")
	flightTab.Role = "tab"
	footerButton := deepLink("International sites", "Footer", "#international-sites")
	footerButton.Role = "button"
	airport := deepLink(target, "Airport suggestions", "#airport-option")
	airport.Role = "option"

	got, err := m.Resolve(context.Background(), &deepScanTestTab{elements: []contracts.DeepElement{flightTab, footerButton, airport}}, target)
	if err != nil {
		t.Fatalf("Resolve(%q): %v", target, err)
	}
	if len(got) != 1 || got[0].Role != "option" || got[0].Name != target {
		t.Fatalf("Resolve(%q) = %+v, want only the exact airport option", target, got)
	}
}
