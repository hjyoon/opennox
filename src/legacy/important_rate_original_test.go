package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type originalImportantRateRecord [6]uint32

func (r originalImportantRateRecord) entry() importantRateEntry {
	return importantRateEntry{
		resendsPerUpdate: uint8(r[0]), resendInterval: uint8(r[1]), updateRate: uint8(r[2]), padding03: uint8(r[3]),
		threshold: r[4], lowerThreshold: r[5],
	}
}

func TestImportantRateMatchesGAMEEXE4E4E50(t *testing.T) {
	var native struct {
		SHA256 string
		Cases  []struct {
			Name         string
			Operation    string
			Index        uint8
			Mode         int
			Rate         uint32
			FPS          uint32
			Initial      originalImportantRateRecord
			Packets      [][2]uint32
			StartStatus  uint32 `json:"start_status"`
			LookupPlayer bool   `json:"lookup_player"`
			Host         bool
			Output       originalImportantRateRecord
			Result       uint32
			FPSReads     int `json:"fps_reads"`
			Lookups      []ntype.PlayerInd
			Clears       [][2]uint32
			FinalStatus  uint32 `json:"final_status"`
		}
		Read []struct {
			Name     string
			Index    uint8
			Aliased  bool
			Result   uint32
			Initial  originalImportantRateRecord
			Output   originalImportantRateRecord
			Returned [3]uint32
		}
	}
	fixture, err := os.ReadFile("testdata/important_rate_original_4e4e50_4e5670.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixture, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 25 || len(native.Read) != 3 {
		t.Fatal("unexpected original rate reference")
	}

	rates := &importantQueue.rateControls
	oldRates, oldLast := *rates, importantQueue.last
	oldFPS, oldMode, oldRate := gameFPSHook, InternetGameFlag_85B7B0(), serverUpdateRate_588278
	oldLookup, oldCleanup, oldHost := importantPlayerByIndHook, importantPlayerPacketCleanupHook, importantGameHostHook
	oldRateGet := importantRateGetHook
	t.Cleanup(func() {
		*rates, importantQueue.last = oldRates, oldLast
		gameFPSHook, serverUpdateRate_588278 = oldFPS, oldRate
		SetInternetGameFlag_85B7B0(oldMode)
		importantPlayerByIndHook, importantPlayerPacketCleanupHook, importantGameHostHook = oldLookup, oldCleanup, oldHost
		importantRateGetHook = oldRateGet
	})
	importantRateGetHook = ServerUpdateRate_40A6C0
	for _, tc := range native.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			SetInternetGameFlag_85B7B0(tc.Mode)
			serverUpdateRate_588278 = tc.Rate
			fpsReads := 0
			gameFPSHook = func() uint32 { fpsReads++; return tc.FPS }

			player := server.Player{StatusFlags: tc.StartStatus}
			var lookups []ntype.PlayerInd
			importantPlayerByIndHook = func(index ntype.PlayerInd) *server.Player {
				lookups = append(lookups, index)
				if tc.LookupPlayer {
					return &player
				}
				return nil
			}
			var clears [][2]uint32
			importantPlayerPacketCleanupHook = func(index uint8) {
				clears = append(clears, [2]uint32{uint32(index), player.StatusFlags})
			}
			importantGameHostHook = func() bool { return tc.Host }
			packets := make([]importantPacket, len(tc.Packets))
			importantQueue.last = nil
			for i, packet := range tc.Packets {
				packets[i].recipient = int8(uint8(packet[0]))
				packets[i].acknowledgedMask = packet[1]
				packets[i].prev = importantQueue.last
				importantQueue.last = &packets[i]
			}

			for slot := range rates {
				i := uint32(slot)
				rates[slot] = originalImportantRateRecord{0x20 + i, 0x40 + i, 0x60 + i, 0x80 + i, 0xb0000000 + i, 0xc0000000 + i}.entry()
			}
			rates[tc.Index] = tc.Initial.entry()
			want := *rates
			want[tc.Index] = tc.Output.entry()
			var result uint32
			switch tc.Operation {
			case "calculate":
				result = uint32(updateImportantRateControl_4E4E50(int32(tc.Index)))
			case "player_reset":
				result = uint32(resetImportantPlayerRate_4E4F40(int32(tc.Index)))
			case "table_reset":
				for slot := range want {
					want[slot] = tc.Output.entry()
				}
				result = uint32(resetImportantRateControls_4E4EF0())
			case "adjust":
				result = adjustImportantResendRate_4E5670(tc.Index)
			default:
				t.Fatalf("unexpected reference operation %q", tc.Operation)
			}
			if result != tc.Result || *rates != want || fpsReads != tc.FPSReads {
				t.Fatalf("result = %08x, rate = %+v, FPS reads = %d, want %08x, %+v, %d",
					result, rates[tc.Index], fpsReads, tc.Result, want[tc.Index], tc.FPSReads)
			}
			if !slices.Equal(lookups, tc.Lookups) || !slices.Equal(clears, tc.Clears) || player.StatusFlags != tc.FinalStatus {
				t.Fatalf("lookups = %v, cleanup = %v, player status = %08x, want %v, %v, %08x",
					lookups, clears, player.StatusFlags, tc.Lookups, tc.Clears, tc.FinalStatus)
			}
		})
	}

	for _, tc := range native.Read {
		t.Run(tc.Name, func(t *testing.T) {
			rate := &rates[tc.Index]
			*rate = tc.Initial.entry()
			var threshold, interval, resends uint32
			out := &threshold
			if tc.Aliased {
				out = (*uint32)(unsafe.Pointer(rate))
			}
			result := readImportantRateControl_4E5630(tc.Index, out, &interval, &resends)
			returned := [3]uint32{*out, interval, resends}
			if result != tc.Result || *rate != tc.Output.entry() || returned != tc.Returned {
				t.Fatalf("read offset=%d values=%08x rate=%+v, want %d %08x %+v",
					result, returned, *rate, tc.Result, tc.Returned, tc.Output.entry())
			}
		})
	}
}
