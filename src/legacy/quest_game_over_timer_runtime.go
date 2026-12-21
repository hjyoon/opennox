package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func questGameOverTimerRootSlot49B6E0() **gui.Window { return &questGameOverWindow_712930 }

func questGameOverTimerBuffer49B6E0() *uint16 {
	return memmap.PtrUint16(questStateBase_5D4594, questGameOverCountdownTextOffset_7122F0)
}

func questGameOverTimerNativeHooks49B6E0() questGameOverTimerHooks49B6E0[*gui.Window, *server.Player, unsafe.Pointer] {
	return questGameOverTimerHooks49B6E0[*gui.Window, *server.Player, unsafe.Pointer]{
		root:   func() *gui.Window { return *questGameOverTimerRootSlot49B6E0() },
		hidden: func(win *gui.Window) int32 { return int32(bool2int(win.GetFlags().IsHidden())) },
		fps:    gameFPS,
		frame:  gameFrame,
		start:  func() uint32 { return memmap.Uint32(questStateBase_5D4594, questGameOverShownFrameOffset_712934) },
		player: LocalClientPlayer_853BB0,
		index:  func(player *server.Player) uint8 { return player.PlayerInd },
		copyEmpty: func() {
			copyLegacyWide(questGameOverTimerBuffer49B6E0(), memmap.PtrUint16(questStateBase_5D4594, questGameOverEmptyCountdownOffset_71293C))
		},
		loadText: func(key, source string, _ int32) unsafe.Pointer {
			return unsafe.Pointer(loadOriginalLocalizedString_40F1D0(key, source))
		},
		format: func(title unsafe.Pointer, seconds int32) {
			formatWithArgs(questGameOverTimerBuffer49B6E0(), 0x3fffffff, alloc.InternCString16(questGameOverTimerFormat49B6E0),
				formatArguments{values: []formatValue{{text: title}, {number: seconds}}})
		},
		child: legacyWindowChildByID,
		setText: func(win *gui.Window) int32 {
			ownedServerWindowText(win, gui.EventStaticTextSetText, unsafe.Pointer(questGameOverTimerBuffer49B6E0()), 0)
			return 0
		},
	}
}

var questGameOverTimerCall49B6E0 = func() int32 {
	return questGameOverTimer49B6E0(questGameOverTimerNativeHooks49B6E0())
}

func UpdateQuestGameOverCountdown_49B6E0() { questGameOverTimerCall49B6E0() }
