package opennox

import (
	"bytes"
	"reflect"
	"testing"
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

// This unit-test platform overrides only Ticks. All other platform behavior
// remains delegated, and the original owner is restored before the next test.
// These are deterministic unit clocks, not native elapsed-delay observations.
type inputDelayClockR275 struct {
	platform.Platform
	now   uint32
	reads int
}

func (p *inputDelayClockR275) Ticks() time.Duration {
	p.reads++
	if env.IsE2E() {
		return time.Duration(p.now)
	}
	return time.Duration(p.now) * time.Millisecond
}

func inputDelayFixtureR275(t *testing.T, host bool) (*Client, *inputDelayClockR275) {
	t.Helper()
	inputHostModeR273(t, host)
	previousPlatform := platform.Get()
	info := clientPlayerInfo()
	previousInfo := *info
	clock := &inputDelayClockR275{Platform: previousPlatform, now: 1000}
	platform.Set(clock)
	info.PlayerClassVal = byte(player.Conjurer)
	t.Cleanup(func() {
		*info = previousInfo
		platform.Set(previousPlatform)
	})
	return inputClientFixtureR273(t), clock
}

func inputDelaySentinelRingR275(start, count int) CtrlEventHandler {
	ctrl := CtrlEventHandler{
		frameInputTick: 1000, playerOrientation: 0x51, pendingWriteIndex: (start + count) % ctrlEventCap,
		pendingReadIndex: start, recentControlCount: 23, historyReadIndex: 17,
		mouseInputMode_68AEDC: 0x91, joystickBindingsBlocked_68BB00: true, frameControlFlags_68C724: 0xabcdef01,
		preparedInputPackets: []byte{0xee, 0xff},
	}
	for i := range ctrl.pendingControls {
		ctrl.pendingControls[i] = queuedControlEvent{inputTick: 0x12345678, PlayerCtrl: server.PlayerCtrl{
			Code: player.CCJump, Data: 0xa5000000 + uint32(i), Active: true,
		}}
		ctrl.recentControls[i] = ctrl.pendingControls[i]
	}
	return ctrl
}

func inputDelayPrepareR275(t *testing.T, c *Client, clock *inputDelayClockR275, wantCursor int, events []queuedControlEvent) []byte {
	t.Helper()
	before, reads := *c.ctrl, clock.reads
	c.ctrl.preparePlayerInputPackets_42D510(player.InputWireOpenNox)
	wantState, gotState := before, *c.ctrl
	wantState.pendingReadIndex = wantCursor
	wantState.preparedInputPackets, gotState.preparedInputPackets = nil, nil
	if !reflect.DeepEqual(gotState, wantState) {
		t.Fatalf("producer changed state beyond consumed cursor: cursor %d -> %d, want %d", before.pendingReadIndex, c.ctrl.pendingReadIndex, wantCursor)
	}
	want := inputReferenceFramesR273(events)
	if !bytes.Equal(c.ctrl.preparedInputPackets, want) {
		t.Fatalf("prepared wire=%x, want=%x", c.ctrl.preparedInputPackets, want)
	}
	if clock.reads != reads+1 {
		t.Fatalf("producer clock reads=%d, want 1", clock.reads-reads)
	}
	return bytes.Clone(c.ctrl.preparedInputPackets)
}

func TestClientInputHostPartialDrainAllCursorsR275(t *testing.T) {
	c, clock := inputDelayFixtureR275(t, true)
	cases := 0
	for start := 0; start < ctrlEventCap; start++ {
		for _, count := range []int{0, 1, 2, 51, 64, 126, 127} {
			seen := make(map[int]bool)
			for _, cut := range []int{0, count / 2, max(0, count-1), count} {
				if seen[cut] {
					continue
				}
				seen[cut] = true
				for activity := 0; activity < 3; activity++ {
					clock.now = 1000
					*c.ctrl = inputDelaySentinelRingR275(start, count)
					events := make([]queuedControlEvent, count)
					for i := range events {
						events[i] = queuedControlEvent{inputTick: 1050, PlayerCtrl: server.PlayerCtrl{
							Code: []player.CtrlCode{29, 1, 6}[i%3], Data: 0x89abcd00 + uint32(i),
							Active: activity == 0 || activity == 1 && i%2 == 0,
						}}
						if i == cut {
							events[i].inputTick = 1051
						} else if i > cut {
							// Older ready entries after a future head cannot bypass it.
							events[i].inputTick = 999
						}
						c.ctrl.pendingControls[(start+i)%ctrlEventCap] = events[i]
					}
					cursor := (start + cut) % ctrlEventCap
					inputDelayPrepareR275(t, c, clock, cursor, events[:cut])
					inputDelayPrepareR275(t, c, clock, cursor, nil)
					clock.now = 1001 // The preserved 1051 head is now exactly due.
					inputDelayPrepareR275(t, c, clock, c.ctrl.pendingWriteIndex, events[cut:])
					inputDelayPrepareR275(t, c, clock, c.ctrl.pendingWriteIndex, nil)
					cases++
				}
			}
		}
	}
	if cases != 8448 {
		t.Fatalf("matrix case count=%d, want 8448", cases)
	}
}

func TestClientInputHostInactiveFutureGateAndAppendR275(t *testing.T) {
	c, clock := inputDelayFixtureR275(t, true)
	*c.ctrl = inputDelaySentinelRingR275(126, 4)
	events := inputRepeatEventsR273(4, player.CCOrientation)
	events[0].inputTick, events[1].inputTick, events[2].inputTick, events[3].inputTick = 1050, 1051, 1052, 999
	events[1].Active = false
	for i, event := range events {
		c.ctrl.pendingControls[(126+i)%ctrlEventCap] = event
	}
	inputDelayPrepareR275(t, c, clock, 127, events[:1])
	inputDelayPrepareR275(t, c, clock, 127, nil)
	before := *c.ctrl
	c.ctrl.queueControl_42E670(player.CCMoveForward, 0x73)
	want := before
	want.pendingControls[2] = queuedControlEvent{inputTick: 1000, PlayerCtrl: server.PlayerCtrl{Code: player.CCMoveForward, Data: 0x73, Active: true}}
	want.pendingWriteIndex = 3
	if !reflect.DeepEqual(*c.ctrl, want) {
		t.Fatal("append after partial drain overwrote retained entries or changed unrelated state")
	}
	inputDelayPrepareR275(t, c, clock, 127, nil)
	clock.now = 1001
	// The now-due inactive head is consumed, but the next future entry still
	// blocks its older successor. No inactive-only MSG_PLAYER_INPUT is emitted.
	inputDelayPrepareR275(t, c, clock, 0, nil)
	inputDelayPrepareR275(t, c, clock, 0, nil)
	clock.now = 1002
	tail := append(append([]queuedControlEvent(nil), events[2:]...), want.pendingControls[2])
	inputDelayPrepareR275(t, c, clock, 3, tail)
	inputDelayPrepareR275(t, c, clock, 3, nil)
}

func TestClientInputHostLongPrefixTailAndBackpressureR275(t *testing.T) {
	c, clock := inputDelayFixtureR275(t, true)
	*c.ctrl = inputDelaySentinelRingR275(125, 127)
	events := inputRepeatEventsR273(127, 29)
	for i := range events {
		events[i].inputTick = 1050
		if i == 64 {
			events[i].inputTick = 1051
		}
		c.ctrl.pendingControls[(125+i)%ctrlEventCap] = events[i]
	}
	cursor := (125 + 64) % ctrlEventCap
	prepared := inputDelayPrepareR275(t, c, clock, cursor, events[:64])
	if parts := inputFrameEventsR273(t, prepared); len(parts) != 3 || len(prepared) != 518 {
		t.Fatalf("long ready prefix must retain three complete bounded envelopes, got %d bytes", len(prepared))
	}
	filler := bytes.Repeat([]byte{byte(netmsg.MSG_KEEP_ALIVE)}, originalInputQueueByteLimit)
	if !c.srv.NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, filler) {
		t.Fatal("could not fill existing legitimate message queue")
	}
	before := *c.ctrl
	list := c.srv.NetList.ByInd(server.HostPlayerIndex, netlist.Kind0)
	if c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) || list.Count() != 1 || list.Size() != len(filler) ||
		!reflect.DeepEqual(*c.ctrl, before) || !bytes.Equal(c.ctrl.preparedInputPackets, prepared) {
		t.Fatal("sender backpressure changed retained cursor/prepared prefix or queued a partial message")
	}
	if got := c.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, filler) {
		t.Fatal("failed send altered existing queue bytes")
	}
	if !c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) || !reflect.DeepEqual(*c.ctrl, before) ||
		!bytes.Equal(c.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0), prepared) {
		t.Fatal("explicit retry of unchanged prepared prefix failed after queue recovery")
	}
	inputDelayPrepareR275(t, c, clock, cursor, nil)
	if !c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) || list.Count() != 0 {
		t.Fatal("repeated blocked prepare queued an empty header or replayed consumed prefix")
	}
	clock.now = 1001
	tail := inputDelayPrepareR275(t, c, clock, c.ctrl.pendingWriteIndex, events[64:])
	if len(inputFrameEventsR273(t, tail)) != 3 || !c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) ||
		!bytes.Equal(c.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0), tail) {
		t.Fatal("delayed tail did not retain complete framing/order through actual sender")
	}
	inputDelayPrepareR275(t, c, clock, c.ctrl.pendingWriteIndex, nil)
	// No receiver storage/admission policy or transport-level retry guarantee
	// is inferred from these producer/sender queue checks.
}

func TestClientInputHostFullGuardAllCursorsR275(t *testing.T) {
	c, _ := inputDelayFixtureR275(t, true)
	for start := 0; start < ctrlEventCap; start++ {
		*c.ctrl = inputDelaySentinelRingR275(start, 127)
		before := *c.ctrl
		c.ctrl.queueControl_42E670(player.CCOrientation, 0x53)
		if !reflect.DeepEqual(*c.ctrl, before) {
			t.Fatalf("full ring admitted input at read=%d write=%d", start, before.pendingWriteIndex)
		}
		*c.ctrl = inputDelaySentinelRingR275(start, 126)
		before = *c.ctrl
		c.ctrl.queueControl_42E670(player.CCOrientation, 0x71)
		want := before
		want.pendingControls[before.pendingWriteIndex] = queuedControlEvent{inputTick: 1000, PlayerCtrl: server.PlayerCtrl{Code: player.CCOrientation, Data: 0x71, Active: true}}
		want.pendingWriteIndex = (before.pendingWriteIndex + 1) % ctrlEventCap
		if !reflect.DeepEqual(*c.ctrl, want) {
			t.Fatalf("last available slot append changed unrelated state at read=%d write=%d", start, before.pendingWriteIndex)
		}
		before = *c.ctrl
		c.ctrl.queueControl_42E670(player.CCMoveForward, 0x99)
		if !reflect.DeepEqual(*c.ctrl, before) {
			t.Fatalf("newly full ring admitted extra input at read=%d write=%d", start, before.pendingWriteIndex)
		}
	}
}

func TestClientInputHostPendingPauseDedupR275(t *testing.T) {
	c, clock := inputDelayFixtureR275(t, true)
	for _, active := range []bool{false, true} {
		*c.ctrl = inputDelaySentinelRingR275(127, 2)
		c.ctrl.pendingControls[127] = queuedControlEvent{inputTick: 1051, PlayerCtrl: server.PlayerCtrl{Code: player.CCAction, Data: 0x61, Active: active}}
		c.ctrl.pendingControls[0] = queuedControlEvent{inputTick: 999, PlayerCtrl: server.PlayerCtrl{Code: player.CCJump, Active: true}}
		before := *c.ctrl
		c.ctrl.queueControl_42E670(player.CCAction, 0x99)
		if !reflect.DeepEqual(*c.ctrl, before) {
			t.Fatalf("pending pause-mode duplicate changed ring (active=%t)", active)
		}
		inputDelayPrepareR275(t, c, clock, 127, nil)
		before = *c.ctrl
		c.ctrl.queueControl_42E670(player.CCAction, 0x88)
		if !reflect.DeepEqual(*c.ctrl, before) {
			t.Fatalf("blocked prepare lost pending pause-mode dedup (active=%t)", active)
		}
	}
}

func TestClientInputNonHostIgnoresTickGateR275(t *testing.T) {
	c, clock := inputDelayFixtureR275(t, false)
	*c.ctrl = inputDelaySentinelRingR275(117, 0)
	c.ctrl.pendingWriteIndex = 128
	events := inputRepeatEventsR273(128, 29)
	for i := range events {
		events[i].inputTick = 1051
		events[i].Active = i%3 != 1
		c.ctrl.pendingControls[i] = events[i]
	}
	wire := inputDelayPrepareR275(t, c, clock, 117, events)
	if !c.queuePreparedPlayerControls_43C918(server.HostPlayerIndex) || !bytes.Equal(c.srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0), wire) {
		t.Fatal("non-host active-event serialization or actual sender changed")
	}
	if again := inputDelayPrepareR275(t, c, clock, 117, events); !bytes.Equal(again, wire) {
		t.Fatal("non-host producer unexpectedly gained host cursor-consumption behavior")
	}
}

// uint32 timestamp wrap and the original owner's higher-word arithmetic are
// explicitly outside R275. These tests assert only cursor retention and the
// modulo full guard; no 64-bit timing equivalence is claimed.

func TestConsecutiveMouseActionPressesReachTheWire(t *testing.T) {
	for _, mode := range []struct {
		name string
		host bool
	}{
		{name: "local host", host: true},
		{name: "joined client"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			c, clock := inputDelayFixtureR275(t, mode.host)
			const action = player.CCAction
			want := []byte{byte(netmsg.MSG_PLAYER_INPUT), 4, byte(action), 0, 0, 0}
			for _, press := range []bool{true, true, false} {
				if !mode.host {
					c.ctrl.pendingWriteIndex = 0
				}
				c.ctrl.frameInputTick = uint64(clock.now)
				c.ctrl.enqueueControl(action, 0, press)
				c.ctrl.suppressRepeatedControls_42DD20()
				c.ctrl.preparePlayerInputPackets_42D510(player.InputWireOpenNox)
				var expected []byte
				if press {
					expected = want
				}
				if !bytes.Equal(c.ctrl.preparedInputPackets, expected) {
					t.Fatalf("new press=%t, frame=%d, input packet=%x, want %x", press, clock.now, c.ctrl.preparedInputPackets, expected)
				}
				clock.now += 33
			}
		})
	}
}
