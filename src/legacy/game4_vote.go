package legacy

import (
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00506A7A reads the minimum number of kick votes from 005BF25C.
const KickVoteMinimumOffset_5BF25C = 0x5BF25C - 0x587000

type gameVote struct {
	voteType                     uint32 // PE32 offset 0. Vote type stored by 00506A20.
	voterCount                   byte   // PE32 offset 4. Count incremented at 00506B7B.
	_                            [3]byte
	voterMask                    uint32 // PE32 offset 8. Bit per player index stored at 00506B78.
	voteThreshold                byte   // PE32 offset 12. Threshold selected at 00506A80 through 00506A90.
	_                            [3]byte
	eligibleTeam                 *server.ObjectTeam // PE32 offset 16. Team used for eligibility in 0050702E.
	restrictToTeam, createdFrame uint32             // PE32 offsets 20 and 24. Team restriction and creation frame.
	targetUnit                   *server.Object     // PE32 offset 28. Unit targeted by the kick vote.
	_                            [3]uint32
	next, previous               *gameVote // PE32 offsets 44 and 48. Vote list links set at 00506AE1 and 00506AEE.
}

type gameVoteState struct {
	recordPool_75AE38                                               unsafe.Pointer // Original allocator pointer stored at 005066E1.
	diagnostic, minQuestKickVotes_5BF268, minQuestResetVotes_5BF264 uint32         // The quest settings are read at 00506B80 and 00506B00.
}

// activeVoteHead_75AE3C is the original list head written at 00506AF1.
var activeVoteHead_75AE3C *gameVote
var voteStorage, _ = alloc.New(gameVoteState{minQuestKickVotes_5BF268: 5, minQuestResetVotes_5BF264: 6})

var game4VotePacketObserver func(int32, []byte) int32

func game4VoteSend(recipient int32, packet []byte) int32 {
	if game4VotePacketObserver != nil {
		return game4VotePacketObserver(recipient, packet)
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

func FreeVotePool_506720() { freeVotePool506720() }

func QuestResetVoteMinimum_5BF264() int     { return int(voteStorage.minQuestResetVotes_5BF264) }
func QuestKickVoteMinimum_5BF268() int      { return int(voteStorage.minQuestKickVotes_5BF268) }
func SetQuestResetVoteMinimum_5BF264(v int) { voteStorage.minQuestResetVotes_5BF264 = uint32(v) }
func SetQuestKickVoteMinimum_5BF268(v int)  { voteStorage.minQuestKickVotes_5BF268 = uint32(v) }

func game4VotePlayer(unit *server.Object) *server.Player {
	if unit == nil || unit.ObjClass&4 == 0 || unit.UpdateData == nil {
		return nil
	}
	return (*server.PlayerUpdateData)(unit.UpdateData).Player
}
func game4VoteTeam(unit *server.Object) *server.ObjectTeam {
	return &unit.TeamVal
}
func game4VoteNamesEqual(a, b *uint16) bool {
	for offset := uintptr(0); ; offset += 2 {
		x := *(*uint16)(unsafe.Add(unsafe.Pointer(a), offset))
		y := *(*uint16)(unsafe.Add(unsafe.Pointer(b), offset))
		if x != y {
			return false
		}
		if x == 0 {
			return true
		}
	}
}
func game4VoteFindPlayer(name *uint16) *server.Player {
	if name == nil {
		return nil
	}
	players := &GetServer().S().Players
	for p := players.First(); p != nil; p = players.Next(p) {
		if p.Active == 1 && game4VoteNamesEqual(&p.NameFinal[0], name) {
			return p
		}
	}
	return nil
}
func game4VoteFind(voteType uint32, targetUnit *server.Object) *gameVote {
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if uint32(vote.voteType) == voteType && (targetUnit == nil || vote.targetUnit == targetUnit) {
			return vote
		}
	}
	return nil
}
func game4VoteAddVoter(vote *gameVote, mask uint32) byte {
	result := uint32(vote.voterMask)
	if result&mask == 0 {
		vote.voterMask |= uint32(mask)
		vote.voterCount++
		result = uint32(vote.voterCount)
	}
	return byte(result)
}
func game4VoteRemoveVoter(vote *gameVote, mask uint32) {
	if vote == nil || uint32(vote.voterMask)&mask == 0 {
		return
	}
	vote.voterMask &^= uint32(mask)
	vote.voterCount--
	if vote.voterCount == 0 {
		removeVote5067B0(vote)
	}
}

func InitVotePool_5066D0() int32 {
	allocator := newGame4SupportClass("VoteClass", unsafe.Sizeof(gameVote{}), 64)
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

func freeVotePool506720() int32 {
	if voteStorage.recordPool_75AE38 != nil {
		alloc.AsClass(voteStorage.recordPool_75AE38).Free()
	}
	voteStorage.recordPool_75AE38 = nil
	activeVoteHead_75AE3C = nil
	voteStorage.diagnostic = 0
	return 0
}

func removePlayerVotes506740(voterUnit *server.Object) int32 {
	player := game4VotePlayer(voterUnit)
	if player == nil || player.PlayerInd >= 32 {
		return 0
	}
	mask := uint32(1) << uint32(player.PlayerInd)
	for vote := activeVoteHead_75AE3C; vote != nil; {
		next := vote.next
		if uint32(vote.voterMask)&mask != 0 {
			vote.voterMask &^= uint32(mask)
			vote.voterCount--
		}
		if vote.voterCount == 0 {
			removeVote5067B0(vote)
		}
		vote = next
	}
	return 0
}

func removeVote5067B0(vote *gameVote) {
	if vote == nil {
		return
	}
	if vote.voteType == 2 {
		for index := uint32(0); index < 32; index++ {
			if uint32(vote.voterMask)&(uint32(1)<<index) != 0 {
				sendVoteCleared506840(int32(index))
			}
		}
	}
	unlinkVote506810(vote)
	if voteStorage.recordPool_75AE38 != nil {
		alloc.AsClass(voteStorage.recordPool_75AE38).FreeObjectFirst(unsafe.Pointer(vote))
	}
	if activeVoteHead_75AE3C == nil {
		sendVoteActive507190(255, 0)
	}
}

func unlinkVote506810(vote *gameVote) *gameVote {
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

func sendVoteCleared506840(recipient int32) int32 {
	return int32(game4VoteSend(int32(recipient), []byte{0xee, 7}))
}

func submitVote506870(voteType int32, voterUnit *server.Object, targetName *uint16) byte {
	if voterUnit == nil || voterUnit.ObjClass&4 == 0 {
		return 0
	}
	switch voteType {
	case 0, 1:
		return submitArenaKickVote5068E0(voteType, voterUnit, targetName)
	case 2:
		if submitQuestResetVote506B00(voteType, voterUnit) != nil {
			return 1
		}
	case 3:
		if submitQuestKickVote506B80(voteType, voterUnit, targetName) != nil {
			return 1
		}
	}
	return 0
}

func submitArenaKickVote5068E0(voteType int32, voterUnit *server.Object, targetName *uint16) byte {
	minimum := *memmap.PtrUint32(0x587000, KickVoteMinimumOffset_5BF25C)
	if minimum == 0 || minimum > 32 || targetName == nil {
		return byte(minimum)
	}
	voter := game4VotePlayer(voterUnit)
	if voter == nil || voter.PlayerInd >= 32 {
		return 0
	}
	targetPlayer := game4VoteFindPlayer(targetName)
	if targetPlayer == nil || targetPlayer.PlayerInd == 31 || targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == voterUnit {
		return 0
	}
	target := targetPlayer.PlayerUnit
	teamMode := noxflags.HasGamePlay(noxflags.GameplayUseTeams)
	if teamMode && !game4VoteTeam(voterUnit).SameAs(game4VoteTeam(target)) {
		return 0
	}
	vote := game4VoteFind(uint32(voteType), target)
	if vote == nil {
		vote = createVote506A20(voteType, voterUnit)
		if vote == nil {
			return 0
		}
		vote.targetUnit = target
		if teamMode {
			vote.restrictToTeam = 1
		} else {
			vote.restrictToTeam = 0
		}
	}
	return game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
}

func allocateVoteRecord5066D0() *gameVote {
	if voteStorage.recordPool_75AE38 == nil {
		return nil
	}
	return (*gameVote)(alloc.AsClass(voteStorage.recordPool_75AE38).NewObject())
}

func createVote506A20(voteType int32, voterUnit *server.Object) *gameVote {
	if voterUnit == nil || voterUnit.ObjClass&4 == 0 {
		return nil
	}
	wasEmpty := activeVoteHead_75AE3C == nil
	vote := allocateVoteRecord5066D0()
	if vote == nil {
		return nil
	}
	vote.voteType = uint32(voteType)
	vote.createdFrame = gameFrame()
	vote.eligibleTeam = game4VoteTeam(voterUnit)
	switch voteType {
	case 0, 1:
		vote.voteThreshold = byte(*memmap.PtrUint8(0x587000, KickVoteMinimumOffset_5BF25C))
	case 2, 3:
		vote.voteThreshold = 6
	default:
		vote.voteThreshold = byte(*memmap.PtrUint8(0x587000, 229984))
	}
	linkVote506AD0(vote)
	if wasEmpty {
		sendVoteActive507190(255, 1)
	}
	return vote
}

func linkVote506AD0(vote *gameVote) *gameVote {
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

func submitQuestResetVote506B00(voteType int32, voterUnit *server.Object) *gameVote {
	if voteStorage.minQuestResetVotes_5BF264 == 0 {
		return nil
	}
	voter := game4VotePlayer(voterUnit)
	if voter == nil || voter.PlayerInd >= 32 || voter.QuestParticipation == 0 {
		return nil
	}
	vote := game4VoteFind(uint32(voteType), nil)
	if vote == nil {
		vote = createVote506A20(voteType, voterUnit)
		if vote == nil {
			return nil
		}
		vote.restrictToTeam = 0
	}
	game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
	return vote
}

func submitQuestKickVote506B80(voteType int32, voterUnit *server.Object, targetName *uint16) *gameVote {
	if voteStorage.minQuestKickVotes_5BF268 == 0 || targetName == nil {
		return nil
	}
	voter := game4VotePlayer(voterUnit)
	if voter == nil || voter.PlayerInd >= 32 || voter.QuestParticipation == 0 {
		return nil
	}
	targetPlayer := game4VoteFindPlayer(targetName)
	if targetPlayer == nil || targetPlayer.PlayerInd == 31 || targetPlayer.QuestParticipation == 0 || targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == voterUnit {
		return nil
	}
	target := targetPlayer.PlayerUnit
	vote := game4VoteFind(uint32(voteType), target)
	if vote == nil {
		vote = createVote506A20(voteType, voterUnit)
		if vote == nil {
			return nil
		}
		vote.targetUnit = target
	}
	game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
	return vote
}

func withdrawVote506C90(voteType int32, voterUnit *server.Object, targetName *uint16) {
	if voterUnit == nil || voterUnit.ObjClass&4 == 0 {
		return
	}
	switch voteType {
	case 0, 1:
		withdrawArenaKickVote506D00(voterUnit, targetName)
	case 2:
		withdrawQuestResetVote506DE0(voterUnit)
	case 3:
		withdrawQuestKickVote506E50(voterUnit, targetName)
	}
}

func withdrawArenaKickVote506D00(voterUnit *server.Object, targetName *uint16) {
	voter, target := game4VotePlayer(voterUnit), game4VoteFindPlayer(targetName)
	if voter == nil || voter.PlayerInd >= 32 || target == nil || target.PlayerInd == 31 || target.PlayerUnit == nil {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if vote.voteType == 0 && vote.targetUnit == target.PlayerUnit && uint32(vote.voterMask)&mask != 0 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func withdrawQuestResetVote506DE0(voterUnit *server.Object) {
	voter := game4VotePlayer(voterUnit)
	if voter == nil || voter.PlayerInd >= 32 {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if vote.voteType == 2 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func withdrawQuestKickVote506E50(voterUnit *server.Object, targetName *uint16) {
	voter, target := game4VotePlayer(voterUnit), game4VoteFindPlayer(targetName)
	if voter == nil || voter.PlayerInd >= 32 || target == nil || target.PlayerInd == 31 || target.PlayerUnit == nil {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := activeVoteHead_75AE3C; vote != nil; vote = vote.next {
		if vote.voteType == 3 && vote.targetUnit == target.PlayerUnit && uint32(vote.voterMask)&mask != 0 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func UpdateVotes_506F30() {
	for vote := activeVoteHead_75AE3C; vote != nil; {
		next := vote.next
		switch vote.voteType {
		case 0, 1:
			updateArenaKickVote506F80(vote)
		case 2:
			updateQuestResetVote507090(vote)
		case 3:
			updateQuestKickVote507100(vote)
		}
		vote = next
	}
}

func updateArenaKickVote506F80(vote *gameVote) {
	if vote == nil || vote.targetUnit == nil || vote.targetUnit.ObjFlags&0x20 != 0 {
		removeVote5067B0(vote)
		return
	}
	vote.eligibleTeam = game4VoteTeam(vote.targetUnit)
	if arenaKickVotePassed507000(vote) != 1 {
		return
	}
	if target := game4VotePlayer(vote.targetUnit); target != nil {
		Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(target.PlayerInd), 4)
		addServerBan_416770(15, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	}
	removeVote5067B0(vote)
}

func arenaKickVotePassed507000(vote *gameVote) int32 {
	if vote == nil {
		return 0
	}
	if vote.voterCount >= vote.voteThreshold {
		return 1
	}
	var players uint32
	for p := GetServer().S().Players.FirstUnit(); p != nil; p = GetServer().S().NextPlayerUnit4DA7F0(p) {
		if vote.restrictToTeam != 1 || vote.eligibleTeam.SameAs(game4VoteTeam(p)) {
			players++
		}
	}
	if uint32(vote.voterCount) >= players-1 && vote.voterCount >= 2 {
		return 1
	}
	return 0
}
func game4VoteQuestPlayerCount() uint32 {
	var count uint32
	for unit := GetServer().S().Players.FirstUnit(); unit != nil; unit = GetServer().S().NextPlayerUnit4DA7F0(unit) {
		p := game4VotePlayer(unit)
		if p == nil {
			continue
		}
		if (!noxflags.HasGame(noxflags.GameHost) || !noxflags.HasEngine(noxflags.EngineNoRendering) || p.PlayerInd != 31) && p.QuestParticipation == 1 {
			count++
		}
	}
	return count
}

func updateQuestResetVote507090(vote *gameVote) {
	if vote == nil || uint32(vote.voterCount) < game4VoteQuestPlayerCount() {
		return
	}
	for unit := GetServer().S().Players.FirstUnit(); unit != nil; unit = GetServer().S().NextPlayerUnit4DA7F0(unit) {
		p := game4VotePlayer(unit)
		if p != nil && p.QuestParticipation == 1 {
			playerRespawnCall4F7EF0(p.PlayerUnit)
		}
	}
	setQuestStageNative4E3CD0(0)
	GetServer().SwitchMap(alloc.GoString((*byte)(questMapFileCall4D0F60())))
	removeVote5067B0(vote)
}

func updateQuestKickVote507100(vote *gameVote) {
	if vote == nil || vote.targetUnit == nil || vote.targetUnit.ObjFlags&0x20 != 0 {
		removeVote5067B0(vote)
		return
	}
	target := game4VotePlayer(vote.targetUnit)
	if target == nil || target.QuestParticipation == 0 {
		removeVote5067B0(vote)
		return
	}
	if vote.voterCount < vote.voteThreshold {
		count := game4VoteQuestPlayerCount()
		if count <= 1 {
			removeVote5067B0(vote)
			return
		}
		if !(uint32(vote.voterCount) >= count-1 && vote.voterCount >= 2) {
			return
		}
	}
	SaveAndDisconnectQuestPlayer_4DCFB0(vote.targetUnit)
	addServerBan_416770(15, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	removeVote5067B0(vote)
}

func sendVoteActive507190(recipient int32, active byte) int32 {
	return int32(game4VoteSend(int32(recipient), []byte{0xee, 6, byte(active)}))
}

func hasActiveVote5071C0() int32 {
	if activeVoteHead_75AE3C != nil {
		return 1
	}
	return 0
}

// VoteStart506870 starts or joins a vote. The optional target name is NUL-terminated.
func VoteStart506870(voteType int, voterUnit *server.Object, targetName []uint16) bool {
	return submitVote506870(int32(voteType), voterUnit, voteNamePointer(targetName)) != 0
}

func VoteCancel506C90(voteType int, voterUnit *server.Object, targetName []uint16) {
	withdrawVote506C90(int32(voteType), voterUnit, voteNamePointer(targetName))
}

func RemovePlayerVotes_506740(player *server.Object) { removePlayerVotes506740(player) }

func HasActiveVote_5071C0() bool { return hasActiveVote5071C0() != 0 }

func voteNamePointer(name []uint16) *uint16 {
	if len(name) == 0 {
		return nil
	}
	return &name[0]
}
