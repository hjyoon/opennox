//go:build cgo

package opennox

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

// Read-only external overlay; runtime source stays frozen at the CI revision.
func TestEnergyBoltNextPublicEntryNativeRecordProbe52E820(t *testing.T) {
	const childEnv = "NOX_ENERGY_BOLT_NEXT_ENTRY_PROBE_CHILD"
	mode := os.Getenv(childEnv)
	if mode == "" {
		binary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"create-nil-caster", "update-nil-caster"} {
			t.Run(mode, func(t *testing.T) {
				cmd := exec.Command(binary, "-test.run=^TestEnergyBoltNextPublicEntryNativeRecordProbe52E820$", "-test.v")
				cmd.Env = append(os.Environ(), childEnv+"="+mode)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("actual EnergyBolt %s C entry: %v\n%s", mode, err, out)
				}
			})
		}
		return
	}
	handles.InitHigh()
	t.Cleanup(handles.Release)
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer, oldGet := noxServer, legacy.GetServer
	noxServer, legacy.GetServer = s, func() legacy.Server { return s }
	t.Cleanup(func() { noxServer, legacy.GetServer = oldServer, oldGet })
	oldFlags := noxflags.GetGame()
	noxflags.UnsetGame(oldFlags)
	t.Cleanup(func() { noxflags.UnsetGame(noxflags.GetGame()); noxflags.SetGame(oldFlags) })
	s.spells.duration.Init(s)
	s.SetFrame(142)
	s.SetTickRate(30)
	type frame struct {
		Before [32]byte
		Record server.DurSpell
		After  [32]byte
	}
	f, free := alloc.NewHigh(frame{})
	t.Cleanup(free)
	*f = frame{}
	source, freeSource := alloc.NewHigh(server.Object{})
	t.Cleanup(freeSource)
	*source = server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(11.5, -22.25)}
	for i := range f.Before {
		f.Before[i], f.After[i] = byte(0x51+i), byte(0xe7-i)
	}
	f.Record = server.DurSpell{ID: 0xabcd, Spell: 24, Level: 3, Source: source, GlyphAnchor: source, Target: source, CastOrigin: types.Ptf(100, 200), ExpirationFrame: 0x87654321, EffectData1: 0x55aa, StateFlags: 0x77556601}
	if unsafe.Sizeof(uintptr(0)) == 8 && (uintptr(f.Record.C()) <= 0xffffffff || uintptr(source.CObj()) <= 0xffffffff) {
		t.Fatal("native C-owned EnergyBolt links must exceed 4 GiB")
	}
	expected := *f
	raw := func(p *frame) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(p)), int(unsafe.Sizeof(*p))) }
	switch mode {
	case "create-nil-caster":
		callback := legacy.SpellLightningCreatePointer_52E820()
		want := s.spells.duration.callCreate4FEBA0(callback, &expected.Record)
		if want != 0 {
			t.Fatal("ordinary native EnergyBolt create control")
		}
		t.Logf("native EnergyBolt create record=%p caster=nil expected-return=%d original-create-control=true", &f.Record, want)
		if got := ccall.CallIntPtr(callback, f.Record.C()); got != int(want) {
			t.Fatalf("C=%d ordinary=%d", got, want)
		}
	case "update-nil-caster":
		callback := legacy.SpellLightningUpdatePointer_52E850()
		want := s.spells.duration.callUpdate4FEEF0(callback, &expected.Record)
		if want != 1 {
			t.Fatal("ordinary native EnergyBolt update control")
		}
		t.Logf("native EnergyBolt update record=%p caster=nil expected-return=%d", &f.Record, want)
		if got := ccall.CallIntPtr(callback, f.Record.C()); got != int(want) {
			t.Fatalf("C=%d ordinary=%d", got, want)
		}
	default:
		t.Fatal("unknown mode")
	}
	if !bytes.Equal(raw(f), raw(&expected)) {
		t.Fatal("public C record/canary differs from ordinary native dispatch")
	}
}
