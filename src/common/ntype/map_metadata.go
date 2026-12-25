package ntype

import "encoding/binary"

const MapMetadataModeFlagsFieldOffset_4CFFA4 = 0x570

// MapMetadataRecord is MapInfo at GAME.EXE 00974880. Map switching copies
// 0x16E DWORDs, including the padding used to terminate a full graphics name.
type MapMetadataRecord [0x5B8]byte

// ModeFlags reads the DWORD at GAME.EXE 00974DF0.
func (metadata *MapMetadataRecord) ModeFlags() uint32 {
	return binary.LittleEndian.Uint32(metadata[MapMetadataModeFlagsFieldOffset_4CFFA4:])
}
