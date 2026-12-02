package connector

import (
	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

// ContactPresence is one contact's active status as the LightSpeed sync reported it.
type ContactPresence struct {
	ContactID             int64
	Status                int64
	LastActiveTimestampMs int64
	ExpirationTimestampMs int64
}

// ContactPresenceUpdate is the presence carried by one table. Truncate means the
// server reset its presence database before the rows that follow.
type ContactPresenceUpdate struct {
	Truncate bool
	Contacts []ContactPresence
}

// PresenceObserver, when set, receives the contact presence rows the existing socket
// already delivers. It is read-only: it sends nothing and requests nothing. It runs
// on the table goroutine and must return quickly.
type PresenceObserver func(login *bridgev2.UserLogin, update ContactPresenceUpdate)

func contactPresenceUpdate(tbl *table.LSTable) (ContactPresenceUpdate, bool) {
	var update ContactPresenceUpdate
	for _, truncate := range tbl.LSTruncatePresenceDatabase {
		update.Truncate = update.Truncate || truncate.ShouldTruncate
	}
	for _, row := range tbl.LSDeleteThenInsertContactPresence {
		if row == nil || row.ContactId == 0 {
			continue
		}
		update.Contacts = append(update.Contacts, ContactPresence{ContactID: row.ContactId, Status: row.Status,
			LastActiveTimestampMs: row.LastActiveTimestampMs, ExpirationTimestampMs: row.ExpirationTimestampMs})
	}
	return update, update.Truncate || len(update.Contacts) > 0
}

func (m *MetaClient) observePresence(tbl *table.LSTable) {
	if tbl == nil || m.Main == nil || m.Main.PresenceObserver == nil {
		return
	}
	if update, ok := contactPresenceUpdate(tbl); ok {
		m.Main.PresenceObserver(m.UserLogin, update)
	}
}
