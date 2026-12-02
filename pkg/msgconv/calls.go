package msgconv

import (
	"strings"

	"go.mau.fi/whatsmeow/proto/waArmadilloXMA"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/event"
)

// CallStateKey carries a call's state on a bridged call message, for clients that show calls:
// "ringing" (the call is going on now), "missed", "ended" or "group".
const CallStateKey = "most.call_state"

// CallPart is a bridged call message: the body, a Beeper call action and the call's state.
func CallPart(video bool, state, body string) *bridgev2.ConvertedMessagePart {
	callType := event.BeeperActionMessageCallTypeVoice
	if video {
		callType = event.BeeperActionMessageCallTypeVideo
	}
	return &bridgev2.ConvertedMessagePart{
		Type: event.EventMessage,
		Content: &event.MessageEventContent{
			MsgType: event.MsgNotice,
			Body:    body,
			BeeperActionMessage: &event.BeeperActionMessage{
				Type:     event.BeeperActionMessageCall,
				CallType: callType,
			},
		},
		Extra: map[string]any{CallStateKey: state},
	}
}

// callKind is "voice call" or "video call".
func callKind(video bool) string {
	if video {
		return "video call"
	}
	return "voice call"
}

// rtcCallState reads an end-to-end encrypted chat's call log (ExtendedContentMessage RTC_*
// target types): whether it is one, voice or video, and its state.
func rtcCallState(t waArmadilloXMA.ExtendedContentMessage_ExtendedContentType) (video bool, state string, ok bool) {
	switch t {
	case waArmadilloXMA.ExtendedContentMessage_RTC_AUDIO_CALL:
		return false, "ended", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_VIDEO_CALL:
		return true, "ended", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_AUDIO_CALL, waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_GROUP_AUDIO_CALL:
		return false, "missed", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_VIDEO_CALL, waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_GROUP_VIDEO_CALL:
		return true, "missed", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_GROUP_AUDIO_CALL:
		return false, "group", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_GROUP_VIDEO_CALL:
		return true, "group", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_AUDIO_CALL:
		return false, "ringing", true
	case waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_VIDEO_CALL:
		return true, "ringing", true
	}
	return false, "", false
}

// rtcCallToMatrix turns an RTC_* call log into a call message, keeping Messenger's own text.
func rtcCallToMatrix(content *waArmadilloXMA.ExtendedContentMessage) *bridgev2.ConvertedMessagePart {
	video, state, ok := rtcCallState(content.GetTargetType())
	if !ok {
		return nil
	}
	return CallPart(video, state, callBody(content.GetMessageText(), video, state))
}

// callBody is Messenger's text for a call, else ours: "Incoming video call", "Missed voice call".
func callBody(text string, video bool, state string) string {
	if text = strings.TrimSpace(text); text != "" {
		return text
	}
	kind := callKind(video)
	switch state {
	case "ringing":
		return "Incoming " + kind
	case "missed":
		return "Missed " + kind
	case "group":
		return "Group " + kind
	}
	return strings.ToUpper(kind[:1]) + kind[1:]
}

// xmaCallState is the state of a non-encrypted chat's call log XMA (xma_rtc_* CTA types).
func xmaCallState(ctaType string) string {
	switch {
	case strings.Contains(ctaType, "_missed_"):
		return "missed"
	case strings.Contains(ctaType, "ongoing"):
		return "ringing"
	case strings.Contains(ctaType, "group"):
		return "group"
	}
	return "ended"
}
