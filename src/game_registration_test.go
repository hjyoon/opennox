package opennox

import (
	"bytes"
	"encoding/binary"
	"slices"
	"testing"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestOnlineGameRegistrationPreservesAccess(t *testing.T) {
	for _, tc := range []struct {
		access lobby.GameAccess
		flags  server.ServerFlags
		want   xwis.Access
	}{
		{lobby.AccessOpen, 0, xwis.AccessOpen},
		{lobby.AccessPassword, server.ServerPrivate, xwis.AccessPrivate},
		{lobby.AccessClosed, server.ServerClosed, xwis.AccessClosed},
	} {
		info := xwisInfoShort{Access: tc.access, RoomRules: xwisHostRules{access: tc.flags}}.GameInfo()
		if info.Game.Access != tc.access || info.XWIS.Access != tc.want {
			t.Errorf("access %q registered as lobby %q and XWIS %d", tc.access, info.Game.Access, info.XWIS.Access)
		}
	}
}

func TestOnlineGameRegistrationUsesOriginalWOLRoomFields(t *testing.T) {
	settings := server.Settings{
		AccessFlags:         server.ServerPrivate | server.ServerNoWizard,
		DisplayModeAndFlags: server.ServerLimitMaxRes,
		RestrictedPingMax:   [2]byte{0x2c, 0x1},
	}
	live := server.GameSettingsRecord{
		GameFlags:         uint16(noxflags.GameModeArena),
		AllowedSpellMask:  server.Settings3{Words: [5]uint32{0x10203040, 0x50607080, 0x90a0b0c0, 0xd0e0f001, 0x11223344}},
		AllowedWeaponMask: [4]byte{0xab, 0xcd, 0xef, 0xfe},
		AllowedArmorMask:  0x89abcdef,
		ScoreLimit:        15,
		TimeLimitMinutes:  30,
		NewGame:           1,
	}
	const liveFlags = noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeChat
	for _, quest := range []bool{false, true} {
		rules := captureXWISHostRules(&settings, &live, liveFlags, 0, quest, 0x10203)
		rules.players, rules.maxPlayers = server.AdvertisedPlayerCounts(3, 32, false, true)
		info := xwisInfoShort{Name: "Local Match", Map: "so_brin", Port: 18601, RoomRules: rules}
		got := info.GameInfo().XWIS
		wire, err := got.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		var want [69]byte
		copy(want[:11], []byte{0x22, 0, 0x80, 3, 32, 0, 0, 0x2c, 1, 0xa9, 0x48})
		copy(want[11:20], "so_brin")
		copy(want[20:35], "Local Match")
		copy(want[35:63], []byte{
			0x40, 0x30, 0x20, 0x10, 0x80, 0x70, 0x60, 0x50, 0xc0, 0xb0, 0xa0, 0x90,
			0x01, 0xf0, 0xe0, 0xd0, 0x44, 0x33, 0x22, 0x11,
			0xab, 0xcd, 0xef, 0xfe, 0xef, 0xcd, 0xab, 0x89,
		})
		wantFlags, wantScore := uint16(liveFlags), uint16(15)
		if quest {
			wantFlags, wantScore = uint16(noxflags.GameHost|noxflags.GameOnline|noxflags.GameModeQuest), 0x0203
		}
		binary.LittleEndian.PutUint16(want[63:], wantFlags)
		binary.LittleEndian.PutUint16(want[65:], wantScore)
		want[67], want[68] = 30, 1
		if !bytes.Equal(wire, want[:]) {
			t.Fatalf("quest=%t: room record %x, want %x", quest, wire, want)
		}
		changed := info
		changed.RoomRules.allowed[2] ^= 1
		if info.Equal(&changed) {
			t.Fatal("a mask change must trigger a new room advertisement")
		}
	}
}

func TestXWISAdvertisedCountsAllowDedicatedHostsWithoutLocalPlayer(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		headless, localHost    bool
		players, limit         int
		wantPlayers, wantLimit int
	}{
		{"listen host", false, true, 4, 32, 4, 32},
		{"headless with host slot", true, true, 4, 32, 3, 31},
		{"dedicated without host slot", true, false, 3, 32, 3, 31},
		{"empty dedicated", true, false, 0, 32, 0, 31},
	} {
		if n, max := server.AdvertisedPlayerCounts(tc.players, tc.limit, tc.headless, tc.localHost); n != tc.wantPlayers || max != tc.wantLimit {
			t.Errorf("%s: advertised %d/%d, want %d/%d", tc.name, n, max, tc.wantPlayers, tc.wantLimit)
		}
	}
}

func TestOnlineGameRegistrationDetectsRosterChanges(t *testing.T) {
	initial := xwisInfoShort{Players: []lobby.PlayerInfo{
		{Name: "A", Class: "Warrior"},
		{Name: "B", Class: "Wizard"},
	}}
	for _, updatedPlayer := range []lobby.PlayerInfo{
		{Name: "C", Class: "Warrior"},
		{Name: "A", Class: "Conjurer"},
	} {
		updated := initial
		updated.Players = slices.Clone(initial.Players)
		if !initial.Equal(&updated) {
			t.Fatal("identical independent rosters compare differently")
		}
		updated.Players[0] = updatedPlayer
		if initial.Equal(&updated) {
			t.Errorf("same-size roster change to %+v was ignored", updatedPlayer)
		}
	}
}
