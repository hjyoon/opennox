package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	trigAcosScale_583060       = 0x1.00002f1c1fe7ep+12
	trigAcosCenter_583068      = 1.0
	trigAcosStep_58306C        = 0x1p-12
	trigSineScale_583070       = 0x1p12
	trigSineStep_583078        = 0x1.921fb6p-10 // Original binary32 value widened to binary64.
	trigAcosTableOffset_626FBC = 0x626FBC - 0x5D4594
	trigReadyOffset_62EFBC     = 0x62EFBC - 0x5D4594
)

func trigInitNative414C90() byte {
	flag := memmap.PtrUint8(0x5D4594, trigReadyOffset_62EFBC)
	if *flag != 0 {
		return *flag
	}
	*flag = 1
	var sine noxrender.FixedSineTable
	for i := range sine {
		v := math.Sin(float64(i) * trigSineStep_583078)
		sine[i] = int32(mulFloat64TowardZero(v, trigSineScale_583070))
	}
	noxrender.SetFixedSineTable_85E3E0(sine)
	var last int64
	for i := 0; i < 8192; i++ {
		product := float64(float64(i) * trigAcosStep_58306C)
		v := math.Acos(product - trigAcosCenter_583068)
		last = int64(mulFloat64TowardZero(v, trigAcosScale_583060))
		*memmap.PtrUint32(0x5D4594, trigAcosTableOffset_626FBC+uintptr(i)*4) = uint32(last)
	}
	return byte(last)
}
