//go:build cgo

package legacy

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
)

func TestLocalizedStringExport40F1D0(t *testing.T) {
	original, catalogs := loadLocalizedRoutesOriginal(t)
	world := useLocalizedVariantTestCatalog(t, strman.New())
	source := internCStr(shopSource)
	for _, tc := range original.Shop {
		// An empty shop introduction skips the original lookup entirely.
		if tc.Key == "" || tc.Key[0] == 0 {
			continue
		}
		t.Run(fmt.Sprintf("%s/%q", tc.Catalog, tc.Key), func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			key := internCStr(tc.Key)
			world.Rand.Logic.Reset(tc.Seed)
			voice := internCStr("PriorVoice")
			text := nox_strman_loadString_40F1D0(key, &voice, source, 1128)
			tc.localizedRouteText.check(t, (*uint16)(unsafe.Pointer(text)), (*byte)(unsafe.Pointer(voice)))
			if got := world.Rand.Logic.Index(); got != tc.NextRNG {
				t.Errorf("RNG with voice output = %d, want %d", got, tc.NextRNG)
			}

			world.Rand.Logic.Reset(tc.Seed)
			text = nox_strman_loadString_40F1D0(key, nil, source, 1128)
			expectTextOnly := localizedRouteText{Key: tc.Key, Text: tc.Text}
			expectTextOnly.check(t, (*uint16)(unsafe.Pointer(text)), nil)
			if got := world.Rand.Logic.Index(); got != tc.NextRNG {
				t.Errorf("RNG with text-only output = %d, want %d", got, tc.NextRNG)
			}
		})
	}
}
