package opennox

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerCursorDirection42DC88(t *testing.T) {
	// Directions from GAME.EXE with the gameplay x87 control word 0x0E7F.
	cases := []struct {
		offset image.Point
		want   uint8
	}{
		{image.Pt(0, 0), 0},
		{image.Pt(200, 0), 0},
		{image.Pt(0, 55), 64},
		{image.Pt(-200, 0), 128},
		{image.Pt(0, -55), 192},
		{image.Pt(304, 113), 14},
		{image.Pt(-417, 191), 110},
		{image.Pt(-113, 304), 78},
	}
	for _, tc := range cases {
		if got := playerCursorDirection_42DC88(tc.offset.X, tc.offset.Y); got != tc.want {
			t.Errorf("direction at cursor offset %v = %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestResetControlBindingsAndQueues42CD90(t *testing.T) {
	trace := &mouseInputTrace{prepared: []inputtrace.ControlMark{{ID: 17}}}
	trace.pendingControls[0], trace.pendingControls[ctrlEventCap-1] = 5, 9
	c := CtrlEventHandler{
		bindings: &CtrlEventBinding{}, playerOrientation: 129, frameControlFlags_68C724: 23,
		pendingWriteIndex: 11, pendingReadIndex: 7, recentControlCount: 3, historyReadIndex: 2,
		mouseInputMode_68AEDC: mouseInputModeIgnorePointer, joystickBindingsBlocked_68BB00: true, mouseTrace: trace,
	}
	for range 2 {
		c.ResetControlBindingsAndQueues_42CD90()
		if c.bindings != nil || c.mouseInputMode_68AEDC != 0 || c.joystickBindingsBlocked_68BB00 ||
			c.pendingWriteIndex != 0 || c.pendingReadIndex != 0 || c.recentControlCount != 0 || c.historyReadIndex != 0 {
			t.Fatal("bindings or input cursors survived reset")
		}
		if c.playerOrientation != 129 || c.frameControlFlags_68C724 != 23 {
			t.Fatal("reset modified orientation or frame flags")
		}
		if c.mouseTrace != trace || len(trace.prepared) != 0 || trace.pendingControls != [ctrlEventCap]uint64{} {
			t.Fatal("trace lost its owner or kept stale input marks")
		}
	}
}

func TestPlayerOrientationControls42DC30(t *testing.T) {
	previousCanvas := videoCanvasSize()
	previousOffset := viewportWorldOffset_6E0080
	t.Cleanup(func() {
		setVideoCanvasSize(previousCanvas)
		viewportWorldOffset_6E0080 = previousOffset
	})
	setVideoCanvasSize(image.Pt(640, 480))
	viewportWorldOffset_6E0080 = image.Pt(0, 939)
	for _, tc := range []struct {
		name         string
		host         bool
		mouseMode    byte
		highlight    bool
		cursor       image.Point
		wantFacing   uint32
		wantControls int
	}{
		{"guest cursor", false, 0, false, image.Pt(320, 480), 64, 2},
		{"host cursor", true, 0, false, image.Pt(640, 240), 0, 2},
		{"highlighted target Y", false, 0, true, image.Pt(320, 240), 192, 2},
		{"retain orientation in mode two", false, mouseInputModeIgnorePointer, true, image.Pt(320, 240), 147, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, clock := inputClockFixtureR276(t, tc.host, false)
			if tc.highlight {
				highlight := new(client.Drawable)
				highlight.SetPos(image.Pt(1200, 999))
				legacy.SetCursorHighlight_6E0154(highlight)
			}
			c.ctrl.playerOrientation = 147
			c.ctrl.mouseInputMode_68AEDC = tc.mouseMode
			c.ctrl.buildPlayerControls_42D6B0(tc.cursor, nil)
			if c.ctrl.playerOrientation != tc.wantFacing || c.ctrl.pendingWriteIndex != tc.wantControls {
				t.Fatalf("orientation=%d, controls=%d, want %d, %d", c.ctrl.playerOrientation, c.ctrl.pendingWriteIndex, tc.wantFacing, tc.wantControls)
			}
			wantControl := server.PlayerCtrl{Code: player.CCOrientation, Data: tc.wantFacing, Active: true}
			for _, event := range c.ctrl.pendingControls[:tc.wantControls] {
				if event.PlayerCtrl != wantControl || event.inputTick != clock.now {
					t.Fatalf("queued control=%+v, want %+v at tick %d", event, wantControl, clock.now)
				}
			}
			c.ctrl.preparePlayerInputPackets_42D510(player.InputWireOpenNox)
			record := []byte{byte(player.CCOrientation), 0, 0, 0, byte(tc.wantFacing)}
			wantWire := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(tc.wantControls * len(record))}, bytes.Repeat(record, tc.wantControls)...)
			if got := c.ctrl.preparedInputPackets; !bytes.Equal(got, wantWire) {
				t.Fatalf("orientation wire=%x, want %x", got, wantWire)
			}
		})
	}
}

func TestCursorBeyondRunDistance4F8C4B(t *testing.T) {
	cases := []struct {
		name     string
		cursor   image.Point
		position types.Pointf
		want     bool
	}{
		{"below threshold", image.Pt(163, 1024), types.Ptf(64, 1024), false},
		{"exactly at threshold", image.Pt(164, 1024), types.Ptf(64, 1024), false},
		{"just beyond threshold", image.Pt(164, 1024), types.Ptf(math.Nextafter32(64, 0), 1024), true},
		{"just inside threshold", image.Pt(164, 1024), types.Ptf(math.Nextafter32(64, 128), 1024), false},
		{"diagonal at threshold", image.Pt(124, 1104), types.Ptf(64, 1024), false},
		{"diagonal just beyond threshold", image.Pt(124, 1104), types.Ptf(math.Nextafter32(64, 0), 1024), true},
		{"squared distance rounds toward zero", image.Pt(164, 0), types.Ptf(64, 1.2e-6), false},
		{"unordered distance", image.Pt(164, 1024), types.Ptf(float32(math.NaN()), 1024), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cursorBeyondRunDistance_4F8C4B(tc.cursor, tc.position); got != tc.want {
				t.Errorf("cursor %v with player at %v gives %t, want %t", tc.cursor, tc.position, got, tc.want)
			}
		})
	}
}
