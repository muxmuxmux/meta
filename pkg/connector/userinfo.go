package connector

import (
	"context"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/rs/zerolog"
	"go.mau.fi/util/ptr"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"

	"go.mau.fi/mautrix-meta/pkg/messagix/socket"
	"go.mau.fi/mautrix-meta/pkg/messagix/table"
	"go.mau.fi/mautrix-meta/pkg/messagix/types"
	"go.mau.fi/mautrix-meta/pkg/metaid"
	"go.mau.fi/mautrix-meta/pkg/msgconv/mediadl"
)

func (m *MetaClient) GetUserInfo(ctx context.Context, ghost *bridgev2.Ghost) (*bridgev2.UserInfo, error) {
	if ghost.Name == "" {
		contactID := metaid.ParseUserID(ghost.ID)
		resp, err := m.Client.ExecuteTasks(ctx, &socket.GetContactsFullTask{
			ContactID: contactID,
		})
		if err != nil {
			return nil, err
		}
		for _, info := range resp.LSDeleteThenInsertIGContactInfo {
			err := m.Main.DB.PutFBIDForIGUser(ctx, info.IgId, info.ContactId)
			if err != nil {
				zerolog.Ctx(ctx).Warn().Err(err).Msg("Failed to save FBID for IG user")
			}
		}
		if len(resp.LSDeleteThenInsertContact) > 0 {
			return m.wrapUserInfo(resp.LSDeleteThenInsertContact[0]), nil
		} else {
			return nil, fmt.Errorf("user info not found via GetContactsFullTask")
		}
	}
	return nil, nil
}

const (
	MetaAIInstagramID = 656175869434325
	MetaAIMessengerID = 156025504001094
)

func (m *MetaClient) wrapUserInfo(info types.UserInfo) *bridgev2.UserInfo {
	return &bridgev2.UserInfo{
		Name: ptr.Ptr(m.Main.Config.FormatDisplayname(DisplaynameParams{
			DisplayName: info.GetName(),
			Username:    info.GetUsername(),
			ID:          info.GetFBID(),
		})),
		Avatar: wrapAvatar(info.GetAvatarURL()),
		IsBot:  ptr.Ptr(info.GetFBID() == MetaAIInstagramID || info.GetFBID() == MetaAIMessengerID), // TODO do this in a less hardcoded way?
		// mux: the contact row's username, phone, email and work fields, which upstream drops.
		Identifiers:  m.contactIdentifiers(info),
		ExtraProfile: contactExtraProfile(info),
	}
}

// contactIdentifiers lists the username in the platform's scheme and any phone or email the
// contact row carries, for the receiving side to use as a handle and identity keys.
func (m *MetaClient) contactIdentifiers(info types.UserInfo) []string {
	var out []string
	username := strings.TrimSpace(info.GetUsername())
	if contact, ok := info.(*table.LSDeleteThenInsertContact); ok && contact != nil && strings.TrimSpace(contact.Username) != "" {
		username = strings.TrimSpace(contact.Username)
	}
	if username != "" {
		scheme := "facebook"
		if m.LoginMeta != nil && m.LoginMeta.Platform.IsInstagram() {
			scheme = "instagram"
		}
		out = append(out, scheme+":"+username)
	}
	// A Facebook friend of the logged-in user is a first-degree connection, as LinkedIn reports it.
	if m.LoginMeta == nil || !m.LoginMeta.Platform.IsInstagram() {
		var rel table.ContactViewerRelationship
		switch row := info.(type) {
		case *table.LSDeleteThenInsertContact:
			if row != nil {
				rel = row.ContactViewerRelationship
			}
		case *table.LSVerifyContactRowExists:
			if row != nil {
				rel = row.ContactViewerRelationship
			}
		}
		if rel == table.FACEBOOK_FRIEND {
			out = append(out, "facebook-degree:1")
		}
	}
	if contact, ok := info.(*table.LSDeleteThenInsertContact); ok && contact != nil {
		if contact.PhoneNumber > 0 {
			out = append(out, "tel:+"+strconv.FormatInt(contact.PhoneNumber, 10))
		}
		if email := strings.TrimSpace(contact.EmailAddress); email != "" && strings.Contains(email, "@") {
			out = append(out, "mailto:"+email)
		}
	}
	return out
}

// contactExtraProfile carries the contact row's work company and job title under the mux profile key.
func contactExtraProfile(info types.UserInfo) database.ExtraProfile {
	contact, ok := info.(*table.LSDeleteThenInsertContact)
	if !ok || contact == nil {
		return nil
	}
	fields := map[string]string{}
	if v := strings.TrimSpace(contact.WorkCompanyName); v != "" {
		fields["company"] = v
	}
	if v := strings.TrimSpace(contact.WorkJobTitle); v != "" {
		fields["title"] = v
	}
	if len(fields) == 0 {
		return nil
	}
	var ep database.ExtraProfile
	_ = ep.With("io.most.profile", fields)
	return ep
}

func wrapAvatar(avatarURL string) *bridgev2.Avatar {
	if avatarURL == "" {
		return &bridgev2.Avatar{Remove: true}
	}
	parsedURL, _ := url.Parse(avatarURL)
	avatarID := path.Base(parsedURL.Path)
	return &bridgev2.Avatar{
		ID: networkid.AvatarID(avatarID),
		Get: func(ctx context.Context) ([]byte, error) {
			return mediadl.DownloadAvatar(ctx, avatarURL)
		},
	}
}
