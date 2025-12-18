package openrouter

// Message represents a chat message for the OpenRouter API
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// For tool responses, these fields are required by Google's API
	Name       string `json:"name,omitempty"`
	ToolCallID string `json:"tool_call_id,omitempty"`
}

// ToolFunction describes a function tool schema
type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

// Tool represents a tool definition for chat completions
type Tool struct {
	Type     string        `json:"type"` // "function"
	Function *ToolFunction `json:"function,omitempty"`
}

// ToolCallFunction represents the function call in a tool call
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolCall represents a tool call request from the model
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"` // "function"
	Function ToolCallFunction `json:"function"`
}

// ChoiceMessage is the assistant message with potential tool calls
type ChoiceMessage struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// Choice is an item in response.choices
type Choice struct {
	Message ChoiceMessage `json:"message"`
}

// ChatCompletionRequest is the request payload for chat completions
type ChatCompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Tools       []Tool    `json:"tools,omitempty"`
	ToolChoice  string    `json:"tool_choice,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

// ChatCompletionResponse is the response payload
type ChatCompletionResponse struct {
	Choices []Choice `json:"choices"`
}
