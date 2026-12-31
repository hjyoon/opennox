package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
)

func TestConsoleOutput450C30(t *testing.T) {
	sm := strman.New()
	file := filepath.Join(t.TempDir(), "strings.json")
	if err := os.WriteFile(file, []byte(`{"entries":[{"id":"guicon.c:InternalError","vals":[{"str":"internal error"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(file); err != nil {
		t.Fatal(err)
	}
	out := new(resultNoticeTestPrinter)
	c := console.New(out)
	c.Localize(sm)
	old := GetConsole
	GetConsole = func() *console.Console { return c }
	t.Cleanup(func() { GetConsole = old })
	printConsoleText_450C30(console.ColorRed, "", false)
	printConsoleText_450C30(console.ColorWhite, "", true)
	printConsoleText_450C30(console.ColorRed, "정상", true)
	want := []resultNoticeConsoleLine{{console.ColorRed, "internal error"}, {console.ColorWhite, ""}, {console.ColorRed, "정상"}}
	if !slices.Equal(out.lines, want) {
		t.Fatalf("lines: %+v", out.lines)
	}
}
