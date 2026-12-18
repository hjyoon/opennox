package opennox

import (
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newCastUseTestServer53ED90(t *testing.T) *Server {
	t.Helper()
	s := newSpellBalanceTestServer(t, "TagDurationPerLevel: 12\n")
	s.spells.duration.Init(s)
	if !s.Spells.Dur.Init() {
		t.Fatal("initialize spell durations")
	}
	t.Cleanup(s.Spells.Dur.Free)
	s.SetFrame(200)
	return s
}

func TestCastUse53ED90AimAndItemDeletion(t *testing.T) {
	s := newCastUseTestServer53ED90(t)
	for _, tc := range []struct {
		name        string
		player      bool
		use         *server.CastUseData
		wantAimBits [2]uint32
	}{
		{"player cursor", true, &server.CastUseData{Spell: int32(spell.SPELL_TAG)}, [2]uint32{0x4b800001, 0xcb800001}},
		{"monster position", false, &server.CastUseData{Spell: int32(spell.SPELL_TAG)}, [2]uint32{0x80000000, 0x42280000}},
		{"rejected spell", true, &server.CastUseData{}, [2]uint32{}},
		{"missing use data", true, nil, [2]uint32{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user := &server.Object{ObjClass: object.ClassMonster, WorldPosition: types.Ptf(math.Float32frombits(0x80000000), 42)}
			if tc.player {
				user.ObjClass = object.ClassPlayer
				player := s.Players.ResetInd(11)
				player.Active, player.PlayerUnit = 1, user
				player.CursorVec = image.Pt(16777219, -16777219)
				update := &server.PlayerUpdateData{Player: player, CursorTarget: &server.Object{ObjClass: object.ClassMonster}}
				user.UpdateData = unsafe.Pointer(update)
			}
			item := &server.Object{
				ObjClass: object.ClassFood,
				Use:      server.UseFuncPtr{Ptr: legacy.Get_nox_xxx_useCast_53ED90()},
				UseData:  server.UseDataPtr{Ptr: unsafe.Pointer(tc.use)},
			}
			if !item.Use.Get()(user, item) {
				t.Fatal("CastUse did not return success")
			}
			if s.Objs.PendingDeletionList != item || !item.Flags().Has(object.FlagDestroyed) || item.DeletionMarkedFrame != s.Frame() {
				t.Fatal("CastUse did not schedule deletion of the consumed item")
			}
			s.Objs.PendingDeletionList = nil
			record := s.Spells.Dur.ListHead_753954
			if tc.use == nil || tc.use.Spell == 0 {
				if record != nil {
					t.Fatal("unavailable spell created a duration")
				}
				return
			}
			if record == nil || record.Source != item || record.Caster != item || record.Target != user || record.Level != 4 {
				t.Fatalf("duration record = %v, want item source and caster, user target, and level 4", record)
			}
			aimBits := [2]uint32{math.Float32bits(record.AimPos.X), math.Float32bits(record.AimPos.Y)}
			if aimBits != tc.wantAimBits {
				t.Errorf("aim bits = %08x, GAME.EXE = %08x", aimBits, tc.wantAimBits)
			}
			s.Spells.Dur.Unlink(record)
			s.Spells.Dur.FreeRecursive(record)
		})
	}
}
