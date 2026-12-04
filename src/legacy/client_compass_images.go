package legacy

import (
	"strconv"

	"github.com/opennox/opennox/v1/common/memmap"
)

func LoadMapgenCompassImages_4A9C80() int {
	*memmap.PtrUint32(0x5D4594, 1309664) = 0
	for i := 1; i <= 4; i++ {
		handle := Nox_xxx_gLoadImg("Compass" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, mapgenCompassBackgroundImagesOffset_714160+uintptr(4*(i-1))) = uint32(uintptr(handle))
	}
	for i := 1; i <= 32; i++ {
		handle := Nox_xxx_gLoadImg("CompassMainArrow" + strconv.Itoa(i)).C()
		*memmap.PtrUint32(0x5D4594, mapgenCompassArrowImagesOffset_7140E0+uintptr(4*(i-1))) = uint32(uintptr(handle))
	}
	return 1
}
