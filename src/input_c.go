package opennox

import (
	"image"
	"slices"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	legacyInputSlotFrames_62EFD8 [legacyInputSlotCount]uint32
	keybindEventFrames           = make(map[keybind.Event]uint32)
)

const legacyInputSlotCount = 24 // GAME.EXE 00416190 clears this many DWORDs at 0062EFD8.

const (
	inputSlotPlayerObjectCamera  = 8
	inputSlotComplexObjectCamera = 9
	inputSlotLaugh               = 20
	inputSlotTaunt               = 21
	inputSlotPoint               = 22
)

const joystickButtonMaskOffset_68AED8 = 0x68AED8 - 0x5D4594

func legacyInputSlotFrameDiffers_416120(slot byte) bool {
	return slot < legacyInputSlotCount && legacyInputSlotFrames_62EFD8[slot] != noxServer.Frame()
}

func clearLegacyInputSlotFrame_416170(slot int) int {
	return setLegacyInputSlotFrame_416150(slot, 0)
}

func setLegacyInputSlotFrame_416150(slot, frame int) int {
	if index := byte(slot); index < legacyInputSlotCount {
		legacyInputSlotFrames_62EFD8[index] = uint32(frame)
	}
	return slot
}

func clearInputSlotFrames_416190() {
	clear(legacyInputSlotFrames_62EFD8[:])
	clear(keybindEventFrames)
}

// GAME.EXE VA 0x45D9C0, PE32 file offset 0x05D9C0.
func hasPendingQuickbarCast_45D9C0() bool {
	return memmap.Uint32(0x5D4594, legacy.PendingQuickbarSpellOffset_6D4300) != 0
}

func legacyInputSlotElapsed_4160F0(slot byte, frames uint32) bool {
	// GAME.EXE 004160F0 compares the wrapping DWORD difference as unsigned.
	return slot < legacyInputSlotCount && noxServer.Frame()-legacyInputSlotFrames_62EFD8[slot] > frames
}

func markLegacyInputSlotFrame_4160D0(slot byte) {
	if slot < legacyInputSlotCount {
		legacyInputSlotFrames_62EFD8[slot] = noxServer.Frame()
	}
}

func keybindEventCooldownElapsed(event keybind.Event, frames uint32) bool {
	return int(noxServer.Frame())-int(keybindEventFrames[event]) > int(frames)
}

func markKeybindEventFrame(event keybind.Event) {
	keybindEventFrames[event] = noxServer.Frame()
}

func nox_client_setMousePos_430B10(x, y int) {
	noxClient.ChangeMousePos(image.Pt(x, y), true)
}

// GAME.EXE VA 0x42E960, PE32 file offset 0x02E960.
func keyByLocalizedTitle_42E960(title string) keybind.Key {
	return keyBinding.KeyByTitle(title)
}

// GAME.EXE 0042EA00 reads the cached title populated at 0042EB0A.
func keyTitleByCode_42EA00(key keybind.Key) string {
	if keyBinding != nil {
		return keyBinding.CaptionForKey(key).Text
	}
	if key.IsValid() {
		return key.Title(strMan)
	}
	return ""
}

// GAME.EXE VA 0x42EA40, PE32 file offset 0x02EA40.
func bindingEventByLocalizedTitle_42EA40(title string) *keybind.BindEvent {
	return keyBinding.EventByTitle(title)
}

func restoreDefaultGameInputBindings_4C3CB0() {
	noxClient.ctrl.Reset()
	readLegacyConfig_4317B0("default.cfg", true)
	refreshGameInputBindingLists_4C3B70()
}

func restoreDefaultMenuInputBindings_4CBF40() {
	noxClient.ctrl.Reset()
	readLegacyConfig_4317B0("default.cfg", true)
	refreshMenuInputBindingLists_4CBBF0()
}

func refreshGameInputBindingLists_4C3B70() {
	refreshInputBindingLists(legacy.GameInputActionList_716EA8(), legacy.GameInputLabelList_716EAC(),
		legacy.GameInputPrimaryKeyList_716EB0(), legacy.GameInputSecondaryKeyList_716EB4())
}

func refreshMenuInputBindingLists_4CBBF0() {
	refreshInputBindingLists(legacy.MenuInputActionList_74814C(), legacy.MenuInputLabelList_748150(),
		legacy.MenuInputPrimaryKeyList_748154(), legacy.MenuInputSecondaryKeyList_748158())
}

// refreshInputBindingLists follows GAME.EXE at PE32 offsets 0x0C3B70 and
// 0x0CBBF0. The scroll owner receives a blank row for every action shown in the columns.
func refreshInputBindingLists(scrollOwner, actionLabels, primaryKeys, secondaryKeys *gui.Window) {
	c := noxClient
	for _, list := range [...]*gui.Window{scrollOwner, actionLabels, primaryKeys, secondaryKeys} {
		list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	}
	for _, binding := range keyBinding.Events() {
		if binding.Event == keybind.EventToggleQuitMenu {
			continue
		}
		actionLabels.DispatchWindowMessage(&WindowListAddText{Text: binding.Title, ColorIndex: -1})
		scrollOwner.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		primary := keyBinding.CaptionForKey(c.ctrl.bindingKey_42E8E0(binding.Event, 1))
		secondary := keyBinding.CaptionForKey(c.ctrl.bindingKey_42E8E0(binding.Event, 2))
		primaryText, secondaryText := primary.Text, secondary.Text
		// GAME.EXE 004C3C6B and 004CBCEB compare caption addresses.
		if secondaryText == "" || secondary == primary {
			secondaryText = " "
		}
		if primaryText == "" {
			primaryText = " "
		}
		primaryKeys.DispatchWindowMessage(&WindowListAddText{Text: primaryText, ColorIndex: -1})
		secondaryKeys.DispatchWindowMessage(&WindowListAddText{Text: secondaryText, ColorIndex: -1})
	}
}

const (
	clientInactivityLimitTicks_4308EC    = 2700
	clientInactivityRemoteCommand_59AB90 = 0x59AB90 - 0x587000 // 00430902 sends the remote timeout command.
	clientInactivityHostCommand_59AB98   = 0x59AB98 - 0x587000 // 0043091F dispatches it to the local host.
)

// checkClientInactivityTimeout_4308A0 handles the idle-session branch of GAME.EXE.
// The PE32 entry starts at file offset 0x0308A0.
func (c *Client) checkClientInactivityTimeout_4308A0() {
	if !noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest) ||
		c.Inp.IdleTicks_4308DE() <= clientInactivityLimitTicks_4308EC {
		return
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		command := (*uint16)(memmap.PtrOff(0x587000, clientInactivityRemoteCommand_59AB90))
		sendServerConsoleCommand_440950(0, alloc.GoString16(command))
		return
	}
	if localPlayer := getCurPlayer(); localPlayer != nil {
		command := (*uint16)(memmap.PtrOff(0x587000, clientInactivityHostCommand_59AB98))
		handleRemoteConsoleCommand_443E90(localPlayer, 0, alloc.GoString16(command))
	}
}

func resetClientInput_430140(_ int) {
	noxClient.ResetInput()
}

func releaseKeyboardInput_430210() {
	noxClient.frameCallbackActive_699144 = false
}

func initializeClientInput_430190() error {
	inputInitMouse()
	legacy.RegisterFocusCallback_42EBB0(2, legacy.InputFocusResetCallback_430140(), 0, "Input")
	return nil
}

func (c *CtrlEventHandler) processControlBindings_42D220(inp *input.Handler, layout player.InputWireLayout) {
	c.handleRankKey(inp)
	matches := c.collectMatchingControlBindings_42D220(inp)
	activeBindings := resolveActiveControlBindings_42D375(matches, noxServer.Frame())
	c.buildPlayerControls_42D6B0(inp.GetMousePos(), activeBindings)
	c.preparePlayerInputPackets_42D510(layout)
}

// resolveActiveControlBindings_42D375 compares matches in registration order.
// Once a binding starts comparing its keys, it finishes even if it loses to a longer chord.
func resolveActiveControlBindings_42D375(matches *CtrlEventBinding, frame uint32) *CtrlEventBinding {
	for binding := matches; binding != nil; binding = binding.nextMatching {
		if !binding.activeForDispatch {
			continue
		}
		for _, key := range binding.keys {
			for other := matches; other != nil; other = other.nextMatching {
				if !other.activeForDispatch || other == binding || !slices.Contains(other.keys, key) {
					continue
				}
				if len(binding.keys) >= len(other.keys) {
					other.activeForDispatch = false
				} else {
					binding.activeForDispatch = false
				}
			}
		}
	}
	var activeBindings *CtrlEventBinding
	for match := matches; match != nil; match = match.nextMatching {
		if match.activeForDispatch {
			match.nextActive = activeBindings
			match.lastActiveFrame = frame
			activeBindings = match
		}
	}
	return activeBindings
}

func (c *CtrlEventHandler) handleRankKey(inp *input.Handler) {
	if !noxflags.HasGame(noxflags.GameOnline) || noxClient.GUI.Focused() != nil || legacy.ChatInputActive_46A4A0() != 0 {
		return
	}
	for it := c.bindings; it != nil; it = it.next {
		if it.singleKeyboardKey() && inp.KeyPressedThisTick(it.keys[0]) && slices.Contains(it.events, keybind.EventToggleRank) {
			clientToggleRank()
			return
		}
	}
}

func (c *CtrlEventHandler) collectMatchingControlBindings_42D220(inp *input.Handler) *CtrlEventBinding {
	var matches *CtrlEventBinding
	for binding := c.bindings; binding != nil; binding = binding.next {
		if len(binding.keys) == 0 {
			continue // Keep an unassigned shortcut inert.
		}
		matchedKeys := 0
		for i, key := range binding.keys {
			if key.IsKeyboard() {
				if noxClient.GUI.Focused() != nil || legacy.ChatInputActive_46A4A0() != 0 {
					break
				}
				if inp.IsReleased(key) {
					break
				}
			} else if key.IsMouse() && c.mouseInputMode_68AEDC != mouseInputModeIgnorePointer {
				if inp.MouseAction(key, binding.defEvent()) {
					break
				}
			} else if key.IsJoystick() {
				buttonBit := uint32(1) << (key & 31) // x86 uses the low five bits at 0042D327.
				if c.joystickBindingsBlocked_68BB00 || memmap.Uint32(0x5D4594, joystickButtonMaskOffset_68AED8)&buttonBit == 0 {
					break
				}
			}
			matchedKeys = i + 1
		}
		if matchedKeys == len(binding.keys) {
			binding.nextMatching = matches
			binding.activeForDispatch = true
			matches = binding
		}
	}
	return matches
}

// worldCursorWindowHit_46BF0C follows the front-to-back check at PE32 0x06BF0C.
func worldCursorWindowHit_46BF0C(front, inventory *gui.Window, point image.Point) (inventoryPassThrough, blocksWorldCursor bool) {
	point32 := ntype.Point32{X: int32(point.X), Y: int32(point.Y)}
	for window := front; window != nil; window = window.Prev() {
		if window.Flags.Has(gui.StatusHidden) || !window.PointIn(point) {
			continue
		}
		if window == inventory && legacy.InventoryPassThroughContains(&point32) {
			return true, false
		}
		return false, windowOrAncestorHidden_46C2A0(window) != 1
	}
	return false, false
}

// worldCursorDistanceSquared_46BFC9 uses the signed DWORD result compared at
// PE32 0x06C000 and 0x06C068. The usable-object path does the same at 0x06BEC9.
func worldCursorDistanceSquared_46BFC9(camera, target image.Point) int32 {
	dx := int32(camera.X) - int32(target.X)
	dy := int32(camera.Y) - int32(target.Y)
	return dx*dx + dy*dy
}

const (
	worldCursorDisabledOffset_6D8580      = 0x6D8580 - 0x5D4594 // GAME.EXE 0046BDAD skips the world cursor when set.
	worldCursorMimicTypeOffset_6D8584     = 0x6D8584 - 0x5D4594 // GAME.EXE 0046BE71 caches the Mimic type index.
	worldCursorDialogStatus_46BE4E        = 0x10                // Drawable PE32 +0x118 allows the talk cursor.
	worldCursorUseBlockedMask_46BE89      = 0x0C                // Drawable PE32 +0x118 blocks the use cursor.
	worldCursorNPCBlockedStatus_46C07F    = 0x0200              // Player PE32 +0xE60 suppresses talk and shop cursors.
	worldCursorPickupUseRange_46C000      = 75
	worldCursorNPCInteractionRange_46C068 = 125
)

// GAME.EXE 0046B740 (PE32 file offset 0x6B740) selects the world cursor and dispatches pickup input.
func (c *Client) updateWorldCursor_46B740(showWorldTooltip, pointerInWorld bool, mouseStates []int) {
	if gameGetPlayState() != 3 {
		return
	}
	if memmap.Uint32(0x5D4594, worldCursorDisabledOffset_6D8580) != 0 {
		return
	}
	if legacy.Nox_xxx_playerAnimCheck_4372B0() != 0 {
		return
	}
	if isGamePaused_413A50() {
		return
	}
	if inGameHUDHidden_477600() != 0 {
		return
	}
	if legacy.Nox_xxx_clientIsObserver_4372E0() != 0 {
		return
	}
	inventoryInteraction := legacy.InventoryInteractionMode_4675B0()
	if inventoryInteraction == 5 {
		c.Nox_client_setCursorType(gui.CursorIdentify)
		return
	}
	if inventoryInteraction == 6 {
		c.Nox_client_setCursorType(gui.CursorRepair)
		return
	}
	completedLeftTap := false
	if pointerInWorld && mouseStates[input.NOX_MOUSE_LEFT] == int(input.NOX_MOUSE_LEFT_DOWN) &&
		c.ClientPlayerUnit() != nil && c.draggedInventoryItem() == nil {
		completedLeftTap = c.Inp.CompleteWorldLeftTap()
	}
	// A press and its pointer movement can arrive in the same input batch.
	// Resolve the target at the press position before picking up an item or
	// choosing the meaning of Action. The cached hover is from the last frame.
	for _, code := range mouseStates[:input.MouseButtonCount] {
		_, state := input.MouseStateCode(code).Split()
		if state == input.NOX_MOUSE_DOWN && c.ClientPlayerUnit() != nil {
			legacy.UpdateCursorTargets_476FA0()
			break
		}
	}
	target := legacy.CursorInteractionTarget_476F90()
	if target == nil {
		if legacy.ShopInteractionMode_479590() == legacy.ShopModeStock {
			c.Nox_client_setCursorType(gui.CursorBuy)
		} else if legacy.ShopInteractionMode_479590() == legacy.ShopModeSell {
			c.Nox_client_setCursorType(gui.CursorSell)
		} else if completedLeftTap && c.Nox_client_getCursorType() == gui.CursorMoveArrow &&
			legacy.HighlightedDrawable_476F80() == nil && c.ctrl.leftMouseIsActionOnly() {
			c.coalesceEmptyWorldAttacks()
		}
		return
	}
	if !target.Class().HasAny(object.ClassImmobile|object.MaskUnits) ||
		legacy.DrawableHasActiveSummon_4C3220(target) != 0 ||
		target.Class().Has(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterShopkeeper) ||
		target.Class().Has(object.ClassMonster) && target.XStatus()&worldCursorDialogStatus_46BE4E != 0 {
		inventoryPassThrough, blocksWorldCursor := worldCursorWindowHit_46BF0C(c.GUI.Last(), legacy.InventoryWindow_4676A0(), c.Inp.GetMousePos())
		if blocksWorldCursor {
			return
		}
		showWorldTooltip = showWorldTooltip || inventoryPassThrough

		distanceSquared := worldCursorDistanceSquared_46BFC9(c.Viewport().World.Max, target.Pos())
		if !target.Class().Has(object.ClassPickup) || c.draggedInventoryItem() != nil {
			if distanceSquared < worldCursorNPCInteractionRange_46C068*worldCursorNPCInteractionRange_46C068 {
				if localPlayer := getCurPlayer(); localPlayer != nil {
					if localPlayer.StatusFlags&worldCursorNPCBlockedStatus_46C07F == 0 && legacy.ShopWindowActive_478030() == 0 {
						if target.Class().Has(object.ClassMonster) && target.XStatus()&worldCursorDialogStatus_46BE4E != 0 {
							c.Nox_client_setCursorType(gui.CursorTalk)
						} else if target.Class().Has(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
							c.Nox_client_setCursorType(gui.CursorShop)
						}
					}
				}
			}
		} else {
			if showWorldTooltip {
				legacy.SetCursorTooltipUTF16_4776B0(legacy.ClientItemTooltipUTF16_4BF050(target))
			}
			if distanceSquared >= worldCursorPickupUseRange_46C000*worldCursorPickupUseRange_46C000 {
				c.Nox_client_setCursorType(gui.CursorPickupFar)
			} else {
				if noxflags.HasGame(noxflags.GameModeCoop|noxflags.GameModeQuest) || legacy.DrawablePickupAllowed_57B450(target) != 0 {
					c.Nox_client_setCursorType(gui.CursorPickup)
				} else {
					c.Nox_client_setCursorType(gui.CursorCaution)
				}
				pickupButton := legacy.PickupMouseButton_430AF0()
				if mouseStates[pickupButton] == legacy.PickupMouseDownCode_430B00() {
					c.requestMousePickup(pickupButton, target)
					mouseStates[pickupButton] = 0
				}
			}
		}
	} else {
		mimicTypeIndex := memmap.Uint32(0x5D4594, worldCursorMimicTypeOffset_6D8584)
		if mimicTypeIndex == 0 {
			mimicTypeIndex = uint32(c.Things.IndByID("Mimic"))
			*memmap.PtrUint32(0x5D4594, worldCursorMimicTypeOffset_6D8584) = mimicTypeIndex
		}
		if target.Class().Has(object.ClassImmobile) && target.SubClass().AsOther().Has(object.OtherUseable) &&
			target.XStatus()&worldCursorUseBlockedMask_46BE89 == 0 || target.TypeIDVal == mimicTypeIndex && target.AnimationState == 0 {
			distanceSquared := worldCursorDistanceSquared_46BFC9(c.Viewport().World.Max, target.Pos())
			if distanceSquared < worldCursorPickupUseRange_46C000*worldCursorPickupUseRange_46C000 &&
				target.Flags().Has(object.FlagEnabled) && target.XStatus()&worldCursorUseBlockedMask_46BE89 == 0 {
				c.Nox_client_setCursorType(gui.CursorUse)
			}
		}
	}
}

func (c *CtrlEventHandler) leftMouseIsActionOnly() bool {
	action := false
	for binding := c.bindings; binding != nil; binding = binding.next {
		if !slices.Contains(binding.keys, keybind.KeyLeftMouse) {
			continue
		}
		if len(binding.keys) != 1 || len(binding.events) != 1 || binding.events[0] != keybind.EventAction {
			return false
		}
		action = true
	}
	return action
}

func (c *Client) coalesceEmptyWorldAttacks() {
	// One simulation tick can start one attack. Preserve the first aim and
	// leave any click on a different interaction in the queue for dispatch.
	pressPos := c.Inp.GetMousePos()
	c.Inp.CoalesceWorldLeftTaps(func(pos image.Point) bool {
		if pos == pressPos {
			return true
		}
		if !pos.In(c.Viewport().Screen) {
			return false
		}
		for win := c.GUI.Last(); win != nil; win = win.Prev() {
			if win.Flags.IsEnabled() && !win.Flags.IsHidden() && win.PointIn(pos) {
				return false
			}
		}
		legacy.UpdateCursorTargetsAt(pos)
		if legacy.HighlightedDrawable_476F80() == nil && legacy.CursorInteractionTarget_476F90() == nil {
			return true
		}
		legacy.UpdateCursorTargets_476FA0()
		return false
	})
}

func (c *Client) updateCursor_46B740() {
	mouseStates := [4]int{
		int(c.Inp.GetMouseState(seat.MouseButtonLeft)),
		int(c.Inp.GetMouseState(seat.MouseButtonRight)),
		int(c.Inp.GetMouseState(seat.MouseButtonMiddle)),
		c.Inp.GetMouseWheel(),
	}
	leftDown := input.MouseStateCode(mouseStates[input.NOX_MOUSE_LEFT]) == input.NOX_MOUSE_LEFT_DOWN
	captured := c.GUI.Captured()
	c.dispatchCursorInput(&mouseStates)
	c.Inp.SetMouseState(seat.MouseButtonLeft, input.MouseStateCode(mouseStates[input.NOX_MOUSE_LEFT]))
	c.Inp.SetMouseState(seat.MouseButtonRight, input.MouseStateCode(mouseStates[input.NOX_MOUSE_RIGHT]))
	c.Inp.SetMouseState(seat.MouseButtonMiddle, input.MouseStateCode(mouseStates[input.NOX_MOUSE_MIDDLE]))
	// The hovered window gets wheel input before the weapon switch shortcut.
	if mouseStates[3] == 0 {
		c.Inp.ConsumeMouseWheel()
	} else {
		delta := c.Inp.MouseWheelDelta()
		for range c.Inp.MouseWheelEvents() {
			c.gameexMouseWheel(delta)
		}
	}
	c.GUI.FreeDestroyed()

	// A GUI click activates on release. Preserve both edges within this frame
	// once the GUI owns the press, and leave gameplay input for its normal tick.
	if leftDown && mouseStates[input.NOX_MOUSE_LEFT] == 0 && c.GUI.Captured() == captured &&
		(captured != nil || c.GUI.LeftButtonWindow != nil) && c.Inp.ApplyQueuedLeftRelease() {
		release := [4]int{input.NOX_MOUSE_LEFT: int(c.Inp.GetMouseState(seat.MouseButtonLeft))}
		c.dispatchCursorInput(&release)
		c.Inp.SetMouseState(seat.MouseButtonLeft, input.MouseStateCode(release[input.NOX_MOUSE_LEFT]))
		c.GUI.FreeDestroyed()
	}
}

func (c *Client) dispatchCursorInput(mouseStates *[4]int) {
	var tooltipWindow *gui.Window
	var pointerWindow *gui.Window
	var childUnderCursor *gui.Window
	showWorldTooltip := false
	releasePressedWindow := false

	mousePos := c.Inp.GetMousePos()
	wheelDelta := c.Inp.MouseWheelDelta()
	legacy.SetCursorTooltipUTF16_4776B0(nil)
	if menuShellActive_69B5B0 != 0 || inGameHUDHidden_477600() != 0 {
		c.Nox_client_setCursorType(gui.CursorSelect)
	} else {
		c.Nox_client_setCursorType(gui.CursorMoveArrow)
	}
	if c.GUI.Captured() != nil {
		pointerWindow = c.dispatchCapturedMouse_46B7CD(mouseStates, mousePos, wheelDelta)
	} else if c.GUI.LeftButtonWindow != nil {
		c.Nox_client_setCursorType(gui.CursorSelect)
		switch input.MouseStateCode(mouseStates[input.NOX_MOUSE_LEFT]) {
		case 0, input.NOX_MOUSE_LEFT_PRESSED:
			if c.GUI.LeftButtonWindow.Flags.Has(gui.StatusDraggable) && legacy.BookRewardActive_45D9B0() == 0 {
				movePressedWindow_46B8BA(c.GUI.LeftButtonWindow, c.Inp.GetMouseRel())
			}
			c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: mousePos})
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		case input.NOX_MOUSE_LEFT_DRAG_END:
			c.GUI.LeftButtonWindow.Flags &^= gui.StatusActive
			if c.GUI.LeftButtonWindow.ChildByPos(mousePos) != nil {
				c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DRAG_END, Pos: mousePos})
			} else if c.GUI.LeftButtonWindow.Flags.Has(gui.StatusDraggable) {
				c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DRAG_END, Pos: mousePos})
			}
			releasePressedWindow = true
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		case input.NOX_MOUSE_LEFT_UP:
			c.GUI.LeftButtonWindow.Focus()
			c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: mousePos})
			releasePressedWindow = true
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		default:
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		}
	} else {
		if modalWindow := c.GUI.StackHead(); modalWindow != nil {
			childUnderCursor = modalWindow.ChildByPos(mousePos)
			goto resolvePointerWindow
		}
		for upperWindow := c.GUI.Last(); upperWindow != nil; upperWindow = upperWindow.Prev() {
			if !upperWindow.Flags.Has(gui.StatusAbove) {
				continue
			}
			if upperWindow.Flags.IsHidden() {
				continue
			}
			if upperWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(upperWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.HasTooltip() || *tooltipTarget.DrawData().TooltipUTF16() != 0) {
					tooltipWindow = tooltipTarget
				}
				if upperWindow.Flags.IsEnabled() {
					pointerWindow = upperWindow.ChildByPos(mousePos)
					if pointerWindow == nil {
						break
					}
					goto dispatchWindowMouse
				}
			}
		}
		for regularWindow := c.GUI.Last(); regularWindow != nil; regularWindow = regularWindow.Prev() {
			if regularWindow.Flags.Has(gui.StatusAbove | gui.StatusBelow | gui.StatusHidden) {
				continue
			}
			if regularWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(regularWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.HasTooltip() || *tooltipTarget.DrawData().TooltipUTF16() != 0) {
					tooltipWindow = tooltipTarget
				}
				if regularWindow.Flags.IsEnabled() {
					pointerWindow = regularWindow.ChildByPos(mousePos)
					if pointerWindow == nil {
						break
					}
					goto dispatchWindowMouse
				}
			}
		}
		for pointerWindow = c.GUI.Last(); pointerWindow != nil; pointerWindow = pointerWindow.Prev() {
			if !pointerWindow.Flags.Has(gui.StatusBelow) {
				continue
			}
			if pointerWindow.Flags.IsHidden() {
				continue
			}
			if pointerWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(pointerWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.HasTooltip() || *tooltipTarget.DrawData().TooltipUTF16() != 0) {
					tooltipWindow = tooltipTarget
				}
				if pointerWindow.Flags.IsEnabled() {
					break
				}
			}
		}
		childUnderCursor = pointerWindow.ChildByPos(mousePos)
	resolvePointerWindow:
		pointerWindow = childUnderCursor
		if childUnderCursor == nil {
			goto resolveTooltip
		}
	dispatchWindowMouse:
		if pointerWindow.Flags.Has(gui.StatusNoInput) {
			pointerWindow = nil
		} else {
			c.Nox_client_setCursorType(gui.CursorSelect)
			c.dispatchWindowMouse_46BC6A(pointerWindow, mouseStates, mousePos, wheelDelta)
		}
	resolveTooltip:
		// GAME.EXE 0046BCD3 keeps the first tooltip candidate through
		// input dispatch. The visible input window is a fallback.
		if tooltipWindow == nil && windowOrAncestorHidden_46C2A0(pointerWindow) == 0 {
			tooltipWindow = pointerWindow
		}
		if c.Inp.GetDistSlow() {
			if tooltipWindow != nil {
				if tooltipWindow.HasTooltip() {
					sx := uint16(mousePos.X)
					sy := uint16(mousePos.Y)
					packedMousePos := uintptr(uint32(sx) | (uint32(sy) << 16))
					tooltipWindow.TooltipFunc(packedMousePos)
				} else if tooltip := tooltipWindow.DrawData().TooltipUTF16(); *tooltip != 0 {
					legacy.SetCursorTooltipUTF16_4776B0(tooltip)
				}
			} else {
				showWorldTooltip = true
			}
		}
	}
	if c.GUI.LeftButtonWindow == nil && pointerWindow != c.GUI.HoveredWindow {
		if c.GUI.Captured() != nil {
			if c.GUI.Captured().IsChild(c.GUI.HoveredWindow) {
				c.GUI.HoveredWindow.DispatchInputEvent(&gui.WindowMouseEnterLeave{Event: gui.EventMouseLeave, Pos: mousePos})
			}
		} else if c.GUI.HoveredWindow != nil {
			c.GUI.HoveredWindow.DispatchInputEvent(&gui.WindowMouseEnterLeave{Event: gui.EventMouseLeave, Pos: mousePos})
		}
		if pointerWindow != nil {
			pointerWindow.DispatchInputEvent(&gui.WindowMouseEnterLeave{Event: gui.EventMouseEnter, Pos: mousePos})
		}
		c.GUI.HoveredWindow = pointerWindow
	}
	pointerInWorld := pointerWindow == nil && c.GUI.StackHead() == nil && c.GUI.Captured() == nil && c.GUI.LeftButtonWindow == nil
	c.updateWorldCursor_46B740(showWorldTooltip, pointerInWorld, mouseStates[:])
	if releasePressedWindow {
		c.GUI.LeftButtonWindow = nil
	}
}

// dispatchCapturedMouse_46B7CD uses the live capture slot after each callback.
// GAME.EXE 0046B81F reads it again before following the parent pointer.
func (c *Client) dispatchCapturedMouse_46B7CD(mouseStates *[4]int, mousePos image.Point, wheelDelta int) *gui.Window {
	c.Nox_client_setCursorType(gui.CursorSelect)
	c.GUI.LeftButtonWindow = nil
	child := c.GUI.Captured().ChildByPos(mousePos)
	for button, state := range mouseStates {
		if state == 0 {
			if button == int(input.NOX_MOUSE_LEFT) && c.Inp.IsMousePressed(seat.MouseButtonLeft) {
				child.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: mousePos})
			}
			continue
		}
		event := &gui.WindowMouseState{State: input.MouseStateCode(state), Pos: mousePos, Wheel: wheelDelta}
		if child == nil {
			if gui.EventRespBool(c.GUI.Captured().DispatchInputEvent(event)) {
				mouseStates[button] = 0
			}
			continue
		}
		for window := child; window != nil; window = window.Parent() {
			if gui.EventRespBool(window.DispatchInputEvent(event)) {
				mouseStates[button] = 0
				break
			}
			if window == c.GUI.Captured() {
				break
			}
		}
	}
	return child
}

// movePressedWindow_46B8BA applies parent bounds before screen bounds.
func movePressedWindow_46B8BA(window *gui.Window, delta image.Point) {
	offset, end := window.Offs(), window.End()
	if parent := window.Parent(); parent != nil {
		size := parent.Size()
		if offset.X+delta.X < 0 {
			delta.X = -offset.X
		} else if delta.X+end.X > size.X {
			delta.X = size.X - end.X
		}
		if offset.Y+delta.Y < 0 {
			delta.Y = -offset.Y
		} else if delta.Y+end.Y > size.Y {
			delta.Y = size.Y - end.Y
		}
	}
	offset = offset.Add(delta)
	offset.X = max(offset.X, 0)
	offset.Y = max(offset.Y, 0)
	window.SetOffs(offset)

	videoSize := videoCanvasSize()
	windowSize := window.Size()
	end = offset.Add(windowSize)
	end.X = min(end.X, videoSize.X)
	end.Y = min(end.Y, videoSize.Y)
	window.SetEnd(end)
	window.SetOffs(end.Sub(windowSize))
}

// dispatchWindowMouse_46BC6A gives each event to the first accepting window.
// GAME.EXE 0046BCB7 assigns the owner of a left press before clearing the event.
func (c *Client) dispatchWindowMouse_46BC6A(pointerWindow *gui.Window, mouseStates *[4]int, mousePos image.Point, wheelDelta int) {
	for button, state := range mouseStates {
		if state == 0 {
			continue
		}
		event := &gui.WindowMouseState{State: input.MouseStateCode(state), Pos: mousePos, Wheel: wheelDelta}
		for window := pointerWindow; window != nil; window = window.Parent() {
			if gui.EventRespBool(window.DispatchInputEvent(event)) {
				if button == int(input.NOX_MOUSE_LEFT) && input.MouseStateCode(mouseStates[button]) == input.NOX_MOUSE_LEFT_DOWN {
					c.GUI.LeftButtonWindow = window
				}
				mouseStates[button] = 0
				break
			}
		}
	}
}
