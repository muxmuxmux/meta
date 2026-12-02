package connector

import (
	"testing"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

func TestContactPresenceUpdate(t *testing.T) {
	if _, ok := contactPresenceUpdate(&table.LSTable{}); ok {
		t.Fatal("a table without presence must not notify")
	}
	update, ok := contactPresenceUpdate(&table.LSTable{
		LSTruncatePresenceDatabase: []*table.LSTruncatePresenceDatabase{{ShouldTruncate: true}},
		LSDeleteThenInsertContactPresence: []*table.LSDeleteThenInsertContactPresence{
			{ContactId: 1001, Status: 2, LastActiveTimestampMs: 10, ExpirationTimestampMs: 20},
			nil,
			{ContactId: 0, Status: 2},
		},
	})
	if !ok || !update.Truncate || len(update.Contacts) != 1 {
		t.Fatalf("unexpected update %+v", update)
	}
	if c := update.Contacts[0]; c.ContactID != 1001 || c.Status != 2 || c.LastActiveTimestampMs != 10 || c.ExpirationTimestampMs != 20 {
		t.Fatalf("unexpected contact %+v", c)
	}
}
