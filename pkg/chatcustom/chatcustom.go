// Package chatcustom carries the chat customizations Messenger and Instagram already deliver in
// their thread and participant rows (theme, bubble colour, chat emoji, nicknames) to an optional
// observer. It is read-only: nothing here sends or requests anything.
package chatcustom

import (
	"context"
	"slices"
	"sort"
	"sync"

	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

// GradientColor is one stop of a theme's gradient as an upsertGradientColor row gave it.
type GradientColor struct {
	Index int64
	Color int64
	Type  int64
}

// Theme is one row of the theme catalogue (upsertTheme) with its gradient stops.
type Theme struct {
	ID                int64
	FallbackColor     int64
	Gradient          []GradientColor
	Label             string
	IconURL           string
	BackgroundURL     string
	AppColorMode      int64
	MessageTextColor  int64
	IncomingTextColor int64
	TitlebarColor     int64
}

// Thread is what a thread row says about how the chat is drawn.
type Thread struct {
	ThemeID       int64
	BubbleColor   int64
	Emoji         string
	EmojiImageURL string
}

// Chat is one portal's customizations from a single update. Thread is nil when the update carried
// no thread row. Nicknames is nil when it carried no member; NicknamesFull says whether it covers
// every member, so a member missing from it has no nickname. An empty nickname means none.
type Chat struct {
	Thread        *Thread
	Theme         *Theme
	Nicknames     map[networkid.UserID]string
	NicknamesFull bool
}

// Observer receives the customizations. Both calls run on the bridge's event goroutines and must
// return quickly.
type Observer interface {
	ChatCustomized(ctx context.Context, login *bridgev2.UserLogin, portal *bridgev2.Portal, chat Chat)
	ThemesSeen(ctx context.Context, login *bridgev2.UserLogin, themes []Theme)
}

// Catalogue keeps the theme rows a client has seen, so a thread row can name its theme's colours.
type Catalogue struct {
	mu     sync.Mutex
	themes map[int64]*Theme
}

// Add records the theme and gradient rows of one table and returns the themes they changed.
func (c *Catalogue) Add(themes []*table.LSUpsertTheme, gradients []*table.LSUpsertGradientColor) []Theme {
	if len(themes) == 0 && len(gradients) == 0 {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.themes == nil {
		c.themes = make(map[int64]*Theme)
	}
	touched := map[int64]bool{}
	for _, row := range themes {
		if row == nil {
			continue
		}
		id := row.Fbid
		if id == 0 {
			id = row.NormalThemeId
		}
		if id == 0 {
			continue
		}
		t := c.themes[id]
		if t == nil {
			t = &Theme{ID: id}
			c.themes[id] = t
		}
		t.FallbackColor, t.Label, t.IconURL, t.BackgroundURL = row.FallbackColor, row.AccessibilityLabel, row.IconUrl, row.BackgroundUrl
		t.AppColorMode, t.MessageTextColor, t.IncomingTextColor, t.TitlebarColor = row.AppColorMode, row.MessageTextColor, row.IncomingMessageTextColor, row.TitlebarBackgroundColor
		touched[id] = true
	}
	for _, row := range gradients {
		if row == nil || row.ThemeFbid == 0 {
			continue
		}
		t := c.themes[row.ThemeFbid]
		if t == nil {
			t = &Theme{ID: row.ThemeFbid}
			c.themes[row.ThemeFbid] = t
		}
		stop := GradientColor{Index: row.GradientIndex, Color: row.Color, Type: row.Type}
		i := slices.IndexFunc(t.Gradient, func(g GradientColor) bool { return g.Index == stop.Index && g.Type == stop.Type })
		if i >= 0 {
			t.Gradient[i] = stop
		} else {
			t.Gradient = append(t.Gradient, stop)
		}
		sort.Slice(t.Gradient, func(a, b int) bool {
			if t.Gradient[a].Type != t.Gradient[b].Type {
				return t.Gradient[a].Type < t.Gradient[b].Type
			}
			return t.Gradient[a].Index < t.Gradient[b].Index
		})
		touched[row.ThemeFbid] = true
	}
	out := make([]Theme, 0, len(touched))
	for id := range touched {
		out = append(out, c.themes[id].clone())
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// Get returns a copy of a known theme, or nil.
func (c *Catalogue) Get(id int64) *Theme {
	if id == 0 {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.themes[id]
	if t == nil {
		return nil
	}
	clone := t.clone()
	return &clone
}

func (t *Theme) clone() Theme {
	out := *t
	out.Gradient = slices.Clone(t.Gradient)
	return out
}

// Nicknames reads the nicknames of a member list. A member without a Nickname pointer came from a
// row that carries none, so it is left out, and the list is full only when it is the chat's whole
// member list and every member in it carries one. nicks is nil when no member carries one.
func Nicknames(members *bridgev2.ChatMemberList) (nicks map[networkid.UserID]string, full bool) {
	if members == nil || len(members.MemberMap) == 0 {
		return nil, false
	}
	full = members.IsFull
	for userID, member := range members.MemberMap {
		if userID == "" || member.Nickname == nil {
			full = false
			continue
		}
		if nicks == nil {
			nicks = make(map[networkid.UserID]string, len(members.MemberMap))
		}
		nicks[userID] = *member.Nickname
	}
	if nicks == nil {
		return nil, false
	}
	return nicks, full
}

// Updater returns a ChatInfo ExtraUpdates hook that reports a chat's customizations to the
// observer once the portal is known. thread may be nil; the member list is read when the hook
// runs, because a resync fills it in after the chat info is made.
func Updater(observer Observer, login *bridgev2.UserLogin, thread *Thread, catalogue *Catalogue, info *bridgev2.ChatInfo) bridgev2.ExtraUpdater[*bridgev2.Portal] {
	if observer == nil {
		return nil
	}
	return func(ctx context.Context, portal *bridgev2.Portal) bool {
		chat := Chat{Thread: thread}
		if thread != nil && catalogue != nil {
			chat.Theme = catalogue.Get(thread.ThemeID)
		}
		if info != nil {
			chat.Nicknames, chat.NicknamesFull = Nicknames(info.Members)
		}
		if chat.Thread == nil && chat.Nicknames == nil {
			return false
		}
		observer.ChatCustomized(ctx, login, portal, chat)
		return false
	}
}
