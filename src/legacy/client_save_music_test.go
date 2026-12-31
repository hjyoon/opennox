package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/music"
)

func TestSaveMusicSection41C780EncodedOffsets(t *testing.T) {
	t.Cleanup(noxflags.BindGameFlagState(new(noxflags.GameFlagState), nil))
	module, depth := MusicModule, scriptMusicStackDepth_43DB20()
	t.Cleanup(func() {
		MusicModule = module
		setScriptMusicStackDepth_43DB30(depth)
	})
	setScriptMusicStackDepth_43DB30(0)
	for _, position := range []uint32{0, 512, 513, 8136, 731136, 753664} {
		want := music.MusicState{TrackIndex: 7, Volume: 65, Position: position, SavedWord12: 0x12345678}
		MusicModule = new(music.Module)
		MusicModule.QueueMusicRequest_43D9E0(want)
		path := filepath.Join(t.TempDir(), "music.bin")
		for _, mode := range []cryptfile.Mode{cryptfile.WriteOnly, cryptfile.ReadOnly} {
			if mode == cryptfile.ReadOnly {
				// GAME.EXE 0041C780 writes word 3, byte offset, track, volume, count.
				wire := []byte{11, 0, 1}
				for _, word := range []uint32{0x12345678, position, 7, 65, 0} {
					wire = binary.LittleEndian.AppendUint32(wire, word)
				}
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, wire) {
					t.Fatalf("position %d: got %x, want %x, err=%v", position, got, wire, err)
				}
				MusicModule = new(music.Module)
			}
			file, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			err = SaveMusicSection_41C780(file)
			if closeErr := file.Close(); err != nil || closeErr != nil {
				t.Fatalf("mode=%v transfer=%v close=%v", mode, err, closeErr)
			}
		}
		if got := MusicModule.CurrentMusicRequest_43DD10(); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}
