package opennox

import (
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

// loadNamedImage_42F970 resolves a static name through the bag or auxiliary
// catalogue. GAME.EXE PE32 file offset 0x02F970.
func loadNamedImage_42F970(name string) *noxrender.Image {
	ref := imageResources_694868.Find_42FA20(name)
	if ref == nil || ref.Kind() != legacy.ImageRefStatic {
		return nil
	}
	imageIndex := ref.ImageIndex()
	if imageIndex != -1 {
		return noxClient.r.Bag.ImageByIndex(imageIndex)
	}
	if ref.ExternalImageType == -1 {
		return nil
	}
	return noxClient.r.Bag.LoadExternalImage(byte(ref.ExternalImageType), ref.ExternalName())
}

func findImageResource_42FA20(name string) *legacy.ImageRef {
	return imageResources_694868.Find_42FA20(name)
}

// freeVideoBag_42F4D0 releases the image table, bag and auxiliary catalogue.
// GAME.EXE PE32 file offset 0x02F4D0.
func freeVideoBag_42F4D0() {
	resources := imageResources_694868
	imageResources_694868 = nil
	resources.Free_42F526()
	noxClient.r.Bag.Free()
}
