package connector

import (
	"testing"
	"time"

	"go.mau.fi/whatsmeow/types/events"
)

func TestFBCallState(t *testing.T) {
	for in, want := range map[string]string{
		"call_started": "ringing", "RING": "ringing", "missed_call": "missed", "call_ended": "ended",
		"call_rejected": "rejected", "something_else": "",
	} {
		if got := fbCallState(in); got != want {
			t.Errorf("fbCallState(%q) = %q, want %q", in, got, want)
		}
	}
	if !fbCallVideo("VIDEO") || fbCallVideo("audio") {
		t.Error("video detection")
	}
	if got := fbCallBody(true, "ended", &events.FBCallEvent{Duration: 65 * time.Second}); got != "Video call ended (1 minute and 5 seconds)" {
		t.Errorf("body: %q", got)
	}
	if got := fbCallBody(false, "ringing", &events.FBCallEvent{}); got != "Incoming voice call" {
		t.Errorf("body: %q", got)
	}
	if fbCallID(&events.FBCallEvent{ID: "b", ParentID: "a"}) != "a" || fbCallID(&events.FBCallEvent{ID: "b"}) != "b" {
		t.Error("call ID")
	}
	// The event types upstream mautrix-meta bridges, as Beeper shows them.
	if fbCallState("missed") != "missed" || fbCallState("ended") != "ended" {
		t.Error("upstream's event types")
	}
}
