package opennox

import (
	"strings"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptDialogKeepsRawCallbackWordsAndPortrait(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	unit, update := scriptNSRoamFlagFixture515C80(t)
	const handle = 0x6123
	unit.ScriptIDVal = handle
	unit.ObjClass |= object.ClassImmobile
	world.Objs.List = unit
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		world.Objs.List = nil
	})

	for _, tc := range []struct {
		mode  string
		flags server.DialogFlags
	}{
		{mode: "YESNO", flags: server.DialogYesNo},
		{mode: "yesno", flags: 0},
	} {
		runClassicMapTargetBuiltin(t, world, "ConfigureDialog", tc.mode, asm.BuiltinSetDialog, 0, handle, 0, 0x80000000, 8)
		if update.DialogStartFunc != -0x80000000 || update.DialogEndFunc != 8 || update.DialogFlags != byte(tc.flags) {
			t.Fatalf("%s stored callbacks %d, %d and flags %#x", tc.mode, update.DialogStartFunc, update.DialogEndFunc, update.DialogFlags)
		}
	}

	portrait := strings.Repeat("p", 30) + "x"
	update.DialogPortraitTailWord = 0xabcd7788
	runClassicMapTargetBuiltin(t, world, "SetPortrait", portrait, asm.BuiltinStoryPic, 0, handle, 0)
	if got := update.DialogPortrait(); got != portrait || update.DialogPortraitTailWord != 0xabcd0078 {
		t.Fatalf("portrait = %q, final word %#x", got, update.DialogPortraitTailWord)
	}
}
