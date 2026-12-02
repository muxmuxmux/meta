package connector

import (
	"context"

	"maunium.net/go/mautrix/bridgev2"

	"go.mau.fi/mautrix-meta/pkg/chatcustom"
	"go.mau.fi/mautrix-meta/pkg/messagix/table"
)

// threadCustomization reads the customization fields of a full thread row, or nil for a row that
// carries none of them.
func threadCustomization(tbl table.ThreadInfo) *chatcustom.Thread {
	var t chatcustom.Thread
	switch row := tbl.(type) {
	case *table.LSDeleteThenInsertThread:
		t = chatcustom.Thread{ThemeID: row.ThemeFbid, BubbleColor: row.OutgoingBubbleColor, Emoji: row.CustomEmoji, EmojiImageURL: row.CustomEmojiImageUrl}
	case *table.LSUpdateOrInsertThread:
		t = chatcustom.Thread{ThemeID: row.ThemeFbid, BubbleColor: row.OutgoingBubbleColor, Emoji: row.CustomEmoji, EmojiImageURL: row.CustomEmojiImageUrl}
	default:
		return nil
	}
	return &t
}

// customizationUpdater reports a chat's thread customization and nicknames once the portal is known.
func (m *MetaClient) customizationUpdater(tbl table.ThreadInfo, info *bridgev2.ChatInfo) bridgev2.ExtraUpdater[*bridgev2.Portal] {
	if m.Main == nil || m.Main.CustomizationObserver == nil {
		return nil
	}
	return chatcustom.Updater(m.Main.CustomizationObserver, m.UserLogin, threadCustomization(tbl), &m.themes, info)
}

// nicknameUpdater reports the nicknames of a participant change outside a resync.
func (m *MetaClient) nicknameUpdater(members *bridgev2.ChatMemberList) *bridgev2.ChatInfo {
	if m.Main == nil || m.Main.CustomizationObserver == nil {
		return nil
	}
	info := &bridgev2.ChatInfo{}
	info.ExtraUpdates = chatcustom.Updater(m.Main.CustomizationObserver, m.UserLogin, nil, nil, &bridgev2.ChatInfo{Members: members})
	return info
}

// observeThemes records the theme catalogue rows of a table and passes the changed themes on.
func (m *MetaClient) observeThemes(ctx context.Context, tbl *table.LSTable) {
	if tbl == nil {
		return
	}
	themes := m.themes.Add(tbl.LSUpsertTheme, tbl.LSUpsertGradientColor)
	if len(themes) > 0 && m.Main != nil && m.Main.CustomizationObserver != nil {
		m.Main.CustomizationObserver.ThemesSeen(ctx, m.UserLogin, themes)
	}
}
