package opennox

import (
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestMapHeaderWallOriginBelongsToTheLoadingWorld(t *testing.T) {
	activeOrigin := memmap.PtrT[ntype.MapWallGridOrigin](0x5D4594, 0x689020-0x5D4594)
	oldOrigin, oldFlags, oldServer := *activeOrigin, noxflags.GetGame(), noxServer
	t.Cleanup(func() {
		*activeOrigin = oldOrigin
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	dir := t.TempDir()
	writeMap := func(name string, column, row int) string {
		t.Helper()
		path := filepath.Join(dir, name+maps.Ext)
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		writer, err := maps.NewWriter(file, maps.Header{Offs: image.Pt(column, row)})
		if err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	newWorld := func() *Server {
		s := NewServer(nil, nil, strman.New())
		t.Cleanup(s.Close)
		return s
	}
	readServer := func(s *Server, path string) {
		t.Helper()
		file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := readMapHeaderCRC_4AC458(file); err != nil {
			t.Fatal(err)
		}
		if err := s.readServerMapSections_4CFCE0(file); err != nil {
			t.Fatal(err)
		}
	}
	checkActiveOrigin := func(after string) {
		t.Helper()
		if got, want := *activeOrigin, (ntype.MapWallGridOrigin{Column: 5, Row: 7}); got != want {
			t.Errorf("active wall origin after %s = %+v, want %+v", after, got, want)
		}
	}
	noxServer = newWorld()
	readServer(noxServer, writeMap("active", 5, 7))
	checkActiveOrigin("active server load")
	owner := newWorld()
	readServer(owner, writeMap("other", 16, 19))
	checkActiveOrigin("another server load")
	client := &Client{srv: newWorld()}
	if err := client.readClientMapSections_4AC432(writeMap("guest", 32, 37)); err != nil {
		t.Fatal(err)
	}
	checkActiveOrigin("another client's map load")

	ownerOrigin := ntype.MapWallGridOrigin{Column: 16, Row: 19}
	if got := owner.Map.WallOrigin; got != ownerOrigin {
		t.Errorf("owner's wall origin after another client loaded = %+v, want %+v", got, ownerOrigin)
	}
	if got, want := client.srv.Map.WallOrigin, (ntype.MapWallGridOrigin{Column: 32, Row: 37}); got != want {
		t.Errorf("guest's wall origin = %+v, want %+v", got, want)
	}
	truncated := openPlainMapTestFile(t, []byte{48, 0, 0, 0, 53, 0})
	if err := owner.readServerMapSections_4CFCE0(truncated); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("truncated wall origin = %v, want %v", err, io.ErrUnexpectedEOF)
	}
	if got := owner.Map.WallOrigin; got != ownerOrigin {
		t.Errorf("truncated header replaced the complete origin with %+v", got)
	}
	checkActiveOrigin("truncated header")
}
