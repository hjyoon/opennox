package gui

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestStoreInsertedListBoxTextOriginal4A3B43(t *testing.T) {
	// Observe the original row at entry to 004A3A70, before its bottom is remeasured.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name          string
			Text          []uint16
			Repeat        int
			InitialBottom uint32
			Result        struct {
				TextSHA256   string
				BeforeReflow uint32
			}
		}
	}
	raw, err := os.ReadFile("testdata/scroll_list_inserted_text_original_4a3b43.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original list text cases")
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			item := ScrollListBoxItem{ContentBottom: tc.InitialBottom}
			for i := range item.Text {
				item.Text[i] = 0xcafe
			}
			var source *uint16
			if tc.Text != nil {
				units := make([]uint16, tc.Repeat+len(tc.Text)+1)
				for i := range units[:tc.Repeat] {
					units[i] = 'x'
				}
				copy(units[tc.Repeat:], tc.Text)
				source = &units[0]
			}

			StoreInsertedListBoxText_4A3B43(&item, nil, source)
			var row [512]byte
			for i, unit := range item.Text {
				binary.LittleEndian.PutUint16(row[2*i:], unit)
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(row[:])); got != tc.Result.TextSHA256 {
				t.Errorf("stored UTF-16 hash %s, want %s", got, tc.Result.TextSHA256)
			}
			if item.ContentBottom != tc.Result.BeforeReflow {
				t.Errorf("bottom before reflow %#08x, want %#08x", item.ContentBottom, tc.Result.BeforeReflow)
			}
		})
	}
}
