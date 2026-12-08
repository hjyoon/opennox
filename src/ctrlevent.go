package opennox

import (
	"bufio"
	"encoding/binary"
	"image"
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	allowEmotionsInSolo = true
)

func init() {
	configBoolPtr("game.extensions.solo_allow_emotes", "", true, &allowEmotionsInSolo)
}

const ctrlEventCap = 128 // Each GAME.EXE queue occupies 128 records of 0x18 bytes.

type queuedControlEvent struct {
	inputTick         uint64 // PE32 record low and high DWORDs at +0x00 and +0x04.
	newMousePress     bool   // A physical Action press remains distinct across consecutive ticks.
	server.PlayerCtrl        // PE32 record: code +0x08, payload +0x0C, active +0x10.
}

type CtrlEventBinding struct {
	keys              []keybind.Key
	events            []keybind.Event
	prev              *CtrlEventBinding // PE32 offset 0x48.
	next              *CtrlEventBinding // PE32 offset 0x4C.
	nextMatching      *CtrlEventBinding // PE32 offset 0x50. Threaded through the matching bindings at 0042D35B.
	nextActive        *CtrlEventBinding // PE32 offset 0x54. Dispatch list prepared at 0042D3FF.
	activeForDispatch bool              // PE32 offset 0x58. Cleared when another match claims the input.
	lastActiveFrame   uint32            // PE32 offset 0x5C. Set to the current game frame at 0042D40A.
}

func (c *CtrlEventBinding) defKey() keybind.Key {
	if len(c.keys) == 0 {
		return 0
	}
	return c.keys[0]
}

func (c *CtrlEventBinding) singleKeyboardKey() bool {
	return len(c.keys) == 1 && c.keys[0].IsKeyboard()
}

func (c *CtrlEventBinding) defEvent() keybind.Event {
	if len(c.events) == 0 {
		return 0
	}
	return c.events[0]
}

type CtrlEventHandler struct {
	frameInputTick                 uint64                           // GAME.EXE 0068AEF8 and 0068AEFC.
	playerOrientation              uint32                           // GAME.EXE 0068C720. The outgoing direction uses 256 steps per turn.
	pendingControls                [ctrlEventCap]queuedControlEvent // GAME.EXE 0068AF00.
	recentControls                 [ctrlEventCap]queuedControlEvent // GAME.EXE 0068BB08.
	bindings                       *CtrlEventBinding                // GAME.EXE 0068C71C points to the first binding.
	pendingWriteIndex              int                              // GAME.EXE 0068C708. Next slot to append.
	pendingReadIndex               int                              // GAME.EXE 0068C70C. Host's next slot to serialize.
	recentControlCount             int                              // GAME.EXE 0068C710. Valid records in recentControls.
	historyReadIndex               int                              // GAME.EXE 0068C714. Host read cursor captured after filling recentControls.
	mouseInputMode_68AEDC          byte                             // Value 2 skips mouse binding and aiming at 0042D2A6 and 0042DC30.
	joystickBindingsBlocked_68BB00 bool
	frameControlFlags_68C724       uint32 // Movement modifiers at 0042D754 and spell pattern completion at 0042DD0B.
	preparedInputPackets           []byte // Complete MSG_PLAYER_INPUT envelopes. PE32 006896D0 holds the records.
	mouseTrace                     *mouseInputTrace
}

// Reset clears the control queue indices and binding list from GAME.EXE 0042CD90.
func (c *CtrlEventHandler) Reset() {
	c.bindings = nil
	c.joystickBindingsBlocked_68BB00 = false
	c.pendingWriteIndex = 0
	c.pendingReadIndex = 0
	c.recentControlCount = 0
	c.historyReadIndex = 0
	if trace := c.mouseTrace; trace != nil {
		clear(trace.pendingControls[:])
		trace.prepared = trace.prepared[:0]
	}
}

func (c *CtrlEventHandler) buildPlayerControls_42D6B0(mousePosition image.Point, activeBindings *CtrlEventBinding) {
	c.frameInputTick = platformTicks()
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasGame(noxflags.GameOnline) {
		// The original CDQ/ADD/ADC sign-extends the 32-bit compensation.
		c.frameInputTick += uint64(int64(int32(inputLatencyCompensation_42E630())))
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		c.pendingWriteIndex = 0
	}
	c.enqueueBoundControls_42D6B0(activeBindings)
	c.enqueuePlayerOrientation_42D6B0(mousePosition)
	if clientPlayerInfo().PlayerClass() != player.Warrior {
		legacy.Nox_xxx_guiSpellTargetClickCheckSend_45DBB0()
	}
	if c.frameControlFlags_68C724&4 != 0 {
		c.queueControl_42E670(player.CCSpellPatternEnd, 0)
	}
	c.suppressRepeatedControls_42DD20()
	c.frameControlFlags_68C724 = 0
	c.dispatchLocalControls_42DE76()
}

func (c *CtrlEventHandler) enqueuePlayerOrientation_42D6B0(mousePosition image.Point) {
	// calculates player orientation
	x := mousePosition.X
	y := mousePosition.Y
	if highlighted := legacy.HighlightedDrawable_476F80(); highlighted != nil {
		y = viewportWorldToScreenY_4739D0(highlighted.Pos().Y)
	}
	viewportSize := videoGetWindowSize()
	relativeX := x - viewportSize.X/2
	relativeY := y - viewportSize.Y/2
	radians := math.Atan2(float64(relativeY), float64(relativeX))

	// TODO: support gamepad again
	//if inpHandler.Gamepad().InRelative() {
	//	p := inpHandler.Gamepad().StickRel().Posf()
	//	radians = math.Atan2(float64(p.Y), float64(p.X))
	//}

	// represent as integer
	direction := int((radians+2*math.Pi)*128.0/math.Pi + 0.5)
	if direction < 0 {
		direction += int((uint(255-direction) >> 8) << 8)
	}
	if direction >= 256 {
		direction -= int((uint(direction) >> 8) << 8)
	}
	c.playerOrientation = uint32(direction)
	c.queueControl_42E670(player.CCOrientation, c.playerOrientation)
}

func (c *CtrlEventHandler) enqueueBoundControls_42D6B0(activeBindings *CtrlEventBinding) {
	fps := noxServer.TickRate()
	pl := getCurPlayer()
	for binding := activeBindings; binding != nil; binding = binding.nextActive {
		for _, event := range binding.events {
			switch event {
			case keybind.EventAction:
				cl := noxClient
				switch cl.Nox_client_getCursorType() {
				case gui.CursorShop:
					shopkeeper := legacy.CursorInteractionTarget_476F90()
					legacy.Nox_xxx_clientTrade_42E850(shopkeeper)
				case gui.CursorTalk:
					speaker := legacy.CursorInteractionTarget_476F90()
					if speaker.XStatus()&0x10 != 0 {
						legacy.Nox_xxx_clientTalk_42E7B0(speaker)
					}
				case gui.CursorUse:
					target := legacy.CursorInteractionTarget_476F90()
					legacy.Nox_xxx_clientCollideOrUse_42E810(target)
				default:
					newMousePress := cl.Inp.GetMouseState(seat.MouseButtonLeft) == input.NOX_MOUSE_LEFT_DOWN &&
						slices.Contains(binding.keys, keybind.KeyLeftMouse)
					c.queueMouseControl(player.CCAction, 0, newMousePress, c.mouseBindingEdge(binding))
				}
			case keybind.EventMoveForward:
				var flags uint32
				flags |= 0x1
				if c.frameControlFlags_68C724&0x8 != 0 {
					flags |= 0x2
				}
				c.queueMouseControl(player.CCMoveForward, flags, false, c.mouseBindingEdge(binding))
			case keybind.EventMoveBackward, keybind.EventMoveLeft, keybind.EventMoveRight:
				var code player.CtrlCode
				switch event {
				case keybind.EventMoveBackward:
					code = player.CCMoveBackward
				case keybind.EventMoveLeft:
					code = player.CCMoveLeft
				case keybind.EventMoveRight:
					code = player.CCMoveRight
				}
				var flags uint32
				if c.frameControlFlags_68C724&0x1 != 0 {
					flags |= 0x1
				}
				if c.frameControlFlags_68C724&0x8 != 0 {
					flags |= 0x2
				}
				c.queueMouseControl(code, flags, false, c.mouseBindingEdge(binding))
			case keybind.EventJump:
				c.queueControl_42E670(player.CCJump, 0)
			case keybind.EventToggleInventory:
				c.queueControl_42E670(player.CCInventory, 0)
			case keybind.EventChat:
				c.queueControl_42E670(player.CCChat, 0)
			case keybind.EventTeamChat:
				if pl.StatusFlags&0x1 == 0 {
					c.queueControl_42E670(player.CCTeamChat, 0)
				}
			case keybind.EventToggleBook:
				c.queueControl_42E670(player.CCReadSpellbook, 0)
			case keybind.EventToggleConsole:
				c.queueControl_42E670(player.CCToggleConsole, 0)
			case keybind.EventIncreaseWindowSize:
				if !nox_xxx_checkGameFlagPause_413A50() {
					c.queueControl_42E670(player.CCIncreaseWindowSize, 0)
				}
			case keybind.EventDecreaseWindowSize:
				if !nox_xxx_checkGameFlagPause_413A50() {
					c.queueControl_42E670(player.CCDecreaseWindowSize, 0)
				}
			case keybind.EventIncreaseGamma:
				c.queueControl_42E670(player.CCIncreaseGamma, 0)
			case keybind.EventDecreaseGamma:
				c.queueControl_42E670(player.CCDecreaseGamma, 0)
			case keybind.EventToggleMap:
				c.queueControl_42E670(player.CCReadMap, 0)
			case keybind.EventCastQueued:
				if !nox_xxx_guiSpellTest_45D9C0() {
					targ := legacy.HighlightedDrawableNetCode_476F40()
					c.queueUnpausedPlayerControl_42E780(player.CCCastQueuedSpell, targ)
				}
			case keybind.EventPhonemeUN:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureUp, 0)
				}
			case keybind.EventPhonemeZO:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureDown, 0)
				}
			case keybind.EventPhonemeET:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureLeft, 0)
				}
			case keybind.EventPhonemeCHA:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureRight, 0)
				}
			case keybind.EventPhonemeIN:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureUpperRight, 0)
				}
			case keybind.EventPhonemeKA:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureUpperLeft, 0)
				}
			case keybind.EventPhonemeDO:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureLowerRight, 0)
				}
			case keybind.EventPhonemeRO:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellGestureLowerLeft, 0)
				}
			case keybind.EventSpellEnd:
				if !nox_xxx_guiSpellTest_45D9C0() {
					c.queueUnpausedPlayerControl_42E780(player.CCSpellPatternEnd, 0)
				}
			case keybind.EventCastRecent:
				if !nox_xxx_guiSpellTest_45D9C0() {
					targ := legacy.HighlightedDrawableNetCode_476F40()
					c.queueUnpausedPlayerControl_42E780(player.CCCastMostRecentSpell, targ)
				}
			case keybind.EventInvokeSlot1:
				c.queueUnpausedPlayerControl_42E780(player.CCCastSpell1, 0)
			case keybind.EventInvokeSlot2:
				c.queueUnpausedPlayerControl_42E780(player.CCCastSpell2, 0)
			case keybind.EventInvokeSlot3:
				c.queueUnpausedPlayerControl_42E780(player.CCCastSpell3, 0)
			case keybind.EventInvokeSlot4:
				c.queueUnpausedPlayerControl_42E780(player.CCCastSpell4, 0)
			case keybind.EventInvokeSlot5:
				c.queueUnpausedPlayerControl_42E780(player.CCCastSpell5, 0)
			case keybind.EventSpellSet1, keybind.EventSpellSet2, keybind.EventSpellSet3, keybind.EventSpellSet4, keybind.EventSpellSet5:
				legacy.Nox_xxx_clientUpdateButtonRow_45E110(int(event - keybind.EventSpellSet1))
			case keybind.EventMapZoomIn:
				c.queueControl_42E670(player.CCMapZoomIn, 0)
			case keybind.EventMapZoomOut:
				c.queueControl_42E670(player.CCMapZoomOut, 0)
			case keybind.EventSwapWeapons:
				c.queueUnpausedPlayerControl_42E780(player.CCNextWeapon, 0)
			case keybind.EventQuickHealth:
				c.queueUnpausedPlayerControl_42E780(player.CCQuickHealthPotion, 0)
			case keybind.EventQuickMana:
				c.queueUnpausedPlayerControl_42E780(player.CCQuickManaPotion, 0)
			case keybind.EventQuickCurePoison:
				c.queueUnpausedPlayerControl_42E780(player.CCQuickCurePoisonPotion, 0)
			case keybind.EventNextSpellSet:
				c.queueUnpausedPlayerControl_42E780(player.CCNextSpellSet, 0)
			case keybind.EventPreviousSpellSet:
				c.queueUnpausedPlayerControl_42E780(player.CCPreviousSpellSet, 0)
			case keybind.EventSelectSpellSet:
				c.queueUnpausedPlayerControl_42E780(player.CCSelectSpellSet, 0)
			case keybind.EventPlaceTrapBomber:
				c.queueUnpausedPlayerControl_42E780(player.CCBuildTrap, 0)
			case keybind.EventTrapDrop:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					gameexDropTrap()
				}
			case keybind.EventTrapBomber1, keybind.EventTrapBomber2, keybind.EventTrapBomber3:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					legacy.Nox_client_trapSetSelect_4604B0(int(event - keybind.EventTrapBomber1))
					clientPlaySoundSpecial(sound.SoundChangeSpellbar, 100)
				}
			case keybind.EventQuit:
				c.queueControl_42E670(player.CCQuit, 0)
			case keybind.EventToggleQuitMenu:
				c.queueControl_42E670(player.CCQuitMenu, 0)
			case keybind.EventToggleServerMenu:
				c.queueControl_42E670(player.CCServerOptions, 0)
			case keybind.EventTaunt:
				if (allowEmotionsInSolo || noxflags.HasGame(noxflags.GameOnline)) && legacyInputSlotElapsed_4160F0(21, fps) {
					markLegacyInputSlotFrame_4160D0(21)
					c.queueControl_42E670(player.CCTaunt, 0)
				}
			case keybind.EventLaugh:
				if (allowEmotionsInSolo || noxflags.HasGame(noxflags.GameOnline)) && legacyInputSlotElapsed_4160F0(20, 2*fps) {
					markLegacyInputSlotFrame_4160D0(20)
					c.queueControl_42E670(player.CCLaugh, 0)
				}
			case keybind.EventPoint:
				if (allowEmotionsInSolo || noxflags.HasGame(noxflags.GameOnline)) && legacyInputSlotElapsed_4160F0(22, fps) {
					markLegacyInputSlotFrame_4160D0(22)
					c.queueControl_42E670(player.CCPoint, 0)
				}
			case keybind.EventInvertSpellTarget:
				c.queueControl_42E670(player.CCInvertSpellTarget, 0)
			case keybind.EventToggleRank:
				if noxflags.HasGame(noxflags.GameOnline) && !binding.singleKeyboardKey() {
					c.queueControl_42E670(player.CCToggleRank, 0)
				}
			case keybind.EventToggleNetstat:
				if !nox_xxx_checkGameFlagPause_413A50() {
					c.queueControl_42E670(player.CCToggleNetstat, 0)
				}
			case keybind.EventToggleGUI:
				c.queueControl_42E670(player.CCToggleGUI, 0)
			case keybind.EventAutoSave:
				if noxflags.HasGame(noxflags.GameModeCoop) && inGameHUDHidden_477600() == 0 {
					c.queueControl_42E670(player.CCAutoSave, 0)
				}
			case keybind.EventAutoLoad:
				if noxflags.HasGame(noxflags.GameModeCoop) && inGameHUDHidden_477600() == 0 {
					c.queueControl_42E670(player.CCAutoLoad, 0)
				}
			case keybind.EventScreenShot:
				c.queueControl_42E670(player.CCScreenShot, 0)
			case keybind.EventCreaturesBanish:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					legacy.Nox_client_orderCreature(0, 0)
				}
			case keybind.EventCreaturesGuard:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					legacy.Nox_client_orderCreature(0, 3)
				}
			case keybind.EventCreaturesEscort:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					legacy.Nox_client_orderCreature(0, 4)
				}
			case keybind.EventCreaturesHunt:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					legacy.Nox_client_orderCreature(0, 5)
				}
			case keybind.EventAcceptItemsBatch:
				if keybindEventCooldownElapsed(event, fps/4) {
					markKeybindEventFrame(event)
					clientAcceptTradeOrDrop()
				}
			}
		}
	}
}

func clientAcceptTradeOrDrop() {
	dialog := legacy.Get_nox_gui_itemAmount_dialog_1319228()
	if dialog == nil {
		return
	}
	if dialog.GetFlags().IsHidden() {
		return
	}
	accept := dialog.ChildByID(3606)
	legacy.HandleItemAmountButton_4C01C0(nil, 16391, accept, 0)
}

func recordPhonemeFlashFrame_476E00(phonemeIndex int) {
	*memmap.PtrUint32(0x5D4594, legacy.PhonemeFlashFramesOffset_6E0128+4*uintptr(phonemeIndex)) = noxServer.Frame()
}

func (c *Client) increaseViewport_4766E0() {
	c.nox_draw_setCutSize(0, 2)
}

func (c *Client) decreaseViewport_4766F0() {
	c.nox_draw_setCutSize(0, -2)
}

// dispatchLocalControls_42DE76 is the local-effects pass within GAME.EXE 0042D6B0.
func (c *CtrlEventHandler) dispatchLocalControls_42DE76() {
	startIndex := 0
	endIndex := 0
	if noxflags.HasGame(noxflags.GameHost) {
		startIndex = c.pendingReadIndex
		endIndex = c.pendingWriteIndex
		if c.pendingWriteIndex < c.pendingReadIndex {
			endIndex = c.pendingWriteIndex + cap(c.pendingControls)
		}
	} else {
		endIndex = c.pendingWriteIndex
	}
	for i := startIndex; i < endIndex; i++ {
		event := &c.pendingControls[i%cap(c.pendingControls)]
		if !event.Active {
			continue
		}
		switch event.Code {
		case player.CCSpellGestureUp: // un
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeUp, 100)
				recordPhonemeFlashFrame_476E00(1)
			}
		case player.CCSpellGestureDown: // zo
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeDown, 100)
				recordPhonemeFlashFrame_476E00(6)
			}
		case player.CCSpellGestureLeft: // et
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeLeft, 100)
				recordPhonemeFlashFrame_476E00(3)
			}
		case player.CCSpellGestureRight: // cha
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeRight, 100)
				recordPhonemeFlashFrame_476E00(4)
			}
		case player.CCSpellGestureUpperRight: // in
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeUpRight, 100)
				recordPhonemeFlashFrame_476E00(2)
			}
		case player.CCSpellGestureUpperLeft: // ka
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeUpLeft, 100)
				recordPhonemeFlashFrame_476E00(0)
			}
		case player.CCSpellGestureLowerRight: // do
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeDownRight, 100)
				recordPhonemeFlashFrame_476E00(7)
			}
		case player.CCSpellGestureLowerLeft: // ro
			if !noxflags.HasGame(noxflags.GameModeChat) {
				clientPlaySoundSpecial(sound.SoundSpellPhonemeDownLeft, 100)
				recordPhonemeFlashFrame_476E00(5)
			}
		case player.CCChat:
			legacy.Nox_client_chatStart_46A430(0)
			event.Active = false
		case player.CCTeamChat:
			legacy.Nox_client_chatStart_46A430(1)
			event.Active = false
		case player.CCReadSpellbook:
			legacy.Nox_client_toggleSpellbook_45AC70()
			event.Active = false
		case player.CCToggleConsole:
			guiCon.Toggle()
			event.Active = false
		case player.CCIncreaseWindowSize:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			noxClient.increaseViewport_4766E0()
			event.Active = false
		case player.CCDecreaseWindowSize:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			noxClient.decreaseViewport_4766F0()
			event.Active = false
		case player.CCIncreaseGamma:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			updateGamma(1)
			event.Active = false
		case player.CCDecreaseGamma:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			updateGamma(-1)
			event.Active = false
		case player.CCQuit:
			requestClientQuit_4460C0()
			event.Active = false
		case player.CCQuitMenu:
			if legacy.BriefingActive_450560() != 0 {
				showCampaignSaveWindow_46D580()
			} else {
				legacy.SetDeferredEscapeRequest_42EB90(1)
			}
			event.Active = false
		case player.CCReadMap:
			toggleMinimap_473610()
			event.Active = false
		case player.CCInventory:
			legacy.Nox_client_toggleInventory_467C60()
			event.Active = false
		case player.CCCastSpell1, player.CCCastSpell2, player.CCCastSpell3, player.CCCastSpell4, player.CCCastSpell5:
			legacy.Nox_client_invokeSpellSlot_45DA50(int(event.Code - player.CCCastSpell1))
			event.Active = false
		case player.CCMapZoomIn:
			legacy.Nox_client_mapZoomIn_4724E0()
			event.Active = false
		case player.CCMapZoomOut:
			legacy.Nox_client_mapZoomOut_472500()
			event.Active = false
		case player.CCNextWeapon:
			legacy.SwapAlternateEquipment_4672C0()
			event.Active = false
		case player.CCQuickHealthPotion:
			legacy.Nox_client_quickHealthPotion_472220()
			event.Active = false
		case player.CCQuickManaPotion:
			legacy.Nox_client_quickManaPotion_472240()
			event.Active = false
		case player.CCQuickCurePoisonPotion:
			legacy.Nox_client_quickCurePoisonPotion_472260()
			event.Active = false
		case player.CCNextSpellSet:
			legacy.Nox_client_spellSetNext_4604F0()
			event.Active = false
		case player.CCPreviousSpellSet:
			legacy.Nox_client_spellSetPrev_460540()
			event.Active = false
		case player.CCSelectSpellSet:
			legacy.Nox_client_spellSetSelect_460590()
			event.Active = false
		case player.CCBuildTrap:
			legacy.Nox_client_buildTrap_45E040()
			event.Active = false
		case player.CCServerOptions:
			if !(noxflags.HasGame(noxflags.GameRoundEnded) || !noxflags.HasGame(noxflags.GameOnline)) {
				legacy.Nox_xxx_guiServerOptsLoad_457500()
			}
			event.Active = false
		case player.CCLaugh:
			nox_xxx_netClientSendSocial(server.HostPlayerIndex, 1, nil, 1)
		case player.CCTaunt:
			nox_xxx_netClientSendSocial(server.HostPlayerIndex, 2, nil, 1)
		case player.CCPoint:
			nox_xxx_netClientSendSocial(server.HostPlayerIndex, 4, nil, 1)
		case player.CCInvertSpellTarget:
			legacy.MarkSpellTargetInversion_460630()
			event.Active = false
		case player.CCToggleRank:
			clientToggleRank()
			event.Active = false
		case player.CCToggleNetstat:
			noxClient.guiFPS.toggleFPSCounter_470A60()
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			event.Active = false
		case player.CCToggleGUI:
			if !noxflags.HasEngine(noxflags.EngineNoRendering) {
				renderGUIEnabled_59ABBC = !renderGUIEnabled_59ABBC
				renderGUIPreference_59ABC0 = renderGUIEnabled_59ABBC
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
			}
			event.Active = false
		case player.CCAutoSave:
			if noxflags.HasGame(noxflags.GameModeCoop) {
				if legacy.CanStartCoopSaveLoad_4DCCB0() != 0 {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					SaveCoop(common.SaveAuto)
				} else {
					clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
				}
			}
			event.Active = false
		case player.CCAutoLoad:
			if noxflags.HasGame(noxflags.GameModeCoop) {
				if legacy.CanStartCoopSaveLoad_4DCCB0() != 0 {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					setCoopPaused_413A00(1)
					message := strMan.GetStringInFile("GUIQuit.c:ReallyLoadMessage", "Ctrlevnt.c")
					title := strMan.GetStringInFile("SelChar.c:LoadLabel", "Ctrlevnt.c")
					NewDialogWindow(nil, title, message, gui.DialogYesButton|gui.DialogNoButton|gui.DialogCloseOnResponse, func() {
						setCoopPaused_413A00(0)
						clientLoadCoopGame(common.SaveAuto)
					}, func() {
						setCoopPaused_413A00(0)
					})
				} else {
					clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
				}
			}
			event.Active = false
		case player.CCScreenShot:
			makeScreenshot()
			event.Active = false
		}
	}
}

func clientToggleRank() {
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	cycleRankView_4703F0()
}

// suppressRepeatedControls_42DD20 is the history pass within GAME.EXE 0042D6B0.
func (c *CtrlEventHandler) suppressRepeatedControls_42DD20() {
	if noxflags.HasGame(noxflags.GameHost) {
		readIndex := c.pendingReadIndex
		copiedCount := 0
		for i := c.historyReadIndex; i != readIndex; i = (i + 1) % cap(c.pendingControls) {
			c.recentControls[copiedCount] = c.pendingControls[i]
			copiedCount++
		}
		if copiedCount > 0 {
			c.historyReadIndex = readIndex
			c.recentControlCount = copiedCount
		}
		historyCount := c.recentControlCount
		for i := readIndex; i != c.pendingWriteIndex; i = (i + 1) % cap(c.pendingControls) {
			if historyCount <= 0 {
				continue
			}
			pending := &c.pendingControls[i]
			for j := 0; j < historyCount; j++ {
				recent := &c.recentControls[j]
				if pending.Code == recent.Code {
					if pending.Code.CanPauseMode() && !pending.newMousePress {
						pending.Active = false
					}
					historyCount = c.recentControlCount
					break
				}
			}
		}
	} else {
		for i := 0; i < c.pendingWriteIndex; i++ {
			pending := &c.pendingControls[i]
			pending.Active = true
			if c.recentControlCount <= 0 {
				continue
			}
			for j := 0; j < c.recentControlCount; j++ {
				recent := &c.recentControls[j]
				if pending.Code == recent.Code {
					if pending.Code.CanPauseMode() && !pending.newMousePress {
						pending.Active = false
					}
					break
				}
			}
		}
		pendingCount := c.pendingWriteIndex
		copy(c.recentControls[:pendingCount], c.pendingControls[:pendingCount])
		c.recentControlCount = c.pendingWriteIndex
	}
}

func (c *CtrlEventHandler) queueControl_42E670(code player.CtrlCode, data uint32) {
	c.enqueueControl(code, data, false)
}

func (c *CtrlEventHandler) enqueueControl(code player.CtrlCode, data uint32, newMousePress bool) {
	if !noxflags.HasGame(noxflags.GameHost) {
		if c.pendingWriteIndex >= cap(c.pendingControls) {
			return
		}
	} else {
		if (c.pendingWriteIndex+1)%cap(c.pendingControls) == c.pendingReadIndex {
			return
		}
	}
	if clientPlayerInfo().PlayerClass() != player.Warrior || !code.IsMagicRelated() {
		writeIndex := c.pendingWriteIndex
		if noxflags.HasGame(noxflags.GameHost) && code.CanPauseMode() {
			for i := c.pendingReadIndex; i != c.pendingWriteIndex; i = (i + 1) % cap(c.pendingControls) {
				if c.pendingControls[i].Code == code {
					return
				}
			}
		}
		c.pendingControls[writeIndex] = queuedControlEvent{
			inputTick:     c.frameInputTick,
			newMousePress: newMousePress,
			PlayerCtrl:    server.PlayerCtrl{Code: code, Data: data, Active: true},
		}
		if trace := c.mouseTrace; trace != nil {
			trace.pendingControls[writeIndex] = 0
		}
		c.pendingWriteIndex = writeIndex + 1
		if noxflags.HasGame(noxflags.GameHost) {
			c.pendingWriteIndex %= cap(c.pendingControls)
		}
	}
}

func (c *CtrlEventHandler) queueUnpausedPlayerControl_42E780(code player.CtrlCode, data uint32) {
	if unit := noxClient.ClientPlayerUnit(); unit != nil && !unit.Flags().Has(object.FlagNoUpdate) {
		if !nox_xxx_checkGameFlagPause_413A50() {
			c.queueControl_42E670(code, data)
		}
	}
}

func inputLatencyCompensation_42E630() uint32 {
	sst := getServerSettings()
	switch *(*uint32)(unsafe.Pointer(&sst.LatencyCompensationMode)) {
	case 1:
		return legacy.MinimumRemotePlayerLatency_554290()
	case 2:
		return legacy.AverageRemotePlayerLatency_554300()
	case 3:
		return *(*uint32)(unsafe.Pointer(&sst.LatencyCompensationDelay))
	}
	return 0
}

func (c *CtrlEventHandler) BindingTitle_42E8E0(event keybind.Event, bindingIndex int) string {
	for binding := c.bindings; binding != nil; binding = binding.next {
		for _, boundEvent := range binding.events {
			if boundEvent != event {
				continue
			}
			bindingIndex--
			if bindingIndex <= 0 {
				if key := binding.defKey(); key.IsValid() {
					return key.Title(strMan)
				}
			}
		}
	}
	return ""
}

func (c *CtrlEventHandler) addBinding(ce *CtrlEventBinding) {
	ce.prev = nil
	ce.next = c.bindings
	if c.bindings != nil {
		c.bindings.prev = ce
	}
	c.bindings = ce
}

func (c *CtrlEventHandler) listBindings() []*CtrlEventBinding {
	var tail *CtrlEventBinding
	for it := c.bindings; it != nil; it = it.next {
		tail = it
	}
	if tail == nil {
		return nil
	}
	var out []*CtrlEventBinding
	for it := tail; it != nil; it = it.prev {
		out = append(out, it)
	}
	return out
}

func parseConfigHotkeysLine_42CF50(configText string) int {
	reader := strings.NewReader(configText)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if len(line) == 0 || line[0] == '-' || line[0] == '#' {
			continue
		}
		equalsIndex := strings.IndexByte(line, '=')
		if equalsIndex < 0 {
			noxClient.Log.Error("invalid input config", "line", line)
			continue
		}
		keySpec := strings.TrimSpace(line[:equalsIndex])
		eventSpec := strings.TrimSpace(line[equalsIndex+1:])
		return parseConfigHotkeyBinding(keySpec, eventSpec)
	}
	return 0
}

func parseConfigHotkeyBinding(keySpec, eventSpec string) int {
	c := noxClient
	switch keySpec {
	case "MousePickup":
		pickupButton := strings.ToLower(eventSpec)
		for i, s := range noxMouseSelectOpt {
			if pickupButton == strings.ToLower(s) {
				legacy.SetPickupMouseButton_430AA0(i)
				return 1
			}
		}
		legacy.SetPickupMouseButton_430AA0(0)
		return 1
	}
	binding := new(CtrlEventBinding)
	for _, s := range strings.Split(keySpec, "+") {
		s = strings.TrimSpace(s)
		if k := keybind.KeyByName(s); k != 0 {
			binding.keys = append(binding.keys, k)
		}
	}
	for _, s := range strings.Split(eventSpec, "+") {
		s = strings.TrimSpace(s)
		if b := keyBinding.EventByName(s); b != nil && b.Event != 0 {
			binding.events = append(binding.events, b.Event)
		}
	}
	c.ctrl.addBinding(binding)
	return 1
}

func writeConfigHotkeys(sect *cfg.Section) {
	c := noxClient
	pickupButtonIndex := int(legacy.PickupMouseButton_430AF0())
	sect.Set("MousePickup", noxMouseSelectOpt[pickupButtonIndex])
	for _, it := range c.ctrl.listBindings() {
		var keys []string
		for _, k := range it.keys {
			if !k.IsValid() {
				continue
			}
			keys = append(keys, k.String())
		}
		var vals []string
		for _, k := range it.events {
			if b := keyBinding.EventByCode(k); b != nil && b.Name != "" {
				vals = append(vals, b.Name)
			}
		}
		sect.Set(strings.Join(keys, " + "), strings.Join(vals, " + "))
	}
}

func (c *CtrlEventHandler) preparePlayerInputPackets_42D510() {
	packets := c.preparedInputPackets[:0]
	packetStart := -1
	trace := c.mouseTrace
	if trace != nil {
		trace.prepared = trace.prepared[:0]
	}
	appendRecord := func(index int) {
		event := &c.pendingControls[index]
		if !event.Active {
			if trace != nil {
				if id := trace.pendingControls[index]; id != 0 {
					trace.recordControl("control_suppressed", id, noxServer.Frame(), event.Code, "")
				}
			}
			return
		}
		dataSize := event.Code.DataSize()
		// The wire length is one byte. Split only between complete records;
		// keep all envelopes together so the sender can enqueue them atomically.
		if packetStart < 0 || len(packets)-packetStart-2+4+dataSize > 255 {
			packetStart = len(packets)
			packets = append(packets, byte(netmsg.MSG_PLAYER_INPUT), 0)
		}
		if trace != nil {
			if id := trace.pendingControls[index]; id != 0 {
				trace.prepared = append(trace.prepared, inputtrace.ControlMark{Offset: len(packets), ID: id})
				trace.recordControl("control_encoded", id, noxServer.Frame(), event.Code, "")
			}
		}
		packets = append(packets, byte(event.Code), 0, 0, 0)
		if dataSize != 0 {
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], event.Data)
			packets = append(packets, b[:dataSize]...)
		}
		packets[packetStart+1] = byte(len(packets) - packetStart - 2)
	}
	now := platformTicks()
	if noxflags.HasGame(noxflags.GameHost) {
		i := c.pendingReadIndex
		for ; i != c.pendingWriteIndex; i = (i + 1) % cap(c.pendingControls) {
			event := &c.pendingControls[i]
			if event.inputTick > now+50 {
				break
			}
			appendRecord(i)
		}
		// Leave the first not-yet-due event and its tail queued for a later frame.
		c.pendingReadIndex = i
	} else {
		for i := 0; i < c.pendingWriteIndex; i++ {
			appendRecord(i)
		}
	}
	c.preparedInputPackets = packets
}

func (c *CtrlEventHandler) hasDefBinding(ev keybind.Event, key keybind.Key) bool {
	for it := c.bindings; it != nil; it = it.next {
		if it.defEvent() == ev && it.defKey() == key {
			return true
		}
	}
	return false
}
