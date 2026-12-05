package server

import noxflags "github.com/opennox/opennox/v1/common/flags"

type friendListRelationNativeDeps4E7F90 struct {
	loadMimicTypeID  func() uint32
	lookupType       func(string) uint32
	storeMimicTypeID func(uint32)
	isEnemy          func(*Object, *Object) int32
	isQuest          func() int32
}

func friendListRelationNative4E7F90(
	observer, target *Object,
	deps friendListRelationNativeDeps4E7F90,
) int32 {
	return friendListRelation4E7F90(observer, target, friendListRelationHooks4E7F90[*Object]{
		loadMimicTypeID:  deps.loadMimicTypeID,
		lookupType:       deps.lookupType,
		storeMimicTypeID: deps.storeMimicTypeID,
		isEnemy:          deps.isEnemy,
		isQuest:          deps.isQuest,
		loadType: func(obj *Object) uint16 {
			return obj.TypeInd
		},
		loadClassLow: func(obj *Object) uint8 {
			return uint8(obj.ObjClass)
		},
		loadOwner: func(obj *Object) *Object {
			return obj.ObjOwner
		},
	})
}

func (s *Server) friendListRelationResult_4E7F90(observer, target *Object) int32 {
	return friendListRelationNative4E7F90(observer, target, friendListRelationNativeDeps4E7F90{
		loadMimicTypeID: func() uint32 {
			return uint32(s.Types.fast.mimic)
		},
		lookupType: func(name string) uint32 {
			return uint32(s.Types.IndByID(name))
		},
		storeMimicTypeID: func(value uint32) {
			// GAME.EXE 004E7FAB stores this cached type ID at 00753180.
			s.Types.fast.mimic = int(value)
		},
		isEnemy: func(observer, target *Object) int32 {
			if s.IsEnemyTo(observer, target) {
				return 1
			}
			return 0
		},
		isQuest: func() int32 {
			if noxflags.HasGame(noxflags.GameModeQuest) {
				return 1
			}
			return 0
		},
	})
}

// IsFriendlyForSync_4E7F90 supplies the directed friend-list relation, including the Quest Mimic rule.
func (s *Server) IsFriendlyForSync_4E7F90(observer, target *Object) bool {
	return s.friendListRelationResult_4E7F90(observer, target) == 1
}

// Deprecated: Use IsFriendlyForSync_4E7F90.
func (s *Server) IsHostileMimicXxx(observer, target *Object) bool {
	return s.IsFriendlyForSync_4E7F90(observer, target)
}
