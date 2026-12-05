package server

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type weaponlessPlayerExplosionOriginalCase struct {
	Name           string            `json:"name"`
	Type           object.DamageType `json:"damage_type"`
	Raw            int32             `json:"raw"`
	Armor          uint32            `json:"absorption_bits32"`
	Carry          uint32            `json:"carry_bits32"`
	Quest          bool              `json:"quest"`
	Scale          uint32            `json:"quest_scale_bits32"`
	God            bool              `json:"god"`
	SourceClass    object.Class      `json:"source_class"`
	SourceType     uint16            `json:"source_type"`
	ExpectedCarry  uint32            `json:"expected_carry_bits32"`
	ExpectedDamage []uint32          `json:"expected_damage_bits32"`
}

func weaponlessPlayerExplosionOriginalFrame(p unsafe.Pointer, n uintptr) []byte {
	return unsafe.Slice((*byte)(p), int(n))
}

func observeWeaponlessPlayerExplosionOriginalNative(t *testing.T, c weaponlessPlayerExplosionOriginalCase, partial bool) map[string]any {
	t.Helper()
	var frees []func()
	defer func() {
		for i := len(frees) - 1; i >= 0; i-- {
			frees[i]()
		}
	}()
	v, f := alloc.NewHigh(Object{})
	frees = append(frees, f)
	u, f := alloc.NewHigh(PlayerUpdateData{})
	frees = append(frees, f)
	info, f := alloc.NewHigh(Player{})
	frees = append(frees, f)
	*info = Player{}
	hp, f := alloc.NewHigh(HealthData{})
	frees = append(frees, f)
	*hp = HealthData{Cur: 200, Max: 200, Baseline: 200}
	*u = PlayerUpdateData{Player: info, ArmorAbsorptionBits: c.Armor, DamageCarryBits: c.Carry, LastHitKind: 99, LastHitCode: 77}
	*v = Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(u), HealthData: hp}
	source, f := alloc.NewHigh(Object{})
	frees = append(frees, f)
	*source = Object{TypeInd: c.SourceType, ObjClass: c.SourceClass, WorldPosition: types.Pointf{X: 100}, PreviousPosition: types.Pointf{X: 100}}
	sourceInfo, f := alloc.NewHigh(Player{})
	frees = append(frees, f)
	*sourceInfo = Player{}
	var sourceUpdate []byte
	if c.SourceClass.Has(object.ClassMonster) {
		update, f := alloc.NewHigh(MonsterUpdateData{})
		frees = append(frees, f)
		*update = MonsterUpdateData{}
		source.UpdateData = unsafe.Pointer(update)
		sourceUpdate = weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(update), unsafe.Sizeof(*update))
	} else {
		update, f := alloc.NewHigh(PlayerUpdateData{})
		frees = append(frees, f)
		*update = PlayerUpdateData{Player: sourceInfo}
		if c.SourceClass.Has(object.ClassPlayer) {
			source.UpdateData = unsafe.Pointer(update)
		}
		sourceUpdate = weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(update), unsafe.Sizeof(*update))
	}
	frames := [][]byte{
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(v), unsafe.Sizeof(*v)),
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(u), unsafe.Sizeof(*u)),
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(info), unsafe.Sizeof(*info)),
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(hp), unsafe.Sizeof(*hp)),
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(source), unsafe.Sizeof(*source)),
		sourceUpdate,
		weaponlessPlayerExplosionOriginalFrame(unsafe.Pointer(sourceInfo), unsafe.Sizeof(*sourceInfo)),
	}
	before := make([][]byte, len(frames))
	for i, frame := range frames {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(&frame[0])) <= 0xffffffff {
			t.Fatal("expected C-owned native frames above4GiB")
		}
		before[i] = append([]byte(nil), frame...)
	}
	forward := []uint32{}
	unsupported := []string{}
	exclusions, directions := 0, 0
	r := PlayerDamageRuntime4E17B0{
		CoopMode: func() bool { return false }, GodMode: func() bool { return c.God }, QuestMode: func() bool { return c.Quest }, QuestDamageScale: func() float32 { return math.Float32frombits(c.Scale) },
		BlockSourceOnlyExcluded: func(got *Object) bool {
			if got != source {
				t.Fatal("changed source exclusion identity")
			}
			exclusions++
			return false
		},
		BlockDirection: func(got *Object, point types.Pointf) bool {
			if got != v || point != source.PreviousPosition {
				t.Fatal("changed direction service arguments")
			}
			directions++
			return false // Declared original excluded integer service result.
		},
		DefaultDamage: func(got, src, weapon *Object, amount int32, typ object.DamageType) bool {
			if got != v || src != source || weapon != nil || typ != c.Type {
				t.Fatal("changed default damage identities or type")
			}
			forward = append(forward, uint32(amount))
			return true
		},
		Unsupported: func(reason string, _, _, _ *Object, _ int32, _ object.DamageType) {
			unsupported = append(unsupported, reason)
		},
	}
	if partial {
		r.CoopMode = nil // Existing partial runtime enters the dedicated tail.
	}
	handled, result := PlayerDamageNative4E17B0(v, source, nil, c.Raw, c.Type, r)
	for _, off := range []uintptr{unsafe.Offsetof(u.DamageCarryBits), unsafe.Offsetof(u.LastHitKind), unsafe.Offsetof(u.LastHitCode)} {
		copy(before[1][off:off+4], frames[1][off:off+4])
	}
	preserved := true
	for i, frame := range frames {
		preserved = preserved && bytes.Equal(before[i], frame)
	}
	match := handled && result && len(unsupported) == 0 && reflect.DeepEqual(forward, c.ExpectedDamage) && u.DamageCarryBits == c.ExpectedCarry && u.LastHitKind == 2 && u.LastHitCode == uint32(c.Type) && exclusions == 1 && directions == 1 && preserved
	return map[string]any{"name": c.Name, "handled": handled, "result": result, "forward_bits32": forward, "carry_bits32": u.DamageCarryBits, "unsupported": unsupported, "exclusions": exclusions, "directions": directions, "all_native_nonoutput_frames_preserved": preserved, "matches_original": match}
}

func testPlayerWeaponlessExplosionPrecisionOriginal(t *testing.T, partial bool) {
	t.Helper()
	b, err := os.ReadFile("testdata/weaponless_player_explosion_precision_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []weaponlessPlayerExplosionOriginalCase `json:"cases"`
	}
	if err = json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) != 1419 {
		t.Fatal("incomplete independently executed original nonnil-source explosion contexts")
	}
	for _, c := range fixture.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got := observeWeaponlessPlayerExplosionOriginalNative(t, c, partial)
			if !got["matches_original"].(bool) {
				t.Fatalf("actual native weaponless explosion mismatch=%v original damage=%v carry=%08x", got, c.ExpectedDamage, c.ExpectedCarry)
			}
		})
	}
}

func TestPlayerDamagePlayerWeaponlessExplosionPrecisionOriginal4E17B0Native(t *testing.T) {
	testPlayerWeaponlessExplosionPrecisionOriginal(t, false)
}

func TestPlayerDamagePlayerWeaponlessExplosionPartialPrecisionOriginal4E17B0Native(t *testing.T) {
	testPlayerWeaponlessExplosionPrecisionOriginal(t, true)
}

var weaponlessPlayerExplosionHistoricalRows = sync.OnceValues(func() ([]weaponlessPlayerExplosionOriginalCase, error) {
	b, err := os.ReadFile("testdata/weaponless_player_explosion_historical_original.json")
	if err != nil {
		return nil, err
	}
	var fixture struct {
		Cases []weaponlessPlayerExplosionOriginalCase `json:"cases"`
	}
	err = json.Unmarshal(b, &fixture)
	return fixture.Cases, err
})

func weaponlessPlayerExplosionHistoricalRounding(t *testing.T, source string, raw int32, armor float32) weaponlessPlayerExplosionOriginalCase {
	t.Helper()
	rows, err := weaponlessPlayerExplosionHistoricalRows()
	if err != nil || len(rows) != 94 {
		t.Fatalf("incomplete original historical explosion contexts: %v", err)
	}
	for _, row := range rows {
		if strings.HasPrefix(row.Name, "rounding/"+source+"/") && row.Raw == raw && row.Armor == math.Float32bits(armor) && len(row.ExpectedDamage) == 1 {
			return row
		}
	}
	t.Fatalf("missing original explosion context: %s raw=%d armor=%g", source, raw, armor)
	return weaponlessPlayerExplosionOriginalCase{}
}
