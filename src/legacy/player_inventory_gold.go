package legacy

import (
	"fmt"

	"github.com/opennox/opennox/v1/server"
)

func playerInventorySubGoldNative41AC30(unit *server.Object, amount uint32, protect func(uint32, int32)) error {
	if unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("player has no live UpdateData for gold subtraction")
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	player := update.Player
	if player == nil {
		return fmt.Errorf("player update has no live Player link for gold subtraction")
	}
	if player.GoldVal >= amount {
		player.GoldVal -= amount
	} else {
		player.GoldVal = 0
	}
	player = update.Player
	if player == nil {
		return fmt.Errorf("player link disappeared during gold subtraction")
	}
	protect(player.ProtPlayerGold, int32(uint32(0)-amount))
	return nil
}

func playerInventoryAddGoldNative41AC30(unit *server.Object, amount uint32, protect func(uint32, int32)) error {
	if unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("player has no live UpdateData for gold addition")
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	player := update.Player
	if player == nil {
		return fmt.Errorf("player update has no live Player link for gold addition")
	}
	player.GoldVal += amount
	player = update.Player
	if player == nil {
		return fmt.Errorf("player link disappeared during gold addition")
	}
	protect(player.ProtPlayerGold, int32(amount))
	return nil
}

func game4GoldAdd(unit *server.Object, amount uint32) int32 {
	var result int32
	playerInventoryAddGoldNative41AC30(unit, amount, func(token uint32, delta int32) {
		result = addPlayerProtectedStat(token, uint32(delta))
	})
	return result
}

func game4GoldSub(unit *server.Object, amount uint32) int32 {
	var result int32
	playerInventorySubGoldNative41AC30(unit, amount, func(token uint32, delta int32) {
		result = addPlayerProtectedStat(token, uint32(delta))
	})
	return result
}

func game4GoldGet(unit *server.Object) uint32 {
	if unit == nil || unit.UpdateData == nil {
		return 0
	}
	u := (*server.PlayerUpdateData)(unit.UpdateData)
	if u.Player == nil {
		return 0
	}
	return u.Player.GoldVal
}

func Nox_xxx_playerSubGold_4FA5D0(playerUnit *server.Object, amount int) {
	game4GoldSub(playerUnit, uint32(amount))
}

func Nox_xxx_playerAddGold_4FA590(playerUnit *server.Object, amount int) {
	game4GoldAdd(playerUnit, uint32(amount))
}

func Nox_xxx_protectGoldDelta_56F920(token uint32, delta int32) {
	addPlayerProtectedStat(token, uint32(delta))
}
