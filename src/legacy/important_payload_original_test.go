package legacy

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestImportantPayloadSlicesMatchGAMEEXE4E5030(t *testing.T) {
	const isolated = "OPENNOX_TEST_IMPORTANT_PAYLOAD_4E5030"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestImportantPayloadSlicesMatchGAMEEXE4E5030$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated important payload comparison: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	handles.InitHigh()
	t.Cleanup(handles.Release)
	const frame, removeIfDisconnected = 0x1346abab, 0x12a5fefe
	gameFrameHook = func() uint32 { return frame }
	fixture, err := os.ReadFile("testdata/important_payload_original_4e5030.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA256 string
		Cases  []struct {
			Name                string
			Recipient, Size     int
			Mode                uint8
			Mask                uint32
			HasHead             bool `json:"has_head"`
			Accepted, Allocated bool
			Sequence            [32]uint16
			Increments          []int
		}
		Replacement []struct {
			Name              string
			Size, Result      int
			OldACK            uint32 `json:"old_ack"`
			UnrelatedACK      uint32 `json:"unrelated_ack"`
			HeadIsReplacement bool   `json:"head_is_replacement"`
		}
	}
	if err := json.Unmarshal(fixture, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 12 || len(native.Replacement) != 2 {
		t.Fatal("unexpected important payload reference")
	}
	var initialCounters importantCounters
	for i := range initialCounters {
		initialCounters[i] = math.MaxUint16 - uint16(i)
	}
	initialCounters[7] = math.MaxUint16
	newPool := func(t *testing.T) alloc.ClassT[importantPacket] {
		pool := alloc.NewClassTHigh("important-payload-oracle", importantPacket{}, 3)
		setImportantAllocClassC(pool.UPtr())
		*importantSendCounters_7528E8() = initialCounters
		t.Cleanup(func() {
			setImportantFirst(nil)
			setImportantLast(nil)
			setImportantAllocClassC(nil)
			pool.Free()
		})
		return pool
	}
	for _, tc := range native.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			pool := newPool(t)
			setImportantRecipientMaskC(tc.Mask)
			var previous *importantPacket
			if tc.HasHead {
				previous = pool.NewObject()
				setImportantFirst(previous)
				setImportantLast(previous)
			}
			payload := make([]byte, tc.Size)
			for i := range payload {
				payload[i] = byte(19*i + 0x71)
			}
			wantPayload := bytes.Clone(payload)
			accepted := QueueImportantPacket_4E5030(tc.Recipient, payload, nil, removeIfDisconnected, int(tc.Mode)) == 1
			for i := range payload {
				payload[i] ^= 0xff
			}
			head := importantQueue.first
			if accepted != tc.Accepted || (head != previous) != tc.Allocated {
				t.Fatalf("accepted=%t allocated=%t, want %t and %t", accepted, head != previous, tc.Accepted, tc.Allocated)
			}
			if tc.Allocated {
				if head.createdFrame != frame || head.recipientMask != tc.Mask || head.recipient != int8(tc.Recipient) ||
					head.sequenceMode != tc.Mode || head.removeIfDisconnected != removeIfDisconnected {
					t.Fatal("created packet fields differ from the original")
				}
				if got := head.payload[:head.payloadSize]; !bytes.Equal(got, wantPayload) {
					t.Fatalf("queued payload = %x, want %x", got, wantPayload)
				}
				if head.sequence != tc.Sequence {
					t.Fatalf("sequence words = %v, want %v", head.sequence, tc.Sequence)
				}
				if head.prev != nil || head.next != previous ||
					(previous != nil && previous.prev != head) ||
					(previous == nil && importantQueue.last != head) ||
					(previous != nil && importantQueue.last != previous) {
					t.Fatal("packet was linked differently from the original")
				}
			}
			wantCounters := initialCounters
			for _, i := range tc.Increments {
				wantCounters[i]++
			}
			if got := *importantSendCounters_7528E8(); got != wantCounters {
				t.Fatalf("sequence counters = %v, want %v", got, wantCounters)
			}
		})
	}
	for _, tc := range native.Replacement {
		t.Run(tc.Name, func(t *testing.T) {
			newPool(t)
			const mask = 1<<0 | 1<<2 | 1<<7 | 1<<31
			setImportantRecipientMaskC(mask)
			unrelatedPayload := []byte{byte(netmsg.MSG_REPORT_INVENTORY_LOADED)}
			manaPayload := []byte{byte(netmsg.MSG_REPORT_MANA), 5, 0, 20, 0}
			if QueueImportantPacket_4E5030(2, unrelatedPayload, nil, 0, 0) != 1 ||
				QueueImportantPacket_4E5030(server.ImportantBroadcastRecipient, manaPayload, nil, 0, 0) != 1 {
				t.Fatal("could not prepare queued messages")
			}
			oldHead, unrelated := importantQueue.first, importantQueue.last
			replacement := make([]byte, tc.Size)
			copy(replacement, manaPayload)
			got := replaceQueuedImportantPacket_4E5450(7, replacement, nil, 1)
			if got != int32(tc.Result) || oldHead.acknowledgedMask != tc.OldACK || unrelated.acknowledgedMask != tc.UnrelatedACK {
				t.Errorf("replacement return and acknowledgments = %d, %#x, %#x, want %d, %#x, %#x",
					got, oldHead.acknowledgedMask, unrelated.acknowledgedMask, tc.Result, tc.OldACK, tc.UnrelatedACK)
			}
			if head := importantQueue.first; (head != oldHead) != tc.HeadIsReplacement || importantQueue.last != unrelated {
				t.Error("replacement changed the queue order")
			} else if head != oldHead && (head.next != oldHead || !bytes.Equal(head.payload[:head.payloadSize], replacement)) {
				t.Fatal("replacement did not copy its new payload before the old report")
			}
		})
	}
}
