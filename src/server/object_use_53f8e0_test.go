package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func saveLoadingTestUnit419E60(index uint8) *Object {
	player := &Player{PlayerInd: index}
	update := &PlayerUpdateData{Player: player}
	return &Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
}

func TestPlayerSaveLoadingUsesOriginalShiftCount419E10(t *testing.T) {
	var players serverPlayers
	low := saveLoadingTestUnit419E60(3)
	wrapped := saveLoadingTestUnit419E60(227)
	players.SetPlayerSaveLoading_419E10(wrapped, -1)
	if !players.IsPlayerSaveLoading_419E60(low) || !players.IsPlayerSaveLoading_419E60(wrapped) {
		t.Fatal("GAME.EXE sets and tests bit 3 for both index 227 and index 3")
	}
	players.SetPlayerSaveLoading_419E10(low, 0)
	if players.AnyPlayerSaveLoading_419EA0() {
		t.Fatal("clearing the original slot did not reset the shared loading bit")
	}
	wrapped.ObjClass = object.ClassMonster
	players.SetPlayerSaveLoading_419E10(wrapped, 1)
	if !players.IsPlayerSaveLoading_419E60(low) || players.IsPlayerSaveLoading_419E60(wrapped) {
		t.Fatal("original setter uses the update record and only the query checks the class")
	}
}

func TestUseByNetCode53F8E0SkipsCallbackResolutionWhileLoading(t *testing.T) {
	s := &Server{}
	owner := saveLoadingTestUnit419E60(3)
	s.Players.SetPlayerSaveLoading_419E10(owner, 1)
	var unregisteredCallback byte
	item := &Object{Use: UseFuncPtr{Ptr: unsafe.Pointer(&unregisteredCallback)}}
	if got := s.UseByNetCode53F8E0(owner, item); got != 1 {
		t.Fatalf("while loading = %d, GAME.EXE = 1", got)
	}
}

func TestUseByNetCode53F8E0ReturnsTheCallbackWord(t *testing.T) {
	s := &Server{}
	var token byte
	owner := &Object{}
	item := &Object{Use: UseFuncPtr{Ptr: unsafe.Pointer(&token)}}
	var result int32
	calls := 0
	objUse.Register(item.Use.Ptr, func(gotOwner, gotItem *Object) int32 {
		calls++
		if gotOwner != owner || gotItem != item {
			t.Fatalf("callback args = %p/%p, want %p/%p", gotOwner, gotItem, owner, item)
		}
		return result
	})
	words := []int32{math.MinInt32, -17, 0, 1, 17, math.MaxInt32}
	for _, word := range words {
		result = word
		if got := s.UseByNetCode53F8E0(owner, item); got != word {
			t.Errorf("dispatch returned %d, GAME.EXE = %d", got, word)
		}
		if got := item.Use.Get()(owner, item); got != (word != 0) {
			t.Errorf("boolean Use returned %t for callback word %d", got, word)
		}
	}
	if calls != 2*len(words) {
		t.Errorf("callback calls = %d, want %d", calls, 2*len(words))
	}
}
