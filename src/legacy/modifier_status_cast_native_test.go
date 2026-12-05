package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestModifierStatusCastOriginalNativeC(t *testing.T) {
	blob, err := os.ReadFile("testdata/modifier_status_cast_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type event struct {
		Service   string   `json:"service"`
		Spell     int      `json:"spell"`
		Power     uint32   `json:"power_bits32"`
		SourceNil bool     `json:"source_nil"`
		Position  []uint32 `json:"position_bits32"`
		Index     int      `json:"player_index"`
		Value     int      `json:"value"`
	}
	var fixture struct {
		SHA       string            `json:"original_sha256"`
		Unchanged bool              `json:"original_unchanged"`
		CW        uint16            `json:"actual_startup_control_word"`
		Faults    []json.RawMessage `json:"memory_faults"`
		Rows      []struct {
			Input struct {
				Which     int    `json:"which"`
				Name      string `json:"name"`
				Class     int    `json:"target_class"`
				Power     int32  `json:"power"`
				NilSource bool   `json:"nil_source"`
				Mutation  int    `json:"mutation"`
			} `json:"input"`
			Events    []event `json:"events"`
			Preserved bool    `json:"nonoutput_bytes_preserved"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || !fixture.Unchanged || fixture.CW != 0xe3f || len(fixture.Rows) != 56 || len(fixture.Faults) != 0 {
		t.Fatal("incomplete original status effect fixture")
	}
	for _, row := range fixture.Rows {
		t.Run(row.Input.Name, func(t *testing.T) {
			in := row.Input
			update, liveUpdate := modifierStatusPlayerUpdates(t)
			target := selfWeaponElectricNativeAlloc(t, server.Object{
				ObjClass: object.Class(in.Class), UpdateData: unsafe.Pointer(update),
				WorldPosition: types.Pointf{X: -12.75, Y: math.Float32frombits(0x80000000)}, NetCode: 301,
			})
			owner := selfWeaponElectricNativeAlloc(t, server.Object{NetCode: 269})
			if in.NilSource {
				owner = nil
			}
			other := selfWeaponElectricNativeAlloc(t, server.Object{NetCode: 512})
			effect := selfWeaponElectricNativeAlloc(t, server.ModifierEff{AttackPreHit: server.ModifierEffFnc{IntArg: in.Power}})
			var spellID int
			switch in.Which {
			case 0:
				spellID = 74
			case 1:
				spellID = 12
			default:
				t.Fatalf("invalid original status selector %d", in.Which)
			}
			got := make([]event, 0, len(row.Events))
			cast := func(source *server.Object, arg *server.SpellAcceptArg, power int32) int32 {
				if source != owner || arg.Obj != target {
					t.Fatal("status cast lost source or target")
				}
				got = append(got, event{
					Service: "cast", Spell: spellID, Power: uint32(power), SourceNil: source == nil,
					Position: []uint32{math.Float32bits(arg.Pos.X), math.Float32bits(arg.Pos.Y)},
				})
				if in.Mutation == 0 {
					return 1
				}
				effect.AttackPreHit.IntArg = 1
				target.WorldPosition = types.Pointf{X: 77.5, Y: 88.25}
				arg.Obj = other
				switch in.Mutation {
				case 1:
					target.ObjClass = object.ClassPlayer
				case 2:
					target.ObjClass = object.ClassMonster
				case 3:
					target.UpdateData = unsafe.Pointer(liveUpdate)
				}
				return -1
			}
			inform := func(index byte, value int32) {
				got = append(got, event{Service: "inform", Index: int(index), Value: int(value)})
			}
			applyModifierStatusCast4E04D0(effect, owner, target, int32(in.Which), cast, inform)
			if !reflect.DeepEqual(got, row.Events) || !row.Preserved || target.NetCode != 301 || other.NetCode != 512 {
				t.Fatalf("native status events %+v, original %+v", got, row.Events)
			}
		})
	}
}

func modifierStatusPlayerUpdates(t *testing.T) (*server.PlayerUpdateData, *server.PlayerUpdateData) {
	t.Helper()
	player := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 254})
	livePlayer := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 130})
	update := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: player})
	liveUpdate := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: livePlayer})
	return update, liveUpdate
}

// Keep the actual enchantment-slot gate, registered callback,
// shared server spell logic and live player attribution. Buff application is
// an explicit service that retargets the local spell argument before attribution.
func TestModifierStatusCastActualPreAttack(t *testing.T) {
	for which, callback := range modifierStatusEffectPointers4E04D0() {
		for _, slot := range []int{2, 3} {
			for _, power := range []int32{0x12345678, -129} {
				t.Run(fmt.Sprintf("effect-%d/slot-%d/power-%d", which, slot, power), func(t *testing.T) {
					srv := npcReflectLegacyServer4E17B0(t)
					oldFrame, oldApply := gameFrameHook, buffApplyExportImpl4FF380
					oldStun, oldConfuse := castStunCall52C2C0, castConfuseCall52C1E0
					t.Cleanup(func() {
						gameFrameHook = oldFrame
						buffApplyExportImpl4FF380 = oldApply
						castStunCall52C2C0 = oldStun
						castConfuseCall52C1E0 = oldConfuse
					})
					gameFrameHook = func() uint32 { return 1400 }
					sourcePlayer := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 254})
					sourceUpdate := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: sourcePlayer})
					source := selfWeaponElectricNativeAlloc(t, server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(sourceUpdate)})
					sourcePlayer.PlayerUnit = source
					target := selfWeaponElectricNativeAlloc(t, server.Object{ObjClass: object.ClassMonster, Mass: 12, WorldPosition: types.Ptf(-12.75, -4.5)})
					livePlayer := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 130})
					liveUpdate := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: livePlayer})
					live := selfWeaponElectricNativeAlloc(t, server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(liveUpdate)})
					livePlayer.PlayerUnit = live
					effect := selfWeaponElectricNativeAlloc(t, server.ModifierEff{Attack: server.ModifierEffFnc{IntArg: 99}, AttackPreHit: server.ModifierEffFnc{Callback: callback, IntArg: power}})
					data := selfWeaponElectricNativeAlloc(t, server.ModifierInitData{})
					data.Modifiers[slot] = effect
					weapon := selfWeaponElectricNativeAlloc(t, server.Object{ObjClass: object.ClassWeapon, InitData: unsafe.Pointer(data)})
					var argument *server.SpellAcceptArg
					casts, applies := 0, 0
					wrap := func(delegate func(*server.Object, *server.SpellAcceptArg, int32) int32) func(*server.Object, *server.SpellAcceptArg, int32) int32 {
						return func(caster *server.Object, arg *server.SpellAcceptArg, level int32) int32 {
							casts++
							argument = arg
							if caster != source || arg.Obj != target || arg.Pos != target.WorldPosition || level != power {
								t.Fatal("callback lost cast identity, full power or cached target position")
							}
							if unsafe.Sizeof(uintptr(0)) > 4 {
								for _, p := range []unsafe.Pointer{unsafe.Pointer(arg), unsafe.Pointer(target), unsafe.Pointer(source), unsafe.Pointer(effect), unsafe.Pointer(weapon)} {
									if uintptr(p) <= math.MaxUint32 {
										t.Fatal("expected native pointer above 4 GiB")
									}
								}
							}
							return delegate(caster, arg, level)
						}
					}
					if which == 0 {
						castStunCall52C2C0 = wrap(oldStun)
					} else {
						castConfuseCall52C1E0 = wrap(oldConfuse)
					}
					buffApplyExportImpl4FF380 = func(unit *server.Object, buff int32, duration int16, strength int8) {
						applies++
						want := int32(5)
						if which == 1 {
							want = 3
						}
						if unit != target || buff != want || duration != 0 || strength != int8(power) || argument == nil {
							t.Fatal("shared spell application or narrowing changed")
						}
						argument.Obj = live
					}
					if result := srv.PlayerPreAttackEffects538290(target, source, weapon, nil); result != 0 || casts != 1 || applies != 1 {
						t.Fatalf("actual enchantment slot result=%d casts=%d applies=%d", result, casts, applies)
					}
					if pending, index, frame := livePlayer.LastAggressorState(); pending != 1 || index != 254 || frame != 1400 {
						t.Fatalf("live attribution=%d/%d/%d", pending, index, frame)
					}
					t.Logf("actual enchantment slot %d -> registered status callback -> shared native cast -> live attribution", slot)
				})
			}
		}
	}
}

func TestModifierStatusCastGoHeapPreAttack(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	oldStun := castStunCall52C2C0
	t.Cleanup(func() { castStunCall52C2C0 = oldStun })

	owner := &server.Object{ObjClass: object.ClassPlayer, HealthData: &server.HealthData{Cur: 19, Max: 20}}
	target := &server.Object{
		ObjClass:      object.ClassMonster,
		HealthData:    &server.HealthData{Cur: 17, Max: 20},
		WorldPosition: types.Ptf(-12.75, -4.5),
	}
	const power int32 = -129
	modifier := &server.ModifierEff{AttackPreHit: server.ModifierEffFnc{
		Callback: modifierStatusEffectPointers4E04D0()[0], IntArg: power,
	}}
	item := &server.Object{InitData: unsafe.Pointer(&server.ModifierInitData{
		Modifiers: [4]*server.ModifierEff{2: modifier},
	})}
	attack := &server.ArrowAttackData{Damage: 8, Owner: owner, Source: item}

	casts := 0
	castStunCall52C2C0 = func(caster *server.Object, arg *server.SpellAcceptArg, level int32) int32 {
		casts++
		if caster != owner || arg.Obj != target || arg.Pos != target.WorldPosition || level != power {
			t.Fatalf("cast=%p/%p pos=%+v level=%d", caster, arg.Obj, arg.Pos, level)
		}
		return 1
	}
	if result := srv.PlayerPreAttackEffects538290(target, owner, item, unsafe.Pointer(attack)); result != 0 || casts != 1 {
		t.Fatalf("result=%d casts=%d", result, casts)
	}
}
