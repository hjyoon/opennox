package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	qualifiedScriptNameBufferOffset_8340E0 = 2489164
)

var scriptCallbackQualifyCall542BF0 = scriptCallbackQualifyNative542BF0

var scriptCallbackSetCall509120 = func(object *server.Object, event int, name string) {
	GetServer().S().NoxScriptVM.SetObjectScriptCallback_509120(object, event, name)
}

func writeQualifiedScriptName(name string, limit int) *byte {
	// Both entries use the same 256-byte C return buffer. Keep the bytes
	// written after the error string's NUL within that buffer.
	buf := memmap.Slice(0x5D4594, qualifiedScriptNameBufferOffset_8340E0)[:256]
	alloc.StrCopyZero(buf, name)
	if len(name) >= limit {
		alloc.StrCopy(buf, scriptCallbackError542BF0)
	}
	return &buf[0]
}

func scriptCallbackObjectKindNative542BF0(object *server.Object, world *server.Server) scriptCallbackObjectKind542BF0 {
	typ := world.Types.ByInd(int(object.TypeInd))
	if typ == nil {
		panic("sub_542BF0: object type is nil")
	}
	switch typ.XferFunc() {
	case objectXferIDs.Trigger:
		return scriptCallbackObjectTrigger542BF0
	case objectXferIDs.Monster:
		return scriptCallbackObjectMonster542BF0
	case objectXferIDs.Hole:
		return scriptCallbackObjectHole542BF0
	case objectXferIDs.MonsterGenerator:
		return scriptCallbackObjectGenerator542BF0
	default:
		return scriptCallbackObjectUnknown542BF0
	}
}

func scriptCallbackQualifyNative542BF0(placementOrdinal, offsetX, offsetY int32) {
	scriptCallbackQualifyInWorld_542BF0(placementOrdinal, offsetX, offsetY, nil)
}

func scriptCallbackQualifyInWorld_542BF0(placementOrdinal, offsetX, offsetY int32, world *server.Server) {
	srv := mapgenServerInWorld(world)
	storeCallback := scriptCallbackSetCall509120
	if world != nil {
		storeCallback = world.NoxScriptVM.SetObjectScriptCallback_509120
	}
	scriptCallbackQualify542BF0(placementOrdinal, offsetX, offsetY, scriptCallbackQualifyHooks542BF0[
		*mapStagedObject,
		*server.Waypoint,
	]{
		firstObject: func() *mapStagedObject {
			return *stagedObjectHeadInWorld(world)
		},
		nextObject: func(node *mapStagedObject) *mapStagedObject {
			return node.Next
		},
		loadObjectFlags: func(node *mapStagedObject) uint32 {
			return uint32(node.Object.ObjFlags)
		},
		storeObjectFlags: func(node *mapStagedObject, flags uint32) {
			node.Object.ObjFlags = object.Flags(flags)
		},
		loadObjectID: func(node *mapStagedObject) (string, bool) {
			object := node.Object
			if object.IDPtr == nil {
				return "", false
			}
			return object.ID(), true
		},
		storeObjectID: func(node *mapStagedObject, value string) {
			node.Object.SetQualifiedMapID(value)
		},
		loadCallbackName: func(node *mapStagedObject, event int) (string, bool) {
			return srv.NoxScriptVM.ObjectScriptCallbackName_508CB0(
				node.Object, event,
			)
		},
		objectKind: func(node *mapStagedObject) scriptCallbackObjectKind542BF0 {
			return scriptCallbackObjectKindNative542BF0(node.Object, srv)
		},
		storeCallbackName: func(node *mapStagedObject, event int, name string) {
			storeCallback(node.Object, event, name)
		},
		firstWaypoint: func() *server.Waypoint {
			return srv.WPs.First()
		},
		nextWaypoint: func(waypoint *server.Waypoint) *server.Waypoint {
			return waypoint.Next()
		},
		loadWaypointFlags: func(waypoint *server.Waypoint) uint32 {
			return waypoint.Flags
		},
		storeWaypointFlags: func(waypoint *server.Waypoint, flags uint32) {
			waypoint.Flags = flags
		},
		loadWaypointName: func(waypoint *server.Waypoint) string {
			return waypoint.Name()
		},
		storeWaypointName: func(waypoint *server.Waypoint, name string) {
			waypoint.SetName(name)
		},
	})
}
