package mapper

import "testing"

func TestBotWallRecognizesAccessDenials(t *testing.T) {
	cases := []struct {
		name, title, body string
	}{
		{name: "access denied title", title: "Access Denied"},
		{name: "forbidden title", title: "403 Forbidden"},
		{name: "blocked request body", title: "Example", body: "Request blocked"},
		{name: "forbidden body", title: "Example", body: "Forbidden"},
		{name: "permission denied body", title: "Example", body: "You do not have permission to view this page"},
		{name: "unauthorized body", title: "Example", body: "You are not authorized to access this resource"},
		{name: "access denial body", title: "Example", body: "Access denial"},
		{name: "bot check body", title: "Example", body: "Unusual traffic from your computer network"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := botWall(tc.title, tc.body); got == "" {
				t.Fatalf("botWall(%q, %q) did not recognize the access-control page", tc.title, tc.body)
			}
		})
	}
}

func TestBotWallIgnoresOrdinaryPage(t *testing.T) {
	if got := botWall("Example", "A page about ordinary browser settings."); got != "" {
		t.Fatalf("botWall classified ordinary page content as an access control: %q", got)
	}
}
