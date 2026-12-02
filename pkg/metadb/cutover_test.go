package metadb

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"go.mau.fi/util/dbutil"
	_ "go.mau.fi/util/dbutil/litestream"
	"maunium.net/go/mautrix/bridgev2/networkid"
)

func TestGetThreadCutovers(t *testing.T) {
	ctx := context.Background()
	raw, err := dbutil.NewWithDialect("file:"+filepath.Join(t.TempDir(), "meta.db")+"?_txlock=immediate", "sqlite3-fk-wal")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	// The cutover table references user_login; the test keeps only the mapping table.
	if _, err = raw.Exec(ctx, `CREATE TABLE meta_thread_cutover (
		bridge_id TEXT NOT NULL, login_id TEXT NOT NULL, thread_jid BIGINT NOT NULL,
		open_thread_key BIGINT NOT NULL, show_open_message_history BOOLEAN NOT NULL,
		PRIMARY KEY (bridge_id, login_id, thread_jid))`); err != nil {
		t.Fatal(err)
	}
	db := &MetaDB{Database: raw.Child("meta_version", table, dbutil.ZeroLogger(zerolog.Nop())), BridgeID: "meta"}
	other := &MetaDB{Database: db.Database, BridgeID: "other"}
	for _, put := range []struct {
		db        *MetaDB
		login     string
		jid, open int64
		show      bool
	}{{db, "a", 1, 10, true}, {db, "a", 2, 20, false}, {db, "b", 3, 30, true}, {other, "a", 4, 40, true}, {db, "a", 2, 21, true}} {
		if err = put.db.PutThreadCutover(ctx, networkid.UserLoginID(put.login), put.jid, put.open, put.show); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.GetThreadCutovers(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]ThreadCutover{1: {10, true}, 2: {21, true}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for jid, c := range want {
		if got[jid] != c {
			t.Errorf("thread %d = %+v, want %+v", jid, got[jid], c)
		}
	}
}
