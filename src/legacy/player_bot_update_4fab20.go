package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func playerBotRuntime4FAB20() server.PlayerBotRuntime4FAB20 {
	if rt := playerBotRuntimeOverride4FAB20; rt != nil {
		return *rt
	}
	return server.PlayerBotRuntime4FAB20{
		Create: playerBotCreateRuntime4FA700(),
		Frame: func() uint32 {
			return GetServer().S().Frame()
		},
		LoadSettings: func() *server.Settings {
			return memmap.PtrT[server.Settings](playerRespawnSettingsBase4F7EF0, playerRespawnSettingsOffset4F7EF0)
		},
		NetworkMode: func() uint32 {
			return uint32(InternetGameFlag_85B7B0())
		},
		DefaultItems: func(unit *server.Object, first, second int32) {
			_ = playerMakeDefItemsCall4EF7D0(unit, first, second)
		},
		RespawnCorpse: respawnPlayerImplCall53FBC0,
		FindStart: func(out *types.Pointf, unit *server.Object) {
			GetServer().S().MapFindPlayerStartInto4F7AB0(out, unit)
		},
		Move: func(unit *server.Object, pos *types.Pointf) {
			Nox_xxx_unitMove_4E7010(unit, *pos)
		},
		Audio: func(id int32, unit *server.Object, first, second int32) {
			GetServer().S().Audio.EventObj(sound.ID(id), unit, int(first), uint32(second))
		},
		GameFlag: func(mask uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(mask))
		},
		Buff: func(unit *server.Object, id int32, duration int16, power int8) {
			Nox_xxx_buffApplyTo_4FF380(unit, server.EnchantID(id), int(duration), int(power))
		},
		UpdateMonster: func(unit *server.Object) {
			Nox_xxx_unitUpdateMonster_50A5C0(unit)
		},
		RegularPlayerUpdate: playerBotRegularUpdate4FAB20(),
	}
}

var playerBotRuntimeOverride4FAB20 *server.PlayerBotRuntime4FAB20

func playerBotRegularUpdate4FAB20() unsafe.Pointer {
	return objectUpdateIDs.Player
}

func Get_nox_xxx_updatePlayer_4F8100() unsafe.Pointer {
	return playerBotRegularUpdate4FAB20()
}

func Get_nox_xxx_updatePlayerObserver_4E62F0() unsafe.Pointer {
	return playerObserverUpdateID
}

func Get_nox_xxx_updatePlayerMonsterBot_4FAB20() unsafe.Pointer {
	return playerBotUpdateID
}

func init() {
	server.BindObjectUpdateAddressWithDataGo("PlayerBotUpdate", playerBotUpdateID, func(unit *server.Object) {
		updatePlayerBot4FAB20(unit)
	}, unsafe.Sizeof(server.PlayerUpdateData{}))
	server.BindObjectUpdateAddressWithDataGo("PlayerObserverUpdate", playerObserverUpdateID, func(unit *server.Object) {
		Nox_xxx_updatePlayerObserver_4E62F0(unit)
	}, unsafe.Sizeof(server.PlayerUpdateData{}))
}

func updatePlayerBot4FAB20(unit *server.Object) uint32 {
	return unit.PlayerBotUpdate4FAB20(playerBotRuntime4FAB20())
}
