package lightspeed

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/rs/zerolog"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

func TestLogStoryContactSyncShapes(t *testing.T) {
	var output bytes.Buffer
	log := zerolog.New(&output)
	tbl := &table.LSTable{}
	decoder := NewLightSpeedDecoder(
		DependencyMap{"storyContactSyncFromBucket": "LSStoryContactSyncFromBucket"}, tbl,
	)
	decoder.handleStoredProcedure("storyContactSyncFromBucket", []any{"fixture-value", true})
	if output.Len() != 0 {
		t.Fatal("decoder wrote directly to the client sink")
	}
	LogStoryContactSyncShapes(&log, "socket_sync", 104, tbl.LSStoryContactSyncFromBucket)

	var line struct {
		Source   string   `json:"source"`
		Database int      `json:"sync_database"`
		Count    int      `json:"argument_count"`
		Types    []string `json:"argument_types"`
	}
	if err := json.Unmarshal(output.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line.Source != "socket_sync" || line.Database != 104 || line.Count != 2 ||
		len(line.Types) != 2 || line.Types[0] != "string" || line.Types[1] != "bool" {
		t.Fatalf("unexpected shape: %+v", line)
	}
	if bytes.Contains(output.Bytes(), []byte("fixture-value")) {
		t.Fatal("diagnostic leaked an argument value")
	}
}
