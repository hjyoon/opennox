package server

import (
	"math"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

type questNecroSpawnHooks51A7A0[O, D comparable, U, H, T, P any] struct {
	newObject       func(string) O
	healthScale     func() float64
	loadUpdate      func(O) U
	loadDefinition  func(U) D
	loadQuestHealth func(D) int32
	loadType        func(O) uint16
	lookupType      func(uint16) T
	loadTypeHealth  func(T) H
	loadHealth      func(O) H
	loadCurrent     func(H) uint16
	loadMaximum     func(H) uint16
	setHP           func(O, uint16)
	storeMaximum    func(H, uint16)
	storeAI         func(U, uint32, uint32)
	loadPosition    func() P
	createAt        func(O, P)
	stage           func() uint32
	activateReward  func(O, uint32) O
	inventoryPut    func(O, O, int32)
	freeObject      func(O)
}

// questMinionHealth51A7A0 uses the startup 53-bit multiply without spilling
// before the signed QWORD conversion for current HP. Maximum HP converts the
// separate binary32 spill through 00419A70. Both conversions truncate toward
// zero, and the setters retain the low word.
func questMinionHealth51A7A0(base int32, scale float32) (current, maximum uint16) {
	product := legacycrt.Mul53TowardZero(float64(base), float64(scale))
	if product >= -0x1p63 && product < 0x1p63 {
		current = uint16(int64(product))
	}
	maximum = uint16(netFXTruncateSignedDWORD419A70(legacycrt.Float32TowardZero(product)))
	return current, maximum
}

// questNecroSpawn51A7A0 is GAME.EXE 0051A7A0, including the scale read after
// failed allocation, unordered scale clamp, cached update pointer, live health
// reloads after HP callbacks, late position read and one stage+2 reward.
func questNecroSpawn51A7A0[O, D comparable, U, H, T, P any](h questNecroSpawnHooks51A7A0[O, D, U, H, T, P]) {
	unit := h.newObject("Necromancer")
	scale := legacycrt.Float32TowardZero(h.healthScale())
	var zero O
	if unit == zero {
		return
	}
	update := h.loadUpdate(unit)
	definition := h.loadDefinition(update)
	var zeroDefinition D
	var base int32
	if definition != zeroDefinition {
		base = h.loadQuestHealth(definition)
	} else {
		base = int32(h.loadMaximum(h.loadTypeHealth(h.lookupType(h.loadType(unit)))))
	}
	// FCOM's C0 bit is set for both less-than and unordered operands.
	if scale < 1 || math.IsNaN(float64(scale)) {
		scale = 1
	}
	current, maximum := questMinionHealth51A7A0(base, scale)
	h.setHP(unit, current)
	h.storeMaximum(h.loadHealth(unit), maximum)
	if h.loadCurrent(h.loadHealth(unit)) == 0 {
		h.setHP(unit, 1)
	}
	health := h.loadHealth(unit)
	if h.loadMaximum(health) == 0 {
		h.storeMaximum(health, 1)
	}
	h.storeAI(update, 340, 4)
	h.storeAI(update, 411, 0x10000000)
	h.storeAI(update, 423, 0x10000000)
	h.storeAI(update, 326, 0x3f547ae1)
	h.storeAI(update, 510, 1)
	h.storeAI(update, 410, 0x08000000)
	h.storeAI(update, 444, 0x20000000)
	h.storeAI(update, 415, 0x40000000)
	h.createAt(unit, h.loadPosition())
	marker := h.newObject("RewardMarker")
	if marker == zero {
		return
	}
	if reward := h.activateReward(marker, h.stage()+2); reward != zero {
		h.inventoryPut(unit, reward, 0)
	}
	h.freeObject(marker)
}
