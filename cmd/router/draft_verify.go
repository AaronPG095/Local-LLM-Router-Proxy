package main

import (
	"context"
	"net/http"
	"strings"
)

// RunDraftAndVerify obtains a draft from the router and optionally verifies it.
func RunDraftAndVerify(ctx context.Context, baseURL string, client *http.Client, task string, prompt string, verifyFn func(draft string) error) (draft string, escalated bool, err error) {
	var output strings.Builder
	if err := RunCeremony(ctx, baseURL, client, task, prompt, &output); err != nil {
		return "", false, err
	}
	draft = output.String()
	if verifyFn == nil {
		return draft, false, nil
	}
	if err := verifyFn(draft); err != nil {
		return draft, true, err
	}
	return draft, false, nil
}
