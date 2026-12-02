package chatcustom

import (
	"context"
	"testing"

	"go.mau.fi/util/ptr"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

func TestCatalogueMergesThemeAndGradientRows(t *testing.T) {
	var c Catalogue
	changed := c.Add(nil, []*table.LSUpsertGradientColor{
		{ThemeFbid: 7, GradientIndex: 1, Color: 0xFF00FF00},
		{ThemeFbid: 7, GradientIndex: 0, Color: 0xFFFF0000},
	})
	if len(changed) != 1 || len(changed[0].Gradient) != 2 || changed[0].Gradient[0].Color != 0xFFFF0000 {
		t.Fatalf("gradient stops are kept in order: %+v", changed)
	}
	c.Add([]*table.LSUpsertTheme{{Fbid: 7, FallbackColor: 0xFF0000FF, AccessibilityLabel: "Ocean"}},
		[]*table.LSUpsertGradientColor{{ThemeFbid: 7, GradientIndex: 1, Color: 0xFF000000}})
	got := c.Get(7)
	if got == nil || got.Label != "Ocean" || got.FallbackColor != 0xFF0000FF || len(got.Gradient) != 2 || got.Gradient[1].Color != 0xFF000000 {
		t.Fatalf("theme row and a replaced stop merge: %+v", got)
	}
	got.Gradient[0].Color = 1
	if c.Get(7).Gradient[0].Color == 1 {
		t.Fatal("Get returns a copy")
	}
	if c.Get(8) != nil || c.Get(0) != nil {
		t.Fatal("an unknown theme is nil")
	}
}

func TestNicknamesFullOnlyWhenEveryMemberCarriesOne(t *testing.T) {
	list := &bridgev2.ChatMemberList{IsFull: true, MemberMap: bridgev2.ChatMemberMap{
		"1": {Nickname: ptr.Ptr("Al")},
		"2": {Nickname: ptr.Ptr("")},
	}}
	nicks, full := Nicknames(list)
	if !full || nicks["1"] != "Al" || nicks["2"] != "" || len(nicks) != 2 {
		t.Fatalf("got %v %v", nicks, full)
	}
	list.MemberMap["3"] = bridgev2.ChatMember{}
	if _, full = Nicknames(list); full {
		t.Fatal("a member from a row without nicknames makes the list partial")
	}
	if nicks, _ = Nicknames(&bridgev2.ChatMemberList{IsFull: true, MemberMap: bridgev2.ChatMemberMap{"3": {}}}); nicks != nil {
		t.Fatal("no nickname at all is nil")
	}
}

type recorder struct{ chats []Chat }

func (r *recorder) ChatCustomized(_ context.Context, _ *bridgev2.UserLogin, _ *bridgev2.Portal, chat Chat) {
	r.chats = append(r.chats, chat)
}
func (r *recorder) ThemesSeen(context.Context, *bridgev2.UserLogin, []Theme) {}

func TestUpdaterReadsMembersWhenItRuns(t *testing.T) {
	var c Catalogue
	c.Add([]*table.LSUpsertTheme{{Fbid: 9, AccessibilityLabel: "Sunset"}}, nil)
	r := &recorder{}
	info := &bridgev2.ChatInfo{}
	update := Updater(r, nil, &Thread{ThemeID: 9, Emoji: "🔥"}, &c, info)
	info.Members = &bridgev2.ChatMemberList{MemberMap: bridgev2.ChatMemberMap{networkid.UserID("1"): {Nickname: ptr.Ptr("Bo")}}}
	if update(context.Background(), &bridgev2.Portal{}) {
		t.Fatal("the observer changes nothing on the portal")
	}
	if len(r.chats) != 1 || r.chats[0].Theme == nil || r.chats[0].Theme.Label != "Sunset" || r.chats[0].Nicknames["1"] != "Bo" || r.chats[0].Thread.Emoji != "🔥" {
		t.Fatalf("got %+v", r.chats)
	}
	if Updater(nil, nil, nil, nil, nil) != nil {
		t.Fatal("no observer, no hook")
	}
	Updater(r, nil, nil, nil, &bridgev2.ChatInfo{})(context.Background(), &bridgev2.Portal{})
	if len(r.chats) != 1 {
		t.Fatal("an update with nothing to say is not reported")
	}
}
