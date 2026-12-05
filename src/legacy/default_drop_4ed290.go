package legacy

import (
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func defaultDropRuntime4ED290(outer Server) server.DefaultDropRuntime4ED290 {
	s := outer.S()
	buffRuntime := flagPickupBuffPurgeRuntime4EA7A0(s)
	return server.DefaultDropRuntime4ED290{
		ItemIsDroppable: s.ItemIsDroppable53EBF0,
		ItemDropMask:    s.ItemDropMask53EC80,
		DetachInventory: DetachInventoryItem_4ED0C0,
		CreateAt: func(obj, owner *server.Object, point types.Pointf) {
			outer.CreateObjectAt(obj, owner, point)
		},
		DelayedDelete: outer.DelayedDelete,
		TeamFlagStatus: func(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
			return UpdateTeamFlagStatus_4E82C0(teamID, flagState, flagMaterialIndex, carrierNetCode)
		},
		GameFlag: func(flag uint32) uint32 {
			if noxflags.HasGame(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		SetDecayTime: func(obj *server.Object, frames uint32) {
			// 00511660 remains the sole ABI32 dependency in the decay scheduler;
			// preserve the original signed C-int bit pattern at this boundary.
			Nox_xxx_unitSetDecayTime_511660(obj, int(int32(frames)))
		},
		BuffOff: func(obj *server.Object, enchant uint32) {
			buffRuntime.BuffOff(obj, server.EnchantID(enchant))
		},
	}
}

var defaultDropCall4ED290 = func(
	owner, item *server.Object,
	point *types.Pointf,
) int32 {
	outer := GetServer()
	return outer.S().DefaultDrop4ED290(owner, item, point, defaultDropRuntime4ED290(outer))
}

var (
	UpdateGameBallStatus_4E8290 func(ballState uint8, carrierNetCode uint16) int32
	UpdateTeamFlagStatus_4E82C0 func(teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32
)

func flagPickupBuffPurgeRuntime4EA7A0(_ *server.Server) server.FlagPickupBuffPurgeRuntime4EA7A0 {
	return server.FlagPickupBuffPurgeRuntime4EA7A0{
		BuffOff: func(obj *server.Object, enchant server.EnchantID) int32 {
			return spellBuffOffLegacy4FF5B0(obj, int32(enchant))
		},
	}
}
