package client

import (
	"errors"
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func (c *Client) ReadWalls(file *binfile.MemFile) error {
	wdefs := c.Server.Walls.Defs()
	if len(wdefs) == 0 {
		return errors.New("no server wall definitions")
	}
	file.Skip(4)
	name, _ := file.ReadString8()
	ind := -1
	for i := range wdefs {
		p := &wdefs[i]
		if p.Name() == name {
			ind = i
			break
		}
	}
	if ind == -1 {
		return fmt.Errorf("wall definition not found: %q", name)
	}
	p := &wdefs[ind]
	p.Sprites = [4][15][16]unsafe.Pointer{}
	file.Skip(14)
	brickCount := file.ReadU64Align()
	for i := 0; i < int(brickCount); i++ {
		if i >= len(p.BrickNames) {
			return errors.New("too many wall sub defs")
		}
		file.SkipString8()
	}
	file.SkipString8()
	file.SkipString8()
	file.SkipString8()
	file.Skip(1)

	for dir := server.WallDirUp; dir <= server.WallDirLeftHalfArrowUp; dir++ {
		variationCount := file.ReadU64Align()
		if variationCount >= 16 {
			return errors.New("too many wall sprite defs")
		}
		for variation := 0; variation < int(variationCount); variation++ {
			for variant := 0; variant < 4; variant++ {
				drawX := int(file.ReadI32())
				drawY := int(file.ReadI32())
				p.DrawOffsets[variant][dir][variation] = image.Pt(drawX, drawY)
				imageIndex := int(file.ReadI32())
				var (
					externalImageType byte
					externalImageName string
				)
				if imageIndex == -1 {
					externalImageType = file.ReadU8()
					externalImageName, _ = file.ReadString8()
				}
				img := c.Render().Bag.ImageRef(imageIndex, externalImageType, externalImageName)
				p.Sprites[variant][dir][variation] = unsafe.Pointer(img.C())
			}
		}
	}
	if file.ReadU32() != 0x454E4420 { // "END "
		return errors.New("expected section end")
	}
	return nil
}
