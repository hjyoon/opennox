package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

var renderPixelTokens [2]byte

var (
	renderPixelConvertPack   = unsafe.Pointer(&renderPixelTokens[0])
	renderPixelConvertUnpack = unsafe.Pointer(&renderPixelTokens[1])
)

func Get_sub_480250() unsafe.Pointer { return renderPixelConvertPack }
func Get_sub_480220() unsafe.Pointer { return renderPixelConvertUnpack }

func unpackRenderPixel(rgb *[3]byte, packed *[2]byte) {
	rgb[0] = packed[0] << 3
	rgb[1] = byte(binary.LittleEndian.Uint16(packed[:])>>3) & 0xfc
	rgb[2] = packed[1] & 0xf8
}

func packRenderPixel(rgb *[3]byte, packed *[2]byte) {
	pixel := uint16(rgb[0]>>3) | uint16(rgb[1]&0xfc)<<3 | uint16(rgb[2]&0xf8)<<8
	binary.LittleEndian.PutUint16(packed[:], pixel)
}

func SetDisplayModeCallback_48A210(callback unsafe.Pointer) {
	const displayModeCallbackOffset_6F7BB4 = 1193504 // GAME.EXE 0048B05A supplies the enumerator callback.
	*memmap.PtrPtr(0x5D4594, displayModeCallbackOffset_6F7BB4) = callback
}
