package msgconv

import (
	"testing"

	"go.mau.fi/whatsmeow/proto/waArmadilloXMA"
	"google.golang.org/protobuf/proto"
	"maunium.net/go/mautrix/event"
)

func TestRTCCallLogs(t *testing.T) {
	cases := []struct {
		t     waArmadilloXMA.ExtendedContentMessage_ExtendedContentType
		video bool
		state string
		body  string
	}{
		{waArmadilloXMA.ExtendedContentMessage_RTC_ONGOING_VIDEO_CALL, true, "ringing", "Incoming video call"},
		{waArmadilloXMA.ExtendedContentMessage_RTC_MISSED_AUDIO_CALL, false, "missed", "Missed voice call"},
		{waArmadilloXMA.ExtendedContentMessage_RTC_AUDIO_CALL, false, "ended", "Voice call"},
		{waArmadilloXMA.ExtendedContentMessage_RTC_GROUP_VIDEO_CALL, true, "group", "Group video call"},
	}
	for _, c := range cases {
		part := rtcCallToMatrix(&waArmadilloXMA.ExtendedContentMessage{TargetType: c.t.Enum()})
		if part == nil {
			t.Fatalf("%v: not a call", c.t)
		}
		wantType := event.BeeperActionMessageCallTypeVoice
		if c.video {
			wantType = event.BeeperActionMessageCallTypeVideo
		}
		if part.Content.BeeperActionMessage == nil || part.Content.BeeperActionMessage.CallType != wantType ||
			part.Extra[CallStateKey] != c.state || part.Content.Body != c.body {
			t.Errorf("%v: %+v %v", c.t, part.Content, part.Extra)
		}
	}
	kept := rtcCallToMatrix(&waArmadilloXMA.ExtendedContentMessage{TargetType: waArmadilloXMA.ExtendedContentMessage_RTC_VIDEO_CALL.Enum(), MessageText: proto.String("Video call · 4 min")})
	if kept.Content.Body != "Video call · 4 min" {
		t.Errorf("Messenger's text is kept: %q", kept.Content.Body)
	}
	if rtcCallToMatrix(&waArmadilloXMA.ExtendedContentMessage{TargetType: waArmadilloXMA.ExtendedContentMessage_MSG_EXTERNAL_LINK_SHARE.Enum()}) != nil {
		t.Error("a link share is not a call")
	}
	for in, want := range map[string]string{"xma_rtc_missed_audio": "missed", "xma_rtc_ongoing_video": "ringing", "xma_rtc_audio": "ended"} {
		if got := xmaCallState(in); got != want {
			t.Errorf("xmaCallState(%q) = %q, want %q", in, got, want)
		}
	}
}
