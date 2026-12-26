package legacy

import (
	"encoding/binary"
	"math"

	wire "github.com/opennox/libs/noxnet/discover"

	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverDiscoveryTokenOffset = 8
	serverDiscoveryRequestSize = serverDiscoveryTokenOffset + 4
)

func serverDiscoveryInfo554040(world *server.Server, token uint32) *wire.MsgServerInfo {
	settings := (*server.Settings)(gameSettingsSpanInWorld4161E0(world, publishedServerSettingsOffset_62F0D0, server.PublishedServerRecordSizePE32))
	game := GameSettingsRecordInWorld_416590(world, server.GameSettingsLiveRecordIndex)
	if WOLServerRecordReady_43AF30() == 0 || SoloQuestSelectionWord_4D6F30() != 0 || world == nil {
		return nil
	}
	playerLimit := ServerPlayerLimitInWorld_409FA0(world)
	roster := &world.Players
	players, maxPlayers := server.AdvertisedPlayerCounts(roster.Count(), playerLimit,
		noxflags.HasEngine(noxflags.EngineNoRendering), roster.ByIndRaw(server.HostPlayerIndex).IsActive())
	name := ServerNameInWorld_40A4C0(world)
	flags := uint32(GameFlagsInWorld_40A5B0(world))
	var stage uint16
	if *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		flags = flags&^uint32(noxflags.GameModeChat) | uint32(noxflags.GameModeQuest)
		stage = uint16(Nox_game_getQuestStage_4E3CC0())
	}
	video := byte(CurrentVideoModeID_43BE50())
	mapName := SelectedMapNameInWorld_409B40(world)
	return newServerDiscoveryInfo554040(settings, game, byte(players), byte(maxPlayers),
		name, mapName, flags, stage, video, token)
}

func newServerDiscoveryInfo554040(settings *server.Settings, game *server.GameSettingsRecord,
	players, maxPlayers byte, name, mapName string, flags uint32, stage uint16, video byte, token uint32,
) *wire.MsgServerInfo {
	msg := &wire.MsgServerInfo{
		PlayersCur: players,
		PlayersMax: maxPlayers,
		MapName:    mapName,
		Status1:    byte(settings.DisplayModeAndFlags) | video, // GAME.EXE 0055411B ORs the complete stored byte.
		Status2:    byte(settings.AccessFlags),
		Flags:      uint16(flags),
		Token:      token,
		ServerName: name,
	}
	rules := discover.ServerInfoRules{
		ExperienceLimits:  settings.ExperienceLimits,
		AllowedWeapons:    game.AllowedWeaponMask,
		ClosedStatus:      byte(settings.AccessFlags & server.ServerClosed),
		ProtocolVersion:   settings.ProtocolVersion,
		HighGameFlags:     uint16(flags >> 16),
		AllowedArmor:      game.AllowedArmorMask,
		RestrictedPingMin: settings.RestrictedPingMin,
		RestrictedPingMax: settings.RestrictedPingMax,
		PackedMapPosition: settings.PackedMapPosition,
		AllowedSpells:     game.AllowedSpellMask.Words,
		QuestStage:        stage,
	}
	rules.SetWireFields_554040(msg)
	return msg
}

func MakeServerDiscoveryResponse_554040(request, response []byte) int {
	return MakeServerDiscoveryResponseInWorld_554040(nil, request, response)
}

// MakeServerDiscoveryResponseInWorld_554040 builds the reply for the listening world.
func MakeServerDiscoveryResponseInWorld_554040(world *server.Server, request, response []byte) int {
	if len(request) < serverDiscoveryRequestSize {
		return 0
	}
	if world == nil {
		world = activeGameSettingsWorld()
	}
	token := binary.LittleEndian.Uint32(request[serverDiscoveryTokenOffset:])
	return discover.EncodeServerInfo_554040(response, serverDiscoveryInfo554040(world, token))
}

func visitRemoteLatencySamples(world *server.Server, visit func(int32)) int32 {
	var sampleCount int32
	readLatency := PlayerLatency_554240
	if world == nil {
		world = GetServer().S()
	} else if !usesSharedMapState(world) {
		readLatency = world.NetStr.GetTimingByInd1
	}
	players := &world.Players
	for player := players.First(); player != nil; player = players.Next(player) {
		index := player.PlayerIndex()
		if index == server.HostPlayerIndex || int32(readLatency(index)) <= 0 {
			continue
		}
		// GAME.EXE 005542C8 and 00554337 each read the sample again after checking eligibility.
		visit(int32(readLatency(player.PlayerIndex())))
		sampleCount++
	}
	return sampleCount
}

// MinimumRemotePlayerLatency_554290 selects the minimum sample of eligible peers.
func MinimumRemotePlayerLatency_554290() uint32 {
	return MinimumRemotePlayerLatencyInWorld_554290(nil)
}

// MinimumRemotePlayerLatencyInWorld_554290 selects a sample from this match's peers.
func MinimumRemotePlayerLatencyInWorld_554290(world *server.Server) uint32 {
	minimum := uint32(math.MaxUint32)
	if visitRemoteLatencySamples(world, func(latency int32) { minimum = min(minimum, uint32(latency)) }) == 0 {
		return 0
	}
	return minimum
}

// AverageRemotePlayerLatency_554300 averages the samples of eligible peers.
func AverageRemotePlayerLatency_554300() uint32 {
	return AverageRemotePlayerLatencyInWorld_554300(nil)
}

// AverageRemotePlayerLatencyInWorld_554300 averages the samples of this match's peers.
func AverageRemotePlayerLatencyInWorld_554300(world *server.Server) uint32 {
	var total int32
	sampleCount := visitRemoteLatencySamples(world, func(latency int32) { total += latency })
	if sampleCount == 0 {
		return 0
	}
	return uint32(total / sampleCount)
}
