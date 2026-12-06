package opennox

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func loadTestWallDefinition(t *testing.T, s *Server, name string) {
	t.Helper()
	definition := make([]byte, 4)
	definition = append(definition, byte(len(name)))
	definition = append(definition, name...)
	// Wall and material flags, reserved byte, and starting health.
	definition = append(definition, make([]byte, 13)...)
	definition = append(definition, 20)
	appendAlignedZero := func() {
		for len(definition)%8 != 0 {
			definition = append(definition, 0)
		}
		definition = binary.LittleEndian.AppendUint64(definition, 0)
	}
	appendAlignedZero()                         // No brick types.
	definition = append(definition, 0, 0, 0, 1) // Default sounds and variation period.
	for dir := server.WallDirUp; dir <= server.WallDirLeftHalfArrowUp; dir++ {
		appendAlignedZero() // No sprites.
	}
	definition = binary.LittleEndian.AppendUint32(definition, 0x454e4420)

	path := filepath.Join(t.TempDir(), "wall-definition")
	if err := os.WriteFile(path, definition, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := binfile.LoadMemFile(path, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Free()
	if err := s.Walls.ReadWall(file); err != nil {
		t.Fatal(err)
	}
}
