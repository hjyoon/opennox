package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
)

// MonsterArrowCollideData is the fixed-width eight-byte PE32 record read by
// GAME.EXE 004EB800. Arrow traps initialize both fields at 0054FB86.
type MonsterArrowCollideData struct {
	CoopDamage    int32 // PE32 +0x00. Selected by 004EB81E when the co-op flag is set.
	NonCoopDamage int32 // PE32 +0x04. Selected by 004EB822 when the co-op flag is clear.
}

// MonsterArrowCollideRuntime4EB800 supplies effects whose implementations
// remain above package server. Object and collide-data reads stay native-width
// inside MonsterArrowCollide4EB800.
type MonsterArrowCollideRuntime4EB800 struct {
	TraceHitPoint func() *ntype.Point32
	DamageMap     func(int32, int32, int32, object.DamageType, *Object)
	DelayedDelete func(*Object)
}

type monsterArrowCollideNativeDeps4EB800 struct {
	gameFlag      func(uint32) bool
	findParent    func(*Object) *Object
	targetDamage  func(*Object, *Object, *Object, int32, object.DamageType) int32
	tracePoint    func() *ntype.Point32
	damageMap     func(int32, int32, int32, object.DamageType, *Object)
	delayedDelete func(*Object)
}

func monsterArrowCollideNative4EB800(
	source, target *Object,
	collision *types.Pointf,
	deps monsterArrowCollideNativeDeps4EB800,
) {
	monsterArrowCollide4EB800(source, target, collision, monsterArrowCollideHooks4EB800[
		*Object,
		*MonsterArrowCollideData,
		*ntype.Point32,
	]{
		loadCollideData: func(obj *Object) *MonsterArrowCollideData {
			return (*MonsterArrowCollideData)(obj.CollideData)
		},
		gameFlag: deps.gameFlag,
		loadCoopDamage: func(data *MonsterArrowCollideData) int32 {
			return data.CoopDamage
		},
		loadNonCoopDamage: func(data *MonsterArrowCollideData) int32 {
			return data.NonCoopDamage
		},
		loadTargetFlags: func(obj *Object) uint32 {
			return uint32(obj.ObjFlags)
		},
		findParent: deps.findParent,
		targetDamage: func(target, parent, source *Object, damage int32, damageType uint32) int32 {
			return deps.targetDamage(target, parent, source, damage, object.DamageType(damageType))
		},
		tracePoint: deps.tracePoint,
		loadTraceY: func(point *ntype.Point32) int32 {
			return point.Y
		},
		loadTraceX: func(point *ntype.Point32) int32 {
			return point.X
		},
		damageMap: func(x, y, damage int32, damageType uint32, source *Object) {
			deps.damageMap(x, y, damage, object.DamageType(damageType), source)
		},
		delayedDelete: deps.delayedDelete,
	})
}

// MonsterArrowCollide4EB800 binds the registered collision callback to
// native-width Object and fixed-width MonsterArrowCollideData layouts.
func (s *Server) MonsterArrowCollide4EB800(
	source, target *Object,
	collision *types.Pointf,
	runtime MonsterArrowCollideRuntime4EB800,
) {
	monsterArrowCollideNative4EB800(source, target, collision, monsterArrowCollideNativeDeps4EB800{
		gameFlag: func(flag uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(flag))
		},
		findParent: (*Object).FindOwnerChainPlayer,
		targetDamage: func(target, parent, source *Object, damage int32, damageType object.DamageType) int32 {
			return callObjectDamageNativeResult(
				target.Damage,
				target,
				parent,
				source,
				damage,
				damageType,
			)
		},
		tracePoint:    runtime.TraceHitPoint,
		damageMap:     runtime.DamageMap,
		delayedDelete: runtime.DelayedDelete,
	})
}

var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(MonsterArrowCollideData{})]
	_ = [1]struct{}{}[unsafe.Offsetof(MonsterArrowCollideData{}.CoopDamage)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(MonsterArrowCollideData{}.NonCoopDamage)]
)
