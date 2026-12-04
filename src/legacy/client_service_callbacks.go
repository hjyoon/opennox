package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

var (
	Nox_thing_debug_draw                     func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_monster_draw                   func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vector_animate_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_animate_state_draw             func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_player_draw                    func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_npc_draw                       func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_particle_draw                  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_client_parseConfigHotkeysLine_42CF50 func(s string) int
	UpdateCameraCenter_435600                func(centerX, centerY int)
	ApplyViewportRenderClip_437260           func()
	Get_nox_client_texturedFloors_154956     func() bool
	ViewportScreenToWorld_473970             func(screenPos image.Point) image.Point
	Nox_client_isConnected                   func() bool
	SetMenuShellActive_69B5B0                func(active int)
	Nox_client_onClientStatusA               func(v int)
	Nox_client_setRenderGUI                  func(v int)
	Nox_client_getRenderGUI                  func() int
	CreateMenuSlideAnimation_43C5B0          func(window *gui.Window, shownX, shownY, hiddenX, hiddenY, slideInX, slideInY, slideOutX, slideOutY int) *gui.Anim
	Nox_gui_console_flagXxx_451410           func() int
	Nox_gui_console_Hide_4512B0              func() int
	HasModalDialog_44A4A0                    func() int
	OpenModalDialog_449A10                   func(owner *gui.Window, title, text string, flags gui.DialogFlags, confirm, cancel func())
	SetModalDialogTitle_449E00               func(title string) int
	SetModalDialogText_449E30                func(text string) int
	ModalDialogEntryTextPointer_449E60       func(entrySelector int8) uintptr
	SetModalDialogFlags_449EA0               func(flags gui.DialogFlags)
	CancelModalDialog_44A4E0                 func() int
	RestoreModalDialog_44A4B0                func()
	SetModalDialogFont_44A360                func(useLargeFont int)
	UpdateFPSCounterVisibility_4706C0        func(requestShow int)
	StartMainMenuSlideOut_4A1D40             func() int
	FinishBriefingFadeIn_44E320              func()
	FinishMainMenuSlideOut_4A1D80            func() int
	SetMainMenuLoadingTextHidden_4A24C0      func(hidden int) int
	ShowMainMenu_4A1C00                      func() int
	SetMenuAnimationState_43BE40             func(state int)
	MenuAnimationState_43BE30                func() int
	HandleMenuEscape_4A18E0                  func(window *gui.Window, event, first, second int) int
	ShowServerBrowser_4379F0                 func() int
	MinimapVisible_473670                    func() int
	ToggleMinimap_473610                     func() int
	RefreshLobbyServerList_4378B0            func()
	CollectLobbyDiscoveryResults_438770      func()
	OpenLobbyDiscoverySocket_554B40          func(port int) error
	StopLobbyDiscovery_554D10                func() int
	BackFromServerBrowser_4373A0             func()
	Nox_video_setMenuOptions                 func(win *gui.Window)
	Nox_video_applyOptions                   func()
	Nox_gui_menu_proc_ext                    func(id int) int
	SetBackButtonLabel_4A19F0                func(name strman.ID)
	FinishOptionsMenuSlideOut_4AAA10         func() int
	HandleGameInputOptionsEvent_4C3A90       func(windowWord, event int, sender unsafe.Pointer, eventData int) int
	HandleMenuInputOptionsEvent_4CBE70       func(windowWord, event int, sender unsafe.Pointer, eventData int) int
	SetOptionsButtonEnabled_4A1A40           func(enabled int)
	Nox_new_window_from_file                 func(name string, fnc gui.WindowFunc) *gui.Window
	FinishShutdown_446380                    func()
	LoadCoopAutosave_445B40                  func() int
	SetOptionsBackEnabled_4A1BE0             func(enabled int) int
	ChangeWOLState_41E300                    func(state int) int
	StartCharacterSelectionSlideOut_4A50A0   func() int
	FinishCharacterSelectionSlideOut_4A50D0  func() int
	ResetScreenParticles_431510              func()
	HideCampaignSaveWindow_46D6F0            func() int
	DismissActiveDialog_44A400               func()
	ShowCharacterSelection_4A4DB0            func() int
	ShowCampaignSaveWindow_46D580            func()
	FinishBriefingPlayback_450580            func()
	SetCoopSaveRequest_4DB170                func(requested bool, exit unsafe.Pointer, delayFrames int)
	DrawSummonCommandPopup_4C26F0            func(window *gui.Window) int
	NewButtonOrCheckbox                      func(parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window
	MarkLegacyInputSlotFrame_4160D0          func(slot byte)
	LegacyInputSlotElapsed_4160F0            func(slot byte, frames uint32) bool
	LegacyInputSlotFrameDiffers_416120       func(slot byte) bool
	ClearLegacyInputSlotFrame_416170         func(slot int) int
	SetLegacyInputSlotFrame_416150           func(slot, frame int) int
	Nox_xxx_keybind_nameByTitle_42E960       func(title string) keybind.Key
	Nox_xxx_bindevent_bindNameByTitle_42EA40 func(title string) *keybind.BindEvent
	RefreshGameInputBindingLists_4C3B70      func()
	RefreshMenuInputBindingLists_4CBBF0      func()
	ResetClientInput_430140                  func(focusEvent int)
	ResetMapObjectTypeTOC_42BFB0             func()
	SetMapObjectTypeCode_42C310              func(typeIndex int, typeCode uint16)
	MapObjectTypeCode_42C2E0                 func(typeIndex int) uint16
	MapObjectTypeCodeCount_42C300            func() uint16
	BuildMapObjectTypeTOC_42BFE0             func()
	ObjectTypeNeedsServerInstance_4E3AD0     func(typeIndex int) int
	Nox_video_getCutSize_4766D0              func() int
	Nox_video_setCutSize_4766A0              func(v int)
	Nox_video_setGammaSlider                 func(v int)
	Get_video_mode_string                    func(id int) string
	Nox_getBackbufWidth                      func() int
	Nox_getBackbufHeight                     func() int
	Nox_video_getFullScreen                  func() int
	Nox_video_setFullScreen                  func(v int)
	SetVideoMaxSize_430C30                   func(width, height int)
	VideoGetMaxSize                          func() image.Point
	Nox_video_callCopyBackBuffer_4AD170      func()
	Nox_getBackbufferPitch                   func() int
	Nox_client_clearScreen_440900            func()
	Nox_draw_setCutSize_476700               func(percent, relativeDelta int)
	Nox_xxx_bookSaveSpellForDragDrop_477640  func(spellID, spellKind int)
	Nox_xxx_bookSpellDnDclear_477660         func()
	Nox_xxx_bookGetSpellDnDType_477670       func() int
	Nox_xxx_cursorSetDraggedItem_477690      func(item *client.Drawable)
	Nox_xxx_cursorResetDraggedItem_4776A0    func()
	CancelInventoryAndSpellDrag_478000       func() int
)
