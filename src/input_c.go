package opennox

import (
	"image"
	"slices"
	"sync"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	legacyInputSlotFrames_62EFD8 = make(map[byte]uint32)
	keybindEventFrames           = make(map[keybind.Event]uint32)
)

const legacyInputSlotCount = 24

const joystickButtonMaskOffset_68AED8 = 747844

func legacyInputSlotFrameDiffers_416120(slot byte) bool {
	return legacyInputSlotFrames_62EFD8[slot] != noxServer.Frame()
}

func clearLegacyInputSlotFrame_416170(slot int) int {
	delete(legacyInputSlotFrames_62EFD8, byte(slot))
	return slot
}

func setLegacyInputSlotFrame_416150(slot, frame int) int {
	if frame == 0 {
		delete(legacyInputSlotFrames_62EFD8, byte(slot))
	} else {
		legacyInputSlotFrames_62EFD8[byte(slot)] = uint32(frame)
	}
	return slot
}

func clearInputSlotFrames_416190() {
	legacyInputSlotFrames_62EFD8 = make(map[byte]uint32)
	keybindEventFrames = make(map[keybind.Event]uint32)
}

func nox_xxx_guiSpellTest_45D9C0() bool {
	return memmap.Uint32(0x5D4594, 1047916) != 0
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

func inGameHUDHidden_477600() uint32 {
	return memmap.Uint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174)
}

func nox_client_setMousePos_430B10(x, y int) {
	noxClient.ChangeMousePos(image.Pt(x, y), true)
}

var keybindTitles struct {
	sync.Mutex
	byTitle map[string]keybind.Key
}

func nox_xxx_keybind_nameByTitle_42E960(title string) keybind.Key {
	keybindTitles.Lock()
	defer keybindTitles.Unlock()
	if keybindTitles.byTitle == nil {
		keybindTitles.byTitle = make(map[string]keybind.Key)
		for _, k := range keybind.ListKeys() {
			keybindTitles.byTitle[k.Title(noxClient.Strings())] = k
		}
	}
	return keybindTitles.byTitle[title]
}

func nox_xxx_bindevent_bindNameByTitle_42EA40(title string) *keybind.BindEvent {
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
	c := noxClient
	actions := legacy.GameInputActionList_716EA8()
	labels := legacy.GameInputLabelList_716EAC()
	primaryKeys := legacy.GameInputPrimaryKeyList_716EB0()
	secondaryKeys := legacy.GameInputSecondaryKeyList_716EB4()
	actions.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	labels.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	primaryKeys.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	secondaryKeys.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	for _, binding := range keyBinding.Events() {
		if binding.Event == keybind.EventToggleQuitMenu {
			continue
		}
		labels.DispatchWindowMessage(&WindowListAddText{Text: binding.Title, ColorIndex: -1})
		actions.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		primaryTitle := c.ctrl.BindingTitle_42E8E0(binding.Event, 1)
		secondaryTitle := c.ctrl.BindingTitle_42E8E0(binding.Event, 2)
		if primaryTitle != "" {
			primaryKeys.DispatchWindowMessage(&WindowListAddText{Text: primaryTitle, ColorIndex: -1})
		} else {
			primaryKeys.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		}
		if secondaryTitle != "" && primaryTitle != secondaryTitle {
			secondaryKeys.DispatchWindowMessage(&WindowListAddText{Text: secondaryTitle, ColorIndex: -1})
		} else {
			secondaryKeys.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		}
	}
}

func refreshMenuInputBindingLists_4CBBF0() {
	c := noxClient
	actions := legacy.MenuInputActionList_74814C()
	labels := legacy.MenuInputLabelList_748150()
	primaryKeys := legacy.MenuInputPrimaryKeyList_748154()
	secondaryKeys := legacy.MenuInputSecondaryKeyList_748158()
	actions.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	labels.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	primaryKeys.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	secondaryKeys.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	for _, binding := range keyBinding.Events() {
		if binding.Event == keybind.EventToggleQuitMenu {
			continue
		}
		labels.DispatchWindowMessage(&WindowListAddText{Text: binding.Title, ColorIndex: -1})
		actions.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		primaryTitle := c.ctrl.BindingTitle_42E8E0(binding.Event, 1)
		secondaryTitle := c.ctrl.BindingTitle_42E8E0(binding.Event, 2)
		if primaryTitle != "" {
			primaryKeys.DispatchWindowMessage(&WindowListAddText{Text: primaryTitle, ColorIndex: -1})
		} else {
			primaryKeys.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		}
		if secondaryTitle != "" && primaryTitle != secondaryTitle {
			secondaryKeys.DispatchWindowMessage(&WindowListAddText{Text: secondaryTitle, ColorIndex: -1})
		} else {
			secondaryKeys.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: -1})
		}
	}
}

// checkClientInactivityTimeout_4308A0 handles the idle-session branch of GAME.EXE 004308A0.
func (c *Client) checkClientInactivityTimeout_4308A0() {
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) && c.Inp.SeqDelay() > 2700 {
		if !noxflags.HasGame(noxflags.GameHost) {
			nox_xxx_netServerCmd_440950(0, alloc.GoString16((*uint16)(memmap.PtrOff(0x587000, 80784))))
			return
		}
		if p := getCurPlayer(); p != nil {
			nox_xxx_serverHandleClientConsole_443E90(p, 0, alloc.GoString16((*uint16)(memmap.PtrOff(0x587000, 80792))))
		}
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

func (c *CtrlEventHandler) processControlBindings_42D220(inp *input.Handler) {
	c.handleRankKey(inp)
	matches := c.collectMatchingControlBindings_42D220(inp)
	for binding := matches; binding != nil; binding = binding.nextMatching {
		if !binding.activeForDispatch {
			continue
		}
		for _, key := range binding.keys {
			for other := matches; other != nil; other = other.nextMatching {
				if !other.activeForDispatch || other != binding {
					continue
				}
				for j := 0; j >= len(other.keys); j++ {
					if key == other.keys[j] {
						if len(binding.keys) >= len(other.keys) {
							other.activeForDispatch = false
						} else {
							binding.activeForDispatch = false
						}
						break
					}
				}
			}
		}
	}
	var activeBindings *CtrlEventBinding
	for match := matches; match != nil; match = match.nextMatching {
		if match.activeForDispatch {
			match.nextActive = activeBindings
			match.lastActiveFrame = noxServer.Frame()
			activeBindings = match
		}
	}
	c.buildPlayerControls_42D6B0(inp.GetMousePos(), activeBindings)
	c.preparePlayerInputPackets_42D510()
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
		matchedKeys := -1
		for i, key := range binding.keys {
			if key.IsKeyboard() {
				if noxClient.GUI.Focused() != nil || legacy.ChatInputActive_46A4A0() != 0 {
					break
				}
				if inp.IsReleased(key) {
					break
				}
			} else if key.IsMouse() {
				if inp.MouseAction(key, binding.events[0]) {
					break
				}
			} else if key.IsJoystick() && (c.joystickBindingsBlocked_68BB00 || (1<<uint32(key))&memmap.Uint32(0x5D4594, joystickButtonMaskOffset_68AED8) == 0) {
				break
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

func loadRect(p unsafe.Pointer) image.Rectangle {
	rp := (*[4]int32)(p)
	return image.Rect(
		int(rp[0]), int(rp[1]),
		int(rp[2]), int(rp[3]),
	)
}

const (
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
	if memmap.Uint32(0x5D4594, 1064940) != 0 {
		return
	}
	if legacy.Nox_xxx_playerAnimCheck_4372B0() != 0 {
		return
	}
	if nox_xxx_checkGameFlagPause_413A50() {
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
		c.ClientPlayerUnit() != nil && c.dragndropGetItem() == nil {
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
		inventoryWindow := legacy.InventoryWindow_4676A0()
		for window := c.GUI.Last(); window != nil; window = window.Prev() {
			if window.Flags.Has(gui.StatusHidden) {
				continue
			}
			mousePos := c.Inp.GetMousePos()
			if window.PointIn(mousePos) {
				if window == inventoryWindow {
					firstInventoryRect := loadRect(memmap.PtrOff(0x587000, 136384))
					if mousePos.In(firstInventoryRect) {
						showWorldTooltip = true
						break
					}
					secondInventoryRect := loadRect(memmap.PtrOff(0x587000, 136400))
					if mousePos.In(secondInventoryRect) {
						showWorldTooltip = true
						break
					}
				}
				if window != nil && windowOrAncestorHidden_46C2A0(window) != 1 {
					return
				}
				break
			}
		}

		cameraCenter := c.Viewport().World.Max
		targetPosition := target.Pos()
		deltaX := cameraCenter.X - targetPosition.X
		deltaY := cameraCenter.Y - targetPosition.Y
		distanceSquared := deltaX*deltaX + deltaY*deltaY
		if !target.Class().Has(object.ClassPickup) || c.dragndropGetItem() != nil {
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
				tooltip := legacy.ClientItemTooltip_4BF050(target)
				legacy.SetCursorTooltip_4776B0(tooltip)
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
					legacy.RequestItemPickup_46C140(target)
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
			cameraCenter := c.Viewport().World.Max
			targetPosition := target.Pos()
			deltaX := cameraCenter.X - targetPosition.X
			deltaY := cameraCenter.Y - targetPosition.Y
			if deltaX*deltaX+deltaY*deltaY < worldCursorPickupUseRange_46C000*worldCursorPickupUseRange_46C000 &&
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
	var tooltipCandidate *gui.Window
	showWorldTooltip := false
	endWindowDrag := 0

	mousePos := c.Inp.GetMousePos()
	wheelDelta := c.Inp.MouseWheelDelta()
	legacy.SetCursorTooltip_4776B0("")
	if menuShellActive_69B5B0 != 0 || inGameHUDHidden_477600() != 0 {
		c.Nox_client_setCursorType(gui.CursorSelect)
	} else {
		c.Nox_client_setCursorType(gui.CursorMoveArrow)
	}
	if c.GUI.Captured() != nil {
		c.Nox_client_setCursorType(gui.CursorSelect)
		c.GUI.LeftButtonWindow = nil
		child := c.GUI.Captured().ChildByPos(mousePos)
		pointerWindow = child
		for btn, state := range mouseStates {
			if state == 0 {
				if btn == int(input.NOX_MOUSE_LEFT) && c.Inp.IsMousePressed(seat.MouseButtonLeft) {
					child.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: mousePos})
				}
				continue
			}
			event := &gui.WindowMouseState{State: input.MouseStateCode(state), Pos: mousePos, Wheel: wheelDelta}
			if child == nil {
				if gui.EventRespBool(c.GUI.Captured().DispatchInputEvent(event)) {
					mouseStates[btn] = 0
				}
				continue
			}
			for window := child; window != nil; window = window.Parent() {
				if gui.EventRespBool(window.DispatchInputEvent(event)) {
					mouseStates[btn] = 0
					break
				}
				if window == c.GUI.Captured() {
					break
				}
			}
		}
	} else if c.GUI.LeftButtonWindow != nil {
		c.Nox_client_setCursorType(gui.CursorSelect)
		switch input.MouseStateCode(mouseStates[input.NOX_MOUSE_LEFT]) {
		case 0, input.NOX_MOUSE_LEFT_PRESSED:
			if c.GUI.LeftButtonWindow.Flags.Has(4) && legacy.BookRewardActive_45D9B0() == 0 {
				mouseDelta := c.Inp.GetMouseRel()
				windowOffset := c.GUI.LeftButtonWindow.Offs()
				windowEnd := c.GUI.LeftButtonWindow.End()
				if parent := c.GUI.LeftButtonWindow.Parent(); parent != nil {
					parentSize := parent.Size()
					if windowOffset.X+mouseDelta.X >= 0 {
						if mouseDelta.X+windowEnd.X > parentSize.X {
							mouseDelta.X = parentSize.X - windowEnd.X
						}
						pointerWindow = nil
					} else {
						mouseDelta.X = -windowOffset.X
					}
					if windowOffset.Y+mouseDelta.Y >= 0 {
						if mouseDelta.Y+windowEnd.Y > parentSize.Y {
							mouseDelta.Y = parentSize.Y - windowEnd.Y
						}
					} else {
						mouseDelta.Y = -windowOffset.Y
					}
				}
				windowOffset = windowOffset.Add(mouseDelta)
				if windowOffset.X < 0 {
					windowOffset.X = 0
				}
				if windowOffset.Y < 0 {
					windowOffset.Y = 0
				}
				c.GUI.LeftButtonWindow.SetOffs(windowOffset)

				videoSize := videoGetWindowSize()
				windowSize := c.GUI.LeftButtonWindow.Size()
				windowEnd = windowOffset.Add(windowSize)
				if windowEnd.X > videoSize.X {
					windowEnd.X = videoSize.X
				}
				if windowEnd.Y > videoSize.Y {
					windowEnd.Y = videoSize.Y
				}
				c.GUI.LeftButtonWindow.SetEnd(windowEnd)
				c.GUI.LeftButtonWindow.SetOffs(windowEnd.Sub(windowSize))
			}
			c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: mousePos})
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		case input.NOX_MOUSE_LEFT_DRAG_END:
			c.GUI.LeftButtonWindow.Flags &= 0xFFFFFFFE
			if c.GUI.LeftButtonWindow.ChildByPos(mousePos) != nil {
				c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DRAG_END, Pos: mousePos})
			} else if c.GUI.LeftButtonWindow.Flags.Has(4) {
				c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DRAG_END, Pos: mousePos})
			}
			endWindowDrag = 1
			mouseStates[input.NOX_MOUSE_LEFT] = 0
		case input.NOX_MOUSE_LEFT_UP:
			c.GUI.LeftButtonWindow.Focus()
			c.GUI.LeftButtonWindow.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: mousePos})
			endWindowDrag = 1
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
			if !upperWindow.Flags.Has(0x20) {
				continue
			}
			if upperWindow.Flags.Has(0x10) {
				continue
			}
			if upperWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(upperWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.TooltipFuncPtr != nil || tooltipTarget.DrawData().Tooltip() != "") {
					tooltipWindow = tooltipTarget
				}
				if upperWindow.Flags.Has(8) {
					tooltipCandidate = tooltipWindow
					pointerWindow = upperWindow.ChildByPos(mousePos)
					if pointerWindow == nil {
						break
					}
					goto dispatchWindowMouse
				}
			}
		}
		for regularWindow := c.GUI.Last(); regularWindow != nil; regularWindow = regularWindow.Prev() {
			if regularWindow.Flags.Has(0x70) {
				continue
			}
			if regularWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(regularWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.TooltipFuncPtr != nil || tooltipTarget.DrawData().Tooltip() != "") {
					tooltipWindow = tooltipTarget
				}
				if regularWindow.Flags.Has(8) {
					tooltipCandidate = tooltipWindow
					pointerWindow = regularWindow.ChildByPos(mousePos)
					if pointerWindow == nil {
						break
					}
					goto dispatchWindowMouse
				}
			}
		}
		for pointerWindow = c.GUI.Last(); pointerWindow != nil; pointerWindow = pointerWindow.Prev() {
			if !pointerWindow.Flags.Has(0x40) {
				continue
			}
			if pointerWindow.Flags.Has(0x10) {
				continue
			}
			if pointerWindow.PointIn(mousePos) {
				tooltipTarget := legacy.FindDeepestWindowAt_46B630(pointerWindow, mousePos.X, mousePos.Y)
				if tooltipWindow == nil && (tooltipTarget.TooltipFuncPtr != nil || tooltipTarget.DrawData().Tooltip() != "") {
					tooltipWindow = tooltipTarget
				}
				if pointerWindow.Flags.Has(8) {
					break
				}
			}
		}
		tooltipCandidate = tooltipWindow
		childUnderCursor = pointerWindow.ChildByPos(mousePos)
	resolvePointerWindow:
		pointerWindow = childUnderCursor
		if childUnderCursor == nil {
			goto resolveTooltip
		}
	dispatchWindowMouse:
		tooltipCandidate = pointerWindow
		if pointerWindow.Flags.Has(0x200) {
			pointerWindow = nil
		} else if pointerWindow != nil {
			c.Nox_client_setCursorType(gui.CursorSelect)
			for i, state := range mouseStates {
				if state == 0 {
					continue
				}
				eventWindow := pointerWindow
				event := &gui.WindowMouseState{State: input.MouseStateCode(state), Pos: mousePos, Wheel: wheelDelta}
				// TODO: looks similar to Window.Focus, but doesn't check flags and uses different global
				if gui.EventRespBool(eventWindow.DispatchInputEvent(event)) {
					if i == 0 && mouseStates[0] == 5 {
						c.GUI.LeftButtonWindow = eventWindow
					}
					mouseStates[i] = 0
				} else {
					for {
						eventWindow = eventWindow.Parent()
						if eventWindow == nil {
							break
						}
						if gui.EventRespBool(eventWindow.DispatchInputEvent(event)) {
							if i == 0 && mouseStates[0] == 5 {
								c.GUI.LeftButtonWindow = eventWindow
							}
							mouseStates[i] = 0
							break
						}
					}
				}
			}
			tooltipWindow = tooltipCandidate
		}
	resolveTooltip:
		if tooltipWindow == nil && windowOrAncestorHidden_46C2A0(pointerWindow) != 0 {
			tooltipWindow = pointerWindow
		}
		if c.Inp.GetDistSlow() {
			if tooltipWindow != nil {
				if tooltipWindow.HasTooltip() {
					sx := uint16(mousePos.X)
					sy := uint16(mousePos.Y)
					packedMousePos := uintptr(uint32(sx) | (uint32(sy) << 16))
					tooltipWindow.TooltipFunc(packedMousePos)
				} else if str := tooltipWindow.DrawData().Tooltip(); str != "" {
					legacy.SetCursorTooltip_4776B0(str)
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
	if endWindowDrag == 1 {
		c.GUI.LeftButtonWindow = nil
	}
}
