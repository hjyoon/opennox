package legacy

import (
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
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
