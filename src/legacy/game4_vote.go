package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	KickVoteMinimumOffset_5BF25C      = 0x5BF25C - 0x587000 // GAME.EXE 005068E0 reads the arena kick setting.
	otherVoteThresholdOffset_5BF260   = 0x5BF260 - 0x587000 // 00506A8B reads this byte for other record kinds.
	voteRecordPoolCapacity_5066D0     = 64                  // 005066D0 allocates 64 records.
	maxVoteVoters                     = 32                  // One bit per player in the PE32 +0x08 mask.
	questVoteThreshold_506A85         = 6
	kickVoteMinimumOtherVoters_50707C = 2
	kickVoteDisconnectReason_506FB7   = 4
	kickVoteBanMinutes_506FDF         = 15
	voteRestrictedToTeam_5069F5       = 1
	questPlayerParticipating_4E3D25   = 1
)

type gameVote struct {
	voteType       uint32             // PE32 +0x00. 00506A60 stores the vote kind.
	voterCount     byte               // PE32 +0x04. 00506B7B increments the voter count.
	_              [3]byte            // PE32 +0x05.
	voterMask      uint32             // PE32 +0x08. 00506B78 stores the voter bits.
	voteThreshold  byte               // PE32 +0x0C. 00506A80 through 00506A90 choose the threshold.
	_              [3]byte            // PE32 +0x0D.
	eligibleTeam   *server.ObjectTeam // PE32 +0x10. 00506A6E stores the voter's team and 00506F9F replaces it with the target's team.
	restrictToTeam uint32             // PE32 +0x14. 0050701E checks for exactly one.
	createdFrame   uint32             // PE32 +0x18. 00506A6B stores the creation frame.
	targetUnit     *server.Object     // PE32 +0x1C. 005069E6 and 00506C64 assign the kick target.
	_              [3]uint32          // PE32 +0x20 through +0x2B, reserved between the target and list links.
	next           *gameVote          // PE32 +0x2C. 00506AE1 stores the next record.
	previous       *gameVote          // PE32 +0x30. 00506AEE sets the former head's previous link.
}

type gameVoteState struct {
	recordPool_75AE38         unsafe.Pointer // Original allocator pointer stored at 005066E1.
	diagnostic                uint32         // Native C bridge word cleared on initialization, reset, and shutdown.
	minQuestKickVotes_5BF268  uint32         // KickQuestPlayerMinVotes. 00506B80 checks it for nonzero.
	minQuestResetVotes_5BF264 uint32         // ResetQuestMinVotes. 00506B00 checks it for nonzero.
}

// activeVoteHead_75AE3C is the original list head written at 00506AF1.
var activeVoteHead_75AE3C *gameVote
var voteStorage, _ = alloc.New(gameVoteState{minQuestKickVotes_5BF268: 5, minQuestResetVotes_5BF264: 6})

var votePacketObserver func(int32, []byte) int32

func queueVotePacket_4E5390(recipient int32, packet []byte) int32 {
	if votePacketObserver != nil {
		return votePacketObserver(recipient, packet)
	}
	result := enqueueImportantPacket_4E5030(recipient, unsafe.Pointer(unsafe.SliceData(packet)), int32(len(packet)), nil, 1, server.ImportantPacketSequenced)
	runtime.KeepAlive(packet)
	return result
}

func newGame4SupportClass(name string, size uintptr, count int) unsafe.Pointer {
	if game4SupportClassService != nil {
		return game4SupportClassService(name, size, count)
	}
	return alloc.NewClass(name, size, count).UPtr()
}

func FreeVotePool_506720() { freeVotePool_506720() }

func QuestResetVoteMinimum_5BF264() int { return int(voteStorage.minQuestResetVotes_5BF264) }
func QuestKickVoteMinimum_5BF268() int  { return int(voteStorage.minQuestKickVotes_5BF268) }

func SetQuestResetVoteMinimum_5BF264(minimumVotes int) {
	voteStorage.minQuestResetVotes_5BF264 = uint32(minimumVotes)
}
func SetQuestKickVoteMinimum_5BF268(minimumVotes int) {
	voteStorage.minQuestKickVotes_5BF268 = uint32(minimumVotes)
}

func votePlayerForUnit(unit *server.Object) *server.Player {
	if unit == nil || !unit.Class().Has(object.ClassPlayer) || unit.UpdateData == nil {
		return nil
	}
	return (*server.PlayerUpdateData)(unit.UpdateData).Player
}
func voteUnitTeam(unit *server.Object) *server.ObjectTeam {
	return &unit.TeamVal
}
func equalVoteTargetNames(first, second *uint16) bool {
	for offset := uintptr(0); ; offset += 2 {
		left := *(*uint16)(unsafe.Add(unsafe.Pointer(first), offset))
		right := *(*uint16)(unsafe.Add(unsafe.Pointer(second), offset))
		if left != right {
			return false
		}
		if left == 0 {
			return true
		}
	}
}
func findPlayerByVoteTargetName(targetName *uint16) *server.Player {
	if targetName == nil {
		return nil
	}
	players := &GetServer().S().Players
	for candidate := players.First(); candidate != nil; candidate = players.Next(candidate) {
		if candidate.Active == 1 && equalVoteTargetNames(&candidate.NameFinal[0], targetName) {
			return candidate
		}
	}
	return nil
}
func findActiveVote(voteType uint32, targetUnit *server.Object) *gameVote {
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if uint32(vote.voteType) == voteType && (targetUnit == nil || vote.targetUnit == targetUnit) {
			return vote
		}
	}
	return nil
}

// 005068E0 returns the low byte of the existing mask for a repeated vote.
func addVoterToVote(vote *gameVote, voterBit uint32) byte {
	priorVoters := vote.voterMask
	if priorVoters&voterBit == 0 {
		vote.voterMask |= voterBit
		vote.voterCount++
		return vote.voterCount
	}
	return byte(priorVoters)
}
func removeVoterFromVote(vote *gameVote, voterBit uint32) {
	if vote == nil || vote.voterMask&voterBit == 0 {
		return
	}
	vote.voterMask &^= voterBit
	vote.voterCount--
	if vote.voterCount == 0 {
		removeVote_5067B0(vote)
	}
}

// InitVotePool_5066D0 initializes VoteClass at PE32 file offset 0x1066D0.
func InitVotePool_5066D0() int32 {
	allocator := newGame4SupportClass("VoteClass", unsafe.Sizeof(gameVote{}), voteRecordPoolCapacity_5066D0)
	voteStorage.recordPool_75AE38 = allocator
	if allocator == nil {
		return 0
	}
	activeVoteHead_75AE3C = nil
	voteStorage.diagnostic = 0
	return 1
}

func ResetVotes_506700() {
	if voteStorage.recordPool_75AE38 != nil {
		alloc.AsClass(voteStorage.recordPool_75AE38).FreeAllObjects()
	}
	activeVoteHead_75AE3C = nil
	voteStorage.diagnostic = 0
}

func freeVotePool_506720() int32 {
	if voteStorage.recordPool_75AE38 != nil {
		alloc.AsClass(voteStorage.recordPool_75AE38).Free()
	}
	voteStorage.recordPool_75AE38 = nil
	activeVoteHead_75AE3C = nil
	voteStorage.diagnostic = 0
	return 0
}

func removePlayerVotes_506740(voterUnit *server.Object) int32 {
	player := votePlayerForUnit(voterUnit)
	if player == nil || player.PlayerInd >= maxVoteVoters {
		return 0
	}
	voterBit := uint32(1) << player.PlayerInd
	for vote := activeVoteHead_75AE3C; vote != nil; {
		next := vote.next
		if vote.voterMask&voterBit != 0 {
			vote.voterMask &^= voterBit
			vote.voterCount--
		}
		if vote.voterCount == 0 {
			removeVote_5067B0(vote)
		}
		vote = next
	}
	return 0
}

func removeVote_5067B0(vote *gameVote) {
	if vote == nil {
		return
	}
	if vote.voteType == server.VoteTypeQuestReset {
		for playerIndex := uint32(0); playerIndex < maxVoteVoters; playerIndex++ {
			if vote.voterMask&(uint32(1)<<playerIndex) != 0 {
				sendQuestResetVoteCleared_506840(int32(playerIndex))
			}
		}
	}
	unlinkVote_506810(vote)
	if voteStorage.recordPool_75AE38 != nil {
		alloc.AsClass(voteStorage.recordPool_75AE38).FreeObjectFirst(unsafe.Pointer(vote))
	}
	if activeVoteHead_75AE3C == nil {
		sendVoteIndicator_507190(server.ImportantBroadcastRecipient, server.VoteIndicatorHidden)
	}
}

func unlinkVote_506810(vote *gameVote) *gameVote {
	if vote == nil {
		return nil
	}
	result := vote
	if vote.next != nil {
		vote.next.previous = vote.previous
	}
	if vote.previous != nil {
		result = vote.next
		vote.previous.next = vote.next
	} else {
		activeVoteHead_75AE3C = vote.next
	}
	return result
}

func sendQuestResetVoteCleared_506840(recipient int32) int32 {
	packet := [server.NetworkVoteControlPacketSize51BAD0]byte{byte(netmsg.MSG_VOTE), server.VotePacketClearQuestReset}
	return queueVotePacket_4E5390(recipient, packet[:])
}

func submitVote_506870(voteType int32, voterUnit *server.Object, targetName *uint16) byte {
	if voterUnit == nil || !voterUnit.Class().Has(object.ClassPlayer) {
		return 0
	}
	switch voteType {
	case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride:
		return submitArenaKickVote_5068E0(voteType, voterUnit, targetName)
	case server.VoteTypeQuestReset:
		if submitQuestResetVote_506B00(voteType, voterUnit) != nil {
			return 1
		}
	case server.VoteTypeQuestKick:
		if submitQuestKickVote_506B80(voteType, voterUnit, targetName) != nil {
			return 1
		}
	}
	return 0
}

func submitArenaKickVote_5068E0(voteType int32, voterUnit *server.Object, targetName *uint16) byte {
	minimumVotes := *memmap.PtrUint32(0x587000, KickVoteMinimumOffset_5BF25C)
	if minimumVotes == 0 || minimumVotes > maxVoteVoters || targetName == nil {
		return byte(minimumVotes)
	}
	voter := votePlayerForUnit(voterUnit)
	if voter == nil || voter.PlayerInd >= maxVoteVoters {
		return 0
	}
	targetPlayer := findPlayerByVoteTargetName(targetName)
	if targetPlayer == nil || targetPlayer.PlayerInd == server.HostPlayerIndex || targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == voterUnit {
		return 0
	}
	target := targetPlayer.PlayerUnit
	useTeams := noxflags.HasGamePlay(noxflags.GameplayUseTeams)
	if useTeams && !voteUnitTeam(voterUnit).SameAs(voteUnitTeam(target)) {
		return 0
	}
	vote := findActiveVote(uint32(voteType), target)
	if vote == nil {
		vote = createVote_506A20(voteType, voterUnit)
		if vote == nil {
			return 0
		}
		vote.targetUnit = target
		if useTeams {
			vote.restrictToTeam = voteRestrictedToTeam_5069F5
		} else {
			vote.restrictToTeam = 0
		}
	}
	return addVoterToVote(vote, uint32(1)<<voter.PlayerInd)
}

func allocateVoteRecord_5066D0() *gameVote {
	if voteStorage.recordPool_75AE38 == nil {
		return nil
	}
	return (*gameVote)(alloc.AsClass(voteStorage.recordPool_75AE38).NewObject())
}

func createVote_506A20(voteType int32, voterUnit *server.Object) *gameVote {
	if voterUnit == nil || !voterUnit.Class().Has(object.ClassPlayer) {
		return nil
	}
	wasEmpty := activeVoteHead_75AE3C == nil
	vote := allocateVoteRecord_5066D0()
	if vote == nil {
		return nil
	}
	vote.voteType = uint32(voteType)
	vote.createdFrame = gameFrame()
	vote.eligibleTeam = voteUnitTeam(voterUnit)
	switch voteType {
	case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride:
		vote.voteThreshold = *memmap.PtrUint8(0x587000, KickVoteMinimumOffset_5BF25C)
	case server.VoteTypeQuestReset, server.VoteTypeQuestKick:
		vote.voteThreshold = questVoteThreshold_506A85
	default:
		vote.voteThreshold = *memmap.PtrUint8(0x587000, otherVoteThresholdOffset_5BF260)
	}
	linkVote_506AD0(vote)
	if wasEmpty {
		sendVoteIndicator_507190(server.ImportantBroadcastRecipient, server.VoteIndicatorShown)
	}
	return vote
}

func linkVote_506AD0(vote *gameVote) *gameVote {
	if vote == nil {
		return nil
	}
	vote.previous, vote.next = nil, activeVoteHead_75AE3C
	if activeVoteHead_75AE3C != nil {
		activeVoteHead_75AE3C.previous = vote
	}
	activeVoteHead_75AE3C = vote
	return vote
}

func submitQuestResetVote_506B00(voteType int32, voterUnit *server.Object) *gameVote {
	if voteStorage.minQuestResetVotes_5BF264 == 0 {
		return nil
	}
	voter := votePlayerForUnit(voterUnit)
	if voter == nil || voter.PlayerInd >= maxVoteVoters || voter.QuestParticipation == 0 {
		return nil
	}
	vote := findActiveVote(uint32(voteType), nil)
	if vote == nil {
		vote = createVote_506A20(voteType, voterUnit)
		if vote == nil {
			return nil
		}
		vote.restrictToTeam = 0
	}
	addVoterToVote(vote, uint32(1)<<voter.PlayerInd)
	return vote
}

func submitQuestKickVote_506B80(voteType int32, voterUnit *server.Object, targetName *uint16) *gameVote {
	if voteStorage.minQuestKickVotes_5BF268 == 0 || targetName == nil {
		return nil
	}
	voter := votePlayerForUnit(voterUnit)
	if voter == nil || voter.PlayerInd >= maxVoteVoters || voter.QuestParticipation == 0 {
		return nil
	}
	targetPlayer := findPlayerByVoteTargetName(targetName)
	if targetPlayer == nil || targetPlayer.PlayerInd == server.HostPlayerIndex || targetPlayer.QuestParticipation == 0 ||
		targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == voterUnit {
		return nil
	}
	target := targetPlayer.PlayerUnit
	vote := findActiveVote(uint32(voteType), target)
	if vote == nil {
		vote = createVote_506A20(voteType, voterUnit)
		if vote == nil {
			return nil
		}
		vote.targetUnit = target
	}
	addVoterToVote(vote, uint32(1)<<voter.PlayerInd)
	return vote
}

func withdrawVote_506C90(voteType int32, voterUnit *server.Object, targetName *uint16) {
	if voterUnit == nil || !voterUnit.Class().Has(object.ClassPlayer) {
		return
	}
	switch voteType {
	case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride:
		withdrawArenaKickVote_506D00(voterUnit, targetName)
	case server.VoteTypeQuestReset:
		withdrawQuestResetVote_506DE0(voterUnit)
	case server.VoteTypeQuestKick:
		withdrawQuestKickVote_506E50(voterUnit, targetName)
	}
}

func withdrawArenaKickVote_506D00(voterUnit *server.Object, targetName *uint16) {
	voter, target := votePlayerForUnit(voterUnit), findPlayerByVoteTargetName(targetName)
	if voter == nil || voter.PlayerInd >= maxVoteVoters || target == nil || target.PlayerInd == server.HostPlayerIndex || target.PlayerUnit == nil {
		return
	}
	voterBit := uint32(1) << voter.PlayerInd
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		// The test at 00506D99 matches type zero even when 00506C90 dispatched from type one.
		if vote.voteType == server.VoteTypeArenaKick && vote.targetUnit == target.PlayerUnit && vote.voterMask&voterBit != 0 {
			removeVoterFromVote(vote, voterBit)
			return
		}
	}
}

func withdrawQuestResetVote_506DE0(voterUnit *server.Object) {
	voter := votePlayerForUnit(voterUnit)
	if voter == nil || voter.PlayerInd >= maxVoteVoters {
		return
	}
	voterBit := uint32(1) << voter.PlayerInd
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if vote.voteType == server.VoteTypeQuestReset {
			removeVoterFromVote(vote, voterBit)
			return
		}
	}
}

func withdrawQuestKickVote_506E50(voterUnit *server.Object, targetName *uint16) {
	voter, target := votePlayerForUnit(voterUnit), findPlayerByVoteTargetName(targetName)
	if voter == nil || voter.PlayerInd >= maxVoteVoters || target == nil || target.PlayerInd == server.HostPlayerIndex || target.PlayerUnit == nil {
		return
	}
	voterBit := uint32(1) << voter.PlayerInd
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if vote.voteType == server.VoteTypeQuestKick && vote.targetUnit == target.PlayerUnit && vote.voterMask&voterBit != 0 {
			removeVoterFromVote(vote, voterBit)
			return
		}
	}
}

func UpdateVotes_506F30() {
	for vote := activeVoteHead_75AE3C; vote != nil; {
		next := vote.next
		switch vote.voteType {
		case server.VoteTypeArenaKick, server.VoteTypeArenaKickOverride:
			updateArenaKickVote_506F80(vote)
		case server.VoteTypeQuestReset:
			updateQuestResetVote_507090(vote)
		case server.VoteTypeQuestKick:
			updateQuestKickVote_507100(vote)
		}
		vote = next
	}
}

func updateArenaKickVote_506F80(vote *gameVote) {
	if vote == nil || vote.targetUnit == nil || vote.targetUnit.Flags().Has(object.FlagDestroyed) {
		removeVote_5067B0(vote)
		return
	}
	vote.eligibleTeam = voteUnitTeam(vote.targetUnit)
	if arenaKickVotePassed_507000(vote) != 1 {
		return
	}
	if target := votePlayerForUnit(vote.targetUnit); target != nil {
		Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(target.PlayerInd), kickVoteDisconnectReason_506FB7)
		addServerBan_416770(kickVoteBanMinutes_506FDF, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	}
	removeVote_5067B0(vote)
}

func arenaKickVotePassed_507000(vote *gameVote) int32 {
	if vote == nil {
		return 0
	}
	if vote.voterCount >= vote.voteThreshold {
		return 1
	}
	var eligiblePlayers uint32
	for unit := GetServer().S().Players.FirstUnit(); unit != nil; unit = GetServer().S().NextPlayerUnit4DA7F0(unit) {
		if vote.restrictToTeam != voteRestrictedToTeam_5069F5 || vote.eligibleTeam.SameAs(voteUnitTeam(unit)) {
			eligiblePlayers++
		}
	}
	if uint32(vote.voterCount) >= eligiblePlayers-1 && vote.voterCount >= kickVoteMinimumOtherVoters_50707C {
		return 1
	}
	return 0
}
func countQuestVoters_4E3CE0() uint32 {
	var count uint32
	for unit := GetServer().S().Players.FirstUnit(); unit != nil; unit = GetServer().S().NextPlayerUnit4DA7F0(unit) {
		player := votePlayerForUnit(unit)
		if player == nil {
			continue
		}
		if (!noxflags.HasGame(noxflags.GameHost) || !noxflags.HasEngine(noxflags.EngineNoRendering) || player.PlayerInd != server.HostPlayerIndex) &&
			player.QuestParticipation == questPlayerParticipating_4E3D25 {
			count++
		}
	}
	return count
}

func updateQuestResetVote_507090(vote *gameVote) {
	if vote == nil || uint32(vote.voterCount) < countQuestVoters_4E3CE0() {
		return
	}
	for unit := GetServer().S().Players.FirstUnit(); unit != nil; unit = GetServer().S().NextPlayerUnit4DA7F0(unit) {
		player := votePlayerForUnit(unit)
		if player != nil && player.QuestParticipation == questPlayerParticipating_4E3D25 {
			playerRespawnCall4F7EF0(player.PlayerUnit)
		}
	}
	setQuestStageNative4E3CD0(0)
	GetServer().SwitchMap(alloc.GoString((*byte)(questMapFileCall4D0F60())))
	removeVote_5067B0(vote)
}

func updateQuestKickVote_507100(vote *gameVote) {
	if vote == nil || vote.targetUnit == nil || vote.targetUnit.Flags().Has(object.FlagDestroyed) {
		removeVote_5067B0(vote)
		return
	}
	target := votePlayerForUnit(vote.targetUnit)
	if target == nil || target.QuestParticipation == 0 {
		removeVote_5067B0(vote)
		return
	}
	if vote.voterCount < vote.voteThreshold {
		eligiblePlayers := countQuestVoters_4E3CE0()
		if eligiblePlayers <= 1 {
			removeVote_5067B0(vote)
			return
		}
		if !(uint32(vote.voterCount) >= eligiblePlayers-1 && vote.voterCount >= kickVoteMinimumOtherVoters_50707C) {
			return
		}
	}
	SaveAndDisconnectQuestPlayer_4DCFB0(vote.targetUnit)
	addServerBan_416770(kickVoteBanMinutes_506FDF, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	removeVote_5067B0(vote)
}

func sendVoteIndicator_507190(recipient int32, visibility byte) int32 {
	packet := server.EncodeVoteIndicatorPacket_507190(visibility)
	return queueVotePacket_4E5390(recipient, packet[:])
}

func hasActiveVote_5071C0() int32 {
	if activeVoteHead_75AE3C != nil {
		return 1
	}
	return 0
}

// VoteStart506870 starts or joins a vote. The optional target name is NUL-terminated.
func VoteStart506870(voteType int, voterUnit *server.Object, targetName []uint16) bool {
	return submitVote_506870(int32(voteType), voterUnit, voteNamePointer(targetName)) != 0
}

func VoteCancel506C90(voteType int, voterUnit *server.Object, targetName []uint16) {
	withdrawVote_506C90(int32(voteType), voterUnit, voteNamePointer(targetName))
}

func RemovePlayerVotes_506740(player *server.Object) { removePlayerVotes_506740(player) }

func HasActiveVote_5071C0() bool { return hasActiveVote_5071C0() != 0 }

func voteNamePointer(name []uint16) *uint16 {
	if len(name) == 0 {
		return nil
	}
	return &name[0]
}
