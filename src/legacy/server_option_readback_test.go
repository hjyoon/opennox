package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionReadbackUsesWindowsLongWidth459AA0(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	savedRoot, savedName, savedChildren := serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren
	t.Cleanup(func() {
		serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren = savedRoot, savedName, savedChildren
	})
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	serverWindows.options = root
	newGame := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, nil)
	newGame.SetID(10122)
	newGame.DrawData().StateFlags = 4
	entry := func(text **uint16) *gui.Window {
		return g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if event.EventCode() == gui.EventEntryGetData {
				return gui.RawEventResp(uintptr(unsafe.Pointer(*text)))
			}
			return nil
		})
	}
	name := alloc.InternCString16("Host")
	var score, minutes *uint16
	serverOptionsNameEntry_6D3D84 = entry(&name)
	serverOptionChildren.scoreLimitEntry_6D3D88 = entry(&score)
	serverOptionChildren.timeLimitEntry_6D3D8C = entry(&minutes)
	serverOptionChildren.mapList_6D3D74 = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10,
		func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			switch event.EventCode() {
			case gui.EventListGetSelection:
				return gui.RawEventResp(0xffffffff)
			case gui.EventListGetItemText:
				t.Fatalf("missing map selection queried event %#x", event.EventCode())
			}
			return nil
		})

	spellMask, weaponMask, armorMask := serverSpellFilterMask_6D3984(), serverWeaponFilterMask_6D3960(), serverArmorFilterMask_6D3964()
	savedSpell, savedWeapon, savedArmor := *spellMask, *weaponMask, *armorMask
	t.Cleanup(func() { *spellMask, *weaponMask, *armorMask = savedSpell, savedWeapon, savedArmor })
	*spellMask = server.SpellAllowanceMask{Words: [5]uint32{1, 2, 3, 4, 5}}
	*weaponMask = server.WeaponAllowanceMask{0xab, 0xcd, 0xef, 0xfe}
	*armorMask = 0x12345678
	for _, tc := range []struct {
		name, score, minutes string
		wantScore            uint16
		wantMinutes          uint8
	}{
		{"positive overflow", "2147483648", "4294967296", 0xffff, 255},
		{"negative overflow", "-2147483649", "-4294967298", 0, 0},
		{"signed boundaries", "-2147483648", "2147483647", 0, 255},
		{"ordinary narrow fields", "  +65537x", "257", 1, 1},
		{"empty fields preserve stored limits", "", "", 17, 125},
		{"invalid text parses as zero", "+no digits", "word", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			score, minutes = alloc.InternCString16(tc.score), alloc.InternCString16(tc.minutes)
			var storage [server.SettingsRecordSizePE32 + 8]byte
			copy(storage[:4], "head")
			copy(storage[4+server.SettingsRecordSizePE32:], "tail")
			p := unsafe.Pointer(&storage[4])
			settings := (*server.GameSettingsRecord)(p)
			settings.SetMapName("old")
			settings.ScoreLimit, settings.TimeLimitMinutes = 17, 125
			if result := readServerGUISettings_459AA0(settings); result != -1 {
				t.Errorf("missing map selected returned %d, want -1", result)
			}
			if settings.ScoreLimit != tc.wantScore || settings.TimeLimitMinutes != tc.wantMinutes {
				t.Errorf("limits = %d and %d, want %d and %d", settings.ScoreLimit, settings.TimeLimitMinutes,
					tc.wantScore, tc.wantMinutes)
			}
			serverName := settings.MapAndServerName[server.SettingsMapNameSize:]
			if string(serverName[:5]) != "Host\x00" || settings.MapName() != "" ||
				settings.AllowedSpellMask != *spellMask || settings.AllowedWeaponMask != *weaponMask ||
				settings.AllowedArmorMask != *armorMask || settings.NewGame != 1 {
				t.Errorf("unexpected settings readback: %+v", settings)
			}
			if string(storage[:4]) != "head" || string(storage[4+server.SettingsRecordSizePE32:]) != "tail" {
				t.Error("the readback wrote outside the PE32 record")
			}
		})
	}
}
