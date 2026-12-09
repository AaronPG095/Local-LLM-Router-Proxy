package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/config"
	"github.com/AaronPG095/Local-LLM-Router-Proxy/internal/router"
	"golang.org/x/oauth2"
)

const geminiFreeModel = "gemini-3.1-flash-lite"

var geminiProjectParent = regexp.MustCompile(`^projects/([0-9]+)/locations/global$`)

type geminiFreeAdapter struct {
	project           string
	keysURL           string
	projectsURL       string
	billingURL        string
	inferenceURL      string
	accessToken       func() string
	attestedNoBilling bool
	models            []string
}

func newGeminiFreeAdapter(cfg *config.Config) *geminiFreeAdapter {
	if cfg.FreeCloud.GeminiNoBillingAttested {
		models := cfg.FreeCloud.GeminiModels
		if len(models) == 0 {
			models = []string{geminiFreeModel}
		}
		return &geminiFreeAdapter{
			project:           cfg.FreeCloud.GeminiProject,
			inferenceURL:      "https://generativelanguage.googleapis.com",
			attestedNoBilling: true,
			models:            models,
		}
	}
	if !cfg.FreeCloud.VerifiedOnly || cfg.FreeCloud.GeminiProject == "" {
		return nil
	}
	var adc struct {
		Type         string `json:"type"`
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
		RefreshToken string `json:"refresh_token"`
	}
	if json.Unmarshal([]byte(cfg.GeminiReadOnlyOAuth()), &adc) != nil || adc.Type != "authorized_user" ||
		adc.ClientID == "" || adc.ClientSecret == "" || adc.RefreshToken == "" {
		return nil
	}
	oauth := &oauth2.Config{
		ClientID: adc.ClientID, ClientSecret: adc.ClientSecret,
		Endpoint: oauth2.Endpoint{
			TokenURL: "https://oauth2.googleapis.com/token", AuthStyle: oauth2.AuthStyleInParams,
		},
	}
	oauthClient := &http.Client{Timeout: 4 * time.Second, CheckRedirect: refuseRedirect}
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, oauthClient)
	tokens := oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: adc.RefreshToken})
	return &geminiFreeAdapter{
		project: cfg.FreeCloud.GeminiProject,
		keysURL: "https://apikeys.googleapis.com", projectsURL: "https://cloudresourcemanager.googleapis.com",
		billingURL: "https://cloudbilling.googleapis.com", inferenceURL: "https://generativelanguage.googleapis.com",
		accessToken: func() string {
			token, err := tokens.Token()
			if err != nil || !token.Valid() {
				return ""
			}
			return token.AccessToken
		},
	}
}

func (g *geminiFreeAdapter) eligible(ctx context.Context, client *http.Client, key string) bool {
	if key == "" || ctx.Err() != nil {
		return false
	}
	if g.attestedNoBilling {
		return true
	}
	token := g.accessToken()
	if token == "" {
		return false
	}
	get := func(endpoint string, out any) bool {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return false
		}
		req.Header.Set("Authorization", "Bearer "+token)
		_, ok := readCloudJSON(client, req, out)
		return ok
	}
	var lookup struct {
		Parent string `json:"parent"`
		Name   string `json:"name"`
	}
	query := url.Values{"keyString": {key}}
	if !get(g.keysURL+"/v2/keys:lookupKey?"+query.Encode(), &lookup) {
		return false
	}
	number := geminiProjectParent.FindStringSubmatch(lookup.Parent)
	keyName, hasName := strings.CutPrefix(lookup.Name, lookup.Parent+"/keys/")
	if len(number) != 2 || !hasName || keyName == "" {
		return false
	}
	var project struct {
		Name string `json:"name"`
		ID   string `json:"projectId"`
	}
	resource := "projects/" + number[1]
	if !get(g.projectsURL+"/v3/"+resource, &project) || project.Name != resource || project.ID != g.project {
		return false
	}
	var billing struct {
		Project string `json:"projectId"`
		Enabled *bool  `json:"billingEnabled"`
		Account string `json:"billingAccountName"`
	}
	return get(g.billingURL+"/v1/projects/"+url.PathEscape(project.ID)+"/billingInfo", &billing) &&
		billing.Project == project.ID && billing.Enabled != nil && !*billing.Enabled && billing.Account == ""
}

func isAllowedGeminiFreeModel(model string) bool {
	return model == geminiFreeModel || strings.HasPrefix(model, geminiFreeModel+"-")
}

func (g *geminiFreeAdapter) classify(ctx context.Context, client *http.Client, key string, task freeTextTask) (*http.Response, bool) {
	resp, tryNext, _, _ := g.classifyWithStatus(ctx, client, key, task)
	return resp, tryNext
}

func (g *geminiFreeAdapter) classifyWithStatus(ctx context.Context, client *http.Client, key string, task freeTextTask, budgets ...*dispatchBudget) (*http.Response, bool, int, string) {
	if !g.eligible(ctx, client, key) {
		return nil, true, 0, ""
	}
	maxOut := 64
	if task.kind == "summarize" || task.kind == "extract" {
		maxOut = 256
	} else if isBoundedCodingTask(task.kind) {
		maxOut = 768
	}
	model := geminiFreeModel
	if len(g.models) > 0 {
		model = g.models[0]
	}
	payload, _ := json.Marshal(map[string]any{
		"contents": []any{map[string]any{
			"role": "user", "parts": []map[string]string{{"text": task.instruction()}},
		}},
		"generationConfig": map[string]any{"temperature": 0, "maxOutputTokens": maxOut},
	})
	endpoint := g.inferenceURL + "/v1beta/models/" + model + ":generateContent"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, false, 0, ""
	}
	req.Header.Set("x-goog-api-key", key)
	req.Header.Set("Content-Type", "application/json")
	var result struct {
		geminiUsageEnvelope
		Model      string `json:"modelVersion"`
		Candidates []struct {
			FinishReason string `json:"finishReason"`
			Content      struct {
				Parts []struct {
					Text    string `json:"text"`
					Thought bool   `json:"thought"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	var dispatch *dispatchBudget
	if len(budgets) > 0 {
		dispatch = budgets[0]
	}
	status, retryAfter, decoded := readInferenceJSON(client, req, &result, dispatch, router.RouteTarget{Provider: "gemini", Model: model})
	if !decoded {
		return nil, status == http.StatusNotFound || isRetryableStatus(status), status, retryAfter
	}
	if !isAllowedGeminiFreeModel(result.Model) || result.UsageMetadata == nil {
		return nil, false, status, retryAfter
	}
	if len(result.Candidates) != 1 || result.Candidates[0].FinishReason != "STOP" {
		return nil, true, status, retryAfter
	}
	var output strings.Builder
	for _, part := range result.Candidates[0].Content.Parts {
		if !part.Thought {
			output.WriteString(part.Text)
		}
	}
	label := strings.TrimSpace(output.String())
	if !task.validOutput(label) {
		return nil, true, status, retryAfter
	}
	resultBody, _ := json.Marshal(map[string]any{
		"model": geminiFreeModel,
		"choices": []map[string]any{{
			"finish_reason": "stop",
			"message":       classificationMessage{Role: "assistant", Content: label},
		}},
		"usage": openAIUsage{
			PromptTokens:     result.UsageMetadata.PromptTokenCount,
			CompletionTokens: result.UsageMetadata.CandidatesTokenCount + result.UsageMetadata.ThoughtsTokenCount,
		},
	})
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(resultBody)),
	}, false, http.StatusOK, ""
}
