package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestReceivePrimaryGameSettings48F297(t *testing.T) {
	settings := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	oldSettings := append([]byte(nil), settings...)
	oldFlags, oldFrame := noxflags.GetGame(), lastGameSettingsFrame_40A350()
	oldChanged := legacyWords.clientGameSettingsChanged_6F9814
	oldLimit, oldDirty := serverPlayerLimit_409FA0(), serverSettingsDirty_40A680()
	oldCTF, oldFlagBall := ctfHUDState_6D39FC().active, legacyWords.flagBallHUDActive_6D3A1C
	oldServer, oldPlayState := GetServer, GameGetPlayState
	oldExit, oldSetVersion := Nox_game_exit_xxx2, Nox_client_setVersion_409AE0
	t.Cleanup(func() {
		copy(settings, oldSettings)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		setLastGameSettingsFrame_40A340(oldFrame)
		legacyWords.clientGameSettingsChanged_6F9814 = oldChanged
		setServerPlayerLimit_409F80(oldLimit)
		setServerSettingsDirty_5D5360(oldDirty)
		ctfHUDState_6D39FC().active = oldCTF
		legacyWords.flagBallHUDActive_6D3A1C = oldFlagBall
		GetServer, GameGetPlayState = oldServer, oldPlayState
		Nox_game_exit_xxx2, Nox_client_setVersion_409AE0 = oldExit, oldSetVersion
	})
	GetServer = func() Server { return &netClientSendTestServer{srv: &server.Server{}} }
	Nox_client_setVersion_409AE0 = func(uint32) {}

	const (
		startFrame = 10
		nextFrame  = 11
		chat       = noxflags.GameModeChat
		loaded     = noxflags.GameInitialMapLoaded
	)
	tests := []struct {
		name            string
		previousFlags   noxflags.GameFlag
		incomingFlags   noxflags.GameFlag
		previousMinutes byte
		incomingMinutes byte
		previousScore   uint16
		incomingScore   byte
		playState       int
		frame           uint32
		changed         bool
		exits           bool
		applies         bool
	}{
		{"same 127 minutes", chat, chat | loaded, 127, 127, 20, 20, 3, nextFrame, false, false, true},
		{"same 128 minutes", chat, chat | loaded, 128, 128, 20, 20, 3, nextFrame, false, false, true},
		{"same 255 minutes", chat, chat | loaded, 255, 255, 20, 20, 3, nextFrame, false, false, true},
		{"different time limit", chat, chat | loaded, 127, 128, 20, 20, 3, nextFrame, true, false, true},
		{"different score word", chat, chat | loaded, 128, 128, 0x114, 20, 3, nextFrame, true, false, true},
		{"map flag cleared in chat", chat | loaded, chat, 20, 20, 15, 15, 3, nextFrame, false, true, true},
		{"map flag cleared in arena", noxflags.GameModeArena | loaded, noxflags.GameModeArena, 20, 20, 15, 15, 3, nextFrame, false, true, true},
		{"map flag cleared leaving quest", noxflags.GameModeQuest | loaded, chat, 20, 20, 15, 15, 3, nextFrame, false, true, true},
		{"already outside the game", chat, chat, 20, 20, 15, 15, 2, nextFrame, false, false, true},
		{"stale packet", chat | loaded, chat, 20, 40, 15, 25, 3, startFrame, false, false, false},
		{"host packet", noxflags.GameHost | chat, chat, 20, 40, 15, 25, 3, nextFrame, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(test.previousFlags)
			copy(settings, oldSettings)
			setLastGameSettingsFrame_40A340(startFrame)
			legacyWords.clientGameSettingsChanged_6F9814 = 1
			settings[server.SettingsTimeLimitOffset] = test.previousMinutes
			binary.LittleEndian.PutUint16(settings[server.SettingsScoreLimitOffset:], test.previousScore)
			GameGetPlayState = func() int { return test.playState }
			exits := 0
			Nox_game_exit_xxx2 = func() { exits++ }

			packet := server.GameSettingsPacket(test.frame, legacyProtocolVersion, uint32(test.incomingFlags),
				uint32(serverRuleFlags_409E60()), byte(oldLimit), test.incomingScore, test.incomingMinutes)
			if size, handled := dispatchClientSettingsPacket(netmsg.MSG_GAME_SETTINGS, packet[:]); !handled || size != len(packet) {
				t.Fatalf("settings dispatch = %d, %t, want %d, true", size, handled, len(packet))
			}
			if changed := legacyWords.clientGameSettingsChanged_6F9814 != 0; changed != test.changed {
				t.Errorf("settings changed = %t, want %t", changed, test.changed)
			}
			if (exits != 0) != test.exits || exits > 1 {
				t.Errorf("session exits = %d, want exit %t at most once", exits, test.exits)
			}
			wantMinutes, wantScore := test.previousMinutes, test.previousScore
			if test.applies {
				wantMinutes, wantScore = test.incomingMinutes, uint16(test.incomingScore)
			}
			if gotMinutes, gotScore := settings[server.SettingsTimeLimitOffset], binary.LittleEndian.Uint16(settings[server.SettingsScoreLimitOffset:]); gotMinutes != wantMinutes || gotScore != wantScore {
				t.Errorf("stored limits = %d, %d, want %d, %d", gotMinutes, gotScore, wantMinutes, wantScore)
			}
		})
	}
}

func TestReceiveGameSettingsDetails48F468(t *testing.T) {
	live := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	previous := memmap.Slice(0x5D4594, clientPreviousGameSettingsOffset_6F97D8)[:server.SettingsRecordSizePE32]
	oldLive, oldPrevious := bytes.Clone(live), bytes.Clone(previous)
	oldFlags, oldTimer := noxflags.GetGame(), matchTimerEnabledNative_40A220()
	oldChanged := legacyWords.clientGameSettingsChanged_6F9814
	oldServer, oldConnected := GetServer, Nox_client_isConnected
	t.Cleanup(func() {
		copy(live, oldLive)
		copy(previous, oldPrevious)
		legacyWords.clientGameSettingsChanged_6F9814 = oldChanged
		noxflags.ResetGame()
		setMatchTimerEnabledNative_40A1F0(oldTimer)
		noxflags.SetGame(oldFlags)
		GetServer, Nox_client_isConnected = oldServer, oldConnected
	})
	world := &netClientSendTestServer{srv: &server.Server{}}
	GetServer = func() Server { return world }
	Nox_client_isConnected = func() bool { return false }

	base := server.GameSettingsRecord{
		AllowedSpellMask:  server.SpellAllowanceMask{Words: [5]uint32{0x80000001, 0xaaaaaaaa, 0x01234567, 0xfedcba98, 0x80000101}},
		AllowedWeaponMask: [4]byte{1, 2, 3, 4},
		AllowedArmorMask:  0x13579bdf,
	}
	basePacket := server.GameSettingsDetailsPacket("old room", &base)
	const wireBegin, wireEnd = server.GameSettingsDetailsSpellMaskOffset, server.GameSettingsDetailsRemainingMillisOffset
	const recordBegin, recordEnd = server.SettingsSpellMaskOffset, server.SettingsModeFlagsOffset
	for _, tc := range []struct {
		name    string
		offset  int
		host    bool
		pending bool
	}{
		{name: "identical allowances"},
		{name: "different spell word", offset: server.GameSettingsDetailsSpellMaskOffset + 16},
		{name: "different weapon byte", offset: server.GameSettingsDetailsWeaponMaskOffset},
		{name: "different armor word", offset: server.GameSettingsDetailsArmorMaskOffset},
		{name: "primary settings already changed", pending: true},
		{name: "host leaves details alone", offset: server.GameSettingsDetailsSpellMaskOffset, host: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.ResetGame()
			if tc.host {
				noxflags.SetGame(noxflags.GameHost)
			}
			copy(live, oldLive)
			copy(live[recordBegin:recordEnd], basePacket[wireBegin:wireEnd])
			copy(previous, live)
			legacyWords.clientGameSettingsChanged_6F9814 = legacyUint32(bool2int(tc.pending))

			packet := server.GameSettingsDetailsPacket("New Room", &base)
			if tc.offset != 0 {
				packet[tc.offset] ^= 0x80
			}
			want := bytes.Clone(live)
			if !tc.host {
				copy(want[server.SettingsMapNameSize:recordBegin], packet[server.GameSettingsDetailsNameOffset:wireBegin-1])
				copy(want[recordBegin:recordEnd], packet[wireBegin:wireEnd])
			}

			if size, handled := dispatchClientSettingsPacket(netmsg.MSG_GAME_SETTINGS_2, packet[:]); !handled || size != len(packet) {
				t.Fatalf("settings details dispatch = %d, %t, want %d, true", size, handled, len(packet))
			}
			if !bytes.Equal(live, want) || !bytes.Equal(previous, want) {
				t.Fatalf("live settings %x, snapshot %x, want both %x", live, previous, want)
			}
			wantChanged := !tc.host && (tc.offset != 0 || tc.pending)
			if got := legacyWords.clientGameSettingsChanged_6F9814 != 0; got != wantChanged {
				t.Fatalf("settings changed = %t, want %t", got, wantChanged)
			}
		})
	}
}
