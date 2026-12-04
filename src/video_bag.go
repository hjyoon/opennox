package opennox

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func loadNamedImage_42F970(name string) *noxrender.Image {
	if name == "" {
		return nil
	}
	for _, ref := range imageResources_694868 {
		if name == ref.Name() {
			imageIndex := ref.ImageIndex()
			if imageIndex == -1 {
				if ref.ExternalImageType == -1 {
					return nil
				}
				return noxClient.r.Bag.LoadExternalImage(byte(ref.ExternalImageType), ref.ExternalName())
			}
			return noxClient.r.Bag.ImageByIndex(imageIndex)
		}
	}
	return nil
}

func findImageResource_42FA20(name string) *legacy.ImageRef {
	if name == "" {
		return nil
	}
	for _, ref := range imageResources_694868 {
		if name == ref.Name() {
			return ref
		}
	}
	return nil
}

func freeVideoBag_42F4D0() {
	for _, ref := range imageResources_694868 {
		if ref.Kind() == legacy.ImageRefAnimated {
			anim := ref.Animation()
			alloc.Free(anim.FrameImages)
			alloc.FreePtr(anim.C())
		}
		alloc.FreePtr(ref.C())
	}
	imageResources_694868 = nil
	freeAuxImageDecodeBuffer_47D150()
	noxClient.r.Bag.Free()
}

func freeAuxImageDecodeBuffer_47D150() {
	// GAME.EXE 0047A9E2 decodes an auxdir PCX image into the buffer at 006F6C68.
	const auxImageDecodeBufferOffset_6F6C68 = 1189588
	if bufferSlot := memmap.PtrPtr(0x5D4594, auxImageDecodeBufferOffset_6F6C68); *bufferSlot != nil {
		alloc.FreePtr(*bufferSlot)
		*bufferSlot = nil
	}
}
