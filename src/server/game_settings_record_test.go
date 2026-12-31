package server

import "testing"

func TestGameSettingsRecordPackedView4165F0(t *testing.T) {
	// GAME.EXE 00416590 advances by 58 bytes. 004165F0 copies exactly
	// 14 DWORDs and one WORD, even for an unaligned destination.
	var published Settings
	var packed [58]byte
	for i := range packed {
		packed[i] = byte(i + 1)
	}
	*published.PublishedMapRules_62F13F() = packed
	rules := published.GameSettingsRecord()
	var legacy *Settings2 = published.Settings2()
	if legacy != rules {
		t.Fatal("old and new accessors returned different records")
	}
	if got := rules.PE32Bytes(); got != packed {
		t.Fatalf("encoded record = %x, want %x", got, packed)
	}
	if rules.AllowedSpellMask.Words != [5]uint32{0x1c1b1a19, 0x201f1e1d, 0x24232221, 0x28272625, 0x2c2b2a29} ||
		rules.AllowedWeaponMask != (WeaponAllowanceMask{45, 46, 47, 48}) || rules.AllowedArmorMask != 0x34333231 ||
		rules.GameFlags != 0x3635 || rules.ScoreLimit != 0x3837 || rules.TimeLimitMinutes != 57 || rules.NewGame != 58 {
		t.Fatalf("decoded rules = %+v", rules)
	}
	legacy.SetMapName("abcdefgh")
	copy(packed[:9], "abcdefgh\x00")
	if rules.MapName() != "abcdefgh" || *published.PublishedMapRules_62F13F() != packed {
		t.Fatal("writing the eight-byte map name changed the adjacent server name or rules")
	}
}
