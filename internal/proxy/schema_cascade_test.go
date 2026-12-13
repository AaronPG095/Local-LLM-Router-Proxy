package proxy

import "testing"

func TestValidateOpenAIStructuredResponse(t *testing.T) {
	tests := []struct {
		name   string
		req    string
		resp   string
		valid  bool
		reason string
	}{
		{
			name:  "valid JSON object",
			req:   `{"response_format":{"type":"json_object"}}`,
			resp:  `{"choices":[{"message":{"content":"{\"ok\":true}"}}]}`,
			valid: true,
		},
		{
			name:   "invalid JSON content",
			req:    `{"response_format":{"type":"json_schema"}}`,
			resp:   `{"choices":[{"message":{"content":"not json"}}]}`,
			valid:  false,
			reason: "invalid_json_content",
		},
		{
			name:  "valid tool-call arguments",
			resp:  `{"choices":[{"message":{"tool_calls":[{"function":{"arguments":"{\"count\":2}"}}]}}]}`,
			valid: true,
		},
		{
			name:   "malformed tool-call arguments",
			resp:   `{"choices":[{"message":{"tool_calls":[{"function":{"arguments":"{bad}"}}]}}]}`,
			valid:  false,
			reason: "invalid_tool_call_arguments",
		},
		{
			name:  "normal non-JSON prose",
			req:   `{"response_format":{"type":"text"}}`,
			resp:  `{"choices":[{"message":{"content":"Hello, world."}}]}`,
			valid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, reason := ValidateOpenAIStructuredResponse([]byte(tt.req), []byte(tt.resp))
			if valid != tt.valid || reason != tt.reason {
				t.Fatalf("ValidateOpenAIStructuredResponse() = (%v, %q), want (%v, %q)", valid, reason, tt.valid, tt.reason)
			}
		})
	}
}
