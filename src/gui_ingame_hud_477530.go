package opennox

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

const hudRestoreStateOffset_6E0160 = 0x6E0160 - 0x5D4594

type inGameHUDRestoreState struct {
	spellbook     uint32 // PE32 offset 0x00 (006E0160).
	minimap       uint32 // PE32 offset 0x04 (006E0164).
	serverOptions uint32 // PE32 offset 0x08 (006E0168).
	inventory     uint32 // PE32 offset 0x0C (006E016C).
}

func hudRestoreState_6E0160() *inGameHUDRestoreState {
	return memmap.PtrT[inGameHUDRestoreState](0x5D4594, hudRestoreStateOffset_6E0160)
}

func inGameHUDHidden_477600() uint32 {
	return memmap.Uint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174)
}

// setInGameHUDHidden_477530 publishes the hidden flag after closing the
// panels and clears it before reopening them. PE32 file offset 0x077530.
func setInGameHUDHidden_477530(hidden bool) {
	state := hudRestoreState_6E0160()
	visibility := memmap.PtrUint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174)
	if hidden {
		state.spellbook = uint32(legacy.Nox_xxx_bookHideMB_45ACA0(0))
		state.inventory = uint32(legacy.CloseInventoryTray_467C10())
		state.serverOptions = uint32(legacy.Nox_xxx_guiServerOptionsTryHide_4574D0())
		renderGUIEnabled_59ABBC = false
		minimap := uint32(minimapVisible_473670())
		state.minimap = minimap
		if minimap == 1 {
			toggleMinimap_473610()
		}
		guiCon.Hide()
		legacy.CloseMOTDWindow_446780()
		legacy.CloseInGameOptions_4AD9B0(1)
		legacy.CloseGameInputBindings_4C35B0(1)
		hideCampaignSaveWindow_46D6F0()
		legacy.CancelQuickbarDrag_460660()
		*visibility = 1
		return
	}

	spellbook := state.spellbook
	*visibility = 0
	if spellbook != 0 {
		legacy.Nox_xxx_bookShowMB_45AD70(0)
	}
	if state.inventory != 0 {
		legacy.OpenInventoryTray_467BB0()
	}
	if state.serverOptions != 0 {
		legacy.Nox_xxx_guiServerOptsLoad_457500()
	}
	if state.minimap != 0 {
		toggleMinimap_473610()
	}
	if renderGUIPreference_59ABC0 {
		renderGUIEnabled_59ABBC = true
	}
}
