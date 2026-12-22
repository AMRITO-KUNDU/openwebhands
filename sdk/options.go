package openwebhands

// The option structs are Client's, field for field, minus the ones this build
// cannot honour. LaunchLocalBrowser still returns an error naming a launch option
// it cannot implement, because those are cheap to accept and reject; the model
// fields are gone outright, because a field nothing reads is a lie about what the
// process can do.

// IgnoreDefaultArgs selects which of Client's default Chrome arguments to omit.
type IgnoreDefaultArgs struct {
	All  bool
	Args []string
}

// LocalProxyConfig configures an upstream proxy for a local browser.
type LocalProxyConfig struct {
	Server   string
	Bypass   string
	Username string
	Password string
}

// LocalViewport configures the initial local browser viewport.
type LocalViewport struct {
	Width  int
	Height int
}

// LocalBrowserLaunchOptions configures LaunchLocalBrowser.
type LocalBrowserLaunchOptions struct {
	Args                []string
	ExecutablePath      string
	Port                int
	UserDataDir         string
	PreserveUserDataDir bool
	Headless            bool
	Devtools            bool
	ChromiumSandbox     *bool
	IgnoreDefaultArgs   *IgnoreDefaultArgs
	Proxy               *LocalProxyConfig
	Locale              string
	Viewport            *LocalViewport
	DeviceScaleFactor   *float64
	HasTouch            bool
	IgnoreHTTPSErrors   bool
	DownloadsPath       string
	AcceptDownloads     *bool
	KeepAlive           bool
}

// CreateOptions configures Client over a launched Browser.
//
// There is no APIKey, Model or Generate field, and there will not be: this
// process has no model provider, and act/observe/extract answer deterministically
// from the page. A field that a caller sets and nothing reads is worse than no
// field, because it reads as a capability.
type CreateOptions struct {
	Browser *Browser

	// DOMSettleTimeoutMs bounds one act/observe/extract call. Zero means 45s.
	DOMSettleTimeoutMs *int
}

// ActOptions configures one Act call.
type ActOptions struct {
	Page           *Page
	Timeout        *float64
	Variables      Variables
	Locator        *PageLocator
	IgnoreLocators []*PageLocator
}

// ObserveOptions configures one Observe call.
type ObserveOptions struct {
	Page           *Page
	Timeout        *float64
	Variables      Variables
	Locator        *PageLocator
	IgnoreLocators []*PageLocator
}

// ExtractOptions configures one Extract call.
type ExtractOptions struct {
	Page           *Page
	Screenshot     *bool
	Timeout        *float64
	Locator        *PageLocator
	IgnoreLocators []*PageLocator
}

// PageNavigationOptions configures a navigation.
type PageNavigationOptions struct {
	Timeout   *int       `json:"timeout,omitempty"`
	WaitUntil *LoadState `json:"wait_until,omitempty"`
}

// PageReloadOptions configures a reload.
type PageReloadOptions struct {
	Timeout   *int       `json:"timeout,omitempty"`
	WaitUntil *LoadState `json:"wait_until,omitempty"`
}

// PageWaitForSelectorOptions configures a selector wait.
type PageWaitForSelectorOptions struct {
	State   *string `json:"state,omitempty"`
	Timeout *int    `json:"timeout,omitempty"`
}

// ScreenshotOptions configures a screenshot.
type ScreenshotOptions struct {
	FullPage *bool    `json:"full_page,omitempty"`
	Quality  *int     `json:"quality,omitempty"`
	Timeout  *float64 `json:"timeout,omitempty"`
	Type     *string  `json:"type,omitempty"`
}

// LocatorClickOptions configures a click.
type LocatorClickOptions struct {
	Button     *string  `json:"button,omitempty"`
	ClickCount *int     `json:"click_count,omitempty"`
	Delay      *float64 `json:"delay,omitempty"`
	Force      *bool    `json:"force,omitempty"`
	Modifiers  []string `json:"modifiers,omitempty"`
	Timeout    *float64 `json:"timeout,omitempty"`
}

// LocatorFillOptions configures a fill.
type LocatorFillOptions struct {
	Force   *bool    `json:"force,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
}

// LocatorPressOptions configures a key press.
type LocatorPressOptions struct {
	Delay   *float64 `json:"delay,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
}

// LocatorSelectOptionOptions configures a select.
type LocatorSelectOptionOptions struct {
	Force   *bool    `json:"force,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
}

// LocatorWaitForOptions configures a locator wait.
type LocatorWaitForOptions struct {
	State   *string  `json:"state,omitempty"`
	Timeout *float64 `json:"timeout,omitempty"`
}
