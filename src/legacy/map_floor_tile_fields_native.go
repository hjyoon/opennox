package legacy

import (
	"encoding/binary"
	"fmt"
	"io"
	"unsafe"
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

type floorLayerStream interface {
	ReadOnly() bool
	ReadWrite([]byte) (int, error)
	ReadWriteU8(byte) (byte, error)
	ReadWriteU16(uint16) (uint16, error)
}

func transferCompactFloorFields_422A40(cf floorLayerStream, source, destination *floorTileFields) error {
	// GAME.EXE publishes each layer field before the following transfer.
	tileIndex, err := cf.ReadWriteU8(byte(source.TileIndex))
	if err != nil {
		return err
	}
	destination.TileIndex = int32(tileIndex)
	tileVariant, err := cf.ReadWriteU16(uint16(source.TileVariant))
	if err != nil {
		return err
	}
	destination.TileVariant = int32(int16(tileVariant))
	edgeIndex, err := cf.ReadWriteU8(byte(source.EdgeIndex))
	if err != nil {
		return err
	}
	destination.EdgeIndex = int32(edgeIndex)
	edgeVariant, err := cf.ReadWriteU8(byte(source.EdgeVariant))
	if err != nil {
		return err
	}
	destination.EdgeVariant = int32(edgeVariant)
	return nil
}

// Version 3 transfers four complete DWORDs and excludes the following link.
func transferDenseFloorFields(cf floorLayerStream, source, destination *floorTileFields) error {
	var raw [16]byte
	for i, word := range [...]int32{source.TileIndex, source.TileVariant, source.EdgeIndex, source.EdgeVariant} {
		binary.LittleEndian.PutUint32(raw[i*4:], uint32(word))
	}
	n, err := cf.ReadWrite(raw[:])
	if err != nil {
		return err
	}
	if n != len(raw) {
		if cf.ReadOnly() {
			return io.ErrUnexpectedEOF
		}
		return io.ErrShortWrite
	}
	for i, word := range [...]*int32{&destination.TileIndex, &destination.TileVariant, &destination.EdgeIndex, &destination.EdgeVariant} {
		*word = int32(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return nil
}

// transferFloorLayer_422A40 transfers a layer followed by its counted subtile list.
// GAME.EXE PE32 file offset 0x22A40 is the compact version.
func transferFloorLayer_422A40(cf floorLayerStream, fields *floorTileFields, subtiles **tileListNativeNode411350, dense bool) error {
	transfer := transferCompactFloorFields_422A40
	if dense {
		transfer = transferDenseFloorFields
	}
	initial := *fields
	if err := transfer(cf, fields, fields); err != nil {
		*fields = initial
		return err
	}

	var subtileCount byte
	// 00422AEB counts existing subtiles even on a compact load.
	// The dense loader at 00423311 reads the count directly.
	if !dense || !cf.ReadOnly() {
		for node := *subtiles; node != nil; node = node.Next {
			subtileCount++
		}
	}
	subtileCount, err := cf.ReadWriteU8(subtileCount)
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
			if err := transfer(cf, &node.floorTileFields, &node.floorTileFields); err != nil {
				node.floorTileFields = floorTileFields{}
				freeFloorSubtile(node)
				return err
			}
			*tail = node
			tail = &node.Next
		}
		return nil
	}
	// Saving a subtile reads its live fields without normalizing the node.
	var saved floorTileFields
	for node := *subtiles; node != nil; node = node.Next {
		if err := transfer(cf, &node.floorTileFields, &saved); err != nil {
			return err
		}
	}
	return nil
}
