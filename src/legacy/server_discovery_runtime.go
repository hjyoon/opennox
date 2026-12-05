package legacy

import (
	"encoding/binary"
	"math"

	"github.com/opennox/libs/noxnet/discover"
	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverDiscoveryHeaderSize  = 3
	serverDiscoveryMapOffset   = 10
	serverDiscoveryMapSize     = 9
	serverDiscoveryTokenOffset = 8
	serverDiscoveryRequestSize = serverDiscoveryTokenOffset + 4
)

func serverDiscoveryInfo554040(token uint32) *discover.MsgServerInfo {
	settings := (*server.Settings)(serverSettingsAddress_416640())
	game := (*server.Settings2)(gameSettingsRecordPointer_416590(0))
	if WOLServerRecordReady_43AF30() == 0 || SoloQuestSelectionWord_4D6F30() != 0 {
		return nil
	}
	maxPlayers := serverPlayerLimit_409FA0()
	players := GetServer().S().Players.Count()
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		maxPlayers--
		players--
	}
	name := GoStringP(serverNamePtr_40A4C0())
	flags := uint32(noxflags.GetGame())
	var stage uint16
	if *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
		flags = flags&^uint32(noxflags.GameModeChat) | uint32(noxflags.GameModeQuest)
		stage = uint16(Nox_game_getQuestStage_4E3CC0())
	}
	video := byte(Sub_43BE50_get_video_mode_id())
	mapName := GoStringP(currentMapNamePtr_409B40())
	return newServerDiscoveryInfo554040(settings, game, byte(players), byte(maxPlayers),
		name, mapName, flags, stage, video, token)
}

func newServerDiscoveryInfo554040(settings *server.Settings, game *server.Settings2,
	players, maxPlayers byte, name, mapName string, flags uint32, stage uint16, video byte, token uint32,
) *discover.MsgServerInfo {
	msg := &discover.MsgServerInfo{
		PlayersCur: players,
		PlayersMax: maxPlayers,
		MapName:    mapName,
		Status1:    byte(settings.DisplayModeAndFlags) | video, // GAME.EXE 0055411B ORs the complete stored byte.
		Status2:    byte(settings.AccessFlags),
		Flags:      uint16(flags),
		Token:      token,
		ServerName: name,
	}
	msg.Unk2[0] = settings.ExperienceLimits & 15
	msg.Unk2[1] = settings.ExperienceLimits >> 4
	// The map name starts where the fourth weapon byte would land.
	copy(msg.Unk2[2:], game.AllowedWeaponMask[:3])
	msg.Unk19[0] = byte(settings.AccessFlags & server.ServerClosed)
	binary.LittleEndian.PutUint32(msg.Unk19[3:], settings.ProtocolVersion)
	binary.LittleEndian.PutUint16(msg.Unk27[:], uint16(flags>>16))
	binary.LittleEndian.PutUint32(msg.Unk29[:], game.AllowedArmorMask)
	copy(msg.Unk29[4:6], settings.RestrictedPingMin[:])
	copy(msg.Unk29[6:8], settings.RestrictedPingMax[:])
	binary.LittleEndian.PutUint32(msg.Unk37[:], settings.PackedMapPosition)
	for i, spells := range game.AllowedSpellMask.Words {
		binary.LittleEndian.PutUint32(msg.Unk45[4*i:], spells)
	}
	binary.LittleEndian.PutUint16(msg.Unk65[:], stage)
	return msg
}

func encodeServerDiscovery554040(dst []byte, info *discover.MsgServerInfo) int {
	if info == nil || len(dst) < serverDiscoveryHeaderSize+info.EncodeSize() {
		return 0
	}
	length, err := info.Encode(dst[serverDiscoveryHeaderSize:])
	if err != nil {
		return 0
	}
	// The original also used the ninth map byte when the name filled the field.
	copy(dst[serverDiscoveryMapOffset:serverDiscoveryMapOffset+serverDiscoveryMapSize], info.MapName)
	dst[0] = 0
	dst[1] = 0
	dst[2] = byte(netmsg.MSG_SERVER_INFO)
	return serverDiscoveryHeaderSize + length
}

func MakeServerDiscoveryResponse_554040(request, response []byte) int {
	if len(request) < serverDiscoveryRequestSize {
		return 0
	}
	token := binary.LittleEndian.Uint32(request[serverDiscoveryTokenOffset:])
	return encodeServerDiscovery554040(response, serverDiscoveryInfo554040(token))
}

// MinimumRemotePlayerLatency_554290 selects the smallest positive remote latency.
func MinimumRemotePlayerLatency_554290() uint32 {
	var sampleCount int32
	var minimum uint32 = math.MaxUint32
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.PlayerInd == byte(server.HostPlayerIndex) || int32(PlayerLatency_554240(ntype.PlayerInd(player.PlayerInd))) <= 0 {
			continue
		}
		minimum = min(minimum, uint32(int32(PlayerLatency_554240(ntype.PlayerInd(player.PlayerInd)))))
		sampleCount++
	}
	if sampleCount == 0 {
		return 0
	}
	return minimum
}

// AverageRemotePlayerLatency_554300 averages the positive remote latencies.
func AverageRemotePlayerLatency_554300() uint32 {
	var total, sampleCount int32
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.PlayerInd == byte(server.HostPlayerIndex) || int32(PlayerLatency_554240(ntype.PlayerInd(player.PlayerInd))) <= 0 {
			continue
		}
		total += int32(PlayerLatency_554240(ntype.PlayerInd(player.PlayerInd)))
		sampleCount++
	}
	if sampleCount == 0 {
		return 0
	}
	return uint32(total / sampleCount)
}
