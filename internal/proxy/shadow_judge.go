package proxy

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/storage"
)

// ShadowJudge samples responses and records lightweight quality evaluations.
type ShadowJudge struct {
	store      *storage.Store
	sampleRate float64
	rng        *rand.Rand
	mu         sync.Mutex
}

// NewShadowJudge creates a judge with a bounded sampling rate.
func NewShadowJudge(store *storage.Store, sampleRate float64) *ShadowJudge {
	if sampleRate <= 0 {
		sampleRate = 0.05
	}
	if sampleRate > 1 {
		sampleRate = 1
	}
	return &ShadowJudge{
		store:      store,
		sampleRate: sampleRate,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// EvaluateSync checks a response and persists the result when storage is configured.
func (j *ShadowJudge) EvaluateSync(ctx context.Context, model, taskKind string, reqBody, respBody []byte, latencyMs int64) (passed bool, reason string) {
	passed, reason = ValidateOpenAIStructuredResponse(reqBody, respBody)
	if passed && len(respBody) == 0 {
		passed, reason = false, "empty_response"
	}
	if j.store != nil {
		_ = j.store.InsertEvalRun(ctx, storage.EvalRun{
			TsUTC: time.Now().Unix(), Model: model, TaskKind: taskKind,
			Passed: passed, LatencyMs: latencyMs, ErrorMsg: reason,
		})
	}
	return passed, reason
}

// SampleAndEvaluate evaluates a sampled response asynchronously.
func (j *ShadowJudge) SampleAndEvaluate(model, taskKind string, reqBody, respBody []byte, latencyMs int64) {
	j.mu.Lock()
	sampled := j.rng.Float64() < j.sampleRate
	j.mu.Unlock()
	if !sampled {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		j.EvaluateSync(ctx, model, taskKind, reqBody, respBody, latencyMs)
	}()
}
