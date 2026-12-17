package opennox

import (
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestThingSectionScan_4154F8(t *testing.T) {
	previousServer := noxServer
	noxServer = &Server{Server: &server.Server{}}
	t.Cleanup(func() { noxServer = previousServer })

	const wallTag = 0x57414C4C
	for _, test := range []struct {
		name string
		tail []byte
		err  error
	}{
		{"complete section tag", binary.LittleEndian.AppendUint32(nil, wallTag), io.ErrUnexpectedEOF},
		{"partial section tag", []byte{0x4c, 0x4c, 0x41}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Include both zero and a different unknown tag before the WALL tag.
			wire := binary.LittleEndian.AppendUint32(nil, 0)
			wire = binary.LittleEndian.AppendUint32(wire, 0xDEADBEEF)
			wire = append(wire, test.tail...)
			data, _ := alloc.CloneSlice(wire)
			file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
			defer file.Free()

			if err := loadGameDataSections_4154F8(file, nil); !errors.Is(err, test.err) {
				t.Fatalf("load sections: %v, want %v", err, test.err)
			}
			if cursor, ok := file.CheckedOffset(); !ok || cursor != len(wire) {
				t.Fatalf("archive cursor = %d, valid = %t, want %d", cursor, ok, len(wire))
			}
		})
	}
}
