package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func (c *Client) ReadWalls(file *binfile.MemFile) error {
	return c.Server.Walls.ReadWallSprites_46A010(file, func(imageIndex int, externalType byte, externalName string) unsafe.Pointer {
		return unsafe.Pointer(c.Render().Bag.ImageRef(imageIndex, externalType, externalName).C())
	})
}
