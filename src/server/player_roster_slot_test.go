package server

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/opennox/libs/common"
)

func TestFindOrAllocatePlayerRosterSlot_416F60(t *testing.T) {
	const netCode = uint32(0xfedcba98)
	roster := serverPlayers{list: make([]Player, common.MaxPlayers)}
	roster.list[0] = Player{NetCodeVal: netCode, DeathCount: 15}
	roster.list[7] = Player{NetCodeVal: netCode, PlayerInd: 26, DeathCount: 25, activeWordUpperBytes: [3]byte{1}}
	roster.list[31] = Player{NetCodeVal: netCode, PlayerInd: 5, Active: 1}

	got := roster.FindOrAllocateByNetCode_416F60(netCode)
	if got != &roster.list[7] || got.PlayerInd != 7 || got.DeathCount != 25 || roster.list[31].PlayerInd != 5 {
		t.Fatal("the active match must be reused before any free slot, with only its index refreshed")
	}

	roster.list[7].ClearActiveSlot_4DE85E()
	roster.list[31].ClearActiveSlot_4DE85E()
	got = roster.FindOrAllocateByNetCode_416F60(netCode)
	want := Player{NetCodeVal: netCode, Active: 1, SummonOrderAll: 4}
	if got != &roster.list[0] || !reflect.DeepEqual(*got, want) {
		t.Fatalf("the first free slot must be initialized before storing the code, got %+v", got)
	}

	for i := range roster.list {
		roster.list[i].Active = 1
	}
	if got := roster.FindOrAllocateByNetCode_416F60(netCode ^ 1); got != nil {
		t.Fatalf("an absent code in a full roster must return nil, got %v", got)
	}
}

func TestNewRawPlayerUsesDWORDNetCode(t *testing.T) {
	roster := serverPlayers{list: make([]Player, common.MaxPlayers)}
	if got := roster.NewRaw(-1); got != &roster.list[0] || got.NetCodeVal != 0xffffffff {
		t.Fatalf("signed DWORD representation must retain all 32 bits, got %v", got)
	}
	if strconv.IntSize == 64 {
		outsideDWORD := uint64(0x1ffffffff)
		if got := roster.NewRaw(int(outsideDWORD)); got != nil || roster.list[1].IsActive() {
			t.Fatal("an integer outside the DWORD domain must leave the roster unchanged")
		}
	}
}
