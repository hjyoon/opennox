package legacy

import (
	"encoding/binary"
	"fmt"
	"io"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// floorTileFields is the four-DWORD prefix of each floor layer record.
// Keep its alignment independent of the native pointer that follows it.
type floorTileFields struct {
	TileIndex   int32 // PE32 +0x00.
	TileVariant int32 // PE32 +0x04.
	EdgeIndex   int32 // PE32 +0x08.
	EdgeVariant int32 // PE32 +0x0C.
}

var _ [16]byte = [unsafe.Sizeof(floorTileFields{})]byte{}

func transferCompactFloorFields_422A40(cf *cryptfile.CryptFile, fields floorTileFields) (floorTileFields, error) {
	tileIndex, err := cf.ReadWriteU8(byte(fields.TileIndex))
	if err != nil {
		return fields, err
	}
	tileVariant, err := cf.ReadWriteU16(uint16(fields.TileVariant))
	if err != nil {
		return fields, err
	}
	edgeIndex, err := cf.ReadWriteU8(byte(fields.EdgeIndex))
	if err != nil {
		return fields, err
	}
	edgeVariant, err := cf.ReadWriteU8(byte(fields.EdgeVariant))
	if err != nil {
		return fields, err
	}
	return floorTileFields{
		TileIndex: int32(tileIndex), TileVariant: int32(int16(tileVariant)),
		EdgeIndex: int32(edgeIndex), EdgeVariant: int32(edgeVariant),
	}, nil
}

// Version 3 transfers four complete DWORDs and excludes the following link.
func transferDenseFloorFields(cf *cryptfile.CryptFile, fields floorTileFields) (floorTileFields, error) {
	var raw [16]byte
	words := [...]*int32{&fields.TileIndex, &fields.TileVariant, &fields.EdgeIndex, &fields.EdgeVariant}
	for i, word := range words {
		binary.LittleEndian.PutUint32(raw[i*4:], uint32(*word))
	}
	n, err := cf.ReadWrite(raw[:])
	if err != nil {
		return fields, err
	}
	if n != len(raw) {
		if cf.ReadOnly() {
			return fields, io.ErrUnexpectedEOF
		}
		return fields, io.ErrShortWrite
	}
	for i, word := range words {
		*word = int32(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return fields, nil
}

// transferFloorLayer_422A40 transfers a layer followed by its counted subtile list.
// GAME.EXE PE32 file offset 0x22A40 is the compact version.
func transferFloorLayer_422A40(cf *cryptfile.CryptFile, fields *floorTileFields, subtiles **tileListNativeNode411350, dense bool) error {
	transfer := transferCompactFloorFields_422A40
	if dense {
		transfer = transferDenseFloorFields
	}
	data, err := transfer(cf, *fields)
	if err != nil {
		return err
	}
	*fields = data

	var subtileCount byte
	if !cf.ReadOnly() {
		for node := *subtiles; node != nil; node = node.Next {
			subtileCount++
		}
	}
	subtileCount, err = cf.ReadWriteU8(subtileCount)
	if err != nil {
		return err
	}
	if cf.ReadOnly() {
		*subtiles = nil
		tail := subtiles
		for range subtileCount {
			node := newFloorSubtile(0, 0, 0, 0)
			if node == nil {
				return fmt.Errorf("allocate floor subtile")
			}
			row, err := transfer(cf, floorTileFields{})
			if err != nil {
				freeFloorSubtile(node)
				return err
			}
			node.floorTileFields = row
			*tail = node
			tail = &node.Next
		}
		return nil
	}
	for node := *subtiles; node != nil; node = node.Next {
		if _, err := transfer(cf, node.floorTileFields); err != nil {
			return err
		}
	}
	return nil
}
