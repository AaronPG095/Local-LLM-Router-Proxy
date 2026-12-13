package proxy

import "encoding/json"

// RequestsJSONResponse reports whether the request asks for a JSON response.
func RequestsJSONResponse(reqBody []byte) bool {
	var req struct {
		ResponseFormat struct {
			Type string `json:"type"`
		} `json:"response_format"`
	}
	if err := json.Unmarshal(reqBody, &req); err != nil {
		return false
	}
	return req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema"
}

// ValidateOpenAIStructuredResponse checks structured content and tool arguments
// in the first OpenAI chat completion choice.
func ValidateOpenAIStructuredResponse(reqBody, respBody []byte) (bool, string) {
	var resp struct {
		Choices []struct {
			Message struct {
				Content   string `json:"content"`
				ToolCalls []struct {
					Function struct {
						Arguments string `json:"arguments"`
					} `json:"function"`
				} `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &resp); err != nil || len(resp.Choices) == 0 {
		return true, ""
	}
	message := resp.Choices[0].Message
	if RequestsJSONResponse(reqBody) && message.Content != "" && !json.Valid([]byte(message.Content)) {
		return false, "invalid_json_content"
	}
	for _, tc := range message.ToolCalls {
		if !json.Valid([]byte(tc.Function.Arguments)) {
			return false, "invalid_tool_call_arguments"
		}
	}
	return true, ""
}
