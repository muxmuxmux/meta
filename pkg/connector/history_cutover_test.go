package connector

import (
	"testing"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
	"go.mau.fi/mautrix-meta/pkg/metadb"
)

func TestChangedCutoversSkipsStoredMappings(t *testing.T) {
	stored := map[int64]metadb.ThreadCutover{
		1: {OpenThreadKey: 10, ShowOpenMessageHistory: true},
		2: {OpenThreadKey: 20, ShowOpenMessageHistory: false},
		3: {OpenThreadKey: 30, ShowOpenMessageHistory: true},
	}
	links := []*table.LSCreateOpenToE2EEThreadLink{
		{ArmadilloThreadID: 1, OpenThreadID: 10, ShowOpenMessageHistory: true}, // unchanged
		{ArmadilloThreadID: 2, OpenThreadID: 20, ShowOpenMessageHistory: true}, // flag changed
		{ArmadilloThreadID: 3, OpenThreadID: 31, ShowOpenMessageHistory: true}, // open thread changed
		{ArmadilloThreadID: 4, OpenThreadID: 40},                               // new
		{ArmadilloThreadID: 5, OpenThreadID: 50},                               // repeated: the last wins
		{ArmadilloThreadID: 5, OpenThreadID: 51},
	}
	got := changedCutovers(stored, links)
	want := []int64{2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("changed %d links, want %d", len(got), len(want))
	}
	for i, link := range got {
		if link.ArmadilloThreadID != want[i] {
			t.Errorf("changed[%d] = thread %d, want %d", i, link.ArmadilloThreadID, want[i])
		}
	}
	if got[3].OpenThreadID != 51 {
		t.Errorf("repeated thread kept open thread %d, want 51", got[3].OpenThreadID)
	}
}

func TestChangedCutoversUnchangedSyncWritesNothing(t *testing.T) {
	stored := make(map[int64]metadb.ThreadCutover)
	links := make([]*table.LSCreateOpenToE2EEThreadLink, 0, 500)
	for i := int64(1); i <= 500; i++ {
		stored[i] = metadb.ThreadCutover{OpenThreadKey: i * 7}
		links = append(links, &table.LSCreateOpenToE2EEThreadLink{ArmadilloThreadID: i, OpenThreadID: i * 7})
	}
	if got := changedCutovers(stored, links); len(got) != 0 {
		t.Fatalf("an unchanged sync would write %d links", len(got))
	}
}
