package legacy

import (
	"os"
	"strings"

	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_mapSaveMap_51E010(path string, compress int) bool {
	path, _, _ = strings.Cut(path, "\x00")
	if len(path) < 4 {
		return false
	}
	if err := cryptfile.OpenGlobal(path, cryptfile.WriteOnly, crypt.MapKey); err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return false
	}
	_ = cryptfile.Global().WriteU32(0xFADEFACE)
	checksum := int32(cryptfile.Global().Flush())
	if !writeGeneratedMap51E140() {
		_ = cryptfile.Close()
		return false
	}
	cryptfile.Global().WriteChecksumAt(int64(checksum))
	_ = cryptfile.Close()
	if int32(compress) == 0 {
		return true
	}
	suffix := alloc.GoStringS(memmap.Slice(0x587000, 253112)[:5])
	return compressGeneratedMap(path, path[:len(path)-4]+suffix)
}

func mapCountWalls51DEA0(wall *server.Wall, minX, minY *uint32) {
	*minX = min(*minX, uint32(wall.GridX))
	*minY = min(*minY, uint32(wall.GridY))
}

func writeGeneratedMap51E140() bool {
	minX := memmap.PtrUint32(0x5D4594, mapgenMinWallX)
	minY := memmap.PtrUint32(0x5D4594, mapgenMinWallY)
	*minX, *minY = 256, 256
	GetServer().S().Walls.EachMapWall_410640(func(wall *server.Wall) bool {
		mapCountWalls51DEA0(wall, minX, minY)
		return true
	})
	_, _ = cryptfile.Global().ReadWrite(memmap.Slice(0x5D4594, mapgenMinWallX)[:4])
	_, _ = cryptfile.Global().ReadWrite(memmap.Slice(0x5D4594, mapgenMinWallY)[:4])
	SetMapWallOffset(*minX, *minY)
	ApplySavedWallDirections_5004D0()
	if int32(Nox_xxx_mapWriteSectionsMB_426E20(nil)) == 0 {
		_ = cryptfile.Close()
		return false
	}
	ApplyMagicWallDirections_5004F0()
	var end [1]byte
	_, _ = cryptfile.Global().ReadWrite(end[:])
	return true
}
