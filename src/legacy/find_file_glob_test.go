//go:build !windows

package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindFilePatternComponents(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"visible", ".hidden"} {
		path := filepath.Join(dir, d)
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"a.plr", "b.plr", ".c.plr"} {
			if err := os.WriteFile(filepath.Join(path, name), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for pattern, want := range map[string][]string{
		"*/*.plr":           {"visible/a.plr", "visible/b.plr"},
		".hidden/[!a].plr":  {".hidden/b.plr"},
		".hidden/.*.plr":    {".hidden/.c.plr"},
		"visible/a.plr.*":   {"visible/a.plr"},
		"visible/*.missing": nil,
	} {
		got := findFilePaths(filepath.Join(dir, pattern))
		for i, name := range got {
			var err error
			got[i], err = filepath.Rel(dir, name)
			if err != nil {
				t.Fatal(err)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", pattern, got, want)
		}
	}
}
