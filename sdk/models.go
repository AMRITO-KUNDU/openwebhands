package stagehand

import (
	"encoding/json"

	"openwebhands/contracts"
)

// The response models, field for field and tag for tag, are Stagehand's.
//
// Their Go SDK is generated from the v4 wire schema, so the JSON is snake_case
// on the wire (`action_description`, `input_tokens`) while the TypeScript SDK
// camel-cases it on the way in. A Go caller that ports from
// github.com/browserbase/stagehand/packages/sdk-go sees the same structs and the
// same JSON, which is the point: the output is the contract.

// Action is one thing that can be done to the page.
type Action = contracts.Action

// Snapshot is the page as data: the actions it offers, the tree it prints, and
// the text it shows.
type Snapshot = contracts.Snapshot

// ActResult is what Act returns.
type ActResult struct {
	Data     ActResultData           `json:"data"`
	Metadata StagehandResultMetadata `json:"metadata"`
}

// ActResultData is the body of an ActResult.
type ActResultData struct {
	ActionDescription string   `json:"action_description"`
	Actions           []Action `json:"actions"`
	Message           string   `json:"message"`
	Success           bool     `json:"success"`
}

// ObserveResult is what Observe returns.
type ObserveResult struct {
	Data     []Action                `json:"data"`
	Metadata StagehandResultMetadata `json:"metadata"`
}

// ExtractResult is what Extract returns. Data is the raw JSON so a caller can
// decode it into whatever type it asked for.
type ExtractResult struct {
	Data     json.RawMessage         `json:"data"`
	Metadata StagehandResultMetadata `json:"metadata"`
}

// ExtractResultOf is ExtractResult with Data decoded into T, which is what the
// generic Extract[T] returns.
type ExtractResultOf[T any] struct {
	Data     T                       `json:"data"`
	Metadata StagehandResultMetadata `json:"metadata"`
}

// StagehandResultMetadata accompanies every result.
type StagehandResultMetadata struct {
	ActionID *string `json:"action_id,omitempty"`

	// Cache reports whether server-side caching served this result. This build
	// never consults a cache, so it is always DISABLED.
	Cache CacheMetadata `json:"cache"`

	// Usage is the aggregate LLM usage for the operation. Nothing here runs
	// inference, so it is zeroed — which is exactly what Stagehand reports for an
	// operation that did not call a model.
	Usage StagehandResultUsage `json:"usage"`
}

// StagehandResultUsage is token accounting for one operation.
type StagehandResultUsage struct {
	CachedInputTokens int `json:"cached_input_tokens,omitempty"`
	InferenceTimeMs   int `json:"inference_time_ms,omitempty"`
	InputTokens       int `json:"input_tokens,omitempty"`
	OutputTokens      int `json:"output_tokens,omitempty"`
	ReasoningTokens   int `json:"reasoning_tokens,omitempty"`
}

// CacheMetadata is cache observability for one result.
type CacheMetadata struct {
	Count       *int               `json:"count,omitempty"`
	MissReason  *string            `json:"miss_reason,omitempty"`
	Status      CacheStatus        `json:"status"`
	Threshold   *int               `json:"threshold,omitempty"`
	TokensSaved *CacheTokenSavings `json:"tokens_saved,omitempty"`
}

// CacheTokenSavings is the LLM usage a cache hit avoided.
type CacheTokenSavings struct {
	InputTokens  int `json:"input_tokens,omitempty"`
	OutputTokens int `json:"output_tokens,omitempty"`
}

// CacheStatus says whether a cache served the result.
type CacheStatus string

const (
	CacheStatusDISABLED CacheStatus = "DISABLED"
	CacheStatusHIT      CacheStatus = "HIT"
	CacheStatusMISS     CacheStatus = "MISS"
)

// ModelConfig names the model to use for a call.
//
// It is carried for compatibility and passed through untouched: this build ships
// no model provider, so nothing reads it. The field exists so a caller ported
// from Stagehand compiles and so a wrapper can inspect it.
type ModelConfig struct {
	APIKey    *string           `json:"api_key,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	ModelName ModelName         `json:"model_name"`
}

// ModelName is a provider-qualified model name, e.g. "openai/gpt-5.4-mini".
type ModelName string

// VariableValue is one substitution value: a primitive, or an object with a
// description.
type VariableValue = any

// Variables are substituted into an instruction in %name% form. A value may be a
// primitive or an object with a description.
type Variables map[string]any

// Caching is the per-call cache setting.
type Caching struct {
	Enabled *bool `json:"enabled,omitempty"`
}

// StagehandMetrics is the token accounting for the whole session, in Stagehand's
// field names. Everything here is zero for the same reason Usage is: no
// inference runs in this process.
type StagehandMetrics struct {
	ActCachedInputTokens     float64 `json:"act_cached_input_tokens"`
	ActCompletionTokens      float64 `json:"act_completion_tokens"`
	ActInferenceTimeMs       float64 `json:"act_inference_time_ms"`
	ActPromptTokens          float64 `json:"act_prompt_tokens"`
	ActReasoningTokens       float64 `json:"act_reasoning_tokens"`
	ExtractCachedInputTokens float64 `json:"extract_cached_input_tokens"`
	ExtractCompletionTokens  float64 `json:"extract_completion_tokens"`
	ExtractInferenceTimeMs   float64 `json:"extract_inference_time_ms"`
	ExtractPromptTokens      float64 `json:"extract_prompt_tokens"`
	ExtractReasoningTokens   float64 `json:"extract_reasoning_tokens"`
	ObserveCachedInputTokens float64 `json:"observe_cached_input_tokens"`
	ObserveCompletionTokens  float64 `json:"observe_completion_tokens"`
	ObserveInferenceTimeMs   float64 `json:"observe_inference_time_ms"`
	ObservePromptTokens      float64 `json:"observe_prompt_tokens"`
	ObserveReasoningTokens   float64 `json:"observe_reasoning_tokens"`
}

// LoadState is a document readiness state to wait for.
type LoadState string

const (
	LoadStateLoad             LoadState = "load"
	LoadStateDOMContentLoaded LoadState = "domcontentloaded"
	LoadStateNetworkIdle      LoadState = "networkidle"
)

// newMetadata is the metadata every result carries.
func newMetadata() StagehandResultMetadata {
	return StagehandResultMetadata{
		Cache: CacheMetadata{Status: CacheStatusDISABLED},
		Usage: StagehandResultUsage{},
	}
}
