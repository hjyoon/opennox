//go:build !windows
// +build !windows

package ifs

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shoenig/test/must"
)

func TestNormalize(t *testing.T) {
	dir, err := os.MkdirTemp("", "nox_fs_")
	must.NoError(t, err)
	defer os.RemoveAll(dir)

	dir1 := filepath.Join(dir, "AbC", "def")
	err = os.MkdirAll(dir1, 0755)
	must.NoError(t, err)
	file1 := filepath.Join(dir1, "File.txt")

	err = os.WriteFile(file1, []byte("data"), 0644)
	must.NoError(t, err)

	original, err := os.Stat(file1)
	must.NoError(t, err)
	resolved, err := os.Stat(Normalize(strings.Join([]string{dir, "abc", "Def", "FILE.TXT"}, "\\")))
	must.NoError(t, err)
	if !os.SameFile(original, resolved) {
		t.Fatal("mixed-case path resolved to a different file")
	}
	must.EqOp(t,
		filepath.Join(dir1, "NotExistent"),
		Normalize(strings.Join([]string{dir, "ABC", "DeF", "NotExistent"}, "\\")),
	)
}

func TestPathLookupOpensCaseInsensitiveRules(t *testing.T) {
	t.Chdir(t.TempDir())
	rules := filepath.Join("Maps", "MapOne")
	must.NoError(t, os.MkdirAll(rules, 0755))
	file := filepath.Join(rules, "Default.RUL")
	must.NoError(t, os.WriteFile(file, []byte("stock"), 0644))
	path := `maps\mapone\default.rul`

	var lookup PathLookup
	read := func(path string) string {
		t.Helper()
		f, err := lookup.Open(path)
		must.NoError(t, err)
		defer f.Close()
		data, err := io.ReadAll(f)
		must.NoError(t, err)
		return string(data)
	}
	must.EqOp(t, "stock", read(path))
	missing := `maps\mapone\user.rul`
	for i := 0; i < 2; i++ {
		f, err := lookup.Open(missing)
		if f != nil {
			f.Close()
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("opening missing rules %q returned %v", missing, err)
		}
	}
	must.NoError(t, os.WriteFile(file, []byte("changed"), 0644))
	must.EqOp(t, "changed", read(path))

	must.NoError(t, os.WriteFile(filepath.Join(rules, "USER.RUL"), []byte("custom"), 0644))
	lookup = PathLookup{}
	must.EqOp(t, "custom", read(missing))
}
