package server

import (
	"math"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// ObjectDispatchNativeRuntime519410 binds the original child calls. The raw
// result byte depends on their full return words.
type ObjectDispatchNativeRuntime519410 struct {
	ReportFriendChange func(recipientIndex int32, worldObject *Object, addFriend uint32) uint32
	HasOwner           func(worldObject, recipient *Object) uint32
	HasGameFlag        func(gameFlag uint32) uint32
	MinimapTracks      func(recipientIndex int32, worldObject *Object) uint32
	TraceSightRay      func(endpoints [4]uint32, hitPositionPointer, hitGridPointer, traceFlags int32) uint32
	SendImmobileState  func(recipient *Object, recipientIndex int32, worldObject *Object) uint32
	SendComplexMonster func(recipientIndex int32, monster *Object, reportHealth int32) uint32
	SendPlayer         func(recipient, playerUnit *Object, updateStream, reportHealth int32) uint32
	SendPhantom        func(recipientIndex int32, worldObject *Object) uint32
	SendSimple         func(recipientIndex int32, worldObject *Object) uint32
	SendSpecialReports func(recipient, worldObject *Object) uint32
	SendOutOfSight     func(recipientIndex int32, worldObject *Object) uint32
	SendInShadows      func(recipientIndex int32, worldObject *Object) uint32
}

// ObjectDispatchNative519410 selects visibility and packet types at GAME.EXE
// PE32 file offset 0x119410. Its two results carry the original AL byte and
// whether the object sender reported success.
func ObjectDispatchNative519410(recipient, worldObject *Object, runtime ObjectDispatchNativeRuntime519410) (byte, bool) {
	recipientUpdate := (*PlayerUpdateData)(recipient.UpdateData)
	recipientIndex := int32(recipientUpdate.Player.PlayerInd)
	initialFlags := worldObject.ObjFlags
	resultByte := byte(initialFlags)
	if initialFlags.Has(object.FlagDestroyed) || worldObject.ObjClass.Has(object.ClassClientPredict) {
		return resultByte, false
	}
	recipientBit := uint32(1) << (uint32(recipientIndex) & 31)
	if worldObject != recipient && worldObject.FriendListDirtyMask&recipientBit != 0 {
		var addFriend uint32
		if worldObject.FriendListPlayerMask&recipientBit != 0 {
			addFriend = 1
		}
		runtime.ReportFriendChange(recipientIndex, worldObject, addFriend)
		resultByte = byte(^recipientBit)
		worldObject.FriendListDirtyMask &^= recipientBit
	}
	if worldObject.PendingSyncMask&recipientBit == 0 && !worldObject.ObjClass.Has(object.ClassMissile) {
		return resultByte, false
	}
	if worldObject.ObjFlags.Has(object.FlagOwnerVisible) &&
		runtime.HasOwner(worldObject, recipient) == 0 && runtime.HasGameFlag(uint32(noxflags.GameModeCoopTeam)) == 0 {
		return 0, false
	}
	visibilityWord := objectVisibilityWord_5194D6(recipientUpdate, recipientIndex, worldObject, runtime)
	if visibilityWord == 0 {
		if worldObject.KnownPlayerMask&recipientBit == 0 {
			return 0, false
		}
		if worldObject.ObjClass.HasAny(object.MaskUnits) {
			runtime.SendOutOfSight(recipientIndex, worldObject)
		} else {
			runtime.SendInShadows(recipientIndex, worldObject)
		}
		worldObject.PendingSyncMask |= recipientBit
		worldObject.KnownPlayerMask &^= recipientBit
		return byte(worldObject.KnownPlayerMask), false
	}
	if worldObject.KnownPlayerMask&recipientBit != 0 {
		if worldObject.XStatusFlags&objectXStatusClientBallistic != 0 {
			return byte(visibilityWord), false
		}
	} else if reportFlags := worldObject.RecipientSyncFlags[recipientIndex]; reportFlags&ObjectSyncBaselineMask != 0 {
		worldObject.RecipientSyncFlags[recipientIndex] = reportFlags | (reportFlags&ObjectSyncBaselineMask)<<ObjectSyncPendingShift
	}
	sendResult := sendVisibleObjectState_5195A5(recipient, recipientIndex, worldObject, runtime)
	resultByte = byte(runtime.SendSpecialReports(recipient, worldObject))
	if sendResult != 0 {
		worldObject.PendingSyncMask &^= recipientBit
		worldObject.KnownPlayerMask |= recipientBit
		resultByte = byte(worldObject.KnownPlayerMask)
	}
	return resultByte, sendResult != 0
}

// GAME.EXE 005194D6 reloads the recipient from the cached update and saves
// the ray endpoints before the minimap lookup. PE32 file offset 0x1194D6.
func objectVisibilityWord_5194D6(recipientUpdate *PlayerUpdateData, recipientIndex int32, worldObject *Object, runtime ObjectDispatchNativeRuntime519410) uint32 {
	recipient := recipientUpdate.Player
	sightEndpoints := [4]uint32{
		math.Float32bits(recipient.ViewCenterPos.X), math.Float32bits(recipient.ViewCenterPos.Y),
		math.Float32bits(worldObject.WorldPosition.X), math.Float32bits(worldObject.WorldPosition.Y),
	}
	class := worldObject.ObjClass
	if class.HasAny(ObjectMapSyncClasses) {
		return uint32(class)
	}
	if tracked := runtime.MinimapTracks(recipientIndex, worldObject); tracked != 0 {
		return tracked
	}
	const sightTraceFlags = MapTraceIncludeDoors | MapTraceIgnoreWindows | MapTraceSightBlockingWallsOnly
	return runtime.TraceSightRay(sightEndpoints, 0, 0, int32(sightTraceFlags))
}

// GAME.EXE 005195A5 chooses the sender from the current class word.
// PE32 file offset 0x1195A5.
func sendVisibleObjectState_5195A5(recipient *Object, recipientIndex int32, worldObject *Object, runtime ObjectDispatchNativeRuntime519410) uint32 {
	class := worldObject.ObjClass
	switch {
	case class.Has(object.ClassImmobile):
		return runtime.SendImmobileState(recipient, recipientIndex, worldObject)
	case class.Has(object.ClassComplex) && class.Has(object.ClassMonster):
		return runtime.SendComplexMonster(recipientIndex, worldObject, 1)
	case class.Has(object.ClassComplex) && class.Has(object.ClassPlayer):
		return runtime.SendPlayer(recipient, worldObject, 1, 1)
	case class.Has(object.ClassComplex):
		return runtime.SendPhantom(recipientIndex, worldObject)
	case class.Has(object.ClassSimple):
		return runtime.SendSimple(recipientIndex, worldObject)
	}
	worldObject.PendingSyncMask = 0
	return 0
}
