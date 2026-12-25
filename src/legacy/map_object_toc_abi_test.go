//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestLegacyMapTypeCodeEntriesUseActiveFile(t *testing.T) {
	previousFile := cryptfile.Global()
	previousIndex, previousCode := MapObjectTypeIndexForCode_42C2B0, MapObjectTypeCode_42C2E0
	previousSet := SetMapObjectTypeCode_42C310
	previousCount := MapObjectTypeCodeCount_42C300
	t.Cleanup(func() {
		cryptfile.SetGlobal(previousFile)
		MapObjectTypeIndexForCode_42C2B0, MapObjectTypeCode_42C2E0 = previousIndex, previousCode
		SetMapObjectTypeCode_42C310 = previousSet
		MapObjectTypeCodeCount_42C300 = previousCount
	})

	legacyCodes := ntype.MapObjectTypeCodes{0, 42, 71}
	MapObjectTypeIndexForCode_42C2B0 = legacyCodes.IndexForCode
	MapObjectTypeCode_42C2E0 = func(index int) uint16 { return legacyCodes[index] }
	MapObjectTypeCodeCount_42C300 = func() uint16 { return 2 }
	SetMapObjectTypeCode_42C310 = func(index int, code uint16) { legacyCodes[index] = code }

	file := &cryptfile.CryptFile{
		MapObjectTypeCodes:     ntype.MapObjectTypeCodes{0, 51, 86},
		MapObjectTypeCodeCount: 2,
	}
	cryptfile.SetGlobal(file)
	sub_42C310(0x45610001, 77)
	if got := sub_42C2E0(1); got != 77 || nox_xxx_objectTOCgetTT_42C2B0(77) != 1 ||
		sub_42C300() != 2 || legacyCodes[1] != 42 {
		t.Fatalf("active file code = %d, legacy code = %d", got, legacyCodes[1])
	}
	sub_42BFB0()
	if sub_42C300() != 0 || sub_42C2E0(1) != 0 || nox_xxx_objectTOCgetTT_42C2B0(86) != 0 {
		t.Fatal("reset left codes in the active file")
	}

	cryptfile.SetGlobal(nil)
	sub_42C310(0x45610002, 27)
	if got := sub_42C2E0(2); got != 27 || nox_xxx_objectTOCgetTT_42C2B0(42) != 1 || sub_42C300() != 2 {
		t.Fatalf("legacy code = %d after the low-word update", got)
	}
}
