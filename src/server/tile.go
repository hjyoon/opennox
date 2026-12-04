package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type TileDef struct {
	NameBuf          [32]byte       // 0, 0
	ImageReferences  unsafe.Pointer // PE32 offset 0x20. Native image reference table installed at 00485C3F.
	FootstepMaterial int32          // PE32 offset 0x24. Surface material selected for running and walking sounds.
	Field40          int32          // 10, 40
	VariantCount     uint16         // PE32 offset 0x2C. Column count times row count, checked at 0041103B.
	ImageIndexOffset uint16         // PE32 offset 0x2E. Base index added to the placed tile's variation.
	SolidColor       uint32         // PE32 offset 0x30. Fill color used by the untextured tile renderer.
	VariantColumns   byte           // PE32 offset 0x34. Wraps the horizontal brush coordinate at 0051DB24.
	VariantRows      byte           // PE32 offset 0x35. Wraps the vertical brush coordinate at 0051DB45.
	ImagesPerVariant byte           // PE32 offset 0x36. Multiplies the number of image references at 00411760.
	Field55          byte           // 13, 55
	Field56          byte           // 14, 56
	Field57          byte           // 14, 57
	TextureFlags     byte           // PE32 offset 0x3A. Bit zero marks floors that require texturing.
	Field59          byte           // 14, 59
}

func (t *TileDef) Name() string {
	return alloc.GoStringS(t.NameBuf[:])
}
