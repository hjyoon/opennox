package legacy

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

type mapgenExitThemeOriginalToken struct {
	Token *string
	Count uint32
}

func TestMapgenExitThemeAgainstGameEXE(t *testing.T) {
	// The original parser ran at 0051F800 with a controlled token source.
	data, err := os.ReadFile("testdata/mapgen_exit_theme_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name                 string
		Tokens               []string
		OriginalCount, Count uint32
		Mutations            [][2]uint32
		Result               int32
		Sides                [4]uint32
		Names                [4]string
		Destination          string
		Events               []mapgenExitThemeOriginalToken
	}
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 16 {
		t.Fatalf("original parser cases = %d, want 16", len(samples))
	}

	tokenReads := 0
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			theme := mapgenExitTheme{exitCount: int32(sample.OriginalCount)}
			for i := range theme.exits {
				for j := range theme.exits[i].name {
					theme.exits[i].name[j] = 0xc0 + byte(i)
				}
				theme.exits[i].side = 0x30 + uint32(i)
			}
			for i := range theme.destination {
				theme.destination[i] = 0xe7
			}
			var events []mapgenExitThemeOriginalToken
			index := 0
			next := func() (string, bool) {
				for _, changed := range sample.Mutations {
					if index == int(changed[0]) {
						theme.exitCount = int32(changed[1])
					}
				}
				event := mapgenExitThemeOriginalToken{Count: uint32(theme.exitCount)}
				if index >= len(sample.Tokens) {
					events = append(events, event)
					return "", false
				}
				token := sample.Tokens[index]
				event.Token = &token
				events = append(events, event)
				index++
				var legacy []byte
				for _, letter := range token {
					legacy = append(legacy, byte(letter))
				}
				return string(legacy), true
			}
			result := readMapgenExitSection_51F800(&theme, next)
			tokenReads += len(events)
			if result != sample.Result || uint32(theme.exitCount) != sample.Count || !reflect.DeepEqual(events, sample.Events) {
				gotEvents, _ := json.Marshal(events)
				wantEvents, _ := json.Marshal(sample.Events)
				t.Errorf("result=%d count=%d events=%s, want %d/%d/%s", result, theme.exitCount, gotEvents, sample.Result, sample.Count, wantEvents)
			}
			var sides [4]uint32
			for i, entry := range theme.exits {
				sides[i] = entry.side
				if got := hex.EncodeToString(entry.name[:]); got != sample.Names[i] {
					t.Errorf("exit %d name bytes = %s, want %s", i, got, sample.Names[i])
				}
			}
			if sides != sample.Sides {
				t.Errorf("directions = %v, want %v", sides, sample.Sides)
			}
			if got := hex.EncodeToString(theme.destination[:]); got != sample.Destination {
				t.Errorf("destination bytes = %s, want %s", got, sample.Destination)
			}
		})
	}
	if tokenReads != 66 {
		t.Errorf("token reads = %d, want 66", tokenReads)
	}
}

func TestMapgenExitThemeChecksSlotAfterDirectionRead(t *testing.T) {
	theme := mapgenExitTheme{exitCount: 3}
	tokens := []string{"OBJECT", "Gate", "EAST", "END"}
	reads := 0
	result := readMapgenExitSection_51F800(&theme, func() (string, bool) {
		index := reads
		reads++
		if index == 2 {
			theme.exitCount = 4
		}
		if index >= len(tokens) {
			return "", false
		}
		return tokens[index], true
	})
	if result != 0 || reads != 3 || theme.exitCount != 4 {
		t.Errorf("result=%d reads=%d count=%d, want 0/3/4", result, reads, theme.exitCount)
	}
	if name := string(theme.exits[3].name[:5]); name != "Gate\x00" || theme.exits[3].side != 0 {
		t.Errorf("last slot name=%q side=%d, want Gate and side 0", name, theme.exits[3].side)
	}
}
