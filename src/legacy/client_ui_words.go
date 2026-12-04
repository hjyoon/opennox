package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type clientUIWordState struct {
	wolState_655408                 uint32 // GAME.EXE 0x41E348 stores the WOL state index.
	pickupMouseButton_699150        uint32
	pickupMouseDownCode_59AB84      uint32
	wolServerRecordReady_69B560     uint32 // GAME.EXE 0x43AF30 reads the prepared-record flag.
	lobbyHostSelectionActive_69B55C uint32
	network_state                   uint32
	player_gold                     uint32
	shopActive_6E0914               uint32 // GAME.EXE 00478030 reads the shop visibility word.
	shopMode_6E0918                 uint32 // GAME.EXE 004795A0 stores the shop interaction mode.
	dialog_active                   uint32 // PE32 0x6E6A54. Set at 0047A000 and read at 0047A260.
	render_bubbles                  uint32
}

var clientUIWords = func() *clientUIWordState {
	state, _ := alloc.New(clientUIWordState{})
	state.pickupMouseDownCode_59AB84 = 5
	state.render_bubbles = 1
	return state
}()

func Nox_client_gold_4674A0() uint32  { return clientUIWords.player_gold }
func PickupMouseButton_430AF0() int   { return int(int32(clientUIWords.pickupMouseButton_699150)) }
func PickupMouseDownCode_430B00() int { return int(int32(clientUIWords.pickupMouseDownCode_59AB84)) }
func ShopWindowActive_478030() int    { return int(int32(clientUIWords.shopActive_6E0914)) }
func ShopInteractionMode_479590() int { return int(int32(clientUIWords.shopMode_6E0918)) }
func NPCDialogActive_47A260() int     { return int(int32(clientUIWords.dialog_active)) }
