package connector

import (
	"context"
	"time"

	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
	"go.mau.fi/mautrix-meta/pkg/metadb"
	"go.mau.fi/mautrix-meta/pkg/metaid"
)

// cutoverBatchSize bounds how many cutover mappings one transaction writes, so a large sync does
// not hold the database's write lock while other writers wait.
const cutoverBatchSize = 50

func (m *MetaClient) resetMessengerBackfill(ctx context.Context, portalKey networkid.PortalKey) (bool, error) {
	task, err := m.Main.Bridge.DB.BackfillTask.GetNextForPortal(ctx, portalKey, true)
	if err != nil {
		return false, err
	} else if task != nil && task.UserLoginID != "" && task.UserLoginID != m.UserLogin.ID {
		return false, nil
	}
	if task == nil {
		task = &database.BackfillTask{PortalKey: portalKey, BatchCount: -1}
	}
	task.UserLoginID = m.UserLogin.ID
	task.Cursor = ""
	task.IsDone = false
	task.QueueDone = false
	task.DispatchedAt = time.Time{}
	task.CompletedAt = time.Time{}
	task.NextDispatchMinTS = time.Now()
	err = m.Main.Bridge.DB.BackfillTask.Upsert(ctx, task)
	return err == nil, err
}

// changedCutovers returns the links that differ from the stored mappings, the last one per thread
// when a table repeats a thread. Messenger sends every thread's link on each sync, so on a normal
// start nothing has changed and nothing is written.
func changedCutovers(stored map[int64]metadb.ThreadCutover, links []*table.LSCreateOpenToE2EEThreadLink) []*table.LSCreateOpenToE2EEThreadLink {
	latest := make(map[int64]int, len(links))
	for i, link := range links {
		latest[link.ArmadilloThreadID] = i
	}
	var changed []*table.LSCreateOpenToE2EEThreadLink
	for i, link := range links {
		if latest[link.ArmadilloThreadID] != i {
			continue
		}
		if prev, ok := stored[link.ArmadilloThreadID]; ok && prev.OpenThreadKey == link.OpenThreadID && prev.ShowOpenMessageHistory == link.ShowOpenMessageHistory {
			continue
		}
		changed = append(changed, link)
	}
	return changed
}

// storeThreadCutovers persists a sync's cutover links: unchanged mappings are skipped, and the rest
// are written in short transactions of at most cutoverBatchSize links. A thread whose open thread
// changed gets its Messenger backfill reopened.
func (m *MetaClient) storeThreadCutovers(ctx context.Context, links []*table.LSCreateOpenToE2EEThreadLink) error {
	if len(links) == 0 {
		return nil
	}
	stored, err := m.Main.DB.GetThreadCutovers(ctx, m.UserLogin.ID)
	if err != nil {
		return err
	}
	changed := changedCutovers(stored, links)
	var reopened bool
	var firstErr error
	for start := 0; start < len(changed); start += cutoverBatchSize {
		batch := changed[start:min(start+cutoverBatchSize, len(changed))]
		// A failed batch is rolled back and written again on the next sync; the other batches go on.
		batchReopened := false
		err := m.Main.DB.DoTxn(ctx, nil, func(ctx context.Context) error {
			batchReopened = false
			for _, cutover := range batch {
				if err := m.Main.DB.PutThreadCutover(ctx, m.UserLogin.ID, cutover.ArmadilloThreadID, cutover.OpenThreadID, cutover.ShowOpenMessageHistory); err != nil {
					return err
				}
				if prev, ok := stored[cutover.ArmadilloThreadID]; ok && prev.OpenThreadKey == cutover.OpenThreadID {
					continue
				}
				portal, err := m.Main.Bridge.DB.Portal.GetByIDWithUncertainReceiver(ctx, m.makeFBPortalKey(cutover.ArmadilloThreadID, table.UNKNOWN_THREAD_TYPE))
				if err != nil {
					return err
				} else if portal == nil || portal.MXID == "" || !portal.Metadata.(*metaid.PortalMetadata).ThreadType.IsWhatsApp() {
					continue
				}
				didReopen, err := m.resetMessengerBackfill(ctx, portal.PortalKey)
				if err != nil {
					return err
				}
				batchReopened = batchReopened || didReopen
			}
			return nil
		})
		if err != nil && firstErr == nil {
			firstErr = err
		}
		reopened = reopened || (err == nil && batchReopened)
	}
	if reopened {
		m.Main.Bridge.WakeupBackfillQueue()
	}
	return firstErr
}
