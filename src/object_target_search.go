package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// targetSearchArg4E6EA0 is the runtime counterpart of the ten-word search
// record. Source is a native-width reference to the object at PE32 offset 0x24.
type targetSearchArg4E6EA0[T comparable] struct {
	DirectionMask      uint32          // PE32 offset 0x00.
	RequireInteraction uint32          // PE32 offset 0x04.
	EnemiesOnly        uint32          // PE32 offset 0x08.
	AllowedClasses     object.Class    // PE32 offset 0x0C.
	ExcludedClasses    object.Class    // PE32 offset 0x10.
	AllowedSubclasses  object.SubClass // PE32 offset 0x14.
	ExcludedSubclasses object.SubClass // PE32 offset 0x18.
	AllowedFlags       object.Flags    // PE32 offset 0x1C.
	ExcludedFlags      object.Flags    // PE32 offset 0x20.
	Source             T               // PE32 offset 0x24.
}

type targetSearch4E6EA0Hooks[T comparable] struct {
	eachInCircle    func(types.Pointf, float32, func(T) bool)
	class           func(T) object.Class
	subClass        func(T) object.SubClass
	flags           func(T) object.Flags
	position        func(T) types.Pointf
	facingDirection func(T) int16
	sameTeam        func(T, T) bool
	playerStatus    func(T) uint32
	isEnemy         func(T, T) bool
	direction       func(types.Pointf, int16, types.Pointf) uint32
	canInteract     func(T, T, int) bool
}

// targetSearch4E6EA0 reproduces the setup at 004E6EA0. GAME.EXE rounds the
// squared radius through a float32 global before iteration and stores the
// source in the search record. The native implementation keeps both pieces of
// scratch state local while preserving those observable value semantics.
func targetSearch4E6EA0[T comparable](source T, radius float32, arg *targetSearchArg4E6EA0[T], h targetSearch4E6EA0Hooks[T]) T {
	if arg == nil {
		var zero T
		return zero
	}
	var nearestTarget T
	bestDistanceSquared := radius * radius
	arg.Source = source
	h.eachInCircle(h.position(source), radius, func(candidate T) bool {
		targetSearchCandidate4E6EF0(candidate, arg, &bestDistanceSquared, &nearestTarget, h)
		return true
	})
	return nearestTarget
}

// targetSearchCandidate4E6EF0 preserves the callback's short-circuit order.
// It reloads Source around calls that can change the search record and rounds
// each accepted squared distance through the original float32 scratch slot.
func targetSearchCandidate4E6EF0[T comparable](candidate T, arg *targetSearchArg4E6EA0[T], bestDistanceSquared *float32, nearestTarget *T, h targetSearch4E6EA0Hooks[T]) {
	if uint8(h.flags(candidate))&uint8(object.FlagDestroyed) != 0 {
		return
	}
	if h.sameTeam(candidate, arg.Source) {
		return
	}
	if h.class(candidate)&object.ClassPlayer != 0 && h.playerStatus(candidate)&1 != 0 {
		return
	}
	if arg.EnemiesOnly != 0 && !h.isEnemy(arg.Source, candidate) {
		return
	}

	source := arg.Source
	direction := h.direction(h.position(source), h.facingDirection(source), h.position(candidate))
	if direction&arg.DirectionMask == 0 {
		return
	}

	source = arg.Source
	if candidate == source {
		return
	}
	if arg.RequireInteraction != 0 && !h.canInteract(source, candidate, 0) {
		return
	}

	class := h.class(candidate)
	if class&arg.AllowedClasses == 0 || class&arg.ExcludedClasses != 0 {
		return
	}
	flags := h.flags(candidate)
	if flags&arg.AllowedFlags == 0 || flags&arg.ExcludedFlags != 0 {
		return
	}
	subClass := h.subClass(candidate)
	if subClass != 0 && (subClass&arg.AllowedSubclasses == 0 || subClass&arg.ExcludedSubclasses != 0) {
		return
	}

	// Both positions originate as float32. Convert before subtraction so the
	// differences and products are not prematurely rounded back to float32.
	source = arg.Source
	candidatePos := h.position(candidate)
	sourcePos := h.position(source)
	dx := float64(candidatePos.X) - float64(sourcePos.X)
	dy := float64(candidatePos.Y) - float64(sourcePos.Y)
	distanceSquared := dx*dx + dy*dy
	// GAME.EXE tests x87 C0 only. C0 is set for less-than and unordered, so
	// NaN in either operand selects this candidate. FSTP then rounds to float32.
	if !(distanceSquared >= float64(*bestDistanceSquared)) {
		*bestDistanceSquared = float32(distanceSquared)
		*nearestTarget = candidate
	}
}
