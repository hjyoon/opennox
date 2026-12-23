package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestServerUpdateRateStateMatchesGAMEEXE40A6D0(t *testing.T) {
	type stateRead struct {
		Action string
		Rate   uint32
	}
	var native struct {
		SHA256  string
		Initial uint32
		Cases   []struct {
			Old, Requested, Result uint32
			Loaded                 bool
			Trace                  []stateRead
		}
	}
	data, err := os.ReadFile("testdata/server_update_rate_original_40a6d0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &native); err != nil {
		t.Fatal(err)
	}
	if native.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(native.Cases) != 60 || native.Initial != initialServerUpdateRate_588278 {
		t.Fatal("unexpected original outbound update rate reference")
	}

	previous := ServerUpdateRate_40A6C0()
	t.Cleanup(func() { serverUpdateRate_588278 = previous })
	for _, tc := range native.Cases {
		t.Run(fmt.Sprintf("from_%08x_to_%08x_loaded_%t", tc.Old, tc.Requested, tc.Loaded), func(t *testing.T) {
			serverUpdateRate_588278 = tc.Old
			var reads []stateRead
			defer headSettingsObserve409470(&headSettingsObserver409470{
				Flags: func(mask uint32) bool {
					if mask != uint32(noxflags.GameInitialMapLoaded) {
						t.Fatalf("queried game flags %#x", mask)
					}
					reads = append(reads, stateRead{"flags", ServerUpdateRate_40A6C0()})
					return tc.Loaded
				},
				Notify: func(recipient int32) int32 {
					if recipient != 159 {
						t.Fatalf("sent rate notification to recipient %d", recipient)
					}
					reads = append(reads, stateRead{"notify", ServerUpdateRate_40A6C0()})
					serverUpdateRate_588278 = 0xfefefefe
					return -7
				},
			})()
			if got := uint32(setServerUpdateRate_40A6D0(int32(tc.Requested))); got != tc.Result {
				t.Errorf("setter returned %#x, want %#x", got, tc.Result)
			}
			if got := ServerUpdateRate_40A6C0(); got != tc.Requested {
				t.Errorf("stored rate = %#x, want %#x", got, tc.Requested)
			}
			if !slices.Equal(reads, tc.Trace) {
				t.Errorf("observed reads = %+v, want %+v", reads, tc.Trace)
			}
		})
	}
}
