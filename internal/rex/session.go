package rex

import (
	"context"
	"fmt"
)

// BlockSession resolves the session holding block; Rex no longer exports REX_SESSION.
func BlockSession(ctx context.Context, api API, block string) (string, error) {
	var result struct {
		Results []struct {
			Status string `json:"status"`
			Target struct {
				SessionID string `json:"session_id"`
			} `json:"target"`
		} `json:"results"`
	}
	if err := api.Call(ctx, "", "target.resolve", map[string]any{"kinds": []string{"session"}, "queries": []string{block}}, &result); err != nil {
		return "", err
	}
	if len(result.Results) != 1 || result.Results[0].Status != "resolved" || result.Results[0].Target.SessionID == "" {
		return "", fmt.Errorf("no session holds block %s", block)
	}
	return result.Results[0].Target.SessionID, nil
}
