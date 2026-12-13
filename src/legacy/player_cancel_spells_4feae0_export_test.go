//go:build cgo

package legacy

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerCancelSpellsLegacyServer4FEAE0 struct {
	Server
	srv *server.Server
}

func (s *playerCancelSpellsLegacyServer4FEAE0) S() *server.Server {
	return s.srv
}

func usePlayerCancelSpellsLegacyServer4FEAE0(t *testing.T) *server.Server {
	t.Helper()
	srv := new(server.Server)
	oldGetServer := GetServer
	GetServer = func() Server {
		return &playerCancelSpellsLegacyServer4FEAE0{srv: srv}
	}
	t.Cleanup(func() {
		GetServer = oldGetServer
	})
	return srv
}

func requirePlayerCancelSpellsLegacyPointers4FEAE0(t *testing.T, values ...unsafe.Pointer) {
	t.Helper()
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return
	}
	for i, value := range values {
		if value == nil || uintptr(value) <= math.MaxUint32 {
			t.Fatalf("pointer %d = %p, want native address above 4 GiB", i, value)
		}
	}
}

func TestPlayerCancelSpellsExport4FEAE0PreservesNativePointers(t *testing.T) {
	srv := usePlayerCancelSpellsLegacyServer4FEAE0(t)
	caster, freeCaster := alloc.NewHigh(server.Object{})
	other, freeOther := alloc.NewHigh(server.Object{})
	recordA, freeA := alloc.NewHigh(server.DurSpell{})
	recordB, freeB := alloc.NewHigh(server.DurSpell{})
	recordC, freeC := alloc.NewHigh(server.DurSpell{})
	t.Cleanup(freeCaster)
	t.Cleanup(freeOther)
	t.Cleanup(freeA)
	t.Cleanup(freeB)
	t.Cleanup(freeC)

	recordA.Caster = other
	recordA.StateFlags = 0x12345620
	recordA.Next = recordB
	recordB.Caster = caster
	recordB.StateFlags = 0x89abcdee
	recordB.Next = recordC
	recordC.Caster = caster
	recordC.StateFlags = 0xfedcba40
	srv.Spells.Dur.ListHead_753954 = recordA
	requirePlayerCancelSpellsLegacyPointers4FEAE0(t,
		unsafe.Pointer(caster), unsafe.Pointer(other),
		unsafe.Pointer(recordA), unsafe.Pointer(recordB), unsafe.Pointer(recordC),
	)

	got := playerCancelSpellsExportCall4FEAE0(caster)
	if got != 0 || recordA.StateFlags != 0x12345620 || recordB.StateFlags != 0x89abcdef || recordC.StateFlags != 0xfedcba41 {
		t.Fatalf("result/flags = %d/%#x/%#x/%#x, want 0/0x12345620/0x89abcdef/0xfedcba41",
			got, recordA.StateFlags, recordB.StateFlags, recordC.StateFlags)
	}
	runtime.KeepAlive(caster)
	runtime.KeepAlive(other)
	runtime.KeepAlive(recordA)
	runtime.KeepAlive(recordB)
	runtime.KeepAlive(recordC)
}

func TestPlayerCancelSpellsExport4FEAE0MatchesNilCaster(t *testing.T) {
	srv := usePlayerCancelSpellsLegacyServer4FEAE0(t)
	record, freeRecord := alloc.NewHigh(server.DurSpell{})
	t.Cleanup(freeRecord)
	record.StateFlags = 0x87654320
	srv.Spells.Dur.ListHead_753954 = record
	requirePlayerCancelSpellsLegacyPointers4FEAE0(t, unsafe.Pointer(record))

	if got := playerCancelSpellsExportCall4FEAE0(nil); got != 0 || record.StateFlags != 0x87654321 {
		t.Fatalf("result/flags = %d/%#x, want 0/0x87654321", got, record.StateFlags)
	}
	runtime.KeepAlive(record)
}
