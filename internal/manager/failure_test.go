package manager

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"rex-statusline/internal/presentation"
	"rex-statusline/internal/rex"
)

func TestFailedRenderKeepsLastGoodLine(t *testing.T) {
	m := &Manager{Directory: t.TempDir(), API: apiFunc(func(context.Context, string, string, any, any) error { return nil })}
	source := Source{SessionID: "s", WindowID: "w", Block: rex.Block{ID: "b"}, Rect: rex.Rect{0, 0, 1, 1}, Size: rex.Size{Columns: 80, Rows: 24}}
	status := owned{window: "w", layer: rex.Layer{ID: "l", State: "normal"}}
	read := func() string {
		data, err := os.ReadFile(m.FramePath("w"))
		if err != nil {
			return ""
		}
		var frame presentation.Frame
		if err := json.Unmarshal(data, &frame); err != nil {
			t.Fatal(err)
		}
		return frame.Line
	}

	failed := renderedFrame{source: source, err: errors.New("render failed")}
	if err := m.commit(context.Background(), failed, &status); err != nil {
		t.Fatal(err)
	}
	if line := read(); line != "" {
		t.Fatalf("failure without cache published %q", line)
	}

	good := renderedFrame{source: source, line: "good"}
	if err := m.commit(context.Background(), good, &status); err != nil {
		t.Fatal(err)
	}
	m.cacheFrame(context.Background(), good)
	if err := m.commit(context.Background(), failed, &status); err != nil {
		t.Fatal(err)
	}
	if line := read(); line != "good" {
		t.Fatalf("failure replaced last good line with %q", line)
	}
}
