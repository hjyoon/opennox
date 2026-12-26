package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestServerRuleFlagsAndBroadcastFollowTheirWorld(t *testing.T) {
	first := useServerGUISettingsTestQueue(t)
	second := server.New(nil, nil, nil)
	t.Cleanup(second.Close)
	active := first
	GetServer = func() Server { return &netClientSendTestServer{srv: active} }
	oldFlags := noxflags.GetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeArena | noxflags.GameInitialMapLoaded)
	const firstMode, secondMode = int16(noxflags.GameModeArena), int16(noxflags.GameModeCTF)
	const secondFlags = noxflags.GameHost | noxflags.GameModeCTF | noxflags.GameInitialMapLoaded | noxflags.GamePause
	first.GameFlags.Flags_5D53A4 = noxflags.GetGame()
	second.GameFlags.Flags_5D53A4 = secondFlags
	GameSettingsRecordInWorld_416590(first, server.GameSettingsLiveRecordIndex).GameFlags = uint16(firstMode)
	GameSettingsRecordInWorld_416590(second, server.GameSettingsLiveRecordIndex).GameFlags = uint16(secondMode)
	*gameModeScoreLimitSlotInWorld_5D5334(first, gameModeRuleIndex_409A70(firstMode)) = 17
	*gameModeScoreLimitSlotInWorld_5D5334(second, gameModeRuleIndex_409A70(secondMode)) = 0x101
	const secondMinutes = 128
	*GameModeTimeLimitCellInWorld_5D5340(second, secondMode) = secondMinutes
	SetClientProtocolVersionInWorld_409AE0(second, 0x8001039a)
	const now = 0x100005000
	const remaining = 72_000
	previousClock := PlatformTicks
	PlatformTicks = func() uint64 { return now }
	t.Cleanup(func() { PlatformTicks = previousClock })
	second.MatchTimer.SetDeadlineMillis(now + remaining)
	other := &ImportantPacketQueue{world: second}
	t.Cleanup(other.ReleaseOwned)
	other.SetRecipientMask_85B404(1 << 2)

	firstRules := int32(-2147483647)
	const secondRules int32 = 0x2002
	replaceServerRuleFlags_409E40(firstRules)
	ClearServerSettingsDirty_40A690()
	active = second
	if got := serverRuleFlags_409E60(); got != 0 {
		t.Errorf("the new world's rule word = %#x, want 0", uint32(got))
	}
	replaceServerRuleFlags_409E40(secondRules)
	if got := ServerSettingsDirty_40A680(); got != 1 {
		t.Errorf("the second world's changed word = %d, want 1", got)
	}
	active = first
	if got := serverRuleFlags_409E60(); got != firstRules {
		t.Errorf("the first world's rule word = %#x, want %#x", uint32(got), uint32(firstRules))
	}
	if got := ServerSettingsDirty_40A680(); got != 0 {
		t.Errorf("the first world's changed word = %d, want 0", got)
	}
	replaceServerRuleFlags_409E40(firstRules)
	if got := ServerSettingsDirty_40A680(); got != 0 {
		t.Errorf("restoring unchanged flags marked the first world dirty: %d", got)
	}

	if got := other.BroadcastGameSettings_4DEF00(func() bool { return false }); got != 1 {
		t.Fatalf("settings broadcast = %d, want 1", got)
	}
	packet := other.last
	if packet == nil || netmsg.Op(packet.payload[0]) != netmsg.MSG_GAME_SETTINGS {
		t.Fatal("missing primary settings in the second world's queue")
	}
	if got := binary.LittleEndian.Uint32(packet.payload[server.GameSettingsRuleFlagsOffset:]); got != uint32(secondRules) {
		t.Errorf("second world broadcast flags %#x, want %#x", got, secondRules)
	}
	if got, want := binary.LittleEndian.Uint32(packet.payload[server.GameSettingsGameFlagsOffset:]), uint32(secondFlags&noxflags.GameServerSettings); got != want {
		t.Errorf("second world advertised game flags = %#x, want %#x", got, want)
	}
	if got := binary.LittleEndian.Uint32(packet.payload[server.GameSettingsProtocolVersionOffset:]); got != legacyProtocolVersion {
		t.Errorf("advertised protocol version = %#x, want build version %#x", got, legacyProtocolVersion)
	}
	if score, minutes := packet.payload[server.GameSettingsScoreLimitOffset], packet.payload[server.GameSettingsTimeLimitOffset]; score != 1 || minutes != secondMinutes {
		t.Errorf("second world broadcast limits = %d score, %d minutes, want 1, %d", score, minutes, secondMinutes)
	}
	details := other.first
	if details == nil || netmsg.Op(details.payload[0]) != netmsg.MSG_GAME_SETTINGS_2 {
		t.Fatal("missing detail settings in the second world's queue")
	}
	if got := binary.LittleEndian.Uint32(details.payload[server.GameSettingsDetailsRemainingMillisOffset:]); got != remaining {
		t.Errorf("second world broadcast remaining time = %d, want %d", got, remaining)
	}
	ClearServerSettingsDirtyInWorld_40A690(second)
	SelectMapFilenameInWorld_409D70(second, "inferno.map")
	if got := ServerSettingsDirty_40A680(); got != 0 {
		t.Errorf("changing the second world's selected map marked the first world dirty: %d", got)
	}
	if got := *serverRuleDirtyWordInWorld_5D5360(second); got != 1 {
		t.Errorf("changing the second world's selected map did not mark it dirty: %d", got)
	}
	ClearServerSettingsDirtyInWorld_40A690(second)
	SelectMapFilenameInWorld_409D70(second, "INFERNO.MAP")
	if got := *serverRuleDirtyWordInWorld_5D5360(second); got != 0 {
		t.Errorf("selecting the same map marked the second world dirty: %d", got)
	}
}

func TestClientProtocolVersionMarksOnlyReceivingWorld(t *testing.T) {
	first := server.New(nil, nil, nil)
	defer first.Close()
	second := server.New(nil, nil, nil)
	defer second.Close()

	const previousDirty = 0x11223344
	setServerSettingsDirtyInWorld_5D5360(first, previousDirty)
	if a, b := ClientProtocolVersionInWorld_409AD0(first), ClientProtocolVersionInWorld_409AD0(second); a != 0 || b != 0 {
		t.Fatalf("initial versions %#x, %#x, want zero", a, b)
	}
	SetClientProtocolVersionInWorld_409AE0(first, 0)
	SetClientProtocolVersionInWorld_409AE0(second, legacyProtocolVersion)
	if got := ClientProtocolVersionInWorld_409AD0(second); got != legacyProtocolVersion {
		t.Errorf("received version = %#x, want %#x", got, legacyProtocolVersion)
	}
	ClearServerSettingsDirtyInWorld_40A690(second)
	SetClientProtocolVersionInWorld_409AE0(second, 0)
	if got := ClientProtocolVersionInWorld_409AD0(second); got != 0 {
		t.Errorf("received version = %#x, want zero", got)
	}
	if got := *serverRuleDirtyWordInWorld_5D5360(second); got != 1 {
		t.Errorf("receiving world's dirty word = %#x, want 1", got)
	}
	if v, dirty := ClientProtocolVersionInWorld_409AD0(first), *serverRuleDirtyWordInWorld_5D5360(first); v != 0 || dirty != previousDirty {
		t.Errorf("other world's version %#x and dirty word %#x, want zero and %#x", v, dirty, previousDirty)
	}
}

func TestReceivePrimaryGameSettings48F297(t *testing.T) {
	world := server.New(nil, nil, nil)
	t.Cleanup(world.Close)
	settings := clientSettingsRecordBytes(world, server.GameSettingsLiveRecordIndex)
	oldSettings := append([]byte(nil), settings...)
	oldFlags := noxflags.GetGame()
	oldCTF, oldFlagBall := ctfHUDState_6D39FC().active, legacyWords.flagBallHUDActive_6D3A1C
	oldServer, oldPlayState := GetServer, GameGetPlayState
	oldExit := Nox_game_exit_xxx2
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		ctfHUDState_6D39FC().active = oldCTF
		legacyWords.flagBallHUDActive_6D3A1C = oldFlagBall
		GetServer, GameGetPlayState = oldServer, oldPlayState
		Nox_game_exit_xxx2 = oldExit
	})
	GetServer = func() Server { return &netClientSendTestServer{srv: world} }

	const (
		startFrame  = 10
		nextFrame   = 11
		playerLimit = 8
		hostVersion = uint32(0x800f039a)
		chat        = noxflags.GameModeChat
		loaded      = noxflags.GameInitialMapLoaded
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
			SetClientProtocolVersionInWorld_409AE0(world, legacyProtocolVersion)
			world.ClientSettings.Changed_6F9814 = 1
			settings[server.SettingsTimeLimitOffset] = test.previousMinutes
			binary.LittleEndian.PutUint16(settings[server.SettingsScoreLimitOffset:], test.previousScore)
			GameGetPlayState = func() int { return test.playState }
			exits := 0
			Nox_game_exit_xxx2 = func() { exits++ }

			packet := server.GameSettingsPacket(test.frame, hostVersion, uint32(test.incomingFlags),
				uint32(serverRuleFlags_409E60()), playerLimit, test.incomingScore, test.incomingMinutes)
			if size, handled := dispatchClientSettingsPacket(netmsg.MSG_GAME_SETTINGS, packet[:]); !handled || size != len(packet) {
				t.Fatalf("settings dispatch = %d, %t, want %d, true", size, handled, len(packet))
			}
			if changed := world.ClientSettings.Changed_6F9814 != 0; changed != test.changed {
				t.Errorf("settings changed = %t, want %t", changed, test.changed)
			}
			if (exits != 0) != test.exits || exits > 1 {
				t.Errorf("session exits = %d, want exit %t at most once", exits, test.exits)
			}
			wantVersion := legacyProtocolVersion
			if test.applies {
				wantVersion = hostVersion
			}
			if got := ClientProtocolVersionInWorld_409AD0(world); got != wantVersion {
				t.Errorf("received version = %#08x, want %#08x", got, wantVersion)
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
	world := server.New(nil, nil, nil)
	t.Cleanup(world.Close)
	live := clientSettingsRecordBytes(world, server.GameSettingsLiveRecordIndex)
	previous := world.ClientSettings.PreviousRules_6F97D8[:]
	oldFlags, oldTimer := noxflags.GetGame(), matchTimerEnabledNative_40A220()
	oldServer, oldConnected := GetServer, Nox_client_isConnected
	t.Cleanup(func() {
		noxflags.ResetGame()
		setMatchTimerEnabledNative_40A1F0(oldTimer)
		noxflags.SetGame(oldFlags)
		GetServer, Nox_client_isConnected = oldServer, oldConnected
	})
	GetServer = func() Server { return &netClientSendTestServer{srv: world} }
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
			clear(live)
			copy(live[recordBegin:recordEnd], basePacket[wireBegin:wireEnd])
			copy(previous, live)
			world.ClientSettings.Changed_6F9814 = uint32(bool2int(tc.pending))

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
			if got := world.ClientSettings.Changed_6F9814 != 0; got != wantChanged {
				t.Fatalf("settings changed = %t, want %t", got, wantChanged)
			}
		})
	}
}
