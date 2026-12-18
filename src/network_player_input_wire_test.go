package opennox

import (
	"bytes"
	"encoding/hex"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// The first body uses the records emitted by GAME.EXE 0042D510 for the given
// values. The second includes the OpenNox target fields of the last two spells.
const (
	westwoodInputBody = "01000000341a000000341b000000341200001c000000341200001d0000001e0000000500000034"
	openNoxInputBody  = "01000000341a0000001b0000001c000000341d000000341200001e000000341200000500000034"
)

func TestPlayerInputSpellWireLayouts(t *testing.T) {
	wasHost := noxflags.HasGame(noxflags.GameHost)
	noxflags.UnsetGame(noxflags.GameHost)
	if wasHost {
		t.Cleanup(func() { noxflags.SetGame(noxflags.GameHost) })
	}
	codes := []player.CtrlCode{
		player.CCOrientation, player.CCSpellGestureLowerRight, player.CCSpellGestureLowerLeft,
		player.CCSpellPatternEnd, player.CCCastQueuedSpell, player.CCCastMostRecentSpell, player.CCMoveRight,
	}
	for _, tc := range []struct {
		name    string
		layout  player.InputWireLayout
		body    string
		values  []uint32
		offsets []int
	}{
		{"Westwood", player.InputWireWestwood, westwoodInputBody, []uint32{0x34, 0x34, 0x1234, 0x1234, 0, 0, 0x34}, []int{1, 6, 11, 19, 27, 31, 35}},
		{"OpenNox", player.InputWireOpenNox, openNoxInputBody, []uint32{0x34, 0, 0, 0x34, 0x1234, 0x1234, 0x34}, []int{1, 6, 10, 14, 19, 27, 35}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ctrl CtrlEventHandler
			for i, code := range codes {
				ctrl.pendingControls[i].PlayerCtrl = server.PlayerCtrl{Code: code, Data: 0x1234, Active: true}
			}
			ctrl.pendingWriteIndex = len(codes)
			ctrl.preparePlayerInputPackets_42D510(tc.layout)
			body, err := hex.DecodeString(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			wire := append([]byte{byte(netmsg.MSG_PLAYER_INPUT), byte(len(body))}, body...)
			if got := ctrl.preparedInputPackets; !bytes.Equal(got, wire) {
				t.Fatalf("wire = %x, want %x", got, wire)
			}
			s := new(server.Server)
			pl := &server.Player{PlayerInd: 3, StatusFlags: server.PlayerStatusMapReady}
			wire = append(wire, byte(netmsg.MSG_KEEP_ALIVE))
			var offsets []int
			n, err := s.ReceivePlayerInputWithTrace(pl, wire[1:], tc.layout, func(offset int, _ player.CtrlCode) uint64 {
				offsets = append(offsets, offset)
				return uint64(len(offsets))
			})
			if err != nil || n != len(body)+1 || !slices.Equal(offsets, tc.offsets) {
				t.Fatalf("decoded %d bytes with offsets %v, err=%v", n, offsets, err)
			}
			queue := s.Players.Control.Player(pl.Index())
			index := 0
			for got := queue.First(); got != nil; got = queue.Next() {
				if index >= len(codes) || got.Code != codes[index] || got.Data != tc.values[index] || queue.TakeTraceID() != uint64(index+1) {
					t.Fatalf("control %d = %+v", index, got)
				}
				index++
			}
			if index != len(codes) {
				t.Fatalf("decoded %d controls, want %d", index, len(codes))
			}
		})
	}
}
