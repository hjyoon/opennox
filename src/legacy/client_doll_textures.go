package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func loadDollTexture(source, destination uintptr) {
	name := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, source)))
	*memmap.PtrPtr(0x973A20, destination) = unsafe.Pointer(Nox_xxx_gLoadImg(name).C())
}

func Sub_4BFAD0() int {
	for variant := uintptr(0); variant < 2; variant++ {
		loadDollTexture(180960+4*variant, 16+4*variant)
		loadDollTexture(180968+4*variant, 24+4*variant)
		for layer := uintptr(0); layer < 26; layer++ {
			index := 26*variant + layer
			loadDollTexture(180976+4*index, 32+4*index)
		}
		for layer := uintptr(0); layer < 27; layer++ {
			index := 27*variant + layer
			loadDollTexture(181184+4*index, 256+4*index)
		}
	}
	*memmap.PtrPtr(0x5D4594, 1319052) = unsafe.Pointer(Nox_xxx_gLoadImg("MaleMedievalCloakTop").C())
	return 1
}
