package legacy

import (
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	MapMetadataOffset_974880               = 2408
	MapMetadataModeFlagsFieldOffset_4CFFA4 = 0x570
	mapMetadataMinPlayersFieldOffset       = 0x574
	mapMetadataMaxPlayersFieldOffset       = 0x575
	MapMetadataModeFlagsOffset_974DF0      = MapMetadataOffset_974880 + MapMetadataModeFlagsFieldOffset_4CFFA4
	MapMetadataMinPlayersOffset_974DF4     = MapMetadataOffset_974880 + mapMetadataMinPlayersFieldOffset
	MapMetadataMaxPlayersOffset_974DF5     = MapMetadataOffset_974880 + mapMetadataMaxPlayersFieldOffset
)

func mapSectionTransfer(cf *cryptfile.CryptFile, field []byte) error {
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

func mapMetadataName(cf *cryptfile.CryptFile, buf []byte) error {
	size, err := cf.ReadWriteU8(byte(alloc.StrLenS(buf)))
	if err != nil {
		return err
	}
	if int(size) > len(buf) {
		return fmt.Errorf("map quest name has %d bytes, maximum %d", size, len(buf))
	}
	if err := mapSectionTransfer(cf, buf[:size]); err != nil {
		return err
	}
	if int(size) < len(buf) {
		buf[size] = 0
	}
	return nil
}

func mapRWMetadata(cf *cryptfile.CryptFile) error {
	if cf == nil {
		return fmt.Errorf("map metadata requires an open crypt file")
	}
	version, err := cf.ReadWriteU16(3)
	if err != nil {
		return err
	}
	if version > 3 {
		return fmt.Errorf("unsupported map metadata version %d", version)
	}
	dst := memmap.PtrT[[1462]byte](0x973F18, MapMetadataOffset_974880)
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
		buf[1398] = memmap.Uint8(0x5D4594, 741376)
		buf[1430] = memmap.Uint8(0x5D4594, 741380)
	} else {
		for _, offset := range [...]int{1398, 1430} {
			if err := mapMetadataName(cf, buf[offset:offset+32]); err != nil {
				return err
			}
		}
	}
	*dst = buf
	return nil
}

func ambientMapColor() *[3]uint32 {
	return memmap.PtrT[[3]uint32](0x587000, 0x5A9BD8-0x587000)
}

// SetMapAmbientColor_469B90 stores the three channels at GAME.EXE 005A9BD8.
func SetMapAmbientColor_469B90(rgb [3]uint32) {
	*ambientMapColor() = rgb
}

func mapRWAmbientColor(cf *cryptfile.CryptFile) error {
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
		color = *ambientMapColor()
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
			setRenderLightColor4349C0(&color)
		}
	}
	return nil
}
