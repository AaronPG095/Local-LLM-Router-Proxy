package proxy

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

func TestShadowJudgeEvaluateSync(t *testing.T) {
	store, err := storage.Open(filepath.Join(t.TempDir(), "eval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	judge := NewShadowJudge(store, 0.5)

	tests := []struct {
		name, model, taskKind string
		req, resp             []byte
		wantPassed            bool
		wantReason            string
	}{
		{
			name: "valid structured response", model: "test-model", taskKind: "json",
			req: []byte(`{"response_format":{"type":"json_object"}}`),
			resp: []byte(`{"choices":[{"message":{"content":"{\"ok\":true}"}}]}`),
			wantPassed: true,
		},
		{
			name: "invalid structured response", model: "test-model", taskKind: "json",
			req: []byte(`{"response_format":{"type":"json_object"}}`),
			resp: []byte(`{"choices":[{"message":{"content":"not json"}}]}`),
			wantPassed: false, wantReason: "invalid_json_content",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			passed, reason := judge.EvaluateSync(context.Background(), tt.model, tt.taskKind, tt.req, tt.resp, 17)
			if passed != tt.wantPassed || reason != tt.wantReason {
				t.Fatalf("EvaluateSync() = (%v, %q), want (%v, %q)", passed, reason, tt.wantPassed, tt.wantReason)
			}
		})
	}

	summaries, err := store.GetEvalSummary(context.Background(), time.Now().Unix()-10)
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 1 || summaries[0].Model != "test-model" || summaries[0].Runs != 2 || summaries[0].Passed != 1 {
		t.Fatalf("GetEvalSummary() = %+v, want one test-model summary with 2 runs and 1 pass", summaries)
	}
}
