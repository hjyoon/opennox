package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func questStatsExponent4D66E0() float64 {
	return memmap.Float64(0x581450, 10088)
}

func resetQuestPlayers4D60B0() int {
	GetServer().S().ResetAllQuestStats4D60B0(func() uint32 {
		return uint32(Nox_game_getQuestStage_4E3CC0())
	})
	return 0
}

func sendQuestStats4D6770(ind ntype.PlayerInd) int {
	return sendQuestStatsFromPolygons_4D6770(GetServer().S(), mapPolygonTable{}, ind)
}

func sendQuestStatsFromPolygons_4D6770(world *server.Server, polygons mapPolygonTable, ind ntype.PlayerInd) int {
	return world.SendQuestStats4D6770(
		ind,
		polygons.previousQuestRegionCount(),
		questStatsExponent4D66E0(),
	)
}

func ApplyQuestDifficultyScaling_4E3DD0() {
	questHealthScaleCall4E3DD0()
}

func PrepareQuestRewardContainers_4F1F20() {
	rewardContainerProcessCall4F1F20()
}

func SendQuestParticipant_4D9D20(recipient int, unit *server.Object) {
	GetServer().S().QuestNotifyPlayer4D9D20(recipient, unit)
}
func SendQuestScoreboard_4D6770(recipient ntype.PlayerInd) {
	sendQuestStats4D6770(recipient)
}

func SendQuestScoreboardInWorld_4D6770(world *server.Server, recipient ntype.PlayerInd) {
	sendQuestStatsFromPolygons_4D6770(world, mapPolygonsInWorld(world), recipient)
}

func ResetAllQuestStats_4D60B0() {
	resetQuestPlayers4D60B0()
}

func sendQuestStagePacket(recipient int32, kind byte, ready bool) int32 {
	packet := [69]byte{byte(netmsg.MSG_GAUNTLET), kind}
	if ready {
		packet[4] |= 1
	}
	if memmap.Uint32(0x5D4594, questMinionsEnabledOffset_81B844) != 0 {
		packet[4] |= 2
	}
	binary.LittleEndian.PutUint16(packet[2:4], uint16(Nox_game_getQuestStage_4E3CC0()))
	metadata := CurrentMapMetadata_974880()
	alloc.StrCopyZeroS(packet[5:37], mapMetadataQuestGraphicsName_4D6940(metadata)[:])
	alloc.StrCopyZeroS(packet[37:69], mapMetadataQuestIntroName_4D6950(metadata)[:])
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func SetQuestGeneratorGroup_51A920(group int) {
	*memmap.PtrUint32(0x5D4594, questGeneratorGroupOffset_81B848) = uint32(group)
}

func RecordQuestMapUse_4D10F0(name string) {
	recordQuestMapUse(alloc.InternCString(name))
}

func QuestMapTransitionReady_4D7430() int {
	return int(int32(*legacyQuestStateWord(questMapTransitionReadyOffset_750428)))
}

func SetQuestMapTransitionReady_4D7440(ready int) {
	*legacyQuestStateWord(questMapTransitionReadyOffset_750428) = uint32(ready)
}

func SetQuestRestoreQueued_4D76E0(queued int) {
	*legacyQuestStateWord(questRestoreQueuedOffset_750430) = uint32(queued)
}

func QuestRestoreQueued_4D76F0() int {
	return int(int32(*legacyQuestStateWord(questRestoreQueuedOffset_750430)))
}

func SetQuestJoinSelection_4D6F80(selected int) {
	*legacyQuestStateWord(QuestJoinSelectionOffset_750458) = uint32(selected)
}

func SendQuestRestoreStatus_4D6880(recipient, ready int) {
	sendQuestStagePacket(int32(recipient), 13, int32(ready) != 0)
}

func Nox_game_sendQuestStage_4D6960(recipient ntype.PlayerInd) {
	sendQuestStagePacket(int32(recipient), 14, false)
}

func sendQuestStartNotice(recipient int32) int32 {
	return importantQueue.SendQuestStartNotice_4D9CF0(recipient)
}

func (q *ImportantPacketQueue) SendQuestStartNotice_4D9CF0(recipient int32) int32 {
	packet := [2]byte{byte(netmsg.MSG_GAUNTLET), 0}
	return q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func SendQuestStartNotice_4D9CF0(recipient int) {
	sendQuestStartNotice(int32(recipient))
}

func QuestCanJoin_4E4100() uint32 {
	return uint32(GetServer().S().QuestCanJoin4E4100())
}

// QuestCanJoinInWorld_4E4100 checks the actual Quest participants in the match.
func QuestCanJoinInWorld_4E4100(world *server.Server) uint32 {
	return world.QuestCanJoinWithGameHost4E4100(func() bool {
		return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameHost)
	})
}

func SendTeamDescriptor_4184D0(team unsafe.Pointer) {
	sendTeamDescriptor_4184D0((*server.Team)(team))
}

func restoreQuestServerAccess_4D70B0() uintptr {
	if state := memmap.Uint32(0x5D4594, QuestServerWasClosedOffset_75044C); state != 0 {
		return uintptr(state)
	}
	return uintptr(clearServerClosed_4169F0())
}

func RestoreQuestServerAccess_4D70B0() {
	restoreQuestServerAccess_4D70B0()
}
