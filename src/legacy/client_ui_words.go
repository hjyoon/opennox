package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type clientUIWordState struct {
	wolState_655408                 uint32 // GAME.EXE 0x41E348 stores the WOL state index.
	pickupMouseButton_699150        uint32
	pickupMouseDownCode_59AB84      uint32
	wolServerRecordReady_69B560     uint32 // GAME.EXE 0x43AF30 reads the prepared-record flag.
	lobbyHostSelectionActive_69B55C uint32
	lobbyJoinState_69B368           uint32 // +0x14. GAME.EXE reads VA 0x69B368 at file offset 0x03AF80.
	localPlayerGold_6D7C2C          uint32 // +0x18. GAME.EXE reads VA 0x6D7C2C at file offset 0x0674A0.
	shopActive_6E0914               uint32 // GAME.EXE 00478030 reads the shop visibility word.
	shopMode_6E0918                 uint32 // GAME.EXE 004795A0 stores the shop interaction mode.
	npcDialogActive_6E6A54          uint32 // +0x24. GAME.EXE reads VA 0x6E6A54 at file offset 0x07A260.
	renderMeterBubbles_59ABCC       uint32 // +0x28. GAME.EXE reads VA 0x59ABCC at file offset 0x0334BA.
}

var clientUIWords = func() *clientUIWordState {
	state, _ := alloc.New(clientUIWordState{})
	state.pickupMouseDownCode_59AB84 = 5
	state.renderMeterBubbles_59ABCC = 1
	return state
}()

func Nox_client_gold_4674A0() uint32   { return clientUIWords.localPlayerGold_6D7C2C }
func PickupMouseButton_430AF0() int    { return int(int32(clientUIWords.pickupMouseButton_699150)) }
func PickupMouseDownCode_430B00() int  { return int(int32(clientUIWords.pickupMouseDownCode_59AB84)) }
func ShopWindowActive_478030() int     { return int(int32(clientUIWords.shopActive_6E0914)) }
func shopStockModeActive_479870() bool { return clientUIWords.shopMode_6E0918 == ShopModeStock }

func ShopInteractionMode_479590() int { return int(int32(clientUIWords.shopMode_6E0918)) }
func NPCDialogActive_47A260() int     { return int(int32(clientUIWords.npcDialogActive_6E6A54)) }
