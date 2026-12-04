package server

import (
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

// SparkUpdateData is the fixed-width 16-byte record allocated for SparkUpdate.
// SparkInit initializes both lifetime fields, SparkUpdate decrements the
// remaining lifetime, and SparkCollide consumes Kind.
type SparkUpdateData struct {
	LifetimeInitial   uint32 // PE32 +0x00. Initialized by 0054FDD0.
	LifetimeRemaining uint32 // PE32 +0x04. Initialized by 0054FDD2 and decremented by 0053ADD2.
	Reserved08        uint32 // PE32 +0x08.
	Kind              uint32 // PE32 +0x0C. Initialized by 0054FDD5 and read by 004EA30C.
}

// SparkCollideRuntime4EA300 supplies the legacy-owned map and deletion effects
// shared with WallReflectCollide. Native object, update-data, audio, and
// priority-message state remain inside the server adapter.
type SparkCollideRuntime4EA300 struct {
	WallReflect WallReflectCollideRuntime4E9D80
}

type sparkCollideNativeDeps4EA300 struct {
	wallReflect     func(*Object, *Object, *types.Pointf)
	audio           func(uint32, *Object)
	delayedDelete   func(*Object)
	priorityMessage func(*Object, string)
}

func sparkCollideNative4EA300(
	source, target *Object,
	collision *types.Pointf,
	deps sparkCollideNativeDeps4EA300,
) {
	sparkCollide4EA300(source, target, collision, sparkCollideHooks4EA300[
		*Object,
		*types.Pointf,
		*SparkUpdateData,
	]{
		loadUpdateData: func(obj *Object) *SparkUpdateData {
			return (*SparkUpdateData)(obj.UpdateData)
		},
		loadKind: func(data *SparkUpdateData) uint32 {
			return data.Kind
		},
		wallReflect:   deps.wallReflect,
		audio:         deps.audio,
		delayedDelete: deps.delayedDelete,
		loadSlowCount: func(obj *Object) uint8 {
			return obj.SlowStacks
		},
		loadClassLow: func(obj *Object) uint8 {
			return uint8(obj.ObjClass)
		},
		storeSlowCount: func(obj *Object, count uint8) {
			obj.SlowStacks = count
		},
		storeSlowTimer: func(obj *Object, timer uint16) {
			obj.StatusTimer = timer
		},
		priorityMessage: deps.priorityMessage,
	})
}

func sparkCollideServerDeps4EA300(
	s *Server,
	runtime SparkCollideRuntime4EA300,
) sparkCollideNativeDeps4EA300 {
	wallDeps := wallReflectNativeDeps4E9D80(s, runtime.WallReflect)
	return sparkCollideNativeDeps4EA300{
		wallReflect: func(source, target *Object, collision *types.Pointf) {
			wallReflectCollideNative4E9D80(source, target, collision, wallDeps)
		},
		audio: func(id uint32, obj *Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		delayedDelete: runtime.WallReflect.DelayedDelete,
		priorityMessage: func(obj *Object, message string) {
			s.NetPriMsgToPlayer(obj, strman.ID(message), 0)
		},
	}
}

// SparkCollide4EA300 binds the original callback to native Object pointers,
// the fixed-width Spark update record, and the restored WallReflect callback.
func (s *Server) SparkCollide4EA300(
	source, target *Object,
	collision *types.Pointf,
	runtime SparkCollideRuntime4EA300,
) {
	sparkCollideNative4EA300(source, target, collision, sparkCollideServerDeps4EA300(s, runtime))
}

var (
	_ = [1]struct{}{}[16-unsafe.Sizeof(SparkUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(SparkUpdateData{}.LifetimeInitial)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(SparkUpdateData{}.LifetimeRemaining)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(SparkUpdateData{}.Reserved08)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(SparkUpdateData{}.Kind)]
)
