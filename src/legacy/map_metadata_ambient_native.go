package legacy

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	MapMetadataModeFlagsFieldOffset_4CFFA4   = 0x570
	mapMetadataMinPlayersFieldOffset         = 0x574
	mapMetadataMaxPlayersFieldOffset         = 0x575
	mapMetadataQuestIntroFieldOffset         = 0x576 // 00974DF6, PE32 file offset 0x2A824.
	mapMetadataQuestGraphicsFieldOffset      = 0x596 // 00974E16, PE32 file offset 0x2A868.
	mapMetadataQuestNameSize                 = 32
	mapMetadataGraphicsTerminator_974E36     = mapMetadataQuestGraphicsFieldOffset + mapMetadataQuestNameSize
	mapMetadataIntroFallbackOffset_689594    = 0x689594 - 0x5D4594
	mapMetadataGraphicsFallbackOffset_689598 = 0x689598 - 0x5D4594
)

// MapMetadataRecord is MapInfo at GAME.EXE 00974880. The switch at 004D2450
// copies 0x16E DWORDs at PE32 file offsets 0xD2473 and 0xD24D5.
// The MapInfo parser at 0042A6E0 uses the first padding byte for the terminator
// of a 32-byte Quest graphics name.
type MapMetadataRecord [0x5B8]byte

// The C name getters return writable addresses inside this record.
var currentMapMetadata_974880, _ = alloc.New(MapMetadataRecord{})

func CurrentMapMetadata_974880() *MapMetadataRecord {
	return currentMapMetadata_974880
}

// ModeFlags reads the DWORD at 00974DF0. GAME.EXE PE32 file offset 0xCFFA4.
func (metadata *MapMetadataRecord) ModeFlags() uint32 {
	return binary.LittleEndian.Uint32(metadata[MapMetadataModeFlagsFieldOffset_4CFFA4:])
}

func (metadata *MapMetadataRecord) questIntroName() *[mapMetadataQuestNameSize]byte {
	return (*[mapMetadataQuestNameSize]byte)(metadata[mapMetadataQuestIntroFieldOffset:])
}

func (metadata *MapMetadataRecord) questGraphicsName() *[mapMetadataQuestNameSize]byte {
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

func mapRWMetadata(cf *cryptfile.CryptFile) error {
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
	dst := CurrentMapMetadata_974880()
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
		buf.questIntroName()[0] = memmap.Uint8(0x5D4594, mapMetadataIntroFallbackOffset_689594)
		buf.questGraphicsName()[0] = memmap.Uint8(0x5D4594, mapMetadataGraphicsFallbackOffset_689598)
	} else {
		if _, err := mapMetadataName(cf, buf.questIntroName()[:]); err != nil {
			return err
		}
		graphicsLength, err := mapMetadataName(cf, buf.questGraphicsName()[:])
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

// MapAmbientColor_469BB0 returns the three channels used outside map polygons.
func MapAmbientColor_469BB0() [3]uint32 { return *ambientMapColor() }

// SetMapAmbientColor_469B90 stores the three channels at GAME.EXE 005A9BD8.
func SetMapAmbientColor_469B90(rgb [3]uint32) {
	*ambientMapColor() = rgb
}

// ReadWriteMapAmbientData_429200 transfers the shared map color. A complete
// read also applies it to the renderer when the client or editor flag is set.
// GAME.EXE PE32 file offset 0x029200.
func ReadWriteMapAmbientData_429200(cf *cryptfile.CryptFile, setRenderAmbient func([3]uint32)) error {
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
	var color [3]uint32
	if !cf.ReadOnly() {
		color = MapAmbientColor_469BB0()
	}
	for i, intensity := range color {
		value, err := cf.ReadWriteU32(intensity)
		if err != nil {
			return err
		}
		color[i] = value
	}
	if cf.ReadOnly() {
		SetMapAmbientColor_469B90(color)
		if noxflags.HasGame(noxflags.GameClient | noxflags.GameMapEditor) {
			setRenderAmbient(color)
		}
	}
	return nil
}
