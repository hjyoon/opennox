package legacy

import (
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	MapMetadataModeFlagsFieldOffset_4CFFA4   = ntype.MapMetadataModeFlagsFieldOffset_4CFFA4
	mapMetadataMinPlayersFieldOffset         = 0x574
	mapMetadataMaxPlayersFieldOffset         = 0x575
	mapMetadataQuestIntroFieldOffset         = 0x576 // 00974DF6, PE32 file offset 0x2A824.
	mapMetadataQuestGraphicsFieldOffset      = 0x596 // 00974E16, PE32 file offset 0x2A868.
	mapMetadataQuestNameSize                 = 32
	mapMetadataGraphicsTerminator_974E36     = mapMetadataQuestGraphicsFieldOffset + mapMetadataQuestNameSize
	mapMetadataIntroFallbackOffset_689594    = 0x689594 - 0x5D4594
	mapMetadataGraphicsFallbackOffset_689598 = 0x689598 - 0x5D4594
)

type MapMetadataRecord = ntype.MapMetadataRecord

// The C name getters return writable addresses inside this record.
var currentMapMetadata_974880, _ = alloc.New(MapMetadataRecord{})

func CurrentMapMetadata_974880() *MapMetadataRecord {
	return currentMapMetadata_974880
}

// MapMetadataInWorld_974880 uses the shared ABI record for the running game.
func MapMetadataInWorld_974880(world *server.Server) *MapMetadataRecord {
	if usesSharedMapState(world) {
		return CurrentMapMetadata_974880()
	}
	return &world.Map.Metadata
}

func usesSharedMapState(world *server.Server) bool {
	if world == nil {
		return true
	}
	if GetServer == nil {
		return false
	}
	active := GetServer()
	return active != nil && active.S() == world
}

func mapMetadataQuestIntroName_4D6950(metadata *MapMetadataRecord) *[mapMetadataQuestNameSize]byte {
	return (*[mapMetadataQuestNameSize]byte)(metadata[mapMetadataQuestIntroFieldOffset:])
}

func mapMetadataQuestGraphicsName_4D6940(metadata *MapMetadataRecord) *[mapMetadataQuestNameSize]byte {
	return (*[mapMetadataQuestNameSize]byte)(metadata[mapMetadataQuestGraphicsFieldOffset:])
}

type mapSectionStream interface {
	io.ReadWriter
	ReadOnly() bool
}

func mapSectionTransfer(cf mapSectionStream, field []byte) error {
	if cf.ReadOnly() {
		_, err := io.ReadFull(cf, field)
		return err
	}
	n, err := cf.Write(field)
	if err == nil && n != len(field) {
		return io.ErrShortWrite
	}
	return err
}

func mapMetadataName(cf *cryptfile.CryptFile, buf []byte) (int, error) {
	size, err := cf.ReadWriteU8(byte(alloc.StrLenS(buf)))
	if err != nil {
		return 0, err
	}
	if int(size) > len(buf) {
		return 0, fmt.Errorf("map quest name has %d bytes, maximum %d", size, len(buf))
	}
	if err := mapSectionTransfer(cf, buf[:size]); err != nil {
		return 0, err
	}
	if int(size) < len(buf) {
		buf[size] = 0
	}
	return int(size), nil
}

// ReadWriteMapMetadata_42A6E0 transfers MapInfo using the supplied record.
func ReadWriteMapMetadata_42A6E0(cf *cryptfile.CryptFile, dst *MapMetadataRecord) error {
	if cf == nil {
		return fmt.Errorf("map metadata requires an open crypt file")
	}
	versionWord, err := cf.ReadWriteU16(3)
	if err != nil {
		return err
	}
	version := int16(versionWord) // GAME.EXE 0042A702 branches on the signed WORD.
	if version > 3 {
		return fmt.Errorf("unsupported map metadata version %d", version)
	}
	buf := *dst
	if version >= 1 {
		offset := 0
		for _, size := range [...]int{64, 512, 16, 64, 64, 128, 128, 256, 128, 32, 4} {
			if err := mapSectionTransfer(cf, buf[offset:offset+size]); err != nil {
				return err
			}
			offset += size
		}
		if version == 2 {
			for i := mapMetadataMinPlayersFieldOffset; i <= mapMetadataMaxPlayersFieldOffset; i++ {
				if err := mapSectionTransfer(cf, buf[i:i+1]); err != nil {
					return err
				}
			}
		} else if cf.ReadOnly() {
			buf[mapMetadataMinPlayersFieldOffset], buf[mapMetadataMaxPlayersFieldOffset] = 2, 16
		}
	}
	if version < 3 {
		mapMetadataQuestIntroName_4D6950(&buf)[0] = memmap.Uint8(0x5D4594, mapMetadataIntroFallbackOffset_689594)
		mapMetadataQuestGraphicsName_4D6940(&buf)[0] = memmap.Uint8(0x5D4594, mapMetadataGraphicsFallbackOffset_689598)
	} else {
		if _, err := mapMetadataName(cf, mapMetadataQuestIntroName_4D6950(&buf)[:]); err != nil {
			return err
		}
		graphicsLength, err := mapMetadataName(cf, mapMetadataQuestGraphicsName_4D6940(&buf)[:])
		if err != nil {
			return err
		}
		if graphicsLength == mapMetadataQuestNameSize {
			buf[mapMetadataGraphicsTerminator_974E36] = 0
		}
	}
	*dst = buf
	return nil
}

var initialMapAmbientColor = [3]uint32{25, 25, 25} // GAME.EXE 005A9BD8–005A9BE0.

var mapAmbientColor_5A9BD8 = func() *[3]uint32 {
	color, _ := alloc.New([3]uint32{})
	*color = initialMapAmbientColor
	return color
}()

func ambientMapColor() *[3]uint32 { return mapAmbientColor_5A9BD8 }

func ambientMapColorInWorld(world *server.Server) *[3]uint32 {
	if usesSharedMapState(world) {
		return ambientMapColor()
	}
	if world.Map.AmbientColor == nil {
		color := initialMapAmbientColor
		world.Map.AmbientColor = &color
	}
	return world.Map.AmbientColor
}

// MapAmbientColor_469BB0 returns the three channels used outside map polygons.
func MapAmbientColor_469BB0() [3]uint32 { return *ambientMapColor() }

func MapAmbientColorInWorld_469BB0(world *server.Server) [3]uint32 {
	return *ambientMapColorInWorld(world)
}

// SetMapAmbientColor_469B90 stores the three channels at GAME.EXE 005A9BD8.
func SetMapAmbientColor_469B90(rgb [3]uint32) {
	*ambientMapColor() = rgb
}

func SetMapAmbientColorInWorld_469B90(rgb [3]uint32, world *server.Server) {
	*ambientMapColorInWorld(world) = rgb
}

// ReadWriteMapAmbientData_429200 transfers the shared map color. A complete
// read also applies it to the renderer when the client or editor flag is set.
// GAME.EXE PE32 file offset 0x029200.
func ReadWriteMapAmbientData_429200(cf *cryptfile.CryptFile, setRenderAmbient func([3]uint32)) error {
	return ReadWriteMapAmbientDataInWorld_429200(cf, setRenderAmbient, nil)
}

func ReadWriteMapAmbientDataInWorld_429200(cf *cryptfile.CryptFile, setRenderAmbient func([3]uint32), world *server.Server) error {
	if cf == nil {
		return fmt.Errorf("ambient map lighting requires an open crypt file")
	}
	version, err := cf.ReadWriteU16(1)
	if err != nil {
		return err
	}
	if int16(version) < 1 {
		return fmt.Errorf("unsupported ambient map lighting version %d", version)
	}
	dst := ambientMapColorInWorld(world)
	var color [3]uint32
	if !cf.ReadOnly() {
		color = *dst
	}
	for i, intensity := range color {
		value, err := cf.ReadWriteU32(intensity)
		if err != nil {
			return err
		}
		color[i] = value
	}
	if cf.ReadOnly() {
		*dst = color
		if setRenderAmbient != nil && noxflags.HasGame(noxflags.GameClient|noxflags.GameMapEditor) {
			setRenderAmbient(color)
		}
	}
	return nil
}
