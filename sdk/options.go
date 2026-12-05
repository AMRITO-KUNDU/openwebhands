package stagehand

import "context"

// The option structs are Stagehand's, field for field. Fields this build cannot
// honour are still declared, so ported code compiles, and LaunchLocalBrowser
// returns an error naming the ones it cannot implement rather than silently
// ignoring them.

// IgnoreDefaultArgs selects which of Stagehand's default Chrome arguments to omit.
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

// LLMGenerateFunc lets a caller supply generation. Accepted for compatibility;
// nothing in this build calls it, because nothing here runs inference.
type LLMGenerateFunc func(context.Context, any) (any, error)

// CreateOptions configures Stagehand over a factory-created Browser handle.
type CreateOptions struct {
	Browser *Browser

	// APIKey, APIURL and Model are Stagehand's model wiring. They are carried
	// through untouched and never read: this process has no model provider, and
	// act/observe/extract answer deterministically from the page.
	APIKey *string
	APIURL *string
	Model  *ModelConfig

	Cache              *Caching
	DOMSettleTimeoutMs *int
	Generate           LLMGenerateFunc
	SelfHeal           *bool
	SystemPrompt       *string
}

// StagehandClientActOptions configures one Act call.
type StagehandClientActOptions struct {
	Page           *Page
	Cache          *Caching
	Model          *ModelConfig
	Timeout        *float64
	Variables      Variables
	Locator        *PageLocator
	IgnoreLocators []*PageLocator
}

// StagehandClientObserveOptions configures one Observe call.
type StagehandClientObserveOptions struct {
	Page           *Page
	Cache          *Caching
	Model          *ModelConfig
	Timeout        *float64
	Variables      Variables
	Locator        *PageLocator
	IgnoreLocators []*PageLocator
}

// StagehandClientExtractOptions configures one Extract call.
type StagehandClientExtractOptions struct {
	Page           *Page
	Cache          *Caching
	Model          *ModelConfig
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

// PageWaitForLoadStateOptions configures a load-state wait.
type PageWaitForLoadStateOptions struct {
	Timeout *int `json:"timeout,omitempty"`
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
