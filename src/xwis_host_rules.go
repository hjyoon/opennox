package opennox

import (
	"encoding/binary"
	"time"

	"github.com/opennox/xwis"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// xwisHostRules is the part of the original WOL advertisement that can
// change while the name, map and connected player list stay the same.
type xwisHostRules struct {
	access                    server.ServerFlags
	experience                byte
	display                   server.ServerFlags2
	players, maxPlayers       int
	minPing, maxPing          uint16
	allowed                   [server.SettingsModeFlagsOffset - server.SettingsSpellMaskOffset]byte
	flags, scoreLimit         uint16
	timeLimitMinutes, newGame byte
}

// GAME.EXE 00416690 uses the live map rules after refreshing the mode bits.
// The Quest selector replaces the advertised mode and score with the stage.
func captureXWISHostRules(settings *server.Settings, live *server.GameSettingsRecord, currentFlags noxflags.GameFlag, videoMode int, quest bool, stage int) xwisHostRules {
	rules := xwisHostRules{
		access:           settings.AccessFlags,
		experience:       settings.ExperienceLimits,
		display:          settings.DisplayModeAndFlags&server.ServerLimitMaxRes | server.ServerFlags2(videoMode),
		minPing:          binary.LittleEndian.Uint16(settings.RestrictedPingMin[:]),
		maxPing:          binary.LittleEndian.Uint16(settings.RestrictedPingMax[:]),
		flags:            live.GameFlags,
		scoreLimit:       live.ScoreLimit,
		timeLimitMinutes: live.TimeLimitMinutes,
		newGame:          live.NewGame,
	}
	if (rules.flags^uint16(currentFlags))&0xfff0 != 0 { // GAME.EXE 00416296 compares these bits.
		rules.flags = uint16(currentFlags)
	}
	if quest {
		rules.flags = rules.flags&^uint16(noxflags.GameModeChat) | uint16(noxflags.GameModeQuest)
		rules.scoreLimit = uint16(stage)
	}
	for i, word := range live.AllowedSpellMask.Words {
		binary.LittleEndian.PutUint32(rules.allowed[i*4:], word)
	}
	copy(rules.allowed[server.SettingsWeaponMaskOffset-server.SettingsSpellMaskOffset:], live.AllowedWeaponMask[:])
	binary.LittleEndian.PutUint32(rules.allowed[server.SettingsArmorMaskOffset-server.SettingsSpellMaskOffset:], live.AllowedArmorMask)
	return rules
}

func xwisAdvertisedPlayerCounts(players, limit int, headless, hasLocalHost bool) (int, int) {
	if headless {
		limit--
		// OpenNox dedicated games can run without a local player in the host slot.
		if hasLocalHost {
			players--
		}
	}
	return players, limit
}

func (rules xwisHostRules) gameInfo(name, mapName string, port int) xwis.GameInfo {
	info := xwis.GameInfo{
		Name:           name,
		Map:            mapName,
		Port:           uint16(port),
		Access:         xwis.Access(rules.access >> 4),
		Disallow:       xwis.Class(rules.access & 0xf),
		Resolution:     xwis.Resolution(rules.display & 0xf),
		LimitRes:       rules.display.Has(server.ServerLimitMaxRes),
		Flags:          xwis.GameFlags(rules.flags),
		Players:        rules.players,
		MaxPlayers:     rules.maxPlayers,
		MinPing:        int(rules.minPing),
		MaxPing:        int(rules.maxPing),
		FragLimit:      int(rules.scoreLimit),
		TimeLimit:      time.Duration(rules.timeLimitMinutes) * time.Minute,
		NewGameRequest: rules.newGame,
	}
	info.SetRoomRules(rules.experience, rules.allowed)
	return info
}
