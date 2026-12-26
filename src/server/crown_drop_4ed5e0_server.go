package server

import (
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// CrownDropRuntime4ED5E0 supplies the match rules and the drop, team, and buff services.
type CrownDropRuntime4ED5E0 struct {
	GameFlags     func() noxflags.GameFlag
	GameplayFlags func() noxflags.GameplayFlag
	DefaultDrop   func(*Object, *Object, *types.Pointf) int32
	TeamContains  func(*ObjectTeam, TeamID) int32
	BuffOff       func(*Object, EnchantID)
}

type crownDropNativeDeps4ED5E0 struct {
	gameFlag       func(uint32) int32
	gameplayFlag   func(uint32) int32
	loadFrame      func() uint32
	firstPlayer    func() *Object
	nextPlayer     func(*Object) *Object
	defaultDrop    func(*Object, *Object, *types.Pointf) int32
	teamContains   func(*ObjectTeam, TeamID) int32
	clearOwner     func(*Object)
	buffOff        func(*Object, EnchantID)
	informDrop     func(uint8, uint32, uint32)
	markMinimapAll func(*Object, uint32)
}

func crownDropNative4ED5E0(
	owner, crown *Object,
	point *types.Pointf,
	deps crownDropNativeDeps4ED5E0,
) int32 {
	return crownDrop4ED5E0(crownDropHooks4ED5E0[
		*Object,
		*CrownUpdateData,
		*PlayerUpdateData,
		*types.Pointf,
	]{
		gameFlag:     deps.gameFlag,
		gameplayFlag: deps.gameplayFlag,
		loadCrownArg: func() *Object {
			return crown
		},
		loadFrame: deps.loadFrame,
		loadTeamID: func(obj *Object) uint8 {
			return uint8(obj.TeamVal.ID)
		},
		loadCrownUpdate: func(obj *Object) *CrownUpdateData {
			return (*CrownUpdateData)(obj.UpdateData)
		},
		firstPlayer: deps.firstPlayer,
		loadPlayerData: func(obj *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(obj.UpdateData)
		},
		teamContains: func(obj *Object, teamID uint8) int32 {
			return deps.teamContains(&obj.TeamVal, TeamID(teamID))
		},
		loadPickupFrame: func(data *PlayerUpdateData) uint32 {
			return data.CrownPickupFrame
		},
		nextPlayer: deps.nextPlayer,
		loadOwnerArg: func() *Object {
			return owner
		},
		storePickupTarget: func(data *CrownUpdateData, target *Object) {
			data.PickupTarget = target
		},
		loadPointArg: func() *types.Pointf {
			return point
		},
		defaultDrop: deps.defaultDrop,
		clearOwner:  deps.clearOwner,
		buffOff: func(obj *Object, enchant uint32) {
			deps.buffOff(obj, EnchantID(enchant))
		},
		loadNetCode: func(obj *Object) uint32 {
			return obj.NetCode
		},
		hasTeam: func(obj *Object) int32 {
			if obj.TeamVal.Has() {
				return 1
			}
			return 0
		},
		informDrop:  deps.informDrop,
		markMinimap: deps.markMinimapAll,
	})
}

func crownDropServerDeps4ED5E0(
	s *Server,
	runtime CrownDropRuntime4ED5E0,
) crownDropNativeDeps4ED5E0 {
	gameFlags := runtime.GameFlags
	if gameFlags == nil {
		gameFlags = noxflags.GetGame
	}
	gameplayFlags := runtime.GameplayFlags
	if gameplayFlags == nil {
		gameplayFlags = noxflags.GetGamePlay
	}
	return crownDropNativeDeps4ED5E0{
		gameFlag: func(flag uint32) int32 {
			if gameFlags().Has(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		gameplayFlag: func(flag uint32) int32 {
			if gameplayFlags().Has(noxflags.GameplayFlag(flag)) {
				return 1
			}
			return 0
		},
		loadFrame:    s.Frame,
		firstPlayer:  s.Players.FirstUnit,
		nextPlayer:   s.questNextPlayerUnit4DA7F0,
		defaultDrop:  runtime.DefaultDrop,
		teamContains: runtime.TeamContains,
		clearOwner:   s.ObjClearOwner,
		buffOff:      runtime.BuffOff,
		informDrop:   s.broadcastInformTwoValues_4DA1FE,
		markMinimapAll: func(obj *Object, flags uint32) {
			s.defaultDropMarkMinimapAll4ED290(obj, flags)
		},
	}
}

// CrownDrop4ED5E0 binds GAME.EXE 004ED5E0 to native-width Object, Crown
// update, Player update, and Pointf pointers while retaining the remaining
// legacy services as typed dependencies.
func (s *Server) CrownDrop4ED5E0(
	owner, crown *Object,
	point *types.Pointf,
	runtime CrownDropRuntime4ED5E0,
) int32 {
	return crownDropNative4ED5E0(owner, crown, point, crownDropServerDeps4ED5E0(s, runtime))
}

var (
	_ = [1]struct{}{}[4-unsafe.Offsetof(ObjectTeam{}.ID)]
)
