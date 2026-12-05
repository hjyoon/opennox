package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

func objectReplayChecksumNative4E7700(obj *server.Object) uint32 {
	var in objectReplayChecksumInput4E7700
	// Keep these assignments in the original object-field load order. Named
	// fields make the same contract valid for both native pointer widths.
	in.teamID = uint8(obj.TeamVal.ID)
	in.typeInd = obj.TypeInd
	in.scriptID = obj.ScriptIDVal
	in.posXBits = math.Float32bits(obj.WorldPosition.X)
	in.extent = obj.Extent
	in.netCode = obj.NetCode
	in.xStatusFlags = obj.XStatusFlags
	in.objFlags = uint32(obj.ObjFlags)
	in.posYBits = math.Float32bits(obj.WorldPosition.Y)
	in.newPosXBits = math.Float32bits(obj.NextPosition.X)
	in.newPosYBits = math.Float32bits(obj.NextPosition.Y)
	in.prevPosXBits = math.Float32bits(obj.PreviousPosition.X)
	in.prevPosYBits = math.Float32bits(obj.PreviousPosition.Y)
	in.velXBits = math.Float32bits(obj.HorizontalVelocity.X)
	in.velYBits = math.Float32bits(obj.HorizontalVelocity.Y)
	in.forceXBits = math.Float32bits(obj.MovementForce.X)
	in.forceYBits = math.Float32bits(obj.MovementForce.Y)
	in.externalAccelXBits = math.Float32bits(obj.ExternalAccel.X)
	in.externalAccelYBits = math.Float32bits(obj.ExternalAccel.Y)
	in.zBits = math.Float32bits(obj.Elevation)
	in.verticalSpeedBits = math.Float32bits(obj.VerticalSpeed)
	in.direction1 = int16(obj.FacingDirection)
	in.direction2 = int16(obj.NextFacingDirection)
	in.pendingSyncMask = obj.PendingSyncMask
	in.knownPlayerMask = obj.KnownPlayerMask
	in.stateFrame = obj.StateFrame
	in.syncAnimFrame = obj.SyncAnimFrame
	in.lifetimeStartFrame = obj.LifetimeStartFrame
	in.massBits = math.Float32bits(obj.Mass)
	in.buffs = obj.Buffs
	in.outerRectVisitGeneration = obj.RectVisitGenerations[0]
	if health := obj.HealthData; health != nil {
		in.healthPresent = true
		in.healthMax = health.Max
		in.healthBaseline = health.Baseline
		in.healthCur = health.Cur
	}
	return objectReplayChecksum4E7700(in)
}

// ObjectReplayNoop_4E76F0 is the original one-byte no-op callback.
func ObjectReplayNoop_4E76F0(*server.Object) {}

// ObjectReplayChecksum_4E7700 returns the replay checksum for one object.
//
// The pass at 004E76C0 discards the accumulated checksum, but the original
// still performs each object read. Keep this call boundary so those reads and
// their possible fault remain observable to the traversal.
//
//go:noinline
func ObjectReplayChecksum_4E7700(obj *server.Object) uint32 {
	return objectReplayChecksumNative4E7700(obj)
}

func objectReplayChecksumPassNative4E76C0(first func() *server.Object) *server.Object {
	return objectReplayChecksumPass4E76C0(objectReplayChecksumPassHooks4E76C0[*server.Object]{
		first:    first,
		noop:     ObjectReplayNoop_4E76F0,
		checksum: ObjectReplayChecksum_4E7700,
		next: func(obj *server.Object) *server.Object {
			return obj.Next()
		},
	})
}
