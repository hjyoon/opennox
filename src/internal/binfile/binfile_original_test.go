package binfile

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	crypt "github.com/opennox/noxcrypt"
)

func openTestBinfile(t *testing.T, path string, mode Mode, key int) *Binfile {
	t.Helper()
	f, err := BinfileOpen(path, mode)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.SetKey(key); err != nil {
		f.Close()
		t.Fatal(err)
	}
	return f
}

func TestBinfileInterleavedWrites409200(t *testing.T) {
	dir := t.TempDir()
	paths := [2]string{filepath.Join(dir, "a.bin"), filepath.Join(dir, "b.bin")}
	keys := [2]int{crypt.GameDataBin, crypt.MonsterBin}
	var want [2][]byte
	var files [2]*Binfile
	for i := range files {
		files[i] = openTestBinfile(t, paths[i], WriteOnly, keys[i])
	}
	// GAME.EXE shares the pending bytes, so these same calls switch
	// the destination of the first complete block from a.bin to b.bin.
	for _, step := range []struct {
		file int
		text string
	}{
		{0, ""}, {0, "ABC"}, {1, "de"}, {1, "fgh"}, {0, "IJKLMNOPQRSTUVWX"}, {1, "y"},
	} {
		i := step.file
		n, err := files[i].Write([]byte(step.text))
		if err != nil || n != len(step.text) {
			t.Fatalf("%d: wrote %d of %d: %v", i, n, len(step.text), err)
		}
		want[i] = append(want[i], step.text...)
		for j, f := range files {
			if off := f.Written(); off != int64(len(want[j])) {
				t.Fatalf("file %d offset %d, want %d", j, off, len(want[j]))
			}
		}
	}
	for i, f := range files {
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		r := openTestBinfile(t, paths[i], ReadOnly, keys[i])
		defer r.Close()
		got := make([]byte, len(want[i]))
		if _, err := io.ReadFull(r, got); err != nil || !bytes.Equal(got, want[i]) {
			t.Fatalf("file %d: got %q, want %q: %v", i, got, want[i], err)
		}
	}
	if n, err := files[0].Write([]byte("closed")); n != 0 || err == nil {
		t.Fatalf("write after close: %d, %v", n, err)
	}
}

func TestBinfileInstalledDataRoundTrip409200(t *testing.T) {
	dir := os.Getenv("NOX_TEST_BINFILE_DIR")
	if dir == "" {
		t.Skip("set NOX_TEST_BINFILE_DIR to the installed game data directory")
	}
	for _, tc := range []struct {
		name string
		key  int
	}{
		{"gamedata.bin", crypt.GameDataBin}, {"monster.bin", crypt.MonsterBin}, {"modifier.bin", crypt.ModifierBin},
		{"soundset.bin", crypt.SoundSetBin}, {"thing.bin", crypt.ThingBin},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := filepath.Join(dir, tc.name)
			dst := filepath.Join(t.TempDir(), tc.name)
			want, err := os.ReadFile(src)
			if err != nil {
				t.Fatal(err)
			}
			rd := openTestBinfile(t, src, ReadOnly, tc.key)
			defer rd.Close()
			wr := openTestBinfile(t, dst, WriteOnly, tc.key)
			// Exercise the reader and writer across partial and full blocks.
			sizes := [...]int{3, 2, 3, 16, 1, 4093}
			for pos, j := 0, 0; pos < len(want); j++ {
				part := make([]byte, min(sizes[j%len(sizes)], len(want)-pos))
				if _, err := io.ReadFull(rd, part); err != nil {
					wr.Close()
					t.Fatal(err)
				}
				n, err := wr.Write(part)
				if err != nil || n != len(part) {
					wr.Close()
					t.Fatalf("offset %d: wrote %d of %d: %v", pos, n, len(part), err)
				}
				pos += n
			}
			if err := wr.Close(); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(dst)
			if err != nil || len(want) == 0 || !bytes.Equal(want, got) {
				t.Fatalf("round trip: %d of %d bytes, %v", len(got), len(want), err)
			}
			t.Logf("matched %d bytes", len(got))
		})
	}
}
