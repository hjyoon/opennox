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

func clientOverlayInProgress() bool {
	blocked := ServerOptionsOpen_459DA0() != 0 || EscapeMenuVisible_446360() != 0 ||
		gameSetupWindows.connection != nil || gameSetupWindows.help != nil ||
		(motdRoot != nil && !motdRoot.GetFlags().IsHidden()) ||
		clientRankHasMode() != 0 || Nox_gui_console_flagXxx_451410() != 0
	frame := gameFrame()
	if !blocked && gameFrame() != 2 {
		return gameFrame()-memmap.Uint32(0x5D4594, 811920) == 1
	}
	*memmap.PtrUint32(0x5D4594, 811920) = frame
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

func Nox_xxx_clientDrawAll_436100_draw_A() {
	if clientOverlayInProgress() {
		noxflags.SetEngine(noxflags.EngineProgressOverlay)
	} else {
		noxflags.UnsetEngine(noxflags.EngineProgressOverlay)
	}
	handle := memmap.PtrPtr(0x5D4594, 814540)
	if *handle == nil {
		*handle = unsafe.Pointer(Nox_xxx_gLoadImg("MenuSystemBG").C())
	}
	if !noxflags.HasEngine(noxflags.EngineProgressOverlay) {
		return
	}
	render := GetClient().R2()
	font := render.GetFonts().FontByName("large")
	render.DrawImageAt(render.GetBag().AsImage(noxrender.ImageHandle(*handle)), image.Point{})
	title := alloc.GoString16(loadLocalizedString("InProgress", clientOverlayStrings))
	width := int32(render.GetStringSizeWrapped(font, title, 0).X)
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	x, y := (clientDisplayStorageNative.width-width)/2, clientDisplayStorageNative.height/2
	title = alloc.GoString16(loadLocalizedString("InProgress", clientOverlayStrings))
	render.DrawString(font, title, image.Pt(int(x), int(y)))
}

func overlayLineBreak(word uint16) bool { return word == '\n' || word == '\r' }

func Nox_xxx_clientDrawAll_436100_draw_B() {
	style := memmap.Uint32(0x5D4594, 811060)
	if style >= 2 {
		style = 0
	}
	offset := 4 * uintptr(style)
	handle := memmap.PtrPtr(0x5D4594, 811888+offset)
	if *handle == nil {
		name := (*byte)(*memmap.PtrPtr(0x587000, 85712+offset))
		*handle = unsafe.Pointer(Nox_xxx_gLoadImg(alloc.GoString(name)).C())
	}
	x, y := (clientDisplayStorageNative.width-310)/2, (clientDisplayStorageNative.height-200)/2
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(noxrender.ImageHandle(*handle)), image.Pt(int(x), int(y)))
	var text [264]uint16
	stored := memmap.PtrT[[264]uint16](0x5D4594, 811376)
	copy(text[:len(text)-1], stored[:])
	length := alloc.StrLenN(&text[0], len(text))
	height := int32(render.GetStringSizeWrapped(nil, alloc.GoString16S(text[:]), 220).Y)
	x += 45
	y += (49-height)/2 + 143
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
		left := int(x + (220-width)/2)
		render.DrawStringWrapped(nil, line, image.Rect(left, int(y), left+220, int(y)))
		y += int32(render.FontHeight(nil))
		next++
	}
}

func DrawClientMapDebugOverlay_436F50() { drawClientMapDebugOverlay() }

func drawClientMapDebugOverlay() int32 {
	render := GetClient().R2()
	height := int32(render.FontHeight(nil))
	view := GetClient().Viewport()
	x, y := int32(view.Screen.Min.X)+10, int32(view.Screen.Min.Y)+90
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	text := memmap.PtrUint16(0x5D4594, 811120)
	formatBriefingText(text, alloc.InternCString16("%S"), formatValue{text: currentMapFilenamePtr_409B30()})
	render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y)))
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if local == nil {
		return 0
	}
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 1
	}
	y += height
	formatBriefingText(text, alloc.InternCString16("X:%d\tY:%d"),
		formatValue{number: int32(local.PosVec.X)}, formatValue{number: int32(local.PosVec.Y)})
	render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y)))
	name := (*byte)(*memmap.PtrPtr(0x587000, 29456+4*uintptr(player.PlayerClass())))
	class := loadLocalizedString(alloc.GoString(name), clientOverlayStrings)
	format := loadLocalizedString("PlayerInfo", clientOverlayStrings)
	formatBriefingText(text, format, formatValue{number: int32(player.Level)}, formatValue{text: unsafe.Pointer(class)})
	return int32(render.DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y+height))))
}
