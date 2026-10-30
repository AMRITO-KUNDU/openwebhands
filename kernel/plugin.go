package kernel

import (
	"context"
	"openwebhands/contracts"
)

type Plugin interface {
	Name() string
	Manifest() contracts.Manifest
	Init(ctx context.Context, deps Dependencies) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Dependencies is a shared wiring container for trusted in-process plugins.
// It is not a sandbox or per-plugin permission boundary; expose only the
// narrow contracts needed by each implementation.
type Dependencies struct {
	Browser    contracts.Browser
	Mapper     contracts.PageMapper
	Dispatcher contracts.ActionDispatcher
	LLM        contracts.LLM
	// Extractor turns a page's HTML into the content a person would read. It is a
	// part: swap the plugin, and the mapper needs no change.
	Extractor contracts.Extractor
	// PDFReader turns a PDF into text. A PDF is not HTML: Chrome's viewer exposes
	// nothing to the page, so this cannot be done by looking at the page.
	PDFReader contracts.PDFReader
	// Captcha answers a human-verification challenge where the caller has a
	// solver account, and reports it where they do not.
	Captcha  contracts.Captcha
	Bus      contracts.EventBus
	Tab      contracts.Tab
	Session  contracts.SessionStore
	Observer contracts.Observer
	// Recorder captures a session to a file, for the run nobody was watching.
	Recorder contracts.Recorder
	// Workspaces hands each client its own isolated tab/mapper/dispatcher.
	Workspaces contracts.WorkspacePool
}
