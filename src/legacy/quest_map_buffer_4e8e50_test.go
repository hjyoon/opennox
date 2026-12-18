package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestQuestTransitionMapBufferKeepsTheOriginalTerminator4E8E50(t *testing.T) {
	const originalOffset = 0x7531F8 - 0x5D4594
	const original = "xG_CryptD.map\x00unused-data"
	memory := memmap.Slice(0x5D4594, originalOffset-1)[:len(original)]
	before := bytes.Clone(memory)
	t.Cleanup(func() { copy(memory, before) })
	copy(memory, original)

	if got := questTransitionMapBuffer_4E8E50(); got != &memory[1] {
		t.Fatalf("buffer = %p, want original slot %p", got, &memory[1])
	}
	previous := questTransitionMapName_4E8E50()
	storeQuestNextMap4E9090("g.map")
	if got, want := string(memory), "xg.map\x00tD.map\x00unused-data"; got != want {
		t.Errorf("memory = %q, GAME.EXE = %q", got, want)
	}
	if got := questTransitionMapName_4E8E50(); got != "g.map" || previous != "G_CryptD.map" {
		t.Errorf("map names before and after overwrite = %q and %q", previous, got)
	}
	storeQuestNextMap4E9090("")
	if got := questTransitionMapName_4E8E50(); got != "" || memory[0] != 'x' || memory[2] != '.' {
		t.Errorf("empty pending map changed adjacent bytes: %q", memory)
	}
}
