package noxrender

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

// The inputs and twelve DWORDs after each call were captured from the PE32
// setter and its original RGB555 unpack function, including the cache hits.
func TestPackedMaterialMatchesOriginal4341D0(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_PACKED_MATERIAL")
	if path == "" {
		path = "testdata/packed_material_4341d0.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var transcript struct {
		Executable string
		Function   string
		Cases      []struct {
			Index int
			Steps []struct {
				Packed uint32
				Mode   uint32
				State  [12]uint32
			}
		}
	}
	if err := json.Unmarshal(raw, &transcript); err != nil {
		t.Fatal(err)
	}
	if transcript.Executable != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		transcript.Function != "0x004341D0" || len(transcript.Cases) < 8 {
		t.Fatal("invalid original material transcript")
	}
	var calls, differences int
	for _, tc := range transcript.Cases {
		data := originalMaterialData()
		want := *data
		slot := tc.Index
		if slot < 0 || slot >= len(data.materials) {
			slot = 0
		}
		for _, step := range tc.Steps {
			calls++
			state := step.State
			want.materials[slot] = RenderMat{
				redLanesLow: state[0], redLanesHigh: state[1],
				greenLanesLow: state[2], greenLanesHigh: state[3],
				blueLanesLow: state[4], blueLanesHigh: state[5],
				Color:        RGB{int(state[6]), int(state[7]), int(state[8])},
				colorPadding: state[9], Color32: state[10], stridePadding: state[11],
			}
			data.SetMaterialPackedWithExpansion(tc.Index, step.Packed, step.Mode != 0)
			if *data != want {
				if differences == 0 {
					t.Errorf("slot %d, packed %#08x, expansion flag %#08x: got %+v, want %+v",
						tc.Index, step.Packed, step.Mode, data.materials[slot], want.materials[slot])
				}
				differences++
			}
		}
	}
	t.Logf("original packed material calls=%d, differences=%d", calls, differences)
}

func TestPackedMaterialPE32Layout(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 4 {
		t.Skip("PE32 renderer layout requires a 32-bit build")
	}
	var mat RenderMat
	got := [...]uintptr{
		unsafe.Offsetof(RenderData{}.materials), unsafe.Sizeof(mat),
		unsafe.Offsetof(mat.Color), unsafe.Offsetof(mat.Color32),
		unsafe.Sizeof(RenderData{}),
	}
	want := [...]uintptr{0x108, 48, 24, 40, 1056}
	if got != want {
		t.Fatalf("material base, stride, RGB offset, packed offset and renderer size = %v, want %v", got, want)
	}
}
