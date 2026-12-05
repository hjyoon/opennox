package legacy

import (
	"encoding/binary"
	"image"
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

var worldPlayerDefaults40A830 = worldPlayerRuntime40A830{
	PlayerFirst:       func() *server.Player { return GetServer().S().Players.First() },
	PlayerNext:        func(p *server.Player) *server.Player { return GetServer().S().Players.Next(p) },
	UnitFirst:         func() *server.Object { return GetServer().S().Players.FirstUnit() },
	UnitNext:          func(p *server.Object) *server.Object { return GetServer().S().Players.NextUnit(p) },
	TeamFirst:         func() *server.Team { return GetServer().S().Teams.First() },
	TeamNext:          func(p *server.Team) *server.Team { return GetServer().S().Teams.Next(p) },
	TeamContains:      func(p *server.ObjectTeam, id server.TeamID) bool { return GetServer().S().Teams.ContainsObject(p, id) },
	EngineNoRendering: func() bool { return noxflags.HasEngine(noxflags.EngineNoRendering) },
	GameplayTeams:     func() bool { return noxflags.HasGamePlay(noxflags.GameplayUseTeams) },
	GameFlag: func(mask uint32) uint32 {
		if noxflags.HasGame(noxflags.GameFlag(mask)) {
			return 1
		}
		return 0
	},
	GameFlags:   func() uint32 { return uint32(noxflags.GetGame()) },
	TimerStatus: matchTimerStateNative_40A220,
	TimerMode:   gameModeTimeLimit_40A180,
	TimerStart:  func() { resetMatchTimerFromModeLimitNative_40A250() },
	TimerSet:    setMatchTimerStateNative_40A1F0,
	Send: func(recipient int32, packet []byte) int32 {
		return int32(GetServer().S().QueueSequencedImportantPacket_4E5390(int(recipient), packet, nil, 0))
	},
	Lesson: func(unit *server.Object) {
		packet := playerLessonPacket4D8EF0(unit)
		GetServer().S().QueueSequencedImportantPacket_4E5390(server.ImportantBroadcastRecipient, packet[:], nil, 1)
	},
	Minimap: func(mark bool, index byte, object *server.Object, flags uint32) {
		players := &GetServer().S().Players
		if mark {
			players.MarkMinimapObject_417190(ntype.PlayerInd(index), object, flags)
		} else {
			players.UnmarkMinimapObject_417300(ntype.PlayerInd(index), object, flags)
		}
	},
	WallCreate: func(x, y int32) *server.Wall {
		return GetServer().S().Walls.CreateAtGrid(image.Pt(int(x), int(y)))
	},
	WallAttach: func(w *server.Wall, o *server.Object) unsafe.Pointer {
		if w != nil {
			w.AttachDoor(o)
		}
		return w.C()
	},
	ArmorDefinition: func(kind uint16) *server.Modifier {
		return GetServer().S().Modif.ArmorDefinitionByType_413270(int(kind))
	},
	CompareNames: compareLegacyStringWide,
}

func playerLessonPacket4D8EF0(unit *server.Object) [11]byte {
	player := unit.UpdateDataPlayer().Player
	packet := [11]byte{78}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(unit.NetCode))
	binary.LittleEndian.PutUint32(packet[3:7], uint32(player.Lessons))
	binary.LittleEndian.PutUint32(packet[7:11], player.DeathCount)
	return packet
}

func worldPlayerCallDefend415C00(callback unsafe.Pointer, effect *server.ModifierEff, item *server.Object, value *float32) {
	if applyModifierDefendScalar(callback, effect, value) {
		return
	}
	switch callback {
	case modifierPredicatesCallback4E03D0(0):
		modifierPredicateNative4E03D0(unsafe.Pointer(effect), (*int32)(unsafe.Pointer(value)), true)
	case modifierPredicatesCallback4E03D0(1):
		modifierPredicateNative4E03D0(unsafe.Pointer(effect), (*int32)(unsafe.Pointer(value)), false)
	default:
		worldPlayerForeignDefend415C00(callback, effect, item, value)
	}
	runtime.KeepAlive(effect)
	runtime.KeepAlive(item)
	runtime.KeepAlive(value)
}
