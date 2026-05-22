package ai

type API string

type ProviderID string

type MessageRole string

type Capability string

type StopReason string

type ImagesStopReason string

type ThinkingLevel string

type ModelThinkingLevel string

type CacheRetention string

type Transport string

type ContentBlockType string

const (
	OpenAICompletionsAPI    API = "openai-completions"
	OpenAIResponsesAPI      API = "openai-responses"
	OpenAICodexResponsesAPI API = "openai-codex-responses"
	AnthropicMessagesAPI    API = "anthropic-messages"
	OpenRouterImagesAPI     API = "openrouter-images"
)

const (
	ProviderOpenAI      ProviderID = "openai"
	ProviderOpenAICodex ProviderID = "openai-codex"
	ProviderAnthropic   ProviderID = "anthropic"
	ProviderOpenRouter  ProviderID = "openrouter"
)

const (
	RoleUser       MessageRole = "user"
	RoleAssistant  MessageRole = "assistant"
	RoleToolResult MessageRole = "toolResult"
)

const (
	CapabilityText  Capability = "text"
	CapabilityImage Capability = "image"
)

const (
	StopReasonStop    StopReason = "stop"
	StopReasonLength  StopReason = "length"
	StopReasonToolUse StopReason = "toolUse"
	StopReasonError   StopReason = "error"
	StopReasonAborted StopReason = "aborted"
)

const (
	ImagesStopStop    ImagesStopReason = "stop"
	ImagesStopError   ImagesStopReason = "error"
	ImagesStopAborted ImagesStopReason = "aborted"
)

const (
	ThinkingMinimal ThinkingLevel = "minimal"
	ThinkingLow     ThinkingLevel = "low"
	ThinkingMedium  ThinkingLevel = "medium"
	ThinkingHigh    ThinkingLevel = "high"
	ThinkingXHigh   ThinkingLevel = "xhigh"
)

const (
	ModelThinkingOff     ModelThinkingLevel = "off"
	ModelThinkingMinimal ModelThinkingLevel = "minimal"
	ModelThinkingLow     ModelThinkingLevel = "low"
	ModelThinkingMedium  ModelThinkingLevel = "medium"
	ModelThinkingHigh    ModelThinkingLevel = "high"
	ModelThinkingXHigh   ModelThinkingLevel = "xhigh"
)

const (
	CacheNone  CacheRetention = "none"
	CacheShort CacheRetention = "short"
	CacheLong  CacheRetention = "long"
)

const (
	TransportSSE             Transport = "sse"
	TransportWebSocket       Transport = "websocket"
	TransportWebSocketCached Transport = "websocket-cached"
	TransportAuto            Transport = "auto"
)

const (
	BlockText     ContentBlockType = "text"
	BlockThinking ContentBlockType = "thinking"
	BlockImage    ContentBlockType = "image"
	BlockToolCall ContentBlockType = "toolCall"
)

type ThinkingLevelMap map[ModelThinkingLevel]string

type Cost struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
	Total      float64 `json:"total"`
}

type Usage struct {
	Input       int64 `json:"input"`
	Output      int64 `json:"output"`
	CacheRead   int64 `json:"cacheRead"`
	CacheWrite  int64 `json:"cacheWrite"`
	TotalTokens int64 `json:"totalTokens"`
	Cost        Cost  `json:"cost"`
}

type ContentBlock struct {
	Type              ContentBlockType `json:"type"`
	Text              string           `json:"text,omitempty"`
	Thinking          string           `json:"thinking,omitempty"`
	ThinkingSignature string           `json:"thinkingSignature,omitempty"`
	Redacted          string           `json:"redacted,omitempty"`
	MimeType          string           `json:"mimeType,omitempty"`
	Data              string           `json:"data,omitempty"`
	ID                string           `json:"id,omitempty"`
	Name              string           `json:"name,omitempty"`
	Arguments         map[string]any   `json:"arguments,omitempty"`
	ThoughtSignature  string           `json:"thoughtSignature,omitempty"`
}

type Message struct {
	Role       MessageRole    `json:"role"`
	Content    []ContentBlock `json:"content"`
	ToolCallID string         `json:"toolCallId,omitempty"`
	ToolName   string         `json:"toolName,omitempty"`
	IsError    bool           `json:"isError,omitempty"`
	Timestamp  int64          `json:"timestamp"`
}

type OpenAICompletionsCompat struct {
	SupportsParallelToolCalls bool `json:"supportsParallelToolCalls,omitempty"`
}

type OpenAIResponsesCompat struct {
	SupportsEncryptedReasoning bool `json:"supportsEncryptedReasoning,omitempty"`
}

type AnthropicMessagesCompat struct {
	RequiresAlternatingTurns bool `json:"requiresAlternatingTurns,omitempty"`
}

type ModelCompat struct {
	OpenAICompletions *OpenAICompletionsCompat `json:"openAICompletions,omitempty"`
	OpenAIResponses   *OpenAIResponsesCompat   `json:"openAIResponses,omitempty"`
	AnthropicMessages *AnthropicMessagesCompat `json:"anthropicMessages,omitempty"`
}

type Model struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	API           API               `json:"api"`
	Provider      ProviderID        `json:"provider"`
	BaseURL       string            `json:"baseUrl,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
	Input         []Capability      `json:"input,omitempty"`
	Output        []Capability      `json:"output,omitempty"`
	Reasoning     ThinkingLevelMap  `json:"reasoning,omitempty"`
	ContextWindow int64             `json:"contextWindow,omitempty"`
	MaxTokens     int64             `json:"maxTokens,omitempty"`
	Cost          Cost              `json:"cost"`
	Compat        *ModelCompat      `json:"compat,omitempty"`
}

type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type Context struct {
	SystemPrompt string           `json:"systemPrompt,omitempty"`
	Messages     []Message        `json:"messages"`
	Tools        []ToolDefinition `json:"tools,omitempty"`
}

type AssistantMessage struct {
	Role         MessageRole                  `json:"role"`
	Content      []ContentBlock               `json:"content"`
	API          API                          `json:"api"`
	Provider     ProviderID                   `json:"provider"`
	Model        string                       `json:"model"`
	Usage        Usage                        `json:"usage"`
	StopReason   StopReason                   `json:"stopReason"`
	ErrorMessage string                       `json:"errorMessage,omitempty"`
	ResponseID   string                       `json:"responseId,omitempty"`
	Timestamp    int64                        `json:"timestamp"`
	Diagnostics  []AssistantMessageDiagnostic `json:"diagnostics,omitempty"`
}

type ProviderResponse struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
}

type StreamOptions struct {
	APIKey         string            `json:"-"`
	BaseURL        string            `json:"baseUrl,omitempty"`
	Headers        map[string]string `json:"headers,omitempty"`
	SessionID      string            `json:"sessionId,omitempty"`
	CacheRetention CacheRetention    `json:"cacheRetention,omitempty"`
	Transport      Transport         `json:"transport,omitempty"`
	TimeoutMS      int               `json:"timeoutMs,omitempty"`
	MaxRetries     int               `json:"maxRetries,omitempty"`
}

type SimpleStreamOptions struct {
	StreamOptions
	ReasoningLevel ModelThinkingLevel `json:"reasoningLevel,omitempty"`
}

type AssistantMessageEventType string

const (
	EventStart         AssistantMessageEventType = "start"
	EventTextStart     AssistantMessageEventType = "text_start"
	EventTextDelta     AssistantMessageEventType = "text_delta"
	EventTextEnd       AssistantMessageEventType = "text_end"
	EventThinkingStart AssistantMessageEventType = "thinking_start"
	EventThinkingDelta AssistantMessageEventType = "thinking_delta"
	EventThinkingEnd   AssistantMessageEventType = "thinking_end"
	EventToolCallStart AssistantMessageEventType = "toolcall_start"
	EventToolCallDelta AssistantMessageEventType = "toolcall_delta"
	EventToolCallEnd   AssistantMessageEventType = "toolcall_end"
	EventDone          AssistantMessageEventType = "done"
	EventError         AssistantMessageEventType = "error"
)

type AssistantMessageEvent struct {
	Type         AssistantMessageEventType `json:"type"`
	ContentIndex int                       `json:"contentIndex,omitempty"`
	Delta        string                    `json:"delta,omitempty"`
	Content      string                    `json:"content,omitempty"`
	Partial      *AssistantMessage         `json:"partial,omitempty"`
	ToolCall     *ContentBlock             `json:"toolCall,omitempty"`
	Reason       StopReason                `json:"reason,omitempty"`
	Message      *AssistantMessage         `json:"message,omitempty"`
	Error        *AssistantMessage         `json:"error,omitempty"`
}
