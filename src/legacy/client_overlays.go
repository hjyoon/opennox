package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const clientOverlayStrings = "C:\\NoxPost\\src\\client\\System\\client.c"

// ClientHUDVisibilityAppliedOffset_69A5CC records the visibility propagated by 0043711C.
const ClientHUDVisibilityAppliedOffset_69A5CC = 0x69A5CC - 0x5D4594

const (
	progressOverlayStartupFrame              = 2                   // GAME.EXE 00436594 makes frame two a trigger.
	progressOverlayTriggerFrameOffset_69A924 = 0x69A924 - 0x5D4594 // GAME.EXE 004365AB records the last triggering frame.
	progressOverlayBackgroundOffset_69B360   = 0x69B360 - 0x5D4594 // GAME.EXE 00436291 caches MenuSystemBG.
	roundEndOverlayStyleOffset_69A5C8        = 0x69A5C8 - 0x5D4594 // GAME.EXE 00435716 stores the result's background style.
	roundEndOverlayTextOffset_69A704         = 0x69A704 - 0x5D4594 // GAME.EXE 00435705 copies the result text here.
	roundEndOverlayBackgroundsOffset_69A904  = 0x69A904 - 0x5D4594 // GAME.EXE 00436421 looks up a cached image by style.
	clientMapInfoTextOffset_69A604           = 0x69A604 - 0x5D4594 // GAME.EXE 00436F82 formats all three lines in this buffer.
)

// The PE32 result buffer ends at the first background image pointer.
const roundEndOverlayTextUnits = (roundEndOverlayBackgroundsOffset_69A904 - roundEndOverlayTextOffset_69A704) / 2

// The result text follows the map info scratch buffer in the PE32 layout.
const clientMapInfoTextUnits = (roundEndOverlayTextOffset_69A704 - clientMapInfoTextOffset_69A604) / 2

// GAME.EXE 00436435 selects from the resource names pointed to by 0059BED0.
var roundEndOverlayBackgroundNames_59BED0 = [...]string{
	roundEndVictoryOrTieBackground: "GameVictory",
	roundEndLossBackground:         "GameDefeat",
}

// progressOverlayVisible_436550 checks the UI blockers and their trailing frame.
func progressOverlayVisible_436550() bool {
	overlayRequested := ServerOptionsOpen_459DA0() != 0 || EscapeMenuVisible_446360() != 0 ||
		gameSetupWindows.connectionDialog_7131E8 != nil || gameSetupWindows.help != nil ||
		clientMOTDVisible_446950() ||
		rankViewActive_4706A0() != 0 || Nox_gui_console_flagXxx_451410() != 0
	// Each original branch reads the frame word once after checking its blockers.
	frame := gameFrame()
	lastTrigger := memmap.PtrUint32(0x5D4594, progressOverlayTriggerFrameOffset_69A924)
	if overlayRequested || frame == progressOverlayStartupFrame {
		*lastTrigger = frame
		return true
	}
	return frame-*lastTrigger == 1
}

func SyncClientHUDVisibility_437100() {
	show := int32(Nox_client_getRenderGUI())
	applied := memmap.PtrInt32(0x5D4594, ClientHUDVisibilityAppliedOffset_69A5CC)
	if *applied == show || noxflags.HasEngine(noxflags.EngineNoRendering) {
		return
	}
	*applied = show
	SetClientMeterVisible_4721A0(int(show))
	// 00437126 through 0043716C reload the visibility word after each callback.
	SetQuickbarVisible_460EA0(Nox_client_getRenderGUI())
	SetInventoryWeaponHUDVisible_4674B0(Nox_client_getRenderGUI())
	SetBookListVisible_45D500(Nox_client_getRenderGUI())
	UpdateCTFHUDVisibility_455A00(Nox_client_getRenderGUI())
	UpdateFlagBallHUDVisibility_455F10(Nox_client_getRenderGUI())
	UpdateFPSCounterVisibility_4706C0(int(int32(Nox_client_getRenderGUI())))
	if int32(Nox_client_getRenderGUI()) == 0 {
		CancelInventoryAndSpellDrag_478000()
	}
}

// DrawClientProgressOverlay_43625C displays the progress image and centered caption.
// GAME.EXE PE32 file offset 0x03625C.
func DrawClientProgressOverlay_43625C() {
	if progressOverlayVisible_436550() {
		noxflags.SetEngine(noxflags.EngineProgressOverlay)
	} else {
		noxflags.UnsetEngine(noxflags.EngineProgressOverlay)
	}
	background := memmap.PtrPtr(0x5D4594, progressOverlayBackgroundOffset_69B360)
	if *background == nil {
		*background = unsafe.Pointer(Nox_xxx_gLoadImg("MenuSystemBG").C())
	}
	if !noxflags.HasEngine(noxflags.EngineProgressOverlay) {
		return
	}
	render := GetClient().R2()
	font := render.GetFonts().FontByName("large")
	render.DrawImageAt(render.GetBag().AsImage(noxrender.ImageHandle(*background)), image.Point{})
	title := loadLocalizedString("InProgress", clientOverlayStrings)
	titleSize, _ := measureWrappedTextNative_43F840(render, font, title, 0, noxrender.TextPlain)
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	titleX, titleY := (clientDisplayStorageNative.width-int32(titleSize.X))/2, clientDisplayStorageNative.height/2
	title = loadLocalizedString("InProgress", clientOverlayStrings)
	drawStringNative_43F6E0(render, font, title, image.Pt(int(titleX), int(titleY)), noxrender.TextPlain)
}

// The round result uses the WCHAR separators at 0059C220 and 0059C228.
func overlayLineBreak(word uint16) bool { return word == '\n' || word == '\r' }

// DrawRoundEndOverlay_4363E8 draws the results image followed by the centered text lines.
// GAME.EXE PE32 file offset 0x0363E8.
func DrawRoundEndOverlay_4363E8() {
	// 004363F2 copies the text and 0043641F centers the panel before loading
	// or drawing the image. Those services can change the live display state.
	var text [roundEndOverlayTextUnits]uint16
	resultText := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)
	copy(text[:len(text)-1], resultText[:])
	panelX, panelY := (clientDisplayStorageNative.width-310)/2, (clientDisplayStorageNative.height-200)/2

	backgroundStyle := memmap.Uint32(0x5D4594, roundEndOverlayStyleOffset_69A5C8)
	if backgroundStyle >= uint32(len(roundEndOverlayBackgroundNames_59BED0)) {
		backgroundStyle = uint32(roundEndVictoryOrTieBackground)
	}
	styleOffset := 4 * uintptr(backgroundStyle) // PE32 pointer table stride.
	background := memmap.PtrPtr(0x5D4594, roundEndOverlayBackgroundsOffset_69A904+styleOffset)
	if *background == nil {
		*background = unsafe.Pointer(Nox_xxx_gLoadImg(roundEndOverlayBackgroundNames_59BED0[backgroundStyle]).C())
	}
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(noxrender.ImageHandle(*background)), image.Pt(int(panelX), int(panelY)))
	length := alloc.StrLenS(text[:])
	textSize, _ := measureWrappedTextNative_43F840(render, nil, &text[0], 220, noxrender.TextPlain)
	textX := panelX + 45
	lineY := panelY + (49-int32(textSize.Y))/2 + 143
	white := noxcolor.RGBA5551(Get_nox_color_white_2523948())
	render.Data().SetColor2(white)
	for next := 0; next < length; {
		for next < length && overlayLineBreak(text[next]) {
			next++
		}
		start := next
		for next < length && !overlayLineBreak(text[next]) {
			next++
		}
		if next == start {
			break
		}
		text[next] = 0
		render.Data().SetTextColor(white)
		line := &text[start]
		lineSize, _ := measureWrappedTextNative_43F840(render, nil, line, 0, noxrender.TextPlain)
		left := textX + (220-int32(lineSize.X))/2
		drawWrappedTextNative_43FAF0(render, nil, line, wrappedTextRect(left, lineY, 220, 0), noxrender.TextPlain)
		lineY += int32(render.FontHeight(nil))
		next++
	}
}

// DrawClientMapInfoOverlay_436F50 draws the map, position, level, and class.
// GAME.EXE PE32 file offset 0x036F50.
func DrawClientMapInfoOverlay_436F50() { drawClientMapInfoOverlay_436F50() }

func drawClientMapInfoOverlay_436F50() int32 {
	render := GetClient().R2()
	height := int32(render.FontHeight(nil))
	view := GetClient().Viewport()
	x, y := int32(view.Screen.Min.X)+10, int32(view.Screen.Min.Y)+90
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	text := memmap.PtrT[[clientMapInfoTextUnits]uint16](0x5D4594, clientMapInfoTextOffset_69A604)
	drawLine := func(y int32, format *uint16, values ...formatValue) int32 {
		formatWithArgs(&text[0], clientMapInfoTextUnits-1, format, formatArguments{values: values})
		text[clientMapInfoTextUnits-1] = 0
		return drawStringNative_43F6E0(render, nil, &text[0], image.Pt(int(x), int(y)), noxrender.TextPlain)
	}
	drawLine(y, alloc.InternCString16("%S"), formatValue{text: currentMapFilenamePtr_409B30()})
	local := localPlayerDrawable_852980()
	if local == nil {
		return 0
	}
	if LocalClientPlayer_853BB0() == nil {
		// 00436FB4 returns with the drawable address still in EAX.
		return int32(uintptr(local.C()))
	}
	y += height
	coordinateEnd := drawLine(y, alloc.InternCString16("X:%d\tY:%d"),
		formatValue{number: int32(local.WorldPosition.X)}, formatValue{number: int32(local.WorldPosition.Y)})
	// 00436FDF and 0043700A fetch the current profile at these two boundaries.
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return coordinateEnd
	}
	classIndex := int(player.PlayerClass())
	if classIndex >= len(playerClassResourceNames_58E310) {
		return coordinateEnd
	}
	class := loadLocalizedString(playerClassResourceNames_58E310[classIndex], clientOverlayStrings)
	player = LocalClientPlayer_853BB0()
	if player == nil {
		return coordinateEnd
	}
	level := int32(int8(player.Level)) // GAME.EXE 0043700F sign-extends the level before the format lookup.
	format := loadLocalizedString("PlayerInfo", clientOverlayStrings)
	return drawLine(y+height, format, formatValue{number: level}, formatValue{text: unsafe.Pointer(class)})
}
