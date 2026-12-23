package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
)

func TestImportantSequencesMatchGAMEEXE4E4F30(t *testing.T) {
	data, err := os.ReadFile("testdata/important_sequences_original_4e4f30_4e5770.json")
	if err != nil {
		t.Fatal(err)
	}
	var native struct {
		SHA256 string
		Cases  []struct {
			Name            string
			InitialSequence uint16 `json:"initial_sequence"`
			Wire            []string
			Delivered       []string
			Expected        uint16
		}
		ResetPlayer []int32 `json:"reset_player"`
		ResetAll    int32   `json:"reset_all"`
	}
	if err := json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 3 || len(native.ResetPlayer) != len(importantQueue.sendCounters) {
		t.Fatal("unexpected original sequence reference")
	}

	oldCounters, oldTicks := importantQueue.sendCounters, PlatformTicks
	t.Cleanup(func() {
		importantQueue.sendCounters = oldCounters
		PlatformTicks = oldTicks
	})
	PlatformTicks = func() uint64 { return 1_320 }
	t.Run("all original player slots", func(t *testing.T) {
		var initial importantCounters
		for i := range initial {
			initial[i] = uint16(0x4001 + 0x101*i)
		}
		for index, wantResult := range native.ResetPlayer {
			want := initial
			want[index] = 0
			importantQueue.sendCounters = initial
			if result := resetImportantPlayerCounter_4E4F30(int32(index)); result != wantResult || importantQueue.sendCounters != want {
				t.Fatalf("original reset for slot %d returned %d and set %v, want %d and %v",
					index, result, importantQueue.sendCounters, wantResult, want)
			}

			importantQueue.sendCounters = initial
			ResetImportantPlayerCounter_4E4F30(ntype.PlayerInd(index))
			if importantQueue.sendCounters != want {
				t.Fatalf("join reset for slot %d set %v, want %v", index, importantQueue.sendCounters, want)
			}
		}
		importantQueue.sendCounters = initial
		if result := resetImportantSendCounters_4E4ED0(); result != native.ResetAll || importantQueue.sendCounters != (importantCounters{}) {
			t.Fatalf("whole reset returned %d and set %v, want %d and zero counters",
				result, importantQueue.sendCounters, native.ResetAll)
		}
	})

	for _, tc := range native.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			var queue clientSequenceQueue
			expected := tc.InitialSequence
			for _, raw := range tc.Wire {
				data, err := hex.DecodeString(raw)
				if err != nil || len(data) == 0 {
					t.Fatalf("invalid original record %q: %v", raw, err)
				}
				if netmsg.Op(data[0]) == netmsg.MSG_IMPORTANT {
					continue
				}
				if len(data) < 4 || netmsg.Op(data[0]) != netmsg.MSG_SEQ_IMPORTANT || len(data) != 4+int(data[3]) {
					t.Fatalf("unexpected original sequence envelope %q", raw)
				}
				queue.add(expected, binary.LittleEndian.Uint16(data[1:3]), data[4:])
			}
			var delivered []string
			queue.drain(&expected, func(body []byte) { delivered = append(delivered, hex.EncodeToString(body)) })
			if expected != tc.Expected || !slices.Equal(delivered, tc.Delivered) {
				t.Fatalf("next sequence=%d and delivered %v, want %d and %v", expected, delivered, tc.Expected, tc.Delivered)
			}
		})
	}
}
