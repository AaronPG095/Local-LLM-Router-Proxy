package proxy

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInjectAnthropicCacheControl(t *testing.T) {
	tests := []struct {
		name    string
		payload map[string]any
		want    bool
		check   func(*testing.T, map[string]any)
	}{
		{
			name: "long string system prompt",
			payload: map[string]any{"system": strings.Repeat("s", 4096)},
			want: true,
			check: func(t *testing.T, got map[string]any) {
				blocks := got["system"].([]any)
				block := blocks[0].(map[string]any)
				if block["text"] != strings.Repeat("s", 4096) || block["cache_control"] == nil {
					t.Fatalf("system block missing text or cache_control: %#v", block)
				}
			},
		},
		{
			name: "long block array system prompt",
			payload: map[string]any{"system": []any{
				map[string]any{"type": "text", "text": strings.Repeat("a", 2048)},
				map[string]any{"type": "text", "text": strings.Repeat("b", 2048)},
			}},
			want: true,
			check: func(t *testing.T, got map[string]any) {
				blocks := got["system"].([]any)
				if blocks[1].(map[string]any)["cache_control"] == nil {
					t.Fatal("last system block missing cache_control")
				}
			},
		},
		{
			name: "long tools array",
			payload: map[string]any{"tools": []any{
				map[string]any{"name": "tool", "description": strings.Repeat("d", 4096)},
			}},
			want: true,
			check: func(t *testing.T, got map[string]any) {
				tools := got["tools"].([]any)
				if tools[0].(map[string]any)["cache_control"] == nil {
					t.Fatal("last tool missing cache_control")
				}
			},
		},
		{
			name:    "short prompts are unchanged",
			payload: map[string]any{"system": "short", "tools": []any{map[string]any{"name": "short"}}},
			want:    false,
		},
		{
			name: "already annotated block is unchanged",
			payload: map[string]any{"system": []any{map[string]any{
				"type": "text", "text": strings.Repeat("x", 4096),
				"cache_control": map[string]any{"type": "ephemeral"},
			}}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := json.Marshal(tt.payload)
			if err != nil {
				t.Fatal(err)
			}
			gotRaw, changed := injectAnthropicCacheControl(raw, 4096)
			if changed != tt.want {
				t.Fatalf("changed = %v, want %v", changed, tt.want)
			}
			if !changed && string(gotRaw) != string(raw) {
				t.Fatal("no-op injection changed the raw payload")
			}
			if tt.check != nil {
				var got map[string]any
				if err := json.Unmarshal(gotRaw, &got); err != nil {
					t.Fatal(err)
				}
				tt.check(t, got)
			}
		})
	}
}
