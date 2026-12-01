package rex

import (
	"context"
	"encoding/json"
	"testing"
)

type resolveAPI struct{ reply string }

func (a resolveAPI) Call(_ context.Context, session, method string, args any, out any) error {
	if session != "" || method != "target.resolve" {
		panic(method)
	}
	return json.Unmarshal([]byte(a.reply), out)
}

func TestBlockSession(t *testing.T) {
	got, err := BlockSession(context.Background(), resolveAPI{`{"results":[{"status":"resolved","target":{"kind":"session","session_id":"session:a"}}]}`}, "block:b")
	if err != nil || got != "session:a" {
		t.Fatal(got, err)
	}
	if _, err := BlockSession(context.Background(), resolveAPI{`{"results":[{"status":"not_found"}]}`}, "block:b"); err == nil {
		t.Fatal("expected error")
	}
}
