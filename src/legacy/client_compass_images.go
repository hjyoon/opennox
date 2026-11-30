package legacy

import (
	"strconv"

	"github.com/opennox/opennox/v1/common/memmap"
)

func Nox_xxx_compassGenStrings_4A9C80() int {
	*memmap.PtrUint32(0x5D4594, 1309664) = 0
	for i := 1; i <= 4; i++ {
		h := Nox_xxx_gLoadImg("Compass" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, 1309644+uintptr(4*(i-1))) = uint32(uintptr(h))
	}
	for i := 1; i <= 32; i++ {
		h := Nox_xxx_gLoadImg("CompassMainArrow" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, 1309516+uintptr(4*(i-1))) = uint32(uintptr(h))
	}
	return 1
}
