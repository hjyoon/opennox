package server

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

// GameBallUpdateData4EA800 is the BallUpdate record read through PE32 Object
// +0x2EC at 004EA874 and 0053DF49. It occupies 32 bytes in PE32 and 40 bytes
// on 64-bit hosts.
type GameBallUpdateData4EA800 struct {
	LastCarrier           *Object // PE32 +0x00. Recorded at 004EB9D8 and used for goal credit at 004EA8B1.
	LastCarrierTeamID     uint32  // PE32 +0x04. Zero-extended team ID written at 004EB9DD.
	LastActiveMillis      uint64  // PE32 +0x08. Written on reset at 0041800B/13, on scoring at 004EAA5B/60 and while held at 0053E09B/9E.
	LastCarrierFrame      uint32  // PE32 +0x10. Written at 004EB9E6 and read at 0053DFCA for the possession limit.
	PossessionLimitFrames uint32  // PE32 +0x14. FlagballPossDuration, initialized at 00418028.
	CarrierClearSpeed     float32 // PE32 +0x18. FlagballResetVel, read at 0053E168 to clear the last carrier of an unheld ball.
	Reserved              uint32  // PE32 +0x1C.
}

const gameBallUpdateNativeWord4EA800 = unsafe.Sizeof(uintptr(0))

var (
	_ = [1]struct{}{}[24+2*gameBallUpdateNativeWord4EA800-unsafe.Sizeof(GameBallUpdateData4EA800{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(GameBallUpdateData4EA800{}.LastCarrier)]
	_ = [1]struct{}{}[gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.LastCarrierTeamID)]
	_ = [1]struct{}{}[2*gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.LastActiveMillis)]
	_ = [1]struct{}{}[8+2*gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.LastCarrierFrame)]
	_ = [1]struct{}{}[12+2*gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.PossessionLimitFrames)]
	_ = [1]struct{}{}[16+2*gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.CarrierClearSpeed)]
	_ = [1]struct{}{}[20+2*gameBallUpdateNativeWord4EA800-unsafe.Offsetof(GameBallUpdateData4EA800{}.Reserved)]
)

// FlagBallGoalRuntime4EA800 supplies effects that are still owned by the
// legacy/root runtime. Object, update-data, Player, Team, list and vector fields
// stay native-width inside the server adapter.
type FlagBallGoalRuntime4EA800 struct {
	GameData         func(uint32) uint16
	ObserverMode     func() uint32
	ObserverUpdate   func(*Player, *Player)
	InformScore      func(uint32, uint32, uint32)
	SetGameFlags     func(uint32)
	FlagBallWinner   func(*Team)
	ChangeObjectTeam func(*ObjectTeam, uint32)
	Ticks            func() uint64
	MoveTo           func(*Object, types.Pointf)
	BallStatus       func(uint8, uint16) int32
}

type flagBallGoalNativeDeps4EA800 struct {
	loadBallCache     func() uint32
	lookupType        func(string) uint32
	storeBallCache    func(uint32)
	unitIsGameBall    func(*Object) int32
	gameData          func(uint32) uint16
	teamByID          func(uint8) *Team
	nextTeam          func(*Team) *Team
	firstTeam         func() *Team
	reportPlayerScore func(*Object)
	changeTeamScore   func(*Team, int32)
	observerMode      func() uint32
	observerUpdate    func(*Player, *Player)
	audio             func(uint32, *Object)
	informScore       func(uint32, uint32, uint32)
	pointFX           func(uint32, types.Pointf)
	setGameFlags      func(uint32)
	flagBallWinner    func(*Team)
	loadStartCache    func() uint32
	storeStartCache   func(uint32)
	firstObject       func() *Object
	nextObject        func(*Object) *Object
	randomInt         func(int32, int32) int32
	clearOwner        func(*Object)
	recordCarrier     func(*Object, *Object)
	changeObjectTeam  func(*ObjectTeam, uint32)
	setHPMax          func(*Object)
	ticks             func() uint64
	moveTo            func(*Object, types.Pointf)
	ballStatus        func(uint8, uint16) int32
}

func handleFlagBallGoalCollisionNative_4EA800(
	source, target *Object,
	collision *types.Pointf,
	deps flagBallGoalNativeDeps4EA800,
) {
	handleFlagBallGoalCollision_4EA800(source, target, collision,
		flagBallGoalHooks4EA800[*Object, unsafe.Pointer, *Team, *Player]{
			loadBallCache:  deps.loadBallCache,
			lookupType:     deps.lookupType,
			storeBallCache: deps.storeBallCache,
			loadClassLow: func(obj *Object) uint8 {
				return uint8(obj.ObjClass)
			},
			unitIsGameBall: deps.unitIsGameBall,
			firstOwned: func(obj *Object) *Object {
				return obj.OwnedFirst
			},
			nextOwned: func(obj *Object) *Object {
				return obj.OwnedNext
			},
			loadTypeInd: func(obj *Object) uint16 {
				return obj.TypeInd
			},
			loadUpdate: func(obj *Object) unsafe.Pointer {
				return obj.UpdateData
			},
			loadLastCarrier: func(update unsafe.Pointer) *Object {
				return (*GameBallUpdateData4EA800)(update).LastCarrier
			},
			loadFlagsLow: func(obj *Object) uint8 {
				return uint8(obj.ObjFlags)
			},
			storeLastCarrier: func(update unsafe.Pointer, carrier *Object) {
				(*GameBallUpdateData4EA800)(update).LastCarrier = carrier
			},
			loadTeamID: func(obj *Object) uint8 {
				return uint8(obj.TeamVal.ID)
			},
			teamByID:  deps.teamByID,
			nextTeam:  deps.nextTeam,
			firstTeam: deps.firstTeam,
			loadTeamIDValue: func(team *Team) uint8 {
				return uint8(team.IDVal)
			},
			gameData: deps.gameData,
			changeScore: func(obj *Object, delta int32) {
				if uint8(obj.ObjClass)&uint8(object.ClassPlayer) != 0 {
					update := (*PlayerUpdateData)(obj.UpdateData)
					update.Player.Score += delta
				}
			},
			reportPlayerScore: deps.reportPlayerScore,
			loadTeamScore:     func(team *Team) int32 { return int32(team.Score) },
			changeTeamScore:   deps.changeTeamScore,
			observerMode:      deps.observerMode,
			playerFromUpdate: func(update unsafe.Pointer) *Player {
				return (*PlayerUpdateData)(update).Player
			},
			observerUpdate: deps.observerUpdate,
			audio:          deps.audio,
			loadNetCode: func(obj *Object) uint32 {
				return obj.NetCode
			},
			informScore: deps.informScore,
			pointFX: func(code uint32, obj *Object) {
				deps.pointFX(code, obj.WorldPosition)
			},
			setGameFlags:    deps.setGameFlags,
			flagBallWinner:  deps.flagBallWinner,
			loadStartCache:  deps.loadStartCache,
			storeStartCache: deps.storeStartCache,
			firstObject:     deps.firstObject,
			nextObject:      deps.nextObject,
			randomInt:       deps.randomInt,
			clearOwner:      deps.clearOwner,
			recordCarrier:   deps.recordCarrier,
			changeObjectTeam: func(obj *Object, netCode uint32) {
				deps.changeObjectTeam(&obj.TeamVal, netCode)
			},
			setHPMax: deps.setHPMax,
			ticks:    deps.ticks,
			storeLastActiveMillis: func(update unsafe.Pointer, ticks uint64) {
				(*GameBallUpdateData4EA800)(update).LastActiveMillis = ticks
			},
			moveToMarker: func(ball, marker *Object) {
				deps.moveTo(ball, marker.WorldPosition)
			},
			ballStatus: func(state, netCode uint32) {
				deps.ballStatus(uint8(state), uint16(netCode))
			},
			clearMotion: func(obj *Object) {
				obj.HorizontalVelocity.X = 0
				obj.HorizontalVelocity.Y = 0
				obj.MovementForce.X = 0
				obj.ExternalAccel.Y = 0
			},
		},
	)
}

func flagPickupBallUnitIsGameBall4EA800(s *Server, owner *Object) int32 {
	typeInd := uint32(s.Types.GameBallID())
	for obj := owner.OwnedFirst; obj != nil; obj = obj.OwnedNext {
		if uint32(obj.TypeInd) == typeInd {
			return 1
		}
	}
	return 0
}

// flagPickupBallSetHPMax4EE6F0 is the exact GameBall specialization of
// GAME.EXE 004EE6F0: GameBall is neither a player nor a monster and is no
// longer inventory-held at this call site, so the generic routine reduces to
// synchronization followed by Cur=Max and Field2=Cur.
func flagPickupBallSetHPMax4EE6F0(ball *Object) {
	unitHPSetOnMaxNative4EE6F0(ball, unitHPSetOnMaxNativeDeps4EE6F0{
		setHP: func(ball *Object, value uint16) {
			ball.NeedSync()
			ball.HealthData.Cur = value
		},
		informOwner: func(*Object) {},
	})
}

func flagBallGoalServerDeps4EA800(
	s *Server,
	runtime FlagBallGoalRuntime4EA800,
) flagBallGoalNativeDeps4EA800 {
	return flagBallGoalNativeDeps4EA800{
		loadBallCache: func() uint32 {
			return s.Types.fast.flagGoalGameBallType_75328C
		},
		lookupType: func(name string) uint32 {
			return uint32(s.Types.IndByID(name))
		},
		storeBallCache: func(ind uint32) {
			s.Types.fast.flagGoalGameBallType_75328C = ind
		},
		unitIsGameBall: func(owner *Object) int32 {
			return flagPickupBallUnitIsGameBall4EA800(s, owner)
		},
		gameData: runtime.GameData,
		teamByID: func(id uint8) *Team {
			return s.Teams.ByID(TeamID(id))
		},
		nextTeam:          s.Teams.Next,
		firstTeam:         s.Teams.First,
		reportPlayerScore: s.ReportPlayerScore_4D8EF0,
		changeTeamScore: func(team *Team, score int32) {
			s.SetTeamScore_419090(team, int(score))
		},
		observerMode:   runtime.ObserverMode,
		observerUpdate: runtime.ObserverUpdate,
		audio: func(id uint32, obj *Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		informScore: runtime.InformScore,
		pointFX: func(code uint32, pos types.Pointf) {
			s.SendPointFX_522FF0(netmsg.Op(code), pos)
		},
		setGameFlags:   runtime.SetGameFlags,
		flagBallWinner: runtime.FlagBallWinner,
		loadStartCache: func() uint32 {
			return s.Types.fast.flagGoalStartMarkerType_753288
		},
		storeStartCache: func(ind uint32) {
			s.Types.fast.flagGoalStartMarkerType_753288 = ind
		},
		firstObject: s.Objs.First,
		nextObject: func(obj *Object) *Object {
			return obj.Next()
		},
		randomInt: func(minimum, maximum int32) int32 {
			return int32(s.Rand.Logic.IntClamp(int(minimum), int(maximum)))
		},
		clearOwner: s.ObjClearOwner,
		recordCarrier: func(ball, target *Object) {
			s.RecordGameBallCarrier_4EB9B0(ball, target)
		},
		changeObjectTeam: runtime.ChangeObjectTeam,
		setHPMax:         flagPickupBallSetHPMax4EE6F0,
		ticks:            runtime.Ticks,
		moveTo:           runtime.MoveTo,
		ballStatus:       runtime.BallStatus,
	}
}

// HandleFlagBallGoalCollision_4EA800 awards a FlagBall goal and returns the ball to a start marker.
// GAME.EXE 004EA800 is at PE32 file offset 0xEA800.
func (s *Server) HandleFlagBallGoalCollision_4EA800(
	goal, collider *Object,
	collision *types.Pointf,
	runtime FlagBallGoalRuntime4EA800,
) {
	handleFlagBallGoalCollisionNative_4EA800(goal, collider, collision, flagBallGoalServerDeps4EA800(s, runtime))
}
