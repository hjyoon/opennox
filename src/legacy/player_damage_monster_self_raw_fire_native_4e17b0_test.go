//go:build cgo

package legacy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// nsObj.Damage delegates to Object.DoDamage, which resolves the initialized
// monster as terminal owner and retains that same object as weapon. Exercise
// the same owner-resolution/CallDamage boundary and C dispatcher separately.
// The root DoDamage wrapper itself is not called by this legacy-package test.
func TestPlayerDamageMonsterSelfRawFireNativeDamage4E17B0(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	// Bind the production preflight service. Damage9 or absorbed5 never
	// reaches its hurt-state threshold; HP and damage remain native.
	oldState := Nox_xxx_playerSetState_4FA020
	Nox_xxx_playerSetState_4FA020 = func(*server.Object, server.PlayerState) bool {
		t.Fatal("below-threshold raw/fire damage requested hurt state")
		return false
	}
	t.Cleanup(func() { Nox_xxx_playerSetState_4FA020 = oldState })
	srv.Audio.Init(srv)
	t.Cleanup(srv.Audio.Free)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	for _, name := range []string{"PlayerDamage", "DefaultDamage"} {
		if err := srv.Types.ReadObjectType(&things.Thing{Name: "NativeMonsterSelfRawFire" + name, OnDamage: &things.ProcFunc{Name: name}}); err != nil {
			t.Fatal(err)
		}
	}
	oldLog := srv.Log
	t.Cleanup(func() { srv.Log = oldLog })
	for _, typ := range []object.DamageType{object.DamageFlame, object.DamagePoison, object.DamageDispelUndead, object.DamageExplosion, object.DamageLava, object.DamageDeathMagic, object.DamagePlasma, object.DamageManaBomb, object.DamageZapRay} {
		for _, kind := range []string{"player", "npc", "ordinary-monster"} {
			for _, caller := range []bool{false, true} {
				for _, god := range []bool{false, true} {
					t.Run(fmt.Sprintf("type-%d/target-%s/caller-%t/god-%t", int32(typ), kind, caller, god), func(t *testing.T) {
						if god {
							noxflags.SetEngine(noxflags.EngineGodMode)
						} else {
							noxflags.UnsetEngine(noxflags.EngineGodMode)
						}
						var pin runtime.Pinner
						defer pin.Unpin()
						npc, _ := npcReflectLegacyObjects4E17B0(t, &pin)
						attacker, _ := npcReflectLegacyObjects4E17B0(t, &pin)
						_, hero := npcReflectLegacyObjects4E17B0(t, &pin)
						target := npc
						callback := "PlayerDamage"
						if kind == "player" {
							target = hero
						} else if kind == "ordinary-monster" {
							target.ObjSubClass = 0
							callback = "DefaultDamage"
						}
						target.Buffs = 0
						attacker.PreviousPosition = types.Ptf(32.5, -18.25)
						attacker.TeamVal.ID, target.TeamVal.ID = 1, 2
						target.Damage = srv.Types.ByID("NativeMonsterSelfRawFire" + callback).Damage
						target.PendingSyncMask, target.DamageFrame, target.DamageSource, target.DamageOrigin = 0, 77, nil, types.Ptf(29, 31)
						var carry, marker, kindField *uint32
						if kind == "player" {
							u := target.UpdateDataPlayer()
							u.Player.PlayerUnit = target
							u.Player.PlayerInd = 8
							u.ArmorAbsorptionBits, u.DamageCarryBits, u.LastHitKind, u.LastHitCode = math.Float32bits(.5), math.Float32bits(.25), 99, 77
							carry, marker, kindField = &u.DamageCarryBits, &u.LastHitKind, &u.LastHitCode
						} else {
							u := target.UpdateDataMonster()
							u.ArmorAbsorptionBits, u.DamageCarryBits, u.LastHitKind, u.LastHitCode = math.Float32bits(.5), math.Float32bits(.25), 99, 77
							carry, marker, kindField = &u.DamageCarryBits, &u.LastHitKind, &u.LastHitCode
						}
						wantHP, wantCarry := uint16(195), float32(-.25)
						if typ != object.DamageExplosion || kind == "ordinary-monster" {
							wantHP, wantCarry = 191, .25
						}
						blocked := god && kind == "player"
						if blocked {
							wantHP = 200
						}
						wantMarker, wantKind := uint32(2), uint32(typ)
						if typ == object.DamageDeathMagic && kind == "player" {
							wantMarker, wantKind = 0, 77
						}
						var diagnostics bytes.Buffer
						srv.Log = slog.New(slog.NewTextHandler(&diagnostics, nil))
						var result bool
						if caller {
							result = target.CallDamage(attacker.FindOwnerChainPlayer(), attacker, 9, typ)
						} else {
							result = objectDamageDispatchCallNative(target, attacker, attacker, 9, typ)
						}
						if !result || strings.Contains(diagnostics.String(), "not ported") || target.HealthData.Cur != wantHP || *carry != math.Float32bits(wantCarry) || *marker != wantMarker || *kindField != wantKind {
							t.Fatalf("initialized monster source result=%t HP=%d/%d carry=%x/%x marker=%d/%d log=%s", result, target.HealthData.Cur, wantHP, *carry, math.Float32bits(wantCarry), *marker, *kindField, diagnostics.String())
						}
						if blocked {
							if target.PendingSyncMask != 0 || target.DamageFrame != 77 || target.DamageSource != nil || target.DamageOrigin != types.Ptf(29, 31) {
								t.Fatal("GodMode crossed HP/attribution boundary")
							}
						} else if target.PendingSyncMask != math.MaxUint32 || target.DamageFrame != 1400 || target.DamageSource != attacker || target.DamageOrigin != attacker.PreviousPosition || target.DamageType != uint32(typ) {
							t.Fatal("native player-source attribution/HP sync")
						}
						runtime.KeepAlive(target)
						runtime.KeepAlive(attacker)
					})
				}
			}
		}
	}
}

func TestPlayerDamageMonsterSelfRawFireImmunityNative4E17B0(t *testing.T) {
	srv := npcReflectLegacyServer4E17B0(t)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	const id = "NativeMonsterSelfRawFireImmunity"
	if err := srv.Types.ReadObjectType(&things.Thing{Name: id, OnDamage: &things.ProcFunc{Name: "PlayerDamage"}}); err != nil {
		t.Fatal(err)
	}
	callback := srv.Types.ByID(id).Damage
	oldLog := srv.Log
	t.Cleanup(func() { srv.Log = oldLog })
	blob, err := os.ReadFile("../server/testdata/player_damage_monster_self_raw_fire_integrated_4e17b0.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		OriginalSHA string `json:"original_sha256"`
		Rows        []struct {
			Type        object.DamageType    `json:"damage_type"`
			Subclass    object.SubClass      `json:"subclass"`
			Forward     []uint32             `json:"forward_damage"`
			Carry       uint32               `json:"carry_bits"`
			Marker      uint32               `json:"marker"`
			Kind        uint32               `json:"marker_type"`
			Status      object.MonsterStatus `json:"status_flags"`
			Electric    []byte               `json:"electric_state_bytes"`
			SourceLatch uint32               `json:"source_monster_latch"`
			Return      int                  `json:"return"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(blob, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Rows) != 45 {
		t.Fatal("unexpected original integrated NPC fixture")
	}
	for _, row := range fixture.Rows {
		for _, mode := range []struct{ god, nilHP bool }{{}, {god: true}, {nilHP: true}} {
			t.Run(fmt.Sprintf("type-%d/subclass-%x/god-%t/nil-hp-%t", int32(row.Type), uint32(row.Subclass), mode.god, mode.nilHP), func(t *testing.T) {
				if mode.god {
					noxflags.SetEngine(noxflags.EngineGodMode)
				} else {
					noxflags.UnsetEngine(noxflags.EngineGodMode)
				}
				var pin runtime.Pinner
				defer pin.Unpin()
				var diagnostics bytes.Buffer
				srv.Log = slog.New(slog.NewTextHandler(&diagnostics, nil))
				target, _ := npcReflectLegacyObjects4E17B0(t, &pin)
				player, _ := npcReflectLegacyObjects4E17B0(t, &pin)
				if mode.nilHP {
					target.HealthData = nil
				}
				target.ObjSubClass = row.Subclass
				target.Damage = callback
				target.Buffs = 0
				player.UpdateDataMonster().PendingHitFrame = 0
				player.PreviousPosition = types.Ptf(32.5, -18.25)
				target.TeamVal.ID, player.TeamVal.ID = 2, 1
				target.DamageSource, target.DamageOrigin, target.DamageFrame = player, types.Ptf(29, 31), 77
				ud := target.UpdateDataMonster()
				ud.ArmorAbsorptionBits, ud.DamageCarryBits = math.Float32bits(.5), math.Float32bits(.25)
				ud.ElectricHitTicks, ud.ElectricHitPadding = 0x11, 0xab
				if len(row.Forward) > 1 || len(row.Electric) != 2 {
					t.Fatal("invalid original boundary/state vector")
				}
				wantHP := uint16(200)
				if len(row.Forward) != 0 {
					wantHP -= uint16(row.Forward[0])
				}
				result := objectDamageDispatchCallNative(target, player, player, 9, row.Type)
				if strings.Contains(diagnostics.String(), "not ported") {
					t.Fatal(diagnostics.String())
				}
				hpOK := target.HealthData == nil
				if !mode.nilHP {
					hpOK = target.HealthData != nil && target.HealthData.Cur == wantHP
				}
				if result != (row.Return != 0) || !hpOK || ud.DamageCarryBits != row.Carry || ud.LastHitKind != row.Marker || ud.LastHitCode != row.Kind || ud.StatusFlags != row.Status || ud.ElectricHitTicks != row.Electric[0] || ud.ElectricHitPadding != row.Electric[1] {
					t.Fatalf("C NPC result=%t HP-valid=%t want=%d carry=%x/%x marker=%d/%d kind=%d/%d status=%x/%x electric=%x,%x", result, hpOK, wantHP, ud.DamageCarryBits, row.Carry, ud.LastHitKind, row.Marker, ud.LastHitCode, row.Kind, ud.StatusFlags, row.Status, ud.ElectricHitTicks, ud.ElectricHitPadding)
				}
				if player.UpdateDataMonster().PendingHitFrame != row.SourceLatch {
					t.Fatal("source monster hit timestamp")
				}
				if len(row.Forward) == 0 {
					if target.PendingSyncMask != 0 || target.DamageSource != player || target.DamageOrigin != types.Ptf(29, 31) || target.DamageFrame != 77 {
						t.Fatal("immune NPC crossed attribution/HP boundary")
					}
				} else {
					wantSync := uint32(math.MaxUint32)
					if mode.nilHP {
						wantSync = 0
					}
					if target.PendingSyncMask != wantSync || target.DamageSource != player || target.DamageOrigin != player.PreviousPosition || target.DamageFrame != 1400 || target.DamageType != uint32(row.Type) {
						t.Fatal("monster-source NPC attribution/HP sync")
					}
				}
				runtime.KeepAlive(target)
				runtime.KeepAlive(player)
			})
		}
	}
}
