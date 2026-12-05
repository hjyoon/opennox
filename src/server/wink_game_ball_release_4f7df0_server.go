package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

// ReleaseHeldGameBallRuntime4F7DF0 supplies services that remain owned by the
// root runtime. Object pointers stay native-width; only the original status
// arguments and the fixed-width object fields are narrowed.
type ReleaseHeldGameBallRuntime4F7DF0 struct {
	ApplyForce func(*Object, types.Pointf, float64)
	BallStatus func(uint8, uint16) int32
}

type releaseHeldGameBallNativeDeps4F7DF0 struct {
	loadTypeCache  func() uint32
	lookupType     func(string) uint32
	storeTypeCache func(uint32)
	applyForce     func(*Object, *Object, float32)
	clearOwner     func(*Object)
	audio          func(uint32, *Object, int32, uint32)
	ballStatus     func(uint8, uint16) int32
}

func releaseHeldGameBallNative4F7DF0(
	player *Object,
	deps releaseHeldGameBallNativeDeps4F7DF0,
) int32 {
	return releaseHeldGameBall4F7DF0(player, releaseHeldGameBallHooks4F7DF0[*Object]{
		loadTypeCache:  deps.loadTypeCache,
		lookupType:     deps.lookupType,
		storeTypeCache: deps.storeTypeCache,
		loadFirstOwned: func(owner *Object) *Object {
			return owner.OwnedFirst
		},
		loadTypeInd: func(obj *Object) uint16 {
			return obj.TypeInd
		},
		loadNextOwned: func(obj *Object) *Object {
			return obj.OwnedNext
		},
		loadFlags: func(obj *Object) uint32 {
			return uint32(obj.ObjFlags)
		},
		storeFlags: func(obj *Object, flags uint32) {
			obj.ObjFlags = object.Flags(flags)
		},
		applyForce: deps.applyForce,
		storeDamageSource: func(obj, value *Object) {
			obj.DamageSource = value
		},
		clearOwner: deps.clearOwner,
		audio:      deps.audio,
		ballStatus: deps.ballStatus,
	})
}

func releaseHeldGameBallServerDeps4F7DF0(
	s *Server,
	runtime ReleaseHeldGameBallRuntime4F7DF0,
) releaseHeldGameBallNativeDeps4F7DF0 {
	return releaseHeldGameBallNativeDeps4F7DF0{
		loadTypeCache: func() uint32 {
			return s.Types.fast.gameBallReleaseType_7535FC
		},
		lookupType: func(name string) uint32 {
			return uint32(s.Types.IndByID(name))
		},
		storeTypeCache: func(value uint32) {
			s.Types.fast.gameBallReleaseType_7535FC = value
		},
		applyForce: func(player, ball *Object, force float32) {
			runtime.ApplyForce(ball, player.WorldPosition, float64(force))
		},
		clearOwner: s.ObjClearOwner,
		audio: func(id uint32, obj *Object, kind int32, code uint32) {
			s.Audio.EventObj(sound.ID(id), obj, int(kind), code)
		},
		ballStatus: runtime.BallStatus,
	}
}

// ReleaseHeldGameBall4F7DF0 binds GAME.EXE 004F7DF0 to native-width Object
// fields and its private fixed-width type cache. It intentionally retains the
// original nil-player fault behavior after cache initialization.
func (s *Server) ReleaseHeldGameBall4F7DF0(
	player *Object,
	runtime ReleaseHeldGameBallRuntime4F7DF0,
) int32 {
	return releaseHeldGameBallNative4F7DF0(
		player,
		releaseHeldGameBallServerDeps4F7DF0(s, runtime),
	)
}
