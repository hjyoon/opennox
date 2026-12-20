//go:build cgo

package legacy

import (
	"errors"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestMapSection426EA0ViaC(t *testing.T) {
	oldHandler := ReadMapSection_426EA0
	oldFile := cryptfile.Global()
	defer func() {
		ReadMapSection_426EA0 = oldHandler
		cryptfile.SetGlobal(oldFile)
	}()
	var seenName string
	var seenContext uintptr
	var seenRegion ntype.MapRegionCorners
	wantRegion := ntype.MapRegionCorners{
		North: ntype.Point32{X: 0x5a, Y: -11},
		West:  ntype.Point32{X: -22, Y: 33},
		East:  ntype.Point32{X: 44, Y: -55},
		South: ntype.Point32{X: 66, Y: -77},
	}
	ReadMapSection_426EA0 = func(region *ntype.MapRegionCorners, name string) (bool, error) {
		seenName = name
		seenContext = uintptr(unsafe.Pointer(region))
		seenRegion = *region
		switch name {
		case "Known":
			return true, nil
		case "Broken":
			return false, errors.New("section read failed")
		default:
			return false, nil
		}
	}
	for _, tc := range []struct {
		name       string
		wantResult int
		wantError  uint32
		wantClose  bool
	}{
		{"Known", 1, 0, false},
		{"known", 0, 0, false},
		{"Broken", 0, 1, true},
	} {
		cryptfile.SetGlobal(&cryptfile.CryptFile{})
		got := mapSectionViaC426EA0(tc.name)
		if got.result != tc.wantResult || got.error != tc.wantError ||
			(cryptfile.Global() == nil) != tc.wantClose {
			t.Fatalf("%q = %+v, closed=%v; want result=%d error=%d closed=%v",
				tc.name, got, cryptfile.Global() == nil, tc.wantResult, tc.wantError, tc.wantClose)
		}
		if seenName != tc.name || seenContext != got.context || seenRegion != wantRegion {
			t.Fatalf("%q callback = name %q context %#x region %+v, C context %#x", tc.name, seenName, seenContext, seenRegion, got.context)
		}
		if unsafe.Sizeof(uintptr(0)) > 4 && got.context <= math.MaxUint32 {
			t.Fatalf("C stack context %#x was not above 4GiB", got.context)
		}
	}
}
