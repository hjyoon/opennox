package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/sound"
)

type materialImpactGroup uint8

const (
	impactUnknown materialImpactGroup = iota
	impactFlesh
	impactWood
	impactMetal
	impactStone
	impactEarth
	impactDiamond
	impactGroupCount
)

// The rows are the material being hit and the columns are the source material.
// GAME.EXE 00532930 compares each material as a complete WORD.
var materialImpactSounds_532930 = [impactGroupCount][impactGroupCount]sound.ID{
	impactFlesh: {
		impactFlesh:   sound.SoundFleshHitFlesh,
		impactWood:    sound.SoundWoodHitFlesh,
		impactMetal:   sound.SoundMetalHitFlesh,
		impactStone:   sound.SoundStoneHitFlesh,
		impactDiamond: sound.SoundDiamondHitFlesh,
	},
	impactWood: {
		impactFlesh:   sound.SoundFleshHitWood,
		impactWood:    sound.SoundWoodHitWood,
		impactMetal:   sound.SoundMetalHitWood,
		impactStone:   sound.SoundStoneHitWood,
		impactDiamond: sound.SoundDiamondHitWood,
	},
	impactMetal: {
		impactFlesh:   sound.SoundFleshHitMetal,
		impactWood:    sound.SoundWoodHitMetal,
		impactMetal:   sound.SoundMetalHitMetal,
		impactStone:   sound.SoundStoneHitMetal,
		impactDiamond: sound.SoundDiamondHitMetal,
	},
	impactStone: {
		impactFlesh:   sound.SoundFleshHitStone,
		impactWood:    sound.SoundWoodHitStone,
		impactMetal:   sound.SoundMetalHitStone,
		impactStone:   sound.SoundStoneHitStone,
		impactDiamond: sound.SoundDiamondHitStone,
	},
	impactEarth: {
		impactFlesh:   sound.SoundFleshHitEarth,
		impactWood:    sound.SoundWoodHitEarth,
		impactMetal:   sound.SoundMetalHitEarth,
		impactStone:   sound.SoundStoneHitEarth,
		impactDiamond: sound.SoundDiamondHitEarth,
	},
	impactDiamond: {
		impactFlesh: sound.SoundDiamondHitFlesh,
		impactWood:  sound.SoundDiamondHitWood,
		impactMetal: sound.SoundDiamondHitMetal,
		impactStone: sound.SoundDiamondHitStone,
		// The original also plays the metal sample for diamond on diamond.
		impactDiamond: sound.SoundDiamondHitMetal,
	},
}

func materialImpactGroup_532930(material uint16) materialImpactGroup {
	switch object.Material(material) {
	case object.MaterialFlesh, object.MaterialCloth, object.MaterialAnimalHide:
		return impactFlesh
	case object.MaterialWood:
		return impactWood
	case object.MaterialMetal:
		return impactMetal
	case object.MaterialStone:
		return impactStone
	case object.MaterialEarth, object.MaterialSnow:
		return impactEarth
	case object.MaterialDiamond:
		return impactDiamond
	default:
		return impactUnknown
	}
}

func (s *Server) PlayMaterialImpact_532930(emitter *Object, targetMaterial, sourceMaterial uint16) {
	target := materialImpactGroup_532930(targetMaterial)
	source := materialImpactGroup_532930(sourceMaterial)
	if id := materialImpactSounds_532930[target][source]; id != sound.SoundNone {
		s.Audio.EventObj(id, emitter, 0, 0)
	}
}

func (s *Server) playBreakableMaterialHit_532EC0(emitter *Object, material uint16) {
	var id sound.ID
	switch object.Material(material) {
	case object.MaterialWood:
		id = sound.SoundHitWoodBreakable
	case object.MaterialMetal:
		id = sound.SoundHitMetalBreakable
	case object.MaterialStone:
		id = sound.SoundHitStoneBreakable
	case object.MaterialEarth, object.MaterialSnow:
		id = sound.SoundHitEarthBreakable
	case object.MaterialMagic:
		id = sound.SoundHitMagicBreakable
	default:
		return
	}
	s.Audio.EventObj(id, emitter, 0, 0)
}

func (s *Server) PlaySolidWallHit_532FE0(wallMaterial uint16, emitter *Object) int {
	if emitter != nil {
		s.PlayMaterialImpact_532930(emitter, wallMaterial, emitter.Material)
	}
	return 1
}

func (s *Server) PlayBreakableWallHit_533010(wallMaterial uint16, emitter *Object) int {
	if emitter != nil {
		s.playBreakableMaterialHit_532EC0(emitter, wallMaterial)
	}
	return 1
}

// PlayPlayerDamageSound_5328B0 follows the inventory order used by GAME.EXE
// 005328B0, including breastplates that are in the inventory without being
// equipped.
func PlayPlayerDamageSound_5328B0(player, source *Object) int {
	if source == nil {
		return 1
	}
	s := player.Server()
	material := uint16(object.MaterialFlesh)
	for armor := player.InvFirstItem; armor != nil; armor = armor.InvNextItem {
		if !armor.Class().Has(object.ClassArmor) || !armor.SubClass().AsArmor().Has(object.ArmorBreastplate) {
			continue
		}
		if s.Modif.ItemHasMaterial7Modifier_4133D0(armor) {
			material = uint16(object.MaterialDiamond)
		} else if armor.Material > material {
			material = armor.Material
		}
	}
	s.PlayMaterialImpact_532930(player, material, source.Material)
	return 1
}

func Nox_xxx_soundDefaultDamageSound_532E20(target *Object, source *Object) int {
	if target != nil && target.Class().HasAny(object.ClassWeapon|object.ClassWand) && target.InvHolder != nil {
		return 1
	}
	if source == nil || source.Material == uint16(object.MaterialNone) ||
		!usesMaterialDamageSound_532F70(object.DamageType(target.DamageType)) {
		return 1
	}
	s := target.Server()
	health := target.HealthData
	if health != nil && health.Max != 0 && usesBreakableObjectHit_532FB0(target.Material) {
		s.playBreakableMaterialHit_532EC0(target, target.Material)
		return 1
	}
	s.PlayMaterialImpact_532930(target, target.Material, source.Material)
	return 1
}

func usesMaterialDamageSound_532F70(damageType object.DamageType) bool {
	switch damageType {
	case object.DamageBlade, object.DamageCrush, object.DamageImpale, object.DamageClaw, object.DamageImpact:
		return true
	default:
		return false
	}
}

func usesBreakableObjectHit_532FB0(material uint16) bool {
	switch object.Material(material) {
	case object.MaterialWood, object.MaterialStone, object.MaterialEarth:
		return true
	default:
		return false
	}
}
