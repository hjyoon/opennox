package legacy

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

// GAME.EXE 004AC980 runs with the shared drawable loader and the byte stream
// supplied by the fixture. The original light clamp and transfer order run
// inside the reference.
func TestOriginalColorLightMapTransfer(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_COLOR_LIGHT_MAP")
	if path == "" {
		path = "testdata/color_light_map_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Version                       int16
		Type                          int32
		Read, ChangeMode              bool
		CommonBytes, Result           uint32
		Initial, Input, Output, Light string
		Counts, FinalCounts           uint32
		Consumed                      int
		Events                        [][2]int
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 13 {
		t.Fatalf("invalid original ColorLight map trace %s: %v", path, err)
	}

	var differences, transfers, modeReads int
	for index, tc := range cases {
		var dr client.Drawable
		var initial [client.DrawableLightXferSize]byte
		if n, err := hex.Decode(initial[:], []byte(tc.Initial)); err != nil || n != len(initial) {
			t.Fatalf("case %d has invalid initial light data: %v", index, err)
		}
		input, err := hex.DecodeString(tc.Input)
		if err != nil {
			t.Fatalf("case %d has invalid stream data: %v", index, err)
		}
		dr.ApplyLightXferData(&initial)
		counts := dr.ColorLightKeyframeCountsWord()
		*counts = tc.Counts
		payloadBytes := tc.CommonBytes
		consumed, modeAccesses := 0, 0
		var output []byte
		var events [][2]int
		stream := clientMapObjectStream{
			payloadBytesRead: &payloadBytes,
			services: clientMapObjectServices{
				transferBytes: func(dst []byte) {
					events = append(events, [2]int{1, len(dst)})
					transfers++
					if tc.Read {
						consumed += copy(dst, input[consumed:])
					} else {
						output = append(output, dst...)
					}
				},
				readOnly: func() bool {
					read := tc.Read && !(tc.ChangeMode && modeAccesses != 0)
					modeAccesses++
					modeReads++
					if read {
						events = append(events, [2]int{2, 1})
					} else {
						events = append(events, [2]int{2, 0})
					}
					return read
				},
			},
		}
		transferDrawableColorLight_4AC980(&dr, tc.Type, tc.Version, stream)
		light := dr.LightXferData()
		if payloadBytes != tc.Result || consumed != tc.Consumed || *counts != tc.FinalCounts ||
			hex.EncodeToString(light[:]) != tc.Light || hex.EncodeToString(output) != tc.Output ||
			!slices.Equal(events, tc.Events) {
			differences++
			if differences <= 8 {
				t.Logf("case %d version %d read %t consumed %d/%d bytes %d/%d counts %08x/%08x, light %x/%s, events %v/%v",
					index, tc.Version, tc.Read, consumed, tc.Consumed, payloadBytes, tc.Result, *counts, tc.FinalCounts,
					light, tc.Light, events, tc.Events)
			}
		}
	}
	t.Logf("original ColorLight map cases=%d field transfers=%d mode reads=%d differences=%d",
		len(cases), transfers, modeReads, differences)
	if differences != 0 {
		t.Fail()
	}
}
