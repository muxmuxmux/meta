package connector

import (
	"context"
	"fmt"
	"strings"

	"go.mau.fi/util/exfmt"
	"go.mau.fi/whatsmeow/types/events"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/simplevent"

	"go.mau.fi/mautrix-meta/pkg/metaid"
	"go.mau.fi/mautrix-meta/pkg/msgconv"
)

// fbCallState maps an end-to-end encrypted chat's fb:call event_type to a call state: "ringing"
// while it rings, then "missed", "rejected" or "ended". The event_type values are not documented;
// unknown ones return "" and are logged by type only, so a live call can name them.
func fbCallState(eventType string) string {
	t := strings.ToLower(eventType)
	switch {
	case strings.Contains(t, "miss"):
		return "missed"
	case strings.Contains(t, "reject"), strings.Contains(t, "decline"):
		return "rejected"
	case strings.Contains(t, "end"), strings.Contains(t, "terminat"), strings.Contains(t, "hangup"):
		return "ended"
	case strings.Contains(t, "start"), strings.Contains(t, "ring"), strings.Contains(t, "offer"), strings.Contains(t, "invite"):
		return "ringing"
	}
	return ""
}

// fbCallID is the call an fb:call event belongs to: its parent's ID, else its own.
func fbCallID(evt *events.FBCallEvent) string {
	if evt.ParentID != "" {
		return evt.ParentID
	}
	return evt.ID
}

// fbCallVideo reports whether an fb:call call_type is a video call.
func fbCallVideo(callType string) bool {
	return strings.Contains(strings.ToLower(callType), "video")
}

// fbCallBody is the text of an fb:call event's call message.
func fbCallBody(video bool, state string, evt *events.FBCallEvent) string {
	kind := "voice call"
	if video {
		kind = "video call"
	}
	switch state {
	case "ringing":
		return "Incoming " + kind
	case "missed":
		return "Missed " + kind
	case "rejected":
		return "Declined " + kind
	}
	if evt.Duration > 0 {
		return fmt.Sprintf("%s%s ended (%s)", strings.ToUpper(kind[:1]), kind[1:], exfmt.Duration(evt.Duration))
	}
	return strings.ToUpper(kind[:1]) + kind[1:] + " ended"
}

// handleFBCall bridges an end-to-end encrypted Messenger chat's call event as a call message, so
// a ringing call can alert and its end can be recorded. It never answers or declines a call.
func (m *MetaClient) handleFBCall(evt *events.FBCallEvent) bool {
	state := fbCallState(evt.EventType)
	log := m.UserLogin.Log.With().Str("call_event_type", evt.EventType).Str("call_type", evt.CallType).Logger()
	if state == "" || evt.Chat.IsEmpty() {
		log.Info().Msg("Ignoring Messenger call event of an unknown type")
		return true
	}
	video := fbCallVideo(evt.CallType)
	body := fbCallBody(video, state, evt)
	durationSec := int(evt.Duration.Seconds())
	log.Info().Str("call_state", state).Msg("Bridging Messenger call event")
	return m.Main.Bridge.QueueRemoteEvent(m.UserLogin, &simplevent.Message[*events.FBCallEvent]{
		EventMeta: simplevent.EventMeta{
			Type:         bridgev2.RemoteEventMessage,
			PortalKey:    m.makeWAPortalKey(evt.Chat),
			Sender:       m.makeWAEventSender(evt.Actor),
			Timestamp:    evt.Timestamp,
			CreatePortal: true,
		},
		Data: evt,
		// One call's events share ParentID; upstream keys its call message the same way.
		ID: metaid.MakeWAMessageID(evt.Chat, evt.Actor, "call-"+fbCallID(evt)+"-"+state),
		ConvertMessageFunc: func(ctx context.Context, portal *bridgev2.Portal, intent bridgev2.MatrixAPI, data *events.FBCallEvent) (*bridgev2.ConvertedMessage, error) {
			part := msgconv.CallPart(video, state, body)
			part.Extra["most.call_id"] = "fb:" + fbCallID(data)
			if durationSec > 0 {
				part.Extra["most.call_duration"] = durationSec
			}
			return &bridgev2.ConvertedMessage{Parts: []*bridgev2.ConvertedMessagePart{part}}, nil
		},
	}).Success
}
