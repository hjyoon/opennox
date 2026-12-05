package legacy

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func floorTileFieldsIO(cf *cryptfile.CryptFile, data [4]uint32) ([4]uint32, error) {
	tile, err := cf.ReadWriteU8(byte(data[0]))
	if err != nil {
		return data, err
	}
	variation, err := cf.ReadWriteU16(uint16(data[1]))
	if err != nil {
		return data, err
	}
	edge, err := cf.ReadWriteU8(byte(data[2]))
	if err != nil {
		return data, err
	}
	edgeVariant, err := cf.ReadWriteU8(byte(data[3]))
	if err != nil {
		return data, err
	}
	return [4]uint32{uint32(tile), uint32(int32(int16(variation))), uint32(edge), uint32(edgeVariant)}, nil
}

func floorTileRawFieldsIO(cf *cryptfile.CryptFile, data [4]uint32) ([4]uint32, error) {
	var raw [16]byte
	for i, value := range data {
		binary.LittleEndian.PutUint32(raw[i*4:], value)
	}
	n, err := cf.ReadWrite(raw[:])
	if err != nil {
		return data, err
	}
	if n != len(raw) {
		if cf.ReadOnly() {
			return data, io.ErrUnexpectedEOF
		}
		return data, io.ErrShortWrite
	}
	for i := range data {
		data[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	return data, nil
}

func floorTileLayerIO(cf *cryptfile.CryptFile, fields *[4]uint32, head **tileListNativeNode411350, dense bool) error {
	transfer := floorTileFieldsIO
	if dense {
		transfer = floorTileRawFieldsIO
	}
	data, err := transfer(cf, *fields)
	if err != nil {
		return err
	}
	*fields = data

	var count byte
	if !cf.ReadOnly() {
		for node := *head; node != nil; node = node.Next {
			count++
		}
	}
	count, err = cf.ReadWriteU8(count)
	if err != nil {
		return err
	}
	if cf.ReadOnly() {
		*head = nil
		tail := head
		for range count {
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
	for node := *head; node != nil; node = node.Next {
		row := [4]uint32{uint32(node.TileIndex), uint32(node.TileVariant), uint32(node.EdgeIndex), uint32(node.EdgeVariant)}
		if _, err := transfer(cf, row); err != nil {
			return err
		}
	}
	return nil
}
