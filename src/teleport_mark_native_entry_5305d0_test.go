//go:build cgo

package opennox

import (
	"bytes"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
	"os"
	"os/exec"
	"testing"
	"unsafe"
)

// Direct C callbacks and ordinary duration dispatch must agree for guarded
// native records: valid living non-player source, scheduling create and
// wrong-frame update. This is a read-only next-entry probe, not a fix.
func TestTeleportMarkNextPublicEntryNativeRecordProbe5305D0(t *testing.T) {
	const childEnv = "NOX_TELEPORT_MARK_NEXT_ENTRY_PROBE_CHILD"
	mode := os.Getenv(childEnv)
	if mode == "" {
		binary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"create", "update"} {
			t.Run(mode, func(t *testing.T) {
				cmd := exec.Command(binary, "-test.run=^TestTeleportMarkNextPublicEntryNativeRecordProbe5305D0$", "-test.v")
				cmd.Env = append(os.Environ(), childEnv+"="+mode)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("actual TeleportMark %s C entry: %v\n%s", mode, err, out)
				}
			})
		}
		return
	}
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.spells.duration.Init(s)
	s.SetFrame(0xf0)
	oldServer, oldGet := noxServer, legacy.GetServer
	noxServer, legacy.GetServer = s, func() legacy.Server { return s }
	t.Cleanup(func() { noxServer, legacy.GetServer = oldServer, oldGet })
	oldFlags := noxflags.GetGame()
	noxflags.UnsetGame(oldFlags)
	t.Cleanup(func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) })
	type frame struct {
		Before [32]byte
		Record server.DurSpell
		After  [32]byte
	}
	f, free := alloc.NewHigh(frame{})
	t.Cleanup(free)
	*f = frame{}
	target, freeTarget := alloc.NewHigh(server.Object{})
	t.Cleanup(freeTarget)
	*target = server.Object{ObjClass: object.ClassMonster, ObjFlags: object.Flags(0)}
	for i := range f.Before {
		f.Before[i], f.After[i] = byte(0x51+i), byte(0xe7-i)
	}
	f.Record = server.DurSpell{ID: 0xabcd, Spell: uint32(spell.SPELL_TELEPORT_TO_MARK_1), Level: 3, Source: target, Caster: target, Target: target, CastOrigin: types.Ptf(11.5, -22.25), ExpirationFrame: 0x87654321, PlasmaRayTargetPE32: 0x13579bdf, StateFlags: 0x77556601}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(f.Record.C()) <= 0xffffffff || uintptr(target.CObj()) <= 0xffffffff) {
		t.Fatal("native C-owned TeleportMark frames must be above4GiB")
	}
	expected := *f
	var callback unsafe.Pointer
	var want int32
	switch mode {
	case "create":
		callback = legacy.SpellTeleportToMarkCreatePointer_5305D0()
		want = s.spells.duration.callCreate4FEBA0(callback, &expected.Record)
	case "update":
		callback = legacy.SpellTeleportToMarkUpdatePointer_530650()
		want = s.spells.duration.callUpdate4FEEF0(callback, &expected.Record)
	default:
		t.Fatal("unknown probe mode")
	}
	t.Logf("native TeleportMark %s record=%p target=%p expected-return=%d expected-timer=%#x", mode, &f.Record, target, want, expected.Record.ExpirationFrame)
	got := ccall.CallIntPtr(callback, f.Record.C())
	if got != int(want) {
		t.Fatalf("public C return=%d ordinary native Go dispatch=%d", got, want)
	}
	raw := func(v *frame) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(v)), int(unsafe.Sizeof(*v))) }
	if !bytes.Equal(raw(f), raw(&expected)) {
		t.Fatalf("public C record/canary differs from ordinary native Go dispatch: timer=%#x want=%#x", f.Record.ExpirationFrame, expected.Record.ExpirationFrame)
	}
}
