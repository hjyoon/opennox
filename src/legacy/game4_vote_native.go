package legacy

/*
#include "game4_list_vote_native.h"
*/
import "C"

import (
	"unsafe"
)

var (
	_ [unsafe.Sizeof(C.nox_vote_5066D0{})]byte          = [unsafe.Sizeof(gameVote{})]byte{}
	_ [unsafe.Sizeof(C.nox_vote_state_t{})]byte         = [unsafe.Sizeof(gameVoteState{})]byte{}
	_ [unsafe.Offsetof(C.nox_vote_5066D0{}.team)]byte   = [unsafe.Offsetof(gameVote{}.eligibleTeam)]byte{}
	_ [unsafe.Offsetof(C.nox_vote_5066D0{}.target)]byte = [unsafe.Offsetof(gameVote{}.targetUnit)]byte{}
	_ [unsafe.Offsetof(C.nox_vote_5066D0{}.next)]byte   = [unsafe.Offsetof(gameVote{}.next)]byte{}
)

func asGameVote(vote *C.nox_vote_5066D0) *gameVote { return (*gameVote)(unsafe.Pointer(vote)) }
func nativeGameVote(vote *gameVote) *C.nox_vote_5066D0 {
	return (*C.nox_vote_5066D0)(unsafe.Pointer(vote))
}

//export nox_xxx_allocVoteArray_5066D0
func nox_xxx_allocVoteArray_5066D0() C.int {
	return C.int(InitVotePool_5066D0())
}

//export sub_506700
func sub_506700() {
	ResetVotes_506700()
}

//export sub_506720
func sub_506720() C.int {
	return C.int(freeVotePool_506720())
}

//export sub_506740
func sub_506740(unit *C.nox_object_t) C.int {
	return C.int(removePlayerVotes_506740(asObjectS(unit)))
}

//export sub_5067B0
func sub_5067B0(vote *C.nox_vote_5066D0) {
	removeVote_5067B0(asGameVote(vote))
}

//export sub_506810
func sub_506810(vote *C.nox_vote_5066D0) *C.nox_vote_5066D0 {
	return nativeGameVote(unlinkVote_506810(asGameVote(vote)))
}

//export nox_xxx_netSendVote_506840
func nox_xxx_netSendVote_506840(index C.int) C.int {
	return C.int(sendQuestResetVoteCleared_506840(int32(index)))
}

//export sub_506870
func sub_506870(kind C.int, unit *C.nox_object_t, name *C.wchar2_t) C.char {
	return C.char(submitVote_506870(int32(kind), asObjectS(unit), (*uint16)(unsafe.Pointer(name))))
}

//export sub_5068E0
func sub_5068E0(kind C.int, unit *C.nox_object_t, name *C.wchar2_t) C.char {
	return C.char(submitArenaKickVote_5068E0(int32(kind), asObjectS(unit), (*uint16)(unsafe.Pointer(name))))
}

//export nox_vote_record_alloc_5066D0
func nox_vote_record_alloc_5066D0() *C.nox_vote_5066D0 {
	return nativeGameVote(allocateVoteRecord_5066D0())
}

//export sub_506A20
func sub_506A20(kind C.int, unit *C.nox_object_t) *C.nox_vote_5066D0 {
	return nativeGameVote(createVote_506A20(int32(kind), asObjectS(unit)))
}

//export nox_xxx_voteAddMB_506AD0
func nox_xxx_voteAddMB_506AD0(vote *C.nox_vote_5066D0) *C.nox_vote_5066D0 {
	return nativeGameVote(linkVote_506AD0(asGameVote(vote)))
}

//export sub_506B00
func sub_506B00(kind C.int, unit *C.nox_object_t) *C.nox_vote_5066D0 {
	return nativeGameVote(submitQuestResetVote_506B00(int32(kind), asObjectS(unit)))
}

//export sub_506B80
func sub_506B80(kind C.int, unit *C.nox_object_t, name *C.wchar2_t) *C.nox_vote_5066D0 {
	return nativeGameVote(submitQuestKickVote_506B80(int32(kind), asObjectS(unit), (*uint16)(unsafe.Pointer(name))))
}

//export sub_506C90
func sub_506C90(kind C.int, unit *C.nox_object_t, name *C.wchar2_t) {
	withdrawVote_506C90(int32(kind), asObjectS(unit), (*uint16)(unsafe.Pointer(name)))
}

//export sub_506D00
func sub_506D00(unit *C.nox_object_t, name *C.wchar2_t) {
	withdrawArenaKickVote_506D00(asObjectS(unit), (*uint16)(unsafe.Pointer(name)))
}

//export sub_506DE0
func sub_506DE0(unit *C.nox_object_t) {
	withdrawQuestResetVote_506DE0(asObjectS(unit))
}

//export sub_506E50
func sub_506E50(unit *C.nox_object_t, name *C.wchar2_t) {
	withdrawQuestKickVote_506E50(asObjectS(unit), (*uint16)(unsafe.Pointer(name)))
}

//export nox_xxx_voteUptate_506F30
func nox_xxx_voteUptate_506F30() {
	UpdateVotes_506F30()
}

//export sub_506F80
func sub_506F80(vote *C.nox_vote_5066D0) {
	updateArenaKickVote_506F80(asGameVote(vote))
}

//export sub_507000
func sub_507000(vote *C.nox_vote_5066D0) C.int {
	return C.int(arenaKickVotePassed_507000(asGameVote(vote)))
}

//export sub_507090
func sub_507090(vote *C.nox_vote_5066D0) {
	updateQuestResetVote_507090(asGameVote(vote))
}

//export sub_507100
func sub_507100(vote *C.nox_vote_5066D0) {
	updateQuestKickVote_507100(asGameVote(vote))
}

//export sub_507190
func sub_507190(recipient C.int, active C.char) C.int {
	return C.int(sendVoteIndicator_507190(int32(recipient), byte(active)))
}

//export sub_5071C0
func sub_5071C0() C.int {
	return C.int(hasActiveVote_5071C0())
}

//export nox_vote_state_storage
func nox_vote_state_storage() *C.nox_vote_state_t {
	return (*C.nox_vote_state_t)(unsafe.Pointer(voteStorage))
}

//export nox_vote_head_5066D0
func nox_vote_head_5066D0() *C.nox_vote_5066D0 { return nativeGameVote(activeVoteHead_75AE3C) }

//export nox_vote_allocator_5066D0
func nox_vote_allocator_5066D0() unsafe.Pointer { return voteStorage.recordPool_75AE38 }

//export nox_vote_record_size_5066D0
func nox_vote_record_size_5066D0() C.size_t { return C.sizeof_nox_vote_5066D0 }

//export nox_vote_next_5066D0
func nox_vote_next_5066D0(vote *C.nox_vote_5066D0) *C.nox_vote_5066D0 {
	if vote == nil {
		return nil
	}
	return nativeGameVote(asGameVote(vote).next)
}

//export nox_vote_previous_5066D0
func nox_vote_previous_5066D0(vote *C.nox_vote_5066D0) *C.nox_vote_5066D0 {
	if vote == nil {
		return nil
	}
	return nativeGameVote(asGameVote(vote).previous)
}

//export nox_vote_team_5066D0
func nox_vote_team_5066D0(vote *C.nox_vote_5066D0) *C.nox_object_team_t {
	if vote == nil {
		return nil
	}
	return (*C.nox_object_team_t)(unsafe.Pointer(asGameVote(vote).eligibleTeam))
}

//export nox_vote_frame_5066D0
func nox_vote_frame_5066D0(vote *C.nox_vote_5066D0) C.uint32_t {
	if vote == nil {
		return 0
	}
	return vote.frame
}

//export nox_vote_voters_5066D0
func nox_vote_voters_5066D0(vote *C.nox_vote_5066D0) C.uint32_t {
	if vote == nil {
		return 0
	}
	return vote.voters
}

//export nox_vote_count_5066D0
func nox_vote_count_5066D0(vote *C.nox_vote_5066D0) C.uint8_t {
	if vote == nil {
		return 0
	}
	return vote.count
}

//export nox_vote_threshold_5066D0
func nox_vote_threshold_5066D0(vote *C.nox_vote_5066D0) C.uint8_t {
	if vote == nil {
		return 0
	}
	return vote.threshold
}

//export nox_vote_set_voters_5066D0
func nox_vote_set_voters_5066D0(vote *C.nox_vote_5066D0, voters C.uint32_t, count C.uint8_t) {
	if vote != nil {
		vote.voters, vote.count = voters, count
	}
}
