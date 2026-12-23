package legacy

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestImportantFlushMatchesGAMEEXE4E5770(t *testing.T) {
	type sendState struct {
		Index    int
		Sent     uint32
		Delay    uint8
		Resends  uint8
		LastSend uint32 `json:"last_send"`
		ACK      uint32
		Related  bool
	}
	var native struct {
		SHA256 string
		Cases  []struct {
			Name      string
			Player    uint8
			Kind      int32
			Frame     uint32
			FPS       uint32
			Rate      uint32
			Interval  uint8
			Cap       uint8
			Active    uint32
			HasPlayer bool `json:"has_player"`
			MapReady  bool `json:"map_ready"`
			Host      bool
			Replay    bool
			Reject    []int
			Packets   []struct {
				Recipient   uint8
				Data        string
				Sequence    *uint16
				Sent        uint32
				ACK         uint32
				Resends     uint8
				Delay       uint8
				Remove      bool
				ObjectFlags *object.Flags `json:"object_flags"`
				Known       uint32
			}
			Sent        []string
			Adjustments []uint8
			Scratch     string
			Remaining   []sendState
		}
	}
	fixture, err := os.ReadFile("testdata/important_flush_original_4e5770.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixture, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 23 {
		t.Fatal("unexpected original flush reference")
	}

	handles.InitHigh()
	t.Cleanup(handles.Release)
	scratch := &importantQueue.sequenceBuffer
	oldQueue, oldRates, oldScratch := importantQueue, *importantRateTable_752758(), *scratch
	oldMask := importantRecipientMaskC()
	oldFrame, oldFPS := gameFrameHook, gameFPSHook
	oldPlayer, oldHost := importantPlayerByIndHook, importantGameHostHook
	oldRate, oldAdjust := importantRateGetHook, importantRateAdjustHook
	oldSend, oldReplay := importantNetSendHook, importantReplayReadHook
	t.Cleanup(func() {
		importantQueue = oldQueue
		*importantRateTable_752758() = oldRates
		*scratch = oldScratch
		setImportantAllocClassC(oldQueue.pool)
		setImportantFirst(oldQueue.first)
		setImportantLast(oldQueue.last)
		setImportantRecipientMaskC(oldMask)
		gameFrameHook, gameFPSHook = oldFrame, oldFPS
		importantPlayerByIndHook, importantGameHostHook = oldPlayer, oldHost
		importantRateGetHook, importantRateAdjustHook = oldRate, oldAdjust
		importantNetSendHook, importantReplayReadHook = oldSend, oldReplay
	})

	for _, tc := range native.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			rate := &importantRateTable_752758()[tc.Player]
			rate.resendInterval, rate.resendsPerUpdate = tc.Interval, tc.Cap
			gameFrameHook = func() uint32 { return tc.Frame }
			gameFPSHook = func() uint32 { return tc.FPS }
			importantRateGetHook = func() uint32 { return tc.Rate }
			importantGameHostHook = func() bool { return tc.Host }
			importantReplayReadHook = func() bool { return tc.Replay }
			var sent []string
			importantNetSendHook = func(player uint8, kind int, data []byte) bool {
				if player != tc.Player || kind != int(tc.Kind) {
					t.Fatalf("sent to player %d, kind %d, want %d, %d", player, kind, tc.Player, tc.Kind)
				}
				sent = append(sent, hex.EncodeToString(data))
				return !slices.Contains(tc.Reject, len(sent))
			}
			var adjustments []uint8
			importantRateAdjustHook = func(player uint8) { adjustments = append(adjustments, player) }
			var player server.Player
			if tc.MapReady {
				player.StatusFlags = server.PlayerStatusMapReady
			}
			importantPlayerByIndHook = func(ind ntype.PlayerInd) *server.Player {
				if ind != ntype.PlayerInd(tc.Player) {
					t.Fatalf("looked up player %d, want %d", ind, tc.Player)
				}
				if tc.HasPlayer {
					return &player
				}
				return nil
			}
			for i := range scratch {
				scratch[i] = byte(0x70 + i*13)
			}
			wantScratch := *scratch
			wantPrefix, err := hex.DecodeString(tc.Scratch)
			if err != nil {
				t.Fatal(err)
			}
			copy(wantScratch[:], wantPrefix)
			setImportantRecipientMaskC(tc.Active)
			setImportantFirst(nil)
			setImportantLast(nil)
			pool := alloc.NewClassTHigh("important-flush-oracle", importantPacket{}, max(1, len(tc.Packets)))
			setImportantAllocClassC(pool.UPtr())
			t.Cleanup(func() {
				setImportantFirst(nil)
				setImportantLast(nil)
				setImportantAllocClassC(nil)
				pool.Free()
			})
			packets := make([]*importantPacket, 0, len(tc.Packets))
			for _, spec := range tc.Packets {
				body, err := hex.DecodeString(spec.Data)
				if err != nil {
					t.Fatal(err)
				}
				record := pool.NewObject()
				record.recipient, record.recipientMask = int8(spec.Recipient), tc.Active
				record.payloadSize = uint8(copy(record.payload[:], body))
				record.acknowledgedMask, record.sentMask = spec.ACK, spec.Sent
				record.resendCount, record.retryDelay[tc.Player] = spec.Resends, spec.Delay
				record.removeIfDisconnected = uint32(bool2int(spec.Remove))
				if spec.Sequence != nil {
					record.sequenceMode = server.ImportantPacketSequenced
					record.sequence[tc.Player] = *spec.Sequence
				}
				if spec.ObjectFlags != nil {
					related, free := alloc.NewHigh(server.Object{})
					related.ObjFlags, related.KnownPlayerMask = *spec.ObjectFlags, spec.Known
					t.Cleanup(free)
					setImportantRelatedObject(record, related)
				}
				if last := importantQueue.last; last != nil {
					setImportantNext(last, record)
					setImportantPrev(record, last)
				} else {
					setImportantFirst(record)
				}
				setImportantLast(record)
				packets = append(packets, record)
			}

			flushImportantPackets_4E5770(tc.Player, tc.Kind)
			if !slices.Equal(sent, tc.Sent) || !slices.Equal(adjustments, tc.Adjustments) {
				t.Fatalf("wire %v and adjustment %v, want %v and %v", sent, adjustments, tc.Sent, tc.Adjustments)
			}
			if *scratch != wantScratch {
				t.Fatal("sequence scratch did not match the original")
			}
			var state []sendState
			var prev *importantPacket
			for record := importantQueue.first; record != nil; record = record.next {
				index := slices.Index(packets, record)
				if index < 0 || record.prev != prev || len(state) >= len(packets) {
					t.Fatal("unexpected queue links after flushing")
				}
				state = append(state, sendState{
					Index: index, Sent: record.sentMask, Delay: record.retryDelay[tc.Player],
					Resends: record.resendCount, LastSend: record.lastSendFrame[tc.Player],
					ACK: record.acknowledgedMask, Related: record.relatedObject != nil,
				})
				prev = record
			}
			if prev != importantQueue.last || !slices.Equal(state, tc.Remaining) {
				t.Fatalf("queue state = %+v, want %+v", state, tc.Remaining)
			}
		})
	}
}
