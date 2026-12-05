package stagehand

import "openwebhands/contracts"

// The vocabulary is Stagehand's, on purpose: a caller porting from the TypeScript
// library should not have to relearn the shapes. Where the two differ, the
// difference is stated in a comment rather than hidden behind a nicer name.

// Action is one thing that can be done to the page.
type Action = contracts.Action

// Snapshot is one look at a page: where it is, what it says, what it offers.
type Snapshot = contracts.Snapshot

// SnapshotElement is one control the snapshot kept.
type SnapshotElement = contracts.SnapshotElement

// Env is where the browser runs. Stagehand has two; this build ships LOCAL and
// says so rather than pretending: BROWSERBASE needs a cloud account and a
// provider client that is not in this repository.
type Env string

const (
	// Local runs Chrome or Chromium on this machine.
	Local Env = "LOCAL"
	// Browserbase is accepted as a value and refused at Init with a clear
	// message, so a caller's configuration fails loudly instead of silently
	// running somewhere it did not ask for.
	Browserbase Env = "BROWSERBASE"
)

// ModelConfiguration is Stagehand's model selector, kept for parity.
//
// It is inert on its own: this package ships no model provider, because the
// product is the hands and the calling agent is the brain. A configuration only
// does something when a Model is injected with WithModel, and then it is passed
// to that model verbatim.
type ModelConfiguration struct {
	ModelName string `json:"modelName"`
	APIKey    string `json:"apiKey,omitempty"`
	BaseURL   string `json:"baseURL,omitempty"`
}

// VariableValue is a value substituted into an instruction, in %name% form.
type VariableValue = any

// ActResult is what Act returns, in Stagehand's shape.
type ActResult struct {
	Success           bool     `json:"success"`
	Message           string   `json:"message"`
	ActionDescription string   `json:"actionDescription"`
	Actions           []Action `json:"actions"`
}

// ActOptions configures one Act call.
type ActOptions struct {
	// Model is the model to use for this call, when a Model is injected.
	Model *ModelConfiguration `json:"model,omitempty"`
	// Variables are substituted into the instruction before it is read, and are
	// never sent anywhere: substitution happens in this process.
	Variables map[string]VariableValue `json:"variables,omitempty"`
	// TimeoutMS bounds the call. Zero means the instance default.
	TimeoutMS int `json:"timeout,omitempty"`
}

// ObserveOptions configures one Observe call.
type ObserveOptions struct {
	Model           *ModelConfiguration      `json:"model,omitempty"`
	Variables       map[string]VariableValue `json:"variables,omitempty"`
	TimeoutMS       int                      `json:"timeout,omitempty"`
	Selector        string                   `json:"selector,omitempty"`
	IgnoreSelectors []string                 `json:"ignoreSelectors,omitempty"`
	// Limit caps how many actions come back. Zero means ten, which is what a
	// caller can actually weigh up in one read.
	Limit int `json:"limit,omitempty"`
}

// ExtractOptions configures one Extract call.
type ExtractOptions struct {
	Model     *ModelConfiguration      `json:"model,omitempty"`
	Variables map[string]VariableValue `json:"variables,omitempty"`
	TimeoutMS int                      `json:"timeout,omitempty"`
	Selector  string                   `json:"selector,omitempty"`
}

// ExtractResult is what Extract returns: the data, and the material it came
// from, so a caller's own model can check the work.
type ExtractResult struct {
	Instruction string         `json:"instruction"`
	URL         string         `json:"url"`
	Title       string         `json:"title"`
	Data        map[string]any `json:"data"`
	// Material is the page text the extraction read. Without a model, this is
	// the useful half: the caller's model gets the material and fills the schema
	// itself, which is the whole point of not being the brain.
	Material string `json:"material,omitempty"`
	// Missing names the schema fields nothing on the page answered.
	Missing []string `json:"missing,omitempty"`
}

// AgentConfig configures an agent instance.
type AgentConfig struct {
	Model        *ModelConfiguration      `json:"model,omitempty"`
	Mode         string                   `json:"mode,omitempty"`
	SystemPrompt string                   `json:"systemPrompt,omitempty"`
	MaxSteps     int                      `json:"maxSteps,omitempty"`
	Variables    map[string]VariableValue `json:"variables,omitempty"`
}

// AgentResult is what one Execute returns.
type AgentResult struct {
	Success bool     `json:"success"`
	Message string   `json:"message"`
	Actions []Action `json:"actions"`
	Steps   int      `json:"steps"`
	// Plan is the step list the run followed. With no model it is the task split
	// on its own conjunctions, which is honest about what a deterministic agent
	// can and cannot do.
	Plan []string `json:"plan"`
}
