package openrouter

import (
	"encoding/json"
	"testing"
)

func TestMessageJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		msg := Message{
			Role:    "user",
			Content: "Hello, world!",
		}

		data, err := json.Marshal(msg)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled Message
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.Role != msg.Role {
			t.Errorf("Message.Role = %q, want %q", unmarshaled.Role, msg.Role)
		}
		if unmarshaled.Content != msg.Content {
			t.Errorf("Message.Content = %q, want %q", unmarshaled.Content, msg.Content)
		}
	})

	t.Run("handles optional fields", func(t *testing.T) {
		msg := Message{
			Role:       "assistant",
			Content:    "Response",
			Name:       "tool-name",
			ToolCallID: "call-123",
		}

		data, err := json.Marshal(msg)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled Message
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.Name != msg.Name {
			t.Errorf("Message.Name = %q, want %q", unmarshaled.Name, msg.Name)
		}
		if unmarshaled.ToolCallID != msg.ToolCallID {
			t.Errorf("Message.ToolCallID = %q, want %q", unmarshaled.ToolCallID, msg.ToolCallID)
		}
	})
}

func TestToolFunctionJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		toolFunc := ToolFunction{
			Name:        "test_function",
			Description: "A test function",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"param1": map[string]any{"type": "string"},
				},
			},
		}

		data, err := json.Marshal(toolFunc)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ToolFunction
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.Name != toolFunc.Name {
			t.Errorf("ToolFunction.Name = %q, want %q", unmarshaled.Name, toolFunc.Name)
		}
		if unmarshaled.Description != toolFunc.Description {
			t.Errorf("ToolFunction.Description = %q, want %q", unmarshaled.Description, toolFunc.Description)
		}
	})
}

func TestToolJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		tool := Tool{
			Type: "function",
			Function: &ToolFunction{
				Name:        "test_function",
				Description: "A test function",
			},
		}

		data, err := json.Marshal(tool)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled Tool
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.Type != tool.Type {
			t.Errorf("Tool.Type = %q, want %q", unmarshaled.Type, tool.Type)
		}
		if unmarshaled.Function == nil {
			t.Fatal("Tool.Function is nil")
		}
		if unmarshaled.Function.Name != tool.Function.Name {
			t.Errorf("Tool.Function.Name = %q, want %q", unmarshaled.Function.Name, tool.Function.Name)
		}
	})
}

func TestToolCallJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		toolCall := ToolCall{
			ID:   "call-123",
			Type: "function",
			Function: ToolCallFunction{
				Name:      "test_function",
				Arguments: `{"param1": "value1"}`,
			},
		}

		data, err := json.Marshal(toolCall)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ToolCall
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.ID != toolCall.ID {
			t.Errorf("ToolCall.ID = %q, want %q", unmarshaled.ID, toolCall.ID)
		}
		if unmarshaled.Type != toolCall.Type {
			t.Errorf("ToolCall.Type = %q, want %q", unmarshaled.Type, toolCall.Type)
		}
		if unmarshaled.Function.Name != toolCall.Function.Name {
			t.Errorf("ToolCall.Function.Name = %q, want %q", unmarshaled.Function.Name, toolCall.Function.Name)
		}
	})
}

func TestChatCompletionRequestJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		req := ChatCompletionRequest{
			Model: "test-model",
			Messages: []Message{
				{Role: "user", Content: "Hello"},
			},
			Temperature: 0.7,
			Stream:      false,
		}

		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ChatCompletionRequest
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if unmarshaled.Model != req.Model {
			t.Errorf("ChatCompletionRequest.Model = %q, want %q", unmarshaled.Model, req.Model)
		}
		if len(unmarshaled.Messages) != len(req.Messages) {
			t.Errorf("ChatCompletionRequest.Messages length = %d, want %d", len(unmarshaled.Messages), len(req.Messages))
		}
		if unmarshaled.Temperature != req.Temperature {
			t.Errorf("ChatCompletionRequest.Temperature = %f, want %f", unmarshaled.Temperature, req.Temperature)
		}
		if unmarshaled.Stream != req.Stream {
			t.Errorf("ChatCompletionRequest.Stream = %v, want %v", unmarshaled.Stream, req.Stream)
		}
	})

	t.Run("handles tools", func(t *testing.T) {
		req := ChatCompletionRequest{
			Model: "test-model",
			Messages: []Message{
				{Role: "user", Content: "Hello"},
			},
			Tools: []Tool{
				{
					Type: "function",
					Function: &ToolFunction{
						Name: "test_tool",
					},
				},
			},
			ToolChoice: "auto",
		}

		data, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ChatCompletionRequest
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if len(unmarshaled.Tools) != 1 {
			t.Errorf("ChatCompletionRequest.Tools length = %d, want %d", len(unmarshaled.Tools), 1)
		}
		if unmarshaled.ToolChoice != req.ToolChoice {
			t.Errorf("ChatCompletionRequest.ToolChoice = %q, want %q", unmarshaled.ToolChoice, req.ToolChoice)
		}
	})
}

func TestChatCompletionResponseJSON(t *testing.T) {
	t.Run("marshals and unmarshals correctly", func(t *testing.T) {
		resp := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: ChoiceMessage{
						Role:    "assistant",
						Content: "Hello! How can I help?",
					},
				},
			},
		}

		data, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ChatCompletionResponse
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if len(unmarshaled.Choices) != len(resp.Choices) {
			t.Errorf("ChatCompletionResponse.Choices length = %d, want %d", len(unmarshaled.Choices), len(resp.Choices))
		}
		if unmarshaled.Choices[0].Message.Content != resp.Choices[0].Message.Content {
			t.Errorf("ChatCompletionResponse.Choices[0].Message.Content = %q, want %q",
				unmarshaled.Choices[0].Message.Content, resp.Choices[0].Message.Content)
		}
	})

	t.Run("handles tool calls", func(t *testing.T) {
		resp := ChatCompletionResponse{
			Choices: []Choice{
				{
					Message: ChoiceMessage{
						Role:    "assistant",
						Content: "",
						ToolCalls: []ToolCall{
							{
								ID:   "call-123",
								Type: "function",
								Function: ToolCallFunction{
									Name:      "test_function",
									Arguments: `{"param": "value"}`,
								},
							},
						},
					},
				},
			},
		}

		data, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}

		var unmarshaled ChatCompletionResponse
		err = json.Unmarshal(data, &unmarshaled)
		if err != nil {
			t.Fatalf("json.Unmarshal() error = %v", err)
		}

		if len(unmarshaled.Choices[0].Message.ToolCalls) != 1 {
			t.Errorf("ChoiceMessage.ToolCalls length = %d, want %d", len(unmarshaled.Choices[0].Message.ToolCalls), 1)
		}
		if unmarshaled.Choices[0].Message.ToolCalls[0].ID != "call-123" {
			t.Errorf("ToolCall.ID = %q, want %q", unmarshaled.Choices[0].Message.ToolCalls[0].ID, "call-123")
		}
	})
}
