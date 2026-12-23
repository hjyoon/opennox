package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type wolListingOriginalCall struct {
	Pending uint32
	GameID  uint32 `json:"game_id"`
}

type gameSettingsMetadataOriginal struct {
	SHA256     string `json:"game_exe_sha256"`
	Selections []struct {
		Before, Selected, After, Returned uint32
		InitialRecord                     uint32 `json:"initial_record"`
	}
	Requests []struct {
		Name          string
		Listed, Relay bool
		HRESULT       uint32
		Reentrant     bool
		Before, After uint32
		IDAfter       uint32 `json:"id_after"`
		Calls         []wolListingOriginalCall
		Returned      int
	}
}

func readGameSettingsMetadataOriginal(t *testing.T) gameSettingsMetadataOriginal {
	t.Helper()
	var fixture gameSettingsMetadataOriginal
	data, err := os.ReadFile("testdata/wol_game_settings_metadata_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(fixture.Selections) != 10 || len(fixture.Requests) != 6 {
		t.Fatal("unexpected GAME.EXE settings selection and listing reference")
	}
	return fixture
}

func TestGameSettingsIndexMatchesGAMEEXE416580(t *testing.T) {
	fixture := readGameSettingsMetadataOriginal(t)
	oldIndex := ActiveGameSettingsIndex_416580()
	t.Cleanup(func() { SetActiveGameSettingsIndex_62F17C(oldIndex) })
	const base = 0x5D4594
	for _, tc := range fixture.Selections {
		t.Run(fmt.Sprintf("%#x to %#x", tc.Before, tc.Selected), func(t *testing.T) {
			SetActiveGameSettingsIndex_62F17C(int32(tc.Before))
			initial := memmap.PtrOff(base, uintptr(tc.InitialRecord-base))
			if index := uint32(ActiveGameSettingsIndex_416580()); index != tc.Before || activeGameSettingsRecord_4165B0() != initial {
				t.Fatalf("initial index %#x and record %p, original %#x and record %p",
					index, activeGameSettingsRecord_4165B0(), tc.Before, initial)
			}
			selected := selectGameSettingsRecord_4165D0(int32(tc.Selected))
			want := memmap.PtrOff(base, uintptr(tc.Returned-base))
			if selected != want || activeGameSettingsRecord_4165B0() != want || uint32(ActiveGameSettingsIndex_416580()) != tc.After {
				t.Fatalf("selected %p, active %p, index %#x; original %p, index %#x",
					selected, activeGameSettingsRecord_4165B0(), uint32(ActiveGameSettingsIndex_416580()), want, tc.After)
			}
			if direct := GameSettingsRecord_416590(int32(tc.Selected)); unsafe.Pointer(direct) != want {
				t.Fatalf("record for index %#x is %p, original %p", tc.Selected, direct, want)
			}
		})
	}
}

func TestWOLListingRequestMatchesGAMEEXE41D650(t *testing.T) {
	checkWOLListingRequestsAgainstGAMEEXE(t, func() int { return bool2int(RequestWOLGameListingUpdate_41D650()) })
}

func checkWOLListingRequestsAgainstGAMEEXE(t *testing.T, request func() int) {
	t.Helper()
	fixture := readGameSettingsMetadataOriginal(t)
	oldRecords, oldQueue := wolGameRecords_656254, QueueWestwoodRoundStart
	oldPending, oldID := WOLGameListingUpdatePending_416650(), PublishedServerSettings_416640().WOLGameID
	login := (*[8]byte)(unsafe.Pointer(wolLoginNameBuffer_656E78()))
	oldLogin := *login
	t.Cleanup(func() {
		wolGameRecords_656254, QueueWestwoodRoundStart = oldRecords, oldQueue
		SetWOLGameListingUpdatePending_62F188(int32(oldPending))
		PublishedServerSettings_416640().WOLGameID = oldID
		*login = oldLogin
	})

	const startingID = 0x2468ace1
	for _, tc := range fixture.Requests {
		t.Run(tc.Name, func(t *testing.T) {
			SetWOLGameListingUpdatePending_62F188(int32(tc.Before))
			PublishedServerSettings_416640().WOLGameID = startingID
			*login = [8]byte{}
			copy(login[:], "NoxHost")
			wolGameRecords_656254 = nil
			if tc.Listed {
				var record [wolGameRecordNameOffsetPE32 + 8]byte
				copy(record[wolGameRecordNameOffsetPE32:], login[:])
				wolGameRecords_656254 = &wolGameListNode{Record: unsafe.Pointer(&record[0])}
			}

			var calls []wolListingOriginalCall
			QueueWestwoodRoundStart = nil
			if tc.Relay {
				QueueWestwoodRoundStart = func() bool {
					calls = append(calls, wolListingOriginalCall{uint32(WOLGameListingUpdatePending_416650()), PublishedServerSettings_416640().WOLGameID})
					if tc.Reentrant {
						ApplyWOLGameID_416670(tc.IDAfter)
					}
					return int32(tc.HRESULT) >= 0
				}
			}
			if result := request(); result != tc.Returned {
				t.Fatalf("request returned %d, original %d", result, tc.Returned)
			}
			if after, id := uint32(WOLGameListingUpdatePending_416650()), PublishedServerSettings_416640().WOLGameID; after != tc.After || id != tc.IDAfter {
				t.Fatalf("pending %#x, ID %#x; original %#x, %#x", after, id, tc.After, tc.IDAfter)
			}
			wantCalls := tc.Calls
			if !tc.Listed && tc.Relay {
				// An active Go channel can send even when the legacy listing is empty.
				wantCalls = []wolListingOriginalCall{{tc.Before, startingID}}
			}
			if !slices.Equal(calls, wantCalls) {
				t.Fatalf("dispatch observations %v, want %v", calls, wantCalls)
			}
		})
	}
}
