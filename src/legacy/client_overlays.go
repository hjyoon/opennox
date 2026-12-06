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
const ClientHUDVisibilityAppliedOffset_69A5CC = 811064

const (
	progressOverlayTriggerFrameOffset_69A924    = 0x69A924 - 0x5D4594 // GAME.EXE 004365AB records the last triggering frame.
	progressOverlayBackgroundOffset_69B360      = 0x69B360 - 0x5D4594 // GAME.EXE 00436291 caches MenuSystemBG.
	roundEndOverlayStyleOffset_69A5C8           = 0x69A5C8 - 0x5D4594 // GAME.EXE 00435716 stores the result's background style.
	roundEndOverlayTextOffset_69A704            = 0x69A704 - 0x5D4594 // GAME.EXE 00435705 copies the result text here.
	roundEndOverlayBackgroundsOffset_69A904     = 0x69A904 - 0x5D4594 // GAME.EXE 00436421 looks up a cached image by style.
	roundEndOverlayBackgroundNamesOffset_59BED0 = 0x59BED0 - 0x587000 // GAME.EXE 00436435 looks up its resource name.
	clientMapInfoTextOffset_69A604              = 0x69A604 - 0x5D4594 // GAME.EXE 00436F82 formats all three lines in this buffer.
	clientMapInfoClassKeysOffset_58E310         = 0x58E310 - 0x587000 // GAME.EXE 00436FF9 indexes the class localization keys.
)

// progressOverlayVisible_436550 checks the UI blockers and their trailing frame.
func progressOverlayVisible_436550() bool {
	overlayRequested := ServerOptionsOpen_459DA0() != 0 || EscapeMenuVisible_446360() != 0 ||
		gameSetupWindows.connection != nil || gameSetupWindows.help != nil ||
		(motdRoot != nil && !motdRoot.GetFlags().IsHidden()) ||
		rankViewActive_4706A0() != 0 || Nox_gui_console_flagXxx_451410() != 0
	frame := gameFrame()
	if !overlayRequested && gameFrame() != 2 {
		return gameFrame()-memmap.Uint32(0x5D4594, progressOverlayTriggerFrameOffset_69A924) == 1
	}
	*memmap.PtrUint32(0x5D4594, progressOverlayTriggerFrameOffset_69A924) = frame
	return true
}

func SyncClientHUDVisibility_437100() {
	show := int32(Nox_client_getRenderGUI())
	applied := memmap.PtrInt32(0x5D4594, ClientHUDVisibilityAppliedOffset_69A5CC)
	if *applied == show || noxflags.HasEngine(noxflags.EngineNoRendering) {
		return
	}
	*applied = show
	visible := show != 0
	setClientMeterVisibility_4721A0(visible)
	setQuickbarVisible(visible)
	Nox_window_set_visible_unk5(int(show))
	updateBookVisibility_45D500(visible)
	updateCTFHUDVisibility_455A00(visible)
	updateFlagBallHUDVisibility_455F10(visible)
	UpdateFPSCounterVisibility_4706C0(int(show))
	if !visible {
		CancelInventoryAndSpellDrag_478000()
	}
}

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
	title := alloc.GoString16(loadLocalizedString("InProgress", clientOverlayStrings))
	width := int32(render.GetStringSizeWrapped(font, title, 0).X)
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	titleX, titleY := (clientDisplayStorageNative.width-width)/2, clientDisplayStorageNative.height/2
	title = alloc.GoString16(loadLocalizedString("InProgress", clientOverlayStrings))
	render.DrawString(font, title, image.Pt(int(titleX), int(titleY)))
}

func overlayLineBreak(word uint16) bool { return word == '\n' || word == '\r' }

func DrawRoundEndOverlay_4363E8() {
	backgroundStyle := memmap.Uint32(0x5D4594, roundEndOverlayStyleOffset_69A5C8)
	if backgroundStyle >= 2 {
		backgroundStyle = 0
	}
	styleOffset := 4 * uintptr(backgroundStyle) // PE32 pointer table stride.
	background := memmap.PtrPtr(0x5D4594, roundEndOverlayBackgroundsOffset_69A904+styleOffset)
	if *background == nil {
		resourceName := (*byte)(*memmap.PtrPtr(0x587000, roundEndOverlayBackgroundNamesOffset_59BED0+styleOffset))
		*background = unsafe.Pointer(Nox_xxx_gLoadImg(alloc.GoString(resourceName)).C())
	}
	panelX, panelY := (clientDisplayStorageNative.width-310)/2, (clientDisplayStorageNative.height-200)/2
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(noxrender.ImageHandle(*background)), image.Pt(int(panelX), int(panelY)))
	var text [264]uint16
	resultText := memmap.PtrT[[264]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)
	copy(text[:len(text)-1], resultText[:])
	length := alloc.StrLenN(&text[0], len(text))
	textHeight := int32(render.GetStringSizeWrapped(nil, alloc.GoString16S(text[:]), 220).Y)
	textX := panelX + 45
	lineY := panelY + (49-textHeight)/2 + 143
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
		line := alloc.GoString16S(text[start:next])
		width := int32(render.GetStringSizeWrapped(nil, line, 0).X)
		left := int(textX + (220-width)/2)
		render.DrawStringWrapped(nil, line, image.Rect(left, int(lineY), left+220, int(lineY)))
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
	text := memmap.PtrUint16(0x5D4594, clientMapInfoTextOffset_69A604)
	formatBriefingText(text, alloc.InternCString16("%S"), formatValue{text: currentMapFilenamePtr_409B30()})
	render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y)))
	local := AsDrawableP(*memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980))
	if local == nil {
		return 0
	}
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 1
	}
	y += height
	formatBriefingText(text, alloc.InternCString16("X:%d\tY:%d"),
		formatValue{number: int32(local.WorldPosition.X)}, formatValue{number: int32(local.WorldPosition.Y)})
	render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y)))
	classKey := clientMapInfoClassKeysOffset_58E310 + 4*uintptr(player.PlayerClass())
	name := (*byte)(*memmap.PtrPtr(0x587000, classKey))
	class := loadLocalizedString(alloc.GoString(name), clientOverlayStrings)
	format := loadLocalizedString("PlayerInfo", clientOverlayStrings)
	level := int32(int8(player.Level)) // GAME.EXE 0043700F sign-extends the profile's level byte.
	formatBriefingText(text, format, formatValue{number: level}, formatValue{text: unsafe.Pointer(class)})
	return int32(render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y+height))))
}
