package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

const (
	pauseFXModeLevelUp              = 0
	pauseFXModeOblivion             = 1
	pauseFXLevelUpObject57AF30      = "LevelUp"
	pauseFXOblivionObject57AF30     = "OblivionUp"
	pauseFXPointOpcode57AF30        = netmsg.Op(154)
	pauseFXLevelUpSound57AF30       = sound.ID(902)
	pauseFXLevelUpMessage57AF30     = strman.ID("expLevel.c:LevelUP")
	pauseFXLevelUpMessagePath57AF30 = `C:\NoxPost\src\common\GameMech\PauseFX.c`
	pauseFXLevelUpMessageLine57AF30 = 109
	pauseFXDuration57AF30           = uint64(5000)
)

type pauseFXState57AF30 struct {
	active  bool           // GAME.EXE 0x83C830
	timed   bool           // GAME.EXE timeout at 0x83C828 with high word at 0x83C82C
	mode    int32          // GAME.EXE 0x83C810
	started uint64         // GAME.EXE 0x83C820 and 0x83C824
	unit    *server.Object // GAME.EXE 0x83C818
	effect  *server.Object // GAME.EXE 0x83C814
}

type pauseFXRuntime57AF30 struct {
	isPaused         func() bool
	newObject        func(string) *server.Object
	createAt         func(*server.Object, *server.Object, types.Pointf)
	freeObject       func(*server.Object)
	pointFX          func(netmsg.Op, types.Pointf)
	audio            func(sound.ID, *server.Object, int, uint32)
	loadString       func(strman.ID, string, int) string
	sendLine         func(*server.Object, string)
	setPlayerState   func(*server.Object, server.PlayerState) bool
	setPause         func(bool)
	ticks            func() uint64
	delayedDelete    func(*server.Object)
	bookRewardActive func() bool
}

// pauseFXStart57AF30 follows the live unit through the original effect calls.
// GAME.EXE PE32 file offset 0x17AF30.
func pauseFXStart57AF30(
	state *pauseFXState57AF30,
	unit *server.Object,
	mode int32,
	runtime pauseFXRuntime57AF30,
) {
	if state.active || runtime.isPaused() {
		return
	}
	if unit != nil {
		state.unit = unit
	}
	switch mode {
	case pauseFXModeLevelUp:
		state.effect = runtime.newObject(pauseFXLevelUpObject57AF30)
	case pauseFXModeOblivion:
		state.effect = runtime.newObject(pauseFXOblivionObject57AF30)
	}
	if effect := state.effect; effect != nil {
		if unit := state.unit; unit != nil {
			runtime.createAt(effect, nil, unit.Pos())
		} else {
			runtime.freeObject(effect)
			state.effect = nil
		}
	}

	timed := mode == pauseFXModeLevelUp || mode == pauseFXModeOblivion
	if unit := state.unit; timed && unit != nil {
		runtime.pointFX(pauseFXPointOpcode57AF30, unit.Pos())
	}
	if unit := state.unit; mode == pauseFXModeLevelUp && unit != nil {
		runtime.audio(pauseFXLevelUpSound57AF30, unit, 2, unit.NetCode)
		message := runtime.loadString(
			pauseFXLevelUpMessage57AF30,
			pauseFXLevelUpMessagePath57AF30,
			pauseFXLevelUpMessageLine57AF30,
		)
		runtime.sendLine(state.unit, message)
	}
	if unit := state.unit; unit != nil {
		// 0057B033 reads the update record before setting recoil. The
		// successful state change writes animation frame 4 to that record.
		update := (*server.PlayerUpdateData)(unit.UpdateData)
		if runtime.setPlayerState(unit, server.PlayerStateRecoil) {
			update.AnimationFrame = 4
		}
	}

	state.timed = timed
	state.mode = mode
	state.active = true
	runtime.setPause(true)
	state.started = runtime.ticks()
}

// pauseFXFinish57B0A0 ends a level-up, Oblivion or book reward pause effect.
// GAME.EXE PE32 file offset 0x17B0A0.
func pauseFXFinish57B0A0(state *pauseFXState57AF30, runtime pauseFXRuntime57AF30) {
	if !state.active {
		return
	}
	if unit := state.unit; unit != nil && (state.mode == pauseFXModeLevelUp || state.mode == pauseFXModeOblivion) {
		runtime.pointFX(pauseFXPointOpcode57AF30, unit.Pos())
	}
	if state.effect != nil {
		runtime.delayedDelete(state.effect)
	}
	state.effect = nil
	if unit := state.unit; unit != nil {
		runtime.setPlayerState(unit, server.PlayerStateIdle)
	}
	state.unit = nil
	if !runtime.bookRewardActive() {
		runtime.setPause(false)
	}
	state.active = false
}

// GAME.EXE 0057B14E skips the clock while the effect has no timeout.
func pauseFXExpired57B140(state *pauseFXState57AF30, ticks func() uint64) bool {
	if !state.timed {
		return false
	}
	deadline := state.started + pauseFXDuration57AF30
	return deadline < ticks()
}

func pauseFXNativeRuntime57AF30() pauseFXRuntime57AF30 {
	return pauseFXRuntime57AF30{
		isPaused: func() bool {
			return noxflags.HasGame(noxflags.GamePause)
		},
		newObject: func(id string) *server.Object {
			return GetServer().S().NewObjectByTypeID(id)
		},
		createAt: func(effect, owner *server.Object, pos types.Pointf) {
			GetServer().CreateObjectAt(effect, owner, pos)
		},
		freeObject: func(effect *server.Object) {
			GetServer().S().Objs.FreeObject(effect)
		},
		pointFX: func(op netmsg.Op, pos types.Pointf) {
			GetServer().S().SendPointFX_522FF0(op, pos)
		},
		audio: func(id sound.ID, unit *server.Object, kind int, code uint32) {
			GetServer().S().Audio.EventObj(id, unit, kind, code)
		},
		loadString: func(id strman.ID, path string, line int) string {
			_ = line
			return GetServer().S().Strings().GetStringInFile(id, path)
		},
		sendLine: func(unit *server.Object, message string) {
			Nox_xxx_netSendLineMessage_4D9EB0(unit, message)
		},
		setPlayerState: Nox_xxx_playerSetState_4FA020,
		setPause: func(pause bool) {
			if pause {
				SetCoopPaused_413A00(1)
			} else {
				SetCoopPaused_413A00(0)
			}
		},
		ticks: PlatformTicks,
		delayedDelete: func(effect *server.Object) {
			GetServer().DelayedDelete(effect)
		},
		bookRewardActive: func() bool {
			return BookRewardActive_45D9B0() != 0
		},
	}
}

var pauseFXStateNative57AF30 pauseFXState57AF30

var pauseFXStartCall57AF30 = func(unit *server.Object, mode int32) {
	pauseFXStart57AF30(
		&pauseFXStateNative57AF30,
		unit,
		mode,
		pauseFXNativeRuntime57AF30(),
	)
}

var pauseFXFinishCall57B0A0 = func() {
	pauseFXFinish57B0A0(
		&pauseFXStateNative57AF30,
		pauseFXNativeRuntime57AF30(),
	)
}

// PauseFXStart57AF30 starts the native-width pause effect without sending the
// Object pointer through the legacy C ABI.
func PauseFXStart57AF30(unit *server.Object, mode int32) {
	pauseFXStartCall57AF30(unit, mode)
}

var SetCoopPaused_413A00 func(pause int)
