package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	ctfHUDActiveOffset_6D39FC             = 1045608 // GAME.EXE 0x455AE5 sets the Capture the Flag HUD active.
	ctfTrackedFlagCountOffset_6D3A10      = 1045628 // GAME.EXE 0x455B02 stores the number of flag indicators.
	ctfFlagStateByTeamIDBaseOffset_6D39FF = 1045611 // GAME.EXE 0x455D8F writes the state using the team ID.
	ctfFlagStatus1Through4Offset_6D3A00   = 1045612 // GAME.EXE 0x455AC8 clears the first four indicator statuses.
	ctfFlagStatus5Through8Offset_6D3A04   = 1045616 // GAME.EXE 0x455ACE clears the next four indicator statuses.
	ctfFlagStatus9Through12Offset_6D3A08  = 1045620 // GAME.EXE 0x455ADA clears four indicator statuses.
	ctfFlagStatus13Through16Offset_6D3A0C = 1045624 // GAME.EXE 0x455AEF clears the final four indicator statuses.
	flagBallHUDStatusOffset_6D3A20        = 1045644 // GAME.EXE 0x45614A stores the ball status.
)

type objectiveHUDDrawIDs struct {
	ctf, flagball unsafe.Pointer
}

var ctfTeamBorder, flagballTeamBorder noxrender.ImageHandle

func setObjectiveHUDHidden(w *gui.Window, hidden bool) int32 {
	if w == nil {
		return -2
	}
	w.SetHidden(hidden)
	return 0
}

func showObjectiveHUD(w *gui.Window, show, active bool) int32 {
	if show && active && gui.StatusFlags(windowFlags46ADA0(w)).IsHidden() {
		return int32(w.ShowModal())
	}
	return setObjectiveHUDHidden(w, true)
}

func updateCTFHUDVisibility_455A00(show bool) int32 {
	return showObjectiveHUD(serverWindows.ctfHUD, show, memmap.Uint32(0x5D4594, ctfHUDActiveOffset_6D39FC) != 0)
}

func hideCTFHUD455C10() int32 {
	*memmap.PtrUint32(0x5D4594, ctfHUDActiveOffset_6D39FC) = 0
	return updateCTFHUDVisibility_455A00(false)
}

func HideCTFHUD_455C10() { hideCTFHUD455C10() }

func updateFlagBallHUDVisibility_455F10(show bool) int32 {
	return showObjectiveHUD(serverWindows.flagballHUD, show, legacyWords.flagBallHUDActive_6D3A1C != 0)
}

func hideFlagBallHUD456050() int32 {
	legacyWords.flagBallHUDActive_6D3A1C = 0
	return updateFlagBallHUDVisibility_455F10(false)
}

func HideFlagBallHUD_456050() { hideFlagBallHUD456050() }

func destroyObjectiveHUD(w *gui.Window) int32 {
	if w == nil {
		return 0
	}
	if !GetClient().Cli().GUI.OwnsWindow(w) {
		return -2
	}
	w.Destroy()
	return 0
}

func destroyCTFHUD455EE0() int32 {
	result := destroyObjectiveHUD(serverWindows.ctfHUD)
	serverWindows.ctfHUD = nil
	*memmap.PtrUint32(0x5D4594, ctfHUDActiveOffset_6D39FC) = 0
	return result
}

func destroyFlagBallHUD456240() int32 {
	result := destroyObjectiveHUD(serverWindows.flagballHUD)
	serverWindows.flagballHUD = nil
	legacyWords.flagBallHUDActive_6D3A1C = 0
	return result
}

func DestroyCTFHUD_455EE0() { destroyCTFHUD455EE0() }

func DestroyFlagBallHUD_456240() { destroyFlagBallHUD456240() }

func objectiveHUDViewportSize() (int, int) {
	var width, height, depth int
	Nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(&width, &height, &depth)
	maxSize := VideoGetMaxSize()
	return min(int(int32(width)), int(int32(maxSize.X))), min(int(int32(height)), int(int32(maxSize.Y)))
}

func startCTFHUD455A50(count byte) byte {
	teamObjectByNetCode418C80(clientPlayerNetCode)
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		return 0
	}
	w := serverWindows.ctfHUD
	if w == nil {
		if !loadCTFHUD455C30() {
			return 0
		}
		w = serverWindows.ctfHUD
	}
	width, height := objectiveHUDViewportSize()
	for _, off := range [...]uintptr{ctfFlagStatus1Through4Offset_6D3A00, ctfFlagStatus5Through8Offset_6D3A04, ctfFlagStatus9Through12Offset_6D3A08} {
		*memmap.PtrUint32(0x5D4594, off) = 0
	}
	*memmap.PtrUint32(0x5D4594, ctfHUDActiveOffset_6D39FC) = 1
	*memmap.PtrUint32(0x5D4594, ctfFlagStatus13Through16Offset_6D3A0C) = 0
	for id := int32(8811); id <= 8826; id++ {
		setObjectiveHUDHidden(legacyWindowChildByID(w, id), true)
	}
	countCell := memmap.PtrUint8(0x5D4594, ctfTrackedFlagCountOffset_6D3A10)
	*countCell = count
	var last *gui.Window
	if count != 0 {
		for i := 0; i < int(*countCell); i++ {
			last = legacyWindowChildByID(w, int32(i)+8811)
			setObjectiveHUDHidden(last, false)
		}
	}
	n := int(*countCell)
	x := width - w.SizeVal.X
	if n <= 4 {
		x = width - w.SizeVal.X/2
	}
	w.Off.X = x - 91
	w.EndPos.X = w.SizeVal.X + w.Off.X
	switch {
	case n <= 4:
		if last == nil {
			*memmap.PtrUint32(0x5D4594, ctfHUDActiveOffset_6D39FC) = 0
			return byte(n)
		}
		w.Off.Y = height - 40*n
	case n <= 8:
		w.Off.Y = height - w.SizeVal.Y/2
	default:
		w.Off.Y = height - w.SizeVal.Y
	}
	w.EndPos.Y = w.SizeVal.Y + w.Off.Y
	return byte(w.ShowModal())
}

func startFlagBallHUD455F60() int32 {
	teamObjectByNetCode418C80(clientPlayerNetCode)
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		return 0
	}
	w := serverWindows.flagballHUD
	if w == nil {
		if !loadFlagBallHUD456070() {
			return 0
		}
		w = serverWindows.flagballHUD
	}
	width, height := objectiveHUDViewportSize()
	legacyWords.flagBallHUDActive_6D3A1C = 1
	w.Off = image.Pt(width-w.SizeVal.X/3-91, height-120)
	w.EndPos = w.SizeVal.Add(w.Off)
	*memmap.PtrUint8(0x5D4594, flagBallHUDStatusOffset_6D3A20) = server.GameBallAtHome
	return int32(w.ShowModal())
}

func StartFlagBallHUD_455F60() { startFlagBallHUD455F60() }

func installObjectiveHUDDraw(w *gui.Window, id unsafe.Pointer, draw gui.WindowDrawFunc) {
	w.SetAllFuncs(nil, draw, nil)
	if id != nil {
		w.SetDrawC(id)
	}
}

func drawObjectiveHUDImage(handle noxrender.ImageHandle, x, y int32) {
	if handle == nil {
		return
	}
	r := GetClient().R2()
	r.DrawImageAt(r.GetBag().AsImage(handle), image.Pt(int(x), int(y)))
}

func drawCTFHUD455CD0(w *gui.Window, d *gui.WindowData) int {
	pos := w.GlobalPos()
	index := uint8(int32(w.ID()) - 8811)
	handle := d.BgImageHnd
	switch memmap.Uint8(0x5D4594, ctfFlagStatus1Through4Offset_6D3A00+uintptr(index)) {
	case server.TeamFlagCarried:
		handle = d.EnImageHnd
	case server.TeamFlagDropped:
		handle = d.DisImageHnd
	}
	drawObjectiveHUDImage(handle, int32(pos.X), int32(pos.Y))
	if w.Flags.Has(gui.StatusAbove) {
		drawObjectiveHUDImage(ctfTeamBorder, int32(pos.X)-4, int32(pos.Y)-4)
	}
	return 1
}

func drawFlagBallHUD4560D0(w *gui.Window, d *gui.WindowData) int {
	pos := w.GlobalPos()
	drawObjectiveHUDImage(d.BgImageHnd, int32(pos.X), int32(pos.Y))
	if w.Flags.Has(gui.StatusAbove) {
		drawObjectiveHUDImage(flagballTeamBorder, int32(pos.X)-4, int32(pos.Y)-4)
	}
	return 1
}

func setObjectiveHUDTeam455E70(index byte) int32 {
	w := serverWindows.ctfHUD
	for i := 0; i < int(memmap.Uint8(0x5D4594, ctfTrackedFlagCountOffset_6D3A10)); i++ {
		if child := legacyWindowChildByID(w, int32(i)+8811); child != nil {
			child.Flags &^= gui.StatusAbove
		}
	}
	child := legacyWindowChildByID(w, int32(index)+8810)
	if child == nil {
		return -2
	}
	previous := child.Flags
	child.Flags |= gui.StatusAbove
	return int32(previous)
}

const (
	clientCTFSource      = `C:\\NoxPost\\src\\client\\Gui\\GUI_CTF.c`
	clientFlagBallSource = `C:\\NoxPost\\src\\client\\Gui\\guifb.c`
)

func setObjectiveHUDTooltip(w *gui.Window, key, source string) {
	text := alloc.GoString16(loadLocalizedString(key, source))
	w.DrawData().SetTooltip(GetClient().Cli().Strings(), text)
}

func loadCTFHUD455C30() bool {
	if serverWindows.ctfHUD != nil {
		return true
	}
	root := Nox_new_window_from_file("GUI_CTF.wnd", nil)
	serverWindows.ctfHUD = root
	if root == nil {
		return false
	}
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasEnd)
	for id := int32(8811); id <= 8826; id++ {
		child := legacyWindowChildByID(serverWindows.ctfHUD, id)
		if child == nil {
			return false
		}
		installObjectiveHUDDraw(child, objectiveHUDDraw.ctf, drawCTFHUD455CD0)
		setObjectiveHUDTooltip(child, "FlagHomeTT", clientCTFSource)
	}
	updateCTFHUDVisibility_455A00(false)
	ctfTeamBorder = noxrender.ImageHandle(Nox_xxx_gLoadImg("FlagTeamBorder").C())
	return true
}

func loadFlagBallHUD456070() bool {
	if serverWindows.flagballHUD != nil {
		return true
	}
	w := Nox_new_window_from_file("gui_fb.wnd", nil)
	serverWindows.flagballHUD = w
	if w == nil {
		return false
	}
	w.AnchorToCanvas(gui.CanvasEnd, gui.CanvasEnd)
	installObjectiveHUDDraw(w, objectiveHUDDraw.flagball, drawFlagBallHUD4560D0)
	updateFlagBallHUDVisibility_455F10(false)
	flagballTeamBorder = noxrender.ImageHandle(Nox_xxx_gLoadImg("FlagTeamBorder").C())
	return true
}

func LoadCTFHUD_455C30() int { return bool2int(loadCTFHUD455C30()) }

func LoadFlagBallHUD_456070() int { return bool2int(loadFlagBallHUD456070()) }

// GAME.EXE 00455D80 (PE32 file offset 0x55D80) sets the flag indicator for a team.
func setCTFHUDStatus_455D80(teamID, flagState byte) {
	if teamID > 16 {
		return
	}
	*memmap.PtrUint8(0x5D4594, ctfFlagStateByTeamIDBaseOffset_6D39FF+uintptr(teamID)) = flagState
	child := legacyWindowChildByID(serverWindows.ctfHUD, int32(teamID)+8810)
	if child == nil {
		return
	}
	var key string
	switch flagState {
	case server.TeamFlagAtHome:
		key = "FlagHomeTT"
	case server.TeamFlagCarried:
		key = "TheirFlagCarriedTT"
		if child.Flags.Has(gui.StatusAbove) {
			key = "YourFlagCarriedTT"
		}
	case server.TeamFlagDropped:
		key = "FlagAwayTT"
	default:
		return
	}
	setObjectiveHUDTooltip(child, key, clientCTFSource)
}

// GAME.EXE 00456140 (PE32 file offset 0x56140) updates the ball indicator.
func setFlagBallHUDStatus_456140(ballState byte) {
	*memmap.PtrUint8(0x5D4594, flagBallHUDStatusOffset_6D3A20) = ballState
	root := serverWindows.flagballHUD
	if root == nil {
		return
	}
	var imageName, tooltip string
	switch ballState {
	case server.GameBallAtHome:
		imageName, tooltip = "BallAtHome", "BallHomeTT"
	case server.GameBallAway:
		imageName, tooltip = "BallAway", "BallAwayTT"
	case server.GameBallCarriedByRed:
		imageName, tooltip = "BallRed", "BallRedTT"
	case server.GameBallCarriedByBlue:
		imageName, tooltip = "BallBlue", "BallBlueTT"
	default:
		return
	}
	root.DrawData().BgImageHnd = noxrender.ImageHandle(Nox_xxx_gLoadImg(imageName).C())
	setObjectiveHUDTooltip(root, tooltip, clientFlagBallSource)
}

func UpdateCTFHUDVisibility_455A00(show int) { updateCTFHUDVisibility_455A00(int32(show) != 0) }
func UpdateFlagBallHUDVisibility_455F10(show int) {
	updateFlagBallHUDVisibility_455F10(int32(show) != 0)
}
