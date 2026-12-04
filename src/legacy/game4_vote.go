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

type gameVote struct {
	kind            uint32
	count           byte
	_               [3]byte
	voters          uint32
	threshold       byte
	_               [3]byte
	team            *server.ObjectTeam
	teamMode, frame uint32
	target          *server.Object
	_               [3]uint32
	next, previous  *gameVote
}

type gameVoteState struct {
	allocator                             unsafe.Pointer
	diagnostic, minimumKick, minimumReset uint32
}

var game4VoteHead *gameVote
var voteStorage, _ = alloc.New(gameVoteState{minimumKick: 5, minimumReset: 6})

var game4VotePacketObserver func(int32, []byte) int32

func game4VoteSend(recipient int32, packet []byte) int32 {
	if game4VotePacketObserver != nil {
		return game4VotePacketObserver(recipient, packet)
	}
	result := sendImportantPacketNative(recipient, unsafe.Pointer(unsafe.SliceData(packet)), int32(len(packet)), nil, 1, 1)
	runtime.KeepAlive(packet)
	return result
}

func newGame4SupportClass(name string, size uintptr, count int) unsafe.Pointer {
	if game4SupportClassService != nil {
		return game4SupportClassService(name, size, count)
	}
	return alloc.NewClass(name, size, count).UPtr()
}

func Sub_506720() { freeVotePool506720() }

func Get_nox_server_resetQuestMinVotes_229988() int       { return int(voteStorage.minimumReset) }
func Get_nox_server_kickQuestPlayerMinVotes_229992() int  { return int(voteStorage.minimumKick) }
func Set_nox_server_resetQuestMinVotes_229988(v int)      { voteStorage.minimumReset = uint32(v) }
func Set_nox_server_kickQuestPlayerMinVotes_229992(v int) { voteStorage.minimumKick = uint32(v) }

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
func game4VoteFind(kind uint32, target *server.Object) *gameVote {
	for vote := game4VoteHead; vote != nil; vote = vote.next {
		if uint32(vote.kind) == kind && (target == nil || vote.target == target) {
			return vote
		}
	}
	return nil
}
func game4VoteAddVoter(vote *gameVote, mask uint32) byte {
	result := uint32(vote.voters)
	if result&mask == 0 {
		vote.voters |= uint32(mask)
		vote.count++
		result = uint32(vote.count)
	}
	return byte(result)
}
func game4VoteRemoveVoter(vote *gameVote, mask uint32) {
	if vote == nil || uint32(vote.voters)&mask == 0 {
		return
	}
	vote.voters &^= uint32(mask)
	vote.count--
	if vote.count == 0 {
		removeVote5067B0(vote)
	}
}

func Nox_xxx_allocVoteArray_5066D0() int32 {
	allocator := newGame4SupportClass("VoteClass", unsafe.Sizeof(gameVote{}), 64)
	voteStorage.allocator = allocator
	if allocator == nil {
		return 0
	}
	game4VoteHead = nil
	voteStorage.diagnostic = 0
	return 1
}

func Sub_506700() {
	if voteStorage.allocator != nil {
		alloc.AsClass(voteStorage.allocator).FreeAllObjects()
	}
	game4VoteHead = nil
	voteStorage.diagnostic = 0
}

func freeVotePool506720() int32 {
	if voteStorage.allocator != nil {
		alloc.AsClass(voteStorage.allocator).Free()
	}
	voteStorage.allocator = nil
	game4VoteHead = nil
	voteStorage.diagnostic = 0
	return 0
}

func removePlayerVotes506740(unit *server.Object) int32 {
	p := game4VotePlayer(unit)
	if p == nil || p.PlayerInd >= 32 {
		return 0
	}
	mask := uint32(1) << uint32(p.PlayerInd)
	for vote := game4VoteHead; vote != nil; {
		next := vote.next
		if uint32(vote.voters)&mask != 0 {
			vote.voters &^= uint32(mask)
			vote.count--
		}
		if vote.count == 0 {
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
	if vote.kind == 2 {
		for index := uint32(0); index < 32; index++ {
			if uint32(vote.voters)&(uint32(1)<<index) != 0 {
				sendVoteCleared506840(int32(index))
			}
		}
	}
	unlinkVote506810(vote)
	if voteStorage.allocator != nil {
		alloc.AsClass(voteStorage.allocator).FreeObjectFirst(unsafe.Pointer(vote))
	}
	if game4VoteHead == nil {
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
		game4VoteHead = vote.next
	}
	return result
}

func sendVoteCleared506840(index int32) int32 {
	return int32(game4VoteSend(int32(index), []byte{0xee, 7}))
}

func submitVote506870(kind int32, unit *server.Object, name *uint16) byte {
	if unit == nil || unit.ObjClass&4 == 0 {
		return 0
	}
	switch kind {
	case 0, 1:
		return submitArenaKickVote5068E0(kind, unit, name)
	case 2:
		if submitQuestResetVote506B00(kind, unit) != nil {
			return 1
		}
	case 3:
		if submitQuestKickVote506B80(kind, unit, name) != nil {
			return 1
		}
	}
	return 0
}

func submitArenaKickVote5068E0(kind int32, unit *server.Object, name *uint16) byte {
	minimum := *memmap.PtrUint32(0x587000, 229980)
	if minimum == 0 || minimum > 32 || name == nil {
		return byte(minimum)
	}
	voter := game4VotePlayer(unit)
	if voter == nil || voter.PlayerInd >= 32 {
		return 0
	}
	targetPlayer := game4VoteFindPlayer(name)
	if targetPlayer == nil || targetPlayer.PlayerInd == 31 || targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == unit {
		return 0
	}
	target := targetPlayer.PlayerUnit
	teamMode := noxflags.HasGamePlay(noxflags.GameplayFlag4)
	if teamMode && !game4VoteTeam(unit).SameAs(game4VoteTeam(target)) {
		return 0
	}
	vote := game4VoteFind(uint32(kind), target)
	if vote == nil {
		vote = createVote506A20(kind, unit)
		if vote == nil {
			return 0
		}
		vote.target = target
		if teamMode {
			vote.teamMode = 1
		} else {
			vote.teamMode = 0
		}
	}
	return game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
}

func allocateVoteRecord5066D0() *gameVote {
	if voteStorage.allocator == nil {
		return nil
	}
	return (*gameVote)(alloc.AsClass(voteStorage.allocator).NewObject())
}

func createVote506A20(kind int32, unit *server.Object) *gameVote {
	if unit == nil || unit.ObjClass&4 == 0 {
		return nil
	}
	wasEmpty := game4VoteHead == nil
	vote := allocateVoteRecord5066D0()
	if vote == nil {
		return nil
	}
	vote.kind = uint32(kind)
	vote.frame = gameFrame()
	vote.team = game4VoteTeam(unit)
	switch kind {
	case 0, 1:
		vote.threshold = byte(*memmap.PtrUint8(0x587000, 229980))
	case 2, 3:
		vote.threshold = 6
	default:
		vote.threshold = byte(*memmap.PtrUint8(0x587000, 229984))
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
	vote.previous, vote.next = nil, game4VoteHead
	if game4VoteHead != nil {
		game4VoteHead.previous = vote
	}
	game4VoteHead = vote
	return vote
}

func submitQuestResetVote506B00(kind int32, unit *server.Object) *gameVote {
	if voteStorage.minimumReset == 0 {
		return nil
	}
	voter := game4VotePlayer(unit)
	if voter == nil || voter.PlayerInd >= 32 || voter.QuestParticipation == 0 {
		return nil
	}
	vote := game4VoteFind(uint32(kind), nil)
	if vote == nil {
		vote = createVote506A20(kind, unit)
		if vote == nil {
			return nil
		}
		vote.teamMode = 0
	}
	game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
	return vote
}

func submitQuestKickVote506B80(kind int32, unit *server.Object, name *uint16) *gameVote {
	if voteStorage.minimumKick == 0 || name == nil {
		return nil
	}
	voter := game4VotePlayer(unit)
	if voter == nil || voter.PlayerInd >= 32 || voter.QuestParticipation == 0 {
		return nil
	}
	targetPlayer := game4VoteFindPlayer(name)
	if targetPlayer == nil || targetPlayer.PlayerInd == 31 || targetPlayer.QuestParticipation == 0 || targetPlayer.PlayerUnit == nil || targetPlayer.PlayerUnit == unit {
		return nil
	}
	target := targetPlayer.PlayerUnit
	vote := game4VoteFind(uint32(kind), target)
	if vote == nil {
		vote = createVote506A20(kind, unit)
		if vote == nil {
			return nil
		}
		vote.target = target
	}
	game4VoteAddVoter(vote, uint32(1)<<uint32(voter.PlayerInd))
	return vote
}

func withdrawVote506C90(kind int32, unit *server.Object, name *uint16) {
	if unit == nil || unit.ObjClass&4 == 0 {
		return
	}
	switch kind {
	case 0, 1:
		withdrawArenaKickVote506D00(unit, name)
	case 2:
		withdrawQuestResetVote506DE0(unit)
	case 3:
		withdrawQuestKickVote506E50(unit, name)
	}
}

func withdrawArenaKickVote506D00(unit *server.Object, name *uint16) {
	voter, target := game4VotePlayer(unit), game4VoteFindPlayer(name)
	if voter == nil || voter.PlayerInd >= 32 || target == nil || target.PlayerInd == 31 || target.PlayerUnit == nil {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := game4VoteHead; vote != nil; vote = vote.next {
		if vote.kind == 0 && vote.target == target.PlayerUnit && uint32(vote.voters)&mask != 0 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func withdrawQuestResetVote506DE0(unit *server.Object) {
	voter := game4VotePlayer(unit)
	if voter == nil || voter.PlayerInd >= 32 {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := game4VoteHead; vote != nil; vote = vote.next {
		if vote.kind == 2 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func withdrawQuestKickVote506E50(unit *server.Object, name *uint16) {
	voter, target := game4VotePlayer(unit), game4VoteFindPlayer(name)
	if voter == nil || voter.PlayerInd >= 32 || target == nil || target.PlayerInd == 31 || target.PlayerUnit == nil {
		return
	}
	mask := uint32(1) << uint32(voter.PlayerInd)
	for vote := game4VoteHead; vote != nil; vote = vote.next {
		if vote.kind == 3 && vote.target == target.PlayerUnit && uint32(vote.voters)&mask != 0 {
			game4VoteRemoveVoter(vote, mask)
			return
		}
	}
}

func Nox_xxx_voteUptate_506F30() {
	for vote := game4VoteHead; vote != nil; {
		next := vote.next
		switch vote.kind {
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
	if vote == nil || vote.target == nil || vote.target.ObjFlags&0x20 != 0 {
		removeVote5067B0(vote)
		return
	}
	vote.team = game4VoteTeam(vote.target)
	if arenaKickVotePassed507000(vote) != 1 {
		return
	}
	if target := game4VotePlayer(vote.target); target != nil {
		Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(target.PlayerInd), 4)
		sub416770Native(15, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	}
	removeVote5067B0(vote)
}

func arenaKickVotePassed507000(vote *gameVote) int32 {
	if vote == nil {
		return 0
	}
	if vote.count >= vote.threshold {
		return 1
	}
	var players uint32
	for p := GetServer().S().Players.FirstUnit(); p != nil; p = GetServer().S().NextPlayerUnit4DA7F0(p) {
		if vote.teamMode != 1 || vote.team.SameAs(game4VoteTeam(p)) {
			players++
		}
	}
	if uint32(vote.count) >= players-1 && vote.count >= 2 {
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
	if vote == nil || uint32(vote.count) < game4VoteQuestPlayerCount() {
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
	if vote == nil || vote.target == nil || vote.target.ObjFlags&0x20 != 0 {
		removeVote5067B0(vote)
		return
	}
	target := game4VotePlayer(vote.target)
	if target == nil || target.QuestParticipation == 0 {
		removeVote5067B0(vote)
		return
	}
	if vote.count < vote.threshold {
		count := game4VoteQuestPlayerCount()
		if count <= 1 {
			removeVote5067B0(vote)
			return
		}
		if !(uint32(vote.count) >= count-1 && vote.count >= 2) {
			return
		}
	}
	Sub_4DCFB0(vote.target)
	sub416770Native(15, unsafe.Pointer(&target.NameFinal[0]), unsafe.Pointer(&target.SerialBuf[0]))
	removeVote5067B0(vote)
}

func sendVoteActive507190(recipient int32, active byte) int32 {
	return int32(game4VoteSend(int32(recipient), []byte{0xee, 6, byte(active)}))
}

func hasActiveVote5071C0() int32 {
	if game4VoteHead != nil {
		return 1
	}
	return 0
}

// VoteStart506870 starts or joins a vote. The optional name is NUL-terminated.
func VoteStart506870(kind int, player *server.Object, name []uint16) bool {
	return submitVote506870(int32(kind), player, voteNamePointer(name)) != 0
}

func VoteCancel506C90(kind int, player *server.Object, name []uint16) {
	withdrawVote506C90(int32(kind), player, voteNamePointer(name))
}

func Sub_506740(player *server.Object) { removePlayerVotes506740(player) }

func Sub_5071C0() bool { return hasActiveVote5071C0() != 0 }

func voteNamePointer(name []uint16) *uint16 {
	if len(name) == 0 {
		return nil
	}
	return &name[0]
}
