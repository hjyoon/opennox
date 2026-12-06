package legacy

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func transferCompactFloorFields_422A40(cf *cryptfile.CryptFile, fields [4]uint32) ([4]uint32, error) {
	tileIndex, err := cf.ReadWriteU8(byte(fields[0]))
	if err != nil {
		return fields, err
	}
	tileVariant, err := cf.ReadWriteU16(uint16(fields[1]))
	if err != nil {
		return fields, err
	}
	edgeIndex, err := cf.ReadWriteU8(byte(fields[2]))
	if err != nil {
		return fields, err
	}
	edgeVariant, err := cf.ReadWriteU8(byte(fields[3]))
	if err != nil {
		return fields, err
	}
	return [4]uint32{uint32(tileIndex), uint32(int32(int16(tileVariant))), uint32(edgeIndex), uint32(edgeVariant)}, nil
}

// Version 3 transfers four complete DWORDs and excludes the following link.
func transferDenseFloorFields(cf *cryptfile.CryptFile, fields [4]uint32) ([4]uint32, error) {
	var raw [16]byte
	for i, value := range fields {
		binary.LittleEndian.PutUint32(raw[i*4:], value)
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
	for i := range fields {
		fields[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	return fields, nil
}

// transferFloorLayer_422A40 transfers a layer followed by its counted subtile list.
// GAME.EXE PE32 file offset 0x22A40 is the compact version.
func transferFloorLayer_422A40(cf *cryptfile.CryptFile, fields *[4]uint32, subtiles **tileListNativeNode411350, dense bool) error {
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
			row, err := transfer(cf, [4]uint32{})
			if err != nil {
				freeFloorSubtile(node)
				return err
			}
			node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant = int32(row[0]), int32(row[1]), int32(row[2]), int32(row[3])
			*tail = node
			tail = &node.Next
		}
		return nil
	}
	for node := *subtiles; node != nil; node = node.Next {
		row := [4]uint32{uint32(node.TileIndex), uint32(node.TileVariant), uint32(node.EdgeIndex), uint32(node.EdgeVariant)}
		if _, err := transfer(cf, row); err != nil {
			return err
		}
	}
	return nil
}
