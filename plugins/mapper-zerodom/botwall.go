package mapper

import (
	"strings"
)

// Detecting an access-control page.
//
// A challenge is not a page to work around. When one is recognised the caller is
// told to stop, because the alternative — retrying, disguising, solving — is the
// behaviour this project refuses.

// botWall reports whether this is a bot-protection interstitial rather than the
// page the caller asked for.
//
// Returning the challenge page as though it were the site is worse than failing:
// an agent reads "Just a moment..." and believes it has the content, then reasons
// from nothing. Naming it turns a silently wrong answer into a clear one, and it
// is the honest thing to do — defeating the check is a different matter and is
// deliberately not attempted.
//
// Titles are checked first because they are unambiguous; the body checks are
// narrow enough not to fire on an ordinary page.
func botWall(title, body string) string {
	t := strings.ToLower(strings.TrimSpace(title))
	switch {
	case strings.Contains(t, "just a moment"):
		return "Cloudflare's browser check"
	case strings.Contains(t, "attention required"):
		return "Cloudflare's block page"
	case strings.Contains(t, "sorry"):
		return "Google's bot check"
	case strings.Contains(t, "are you a robot"), strings.Contains(t, "verify you are human"):
		return "a human check"
	case strings.Contains(t, "access denied"), strings.Contains(t, "forbidden"), strings.Contains(t, "403"):
		return "an access denial"
	}
	b := strings.ToLower(body)
	switch {
	case strings.Contains(b, "checking your browser before accessing"):
		return "Cloudflare's browser check"
	case strings.Contains(b, "enable javascript and cookies to continue"):
		return "a JavaScript and cookie check"
	case strings.Contains(b, "unusual traffic from your computer network"):
		return "Google's bot check"
	case strings.Contains(b, "access denied"), strings.Contains(b, "access denial"),
		strings.Contains(b, "403 forbidden"), strings.Contains(b, "forbidden"),
		strings.Contains(b, "request blocked"), strings.Contains(b, "you do not have permission"),
		strings.Contains(b, "not authorized to access"):
		return "an access denial"
	}
	return ""
}
