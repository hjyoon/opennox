package legacy

import (
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"image"
	"unsafe"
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
	Nox_xxx_cliUpdateCameraPos_435600        func(x, y int)
	Sub_437260                               func()
	Get_nox_client_texturedFloors_154956     func() bool
	Sub_480860                               func(dst, src []uint16, w int, a4p, a5p []uint32)
	Sub_473970                               func(a1 image.Point) image.Point
	Nox_client_isConnected                   func() bool
	Nox_client_gui_set_flag_815132           func(v int)
	Nox_client_onClientStatusA               func(v int)
	Nox_client_setRenderGUI                  func(v int)
	Nox_client_getRenderGUI                  func() int
	Nox_gui_makeAnimation_43C5B0             func(win *gui.Window, x1, y1, x2, y2, in_dx, in_dy, out_dx, out_dy int) *gui.Anim
	Nox_gui_console_flagXxx_451410           func() int
	Nox_gui_console_Hide_4512B0              func() int
	Sub_44A4A0                               func() int
	Nox_xxx_dialogMsgBoxCreate_449A10        func(win *gui.Window, title, text string, a4 gui.DialogFlags, a5, a6 func())
	Sub_449E00                               func(a1 string) int
	Sub_449E30                               func(a1 string) int
	Sub_449E60                               func(a1 int8) uintptr
	Sub_449EA0                               func(a1 gui.DialogFlags)
	Sub_44A4E0                               func() int
	Sub_44A4B0                               func()
	Sub_44A360                               func(a1 int)
	Sub_4706C0                               func(a1 int)
	WinMainMenuAnimOutStartFnc               func() int
	Sub_44E320                               func()
	WinMainMenuAnimOutDoneFnc                func() int
	Sub_4A24C0                               func(a1 int) int
	Nox_game_showMainMenu_4A1C00             func() int
	Sub_43BE40                               func(a1 int)
	Sub_43BE30                               func() int
	Sub_4A18E0                               func(a1 *gui.Window, a2, a3, a4 int) int
	NoxGameShowGameSelNative                 func() int
	Sub_473670                               func() int
	Nox_client_toggleMap_473610              func() int
	Nox_client_refreshServerList_4378B0      func()
	Sub_438770_waitList                      func()
	Nox_xxx_createSocketLocal                func(port int) error
	Sub_554D10                               func() int
	Sub_4373A0                               func()
	Nox_video_setMenuOptions                 func(win *gui.Window)
	Nox_video_applyOptions                   func()
	Nox_gui_menu_proc_ext                    func(id int) int
	Sub_4A19F0                               func(name strman.ID)
	Sub_4AAA10                               func() int
	Sub_4C3A90                               func(a1, a2 int, a3 unsafe.Pointer, a4 int) int
	Sub_4CBE70                               func(a1, a2 int, a3 unsafe.Pointer, a4 int) int
	Sub_4A1A40                               func(a1 int)
	Nox_new_window_from_file                 func(name string, fnc gui.WindowFunc) *gui.Window
	Sub_446380                               func()
	Sub_445B40                               func() int
	Sub_4A1BE0                               func(a1 int) int
	Sub_41E300                               func(a1 int) int
	Sub_4A50A0                               func() int
	Sub_4A50D0                               func() int
	Nox_client_resetScreenParticles_431510   func()
	Sub_46D6F0                               func() int
	Sub_44A400                               func()
	Nox_game_showSelChar_4A4DB0              func() int
	Nox_savegame_sub_46D580                  func()
	Sub_450580                               func()
	Sub_4DB170                               func(a1 bool, a2 unsafe.Pointer, a3 int)
	Sub_4C26F0                               func(a1 *gui.Window) int
	NewButtonOrCheckbox                      func(parent *gui.Window, status gui.StatusFlags, px, py, w, h int, draw *gui.WindowData) *gui.Window
	InputSetKeyTimeoutLegacy                 func(key byte)
	InputKeyCheckTimeoutLegacy               func(key byte, dt uint32) bool
	Sub_416120                               func(key byte) bool
	Sub_416170                               func(key int) int
	Sub_416150                               func(key, ts int) int
	Nox_xxx_keybind_nameByTitle_42E960       func(title string) keybind.Key
	Nox_xxx_bindevent_bindNameByTitle_42EA40 func(title string) *keybind.BindEvent
	Sub_4C3B70                               func()
	Sub_4CBBF0                               func()
	Nox_input_reset_430140                   func(a1 int)
	Sub_42BFB0                               func()
	Sub_42C310                               func(a1 int, a2 uint16)
	Sub_42C2E0                               func(a1 int) uint16
	Sub_42C300                               func() uint16
	Sub_42BFE0                               func()
	Sub_4E3AD0                               func(ind int) int
	Nox_video_getCutSize_4766D0              func() int
	Nox_video_setCutSize_4766A0              func(v int)
	Nox_video_setGammaSlider                 func(v int)
	Get_video_mode_string                    func(id int) string
	Nox_getBackbufWidth                      func() int
	Nox_getBackbufHeight                     func() int
	Nox_video_getFullScreen                  func() int
	Nox_video_setFullScreen                  func(v int)
	Sub_430C30_set_video_max                 func(w, h int)
	VideoGetMaxSize                          func() image.Point
	Nox_video_callCopyBackBuffer_4AD170      func()
	Nox_getBackbufferPitch                   func() int
	Nox_client_clearScreen_440900            func()
	Nox_draw_setCutSize_476700               func(cutPerc int, a2 int)
	Nox_xxx_bookSaveSpellForDragDrop_477640  func(a1, a2 int)
	Nox_xxx_bookSpellDnDclear_477660         func()
	Nox_xxx_bookGetSpellDnDType_477670       func() int
	Nox_xxx_cursorSetDraggedItem_477690      func(a1 *client.Drawable)
	Nox_xxx_cursorResetDraggedItem_4776A0    func()
	Sub_478000                               func() int
)
