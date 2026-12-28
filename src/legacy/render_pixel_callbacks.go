package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	renderPixelPackCallbackOffset_975D3C   = 0x975D3C - 0x973F18 // GAME.EXE 0047FF05 installs the 565 packer.
	renderPixelUnpackCallbackOffset_975398 = 0x975398 - 0x973F18 // GAME.EXE 0047FF0F installs the 565 unpacker.

	mmxRedInputShiftOffset_84EA80    = 0x84EA80 - 0x5D4594 // GAME.EXE 0048034E shifts the masked red input.
	mmxRedResultShiftOffset_84EA88   = 0x84EA88 - 0x5D4594 // GAME.EXE 00480389 places the lit red bits.
	mmxRedByteShiftOffsets_84EA90    = 0x84EA90 - 0x5D4594 // GAME.EXE 0047FFCF and 0047FFDB initialize the pair at 0084EA90 and 0084EA98.
	mmxGreenInputShiftOffset_84EAA0  = 0x84EAA0 - 0x5D4594 // GAME.EXE 00480363 shifts the masked green input.
	mmxGreenResultShiftOffset_84EAA8 = 0x84EAA8 - 0x5D4594 // GAME.EXE 0048039E places the lit green bits.
	mmxGreenByteShiftOffsets_84EAB0  = 0x84EAB0 - 0x5D4594 // GAME.EXE 0047FFD5 and 0047FFE1 initialize the pair at 0084EAB0 and 0084EAB8.
	mmxShiftOperandBytes             = 8
	mmxShiftHighWordOffset           = 4
)

var rgb565ConverterTokens [2]byte

var (
	rgb565PackCallback_480250   = unsafe.Pointer(&rgb565ConverterTokens[0])
	rgb565UnpackCallback_480220 = unsafe.Pointer(&rgb565ConverterTokens[1])
)

// InitRGB565PixelConversion_47FEF0 installs the converters and lighting shifts
// for GAME.EXE display mode 2 (PE32 file offset 0x7FEF0).
func InitRGB565PixelConversion_47FEF0() {
	*memmap.PtrPtr(0x973F18, renderPixelPackCallbackOffset_975D3C) = rgb565PackCallback_480250
	*memmap.PtrPtr(0x973F18, renderPixelUnpackCallbackOffset_975398) = rgb565UnpackCallback_480220

	// PSRLW reads each shift as a qword. Preserve its two original dwords.
	*memmap.PtrUint32(0x5D4594, mmxRedInputShiftOffset_84EA80+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxGreenInputShiftOffset_84EAA0+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxRedResultShiftOffset_84EA88) = 0
	*memmap.PtrUint32(0x5D4594, mmxRedResultShiftOffset_84EA88+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxGreenResultShiftOffset_84EAA8+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxRedByteShiftOffsets_84EA90+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxGreenByteShiftOffsets_84EAB0+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxRedByteShiftOffsets_84EA90+mmxShiftOperandBytes+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxGreenByteShiftOffsets_84EAB0+mmxShiftOperandBytes+mmxShiftHighWordOffset) = 0
	*memmap.PtrUint32(0x5D4594, mmxRedInputShiftOffset_84EA80) = 7
	*memmap.PtrUint32(0x5D4594, mmxGreenInputShiftOffset_84EAA0) = 2
	*memmap.PtrUint32(0x5D4594, mmxGreenResultShiftOffset_84EAA8) = 5
	*memmap.PtrUint32(0x5D4594, mmxRedByteShiftOffsets_84EA90) = 8
	*memmap.PtrUint32(0x5D4594, mmxGreenByteShiftOffsets_84EAB0) = 3
	*memmap.PtrUint32(0x5D4594, mmxRedByteShiftOffsets_84EA90+mmxShiftOperandBytes) = 8
	*memmap.PtrUint32(0x5D4594, mmxGreenByteShiftOffsets_84EAB0+mmxShiftOperandBytes) = 3
}

// unpackRGB565ToBGR_480220 stores blue, green, and red bytes without replicating
// the low bits. GAME.EXE mode 2 installs it at 0047FF0F.
func unpackRGB565ToBGR_480220(bgr *[3]byte, packedPixel *[2]byte) {
	bgr[0] = packedPixel[0] << 3
	bgr[1] = byte(binary.LittleEndian.Uint16(packedPixel[:])>>3) & 0xfc
	bgr[2] = packedPixel[1] & 0xf8
}

func packBGRToRGB565_480250(bgr *[3]byte, packedPixel *[2]byte) {
	pixel := uint16(bgr[0]>>3) | uint16(bgr[1]&0xfc)<<3 | uint16(bgr[2]&0xf8)<<8
	binary.LittleEndian.PutUint16(packedPixel[:], pixel)
}

func SetDisplayModeCallback_48A210(callback unsafe.Pointer) {
	const displayModeCallbackOffset_6F7BB4 = 1193504 // GAME.EXE 0048B05A supplies the enumerator callback.
	*memmap.PtrPtr(0x5D4594, displayModeCallbackOffset_6F7BB4) = callback
}
