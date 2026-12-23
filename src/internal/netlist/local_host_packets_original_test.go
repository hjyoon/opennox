package netlist

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestLocalHostPacketPackingMatchesGAMEEXE494E90(t *testing.T) {
	var native struct {
		SHA256 string
		Cases  []struct {
			Name     string
			World    []int
			Messages []int
			Decoded  []struct {
				Size   int
				SHA256 string
			}
			WorldRemaining []int `json:"world_remaining"`
		}
	}
	fixture, err := os.ReadFile("testdata/local_host_receive_original_494e90.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixture, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 11 {
		t.Fatal("unexpected original host receive reference")
	}

	var scratch PacketBuffer
	for _, tc := range native.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			if len(tc.Decoded) != 2 {
				t.Fatalf("original decoder calls = %d, want 2", len(tc.Decoded))
			}
			list := New()
			list.Init()
			t.Cleanup(list.Free)
			worldQueue := list.ByInd(hostIndex, Kind2)
			messageQueue := list.ByInd(hostIndex, Kind1)
			addPackets := func(queue *MsgList, sizes []int, channel int) {
				for index, size := range sizes {
					data := make([]byte, size)
					for j := range data {
						data[j] = byte(j*29 + index*5 + channel*19)
					}
					queue.add(data, true)
				}
			}
			addPackets(worldQueue, tc.World, 1)
			addPackets(messageQueue, tc.Messages, 2)

			check := func(call int, batch []byte) {
				sum := sha256.Sum256(batch)
				want := tc.Decoded[call]
				if len(batch) != want.Size || hex.EncodeToString(sum[:]) != want.SHA256 {
					t.Fatalf("decoder call %d received %d bytes with SHA-256 %x, want %d bytes with %s",
						call+1, len(batch), sum, want.Size, want.SHA256)
				}
				if len(batch) != 0 && &batch[0] != &scratch[0] {
					t.Fatalf("decoder call %d did not use the supplied buffer", call+1)
				}
			}
			check(0, list.CopyWorldUpdatesInto_40F120(hostIndex, &scratch))
			check(1, list.CopyPacketsAInto(hostIndex, Kind1, &scratch))
			var remaining []int
			worldQueue.Each(func(packet []byte) bool {
				remaining = append(remaining, len(packet))
				return false
			})
			if !slices.Equal(remaining, tc.WorldRemaining) || messageQueue.Count() != 0 {
				t.Fatalf("remaining world records %v and %d ordinary records, want %v and 0",
					remaining, messageQueue.Count(), tc.WorldRemaining)
			}
		})
	}
}
