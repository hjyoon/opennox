//go:build cgo

package legacy

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerAbilityCooldownGetLegacyServer4FBE60 struct {
	Server
	srv *server.Server
}

func (s *playerAbilityCooldownGetLegacyServer4FBE60) S() *server.Server {
	return s.srv
}

func TestPlayerAbilityCooldownGetExport4FBE60PreservesNativePointerAndWidths(t *testing.T) {
	srv := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.Abils.Init4FB990()

	lookupUnit, freeLookup := alloc.NewHigh(server.Object{})
	t.Cleanup(freeLookup)
	lookupUnit.NetCode = 0xfedcba98
	wrongUnit, freeWrong := alloc.NewHigh(server.Object{})
	t.Cleanup(freeWrong)
	lookupPlayer := srv.Players.ResetInd(5)
	lookupPlayer.NetCodeVal = lookupUnit.NetCode
	lookupPlayer.PlayerInd = 7
	lookupPlayer.PlayerUnit = wrongUnit
	want := int32(math.MinInt32 + 0x1234)
	srv.Abils.SetPlayerAbilityCooldownAt(5, server.AbilityTreadLightly, want)
	srv.Abils.SetPlayerAbilityCooldownAt(7, server.AbilityTreadLightly, 17)

	oldGetServer := GetServer
	GetServer = func() Server {
		return &playerAbilityCooldownGetLegacyServer4FBE60{srv: srv}
	}
	t.Cleanup(func() { GetServer = oldGetServer })

	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(lookupUnit)) <= math.MaxUint32 {
		t.Fatalf("unit pointer = %p, want native address above 4 GiB", lookupUnit)
	}

	if got := playerAbilityCooldownGetExportCall4FBE60(lookupUnit, int32(server.AbilityTreadLightly)); got != want {
		t.Fatalf("export cooldown = %#08x, want %#08x", uint32(got), uint32(want))
	}
	if lookupPlayer.PlayerInd != 5 {
		t.Fatalf("export refreshed index to %d, want 5", lookupPlayer.PlayerInd)
	}
	if got := srv.Abils.GetCooldownForUnit(lookupUnit, server.AbilityTreadLightly); got != int(want) {
		t.Fatalf("Go cooldown = %#08x, want %#08x", uint32(got), uint32(want))
	}
	runtime.KeepAlive(lookupUnit)
}
