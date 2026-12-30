package legacy

import (
	"encoding/binary"
	"fmt"
	"image"
	"unicode"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const colorSelectionStringsFile = `C:\NoxPost\src\client\shell\SelColor.c`

// GAME.EXE 004A62B0 publishes the three clothing color tables here.
const CharacterClothingPaletteOffset_713A28 = 0x713A28 - 0x5D4594

type colorSelectionIdentities struct {
	event, paletteEvent, swatchDraw, modelDraw, startOut, doneOut unsafe.Pointer
}

var (
	colorSelectRoot            *gui.Window
	colorSelectPalette         *gui.Window
	colorSelectName            *gui.Window
	colorSelectSwatches        [10]*gui.Window
	colorSelectPreviewControls [4]*gui.Window
	colorSelectProfile         *server.PlayerInfo
	colorSelectPaletteButton   uint32
	colorSelectAnimation       *gui.Anim

	// GAME.EXE 004A5E90 caches the three named armor definitions for the preview.
	streetPantsModifier_713B90    *server.Modifier
	streetShirtModifier_713B94    *server.Modifier
	streetSneakersModifier_713B98 *server.Modifier
)

func SetStreetPantsModifier_713B90(modifier unsafe.Pointer) {
	streetPantsModifier_713B90 = (*server.Modifier)(modifier)
}

func SetStreetShirtModifier_713B94(modifier unsafe.Pointer) {
	streetShirtModifier_713B94 = (*server.Modifier)(modifier)
}

func SetStreetSneakersModifier_713B98(modifier unsafe.Pointer) {
	streetSneakersModifier_713B98 = (*server.Modifier)(modifier)
}

func colorSelectionPacked(window *gui.Window) uint32 {
	if window == nil {
		return 0
	}
	return uint32(uintptr(window.WidgetData))
}

func setColorSelectionPacked(window *gui.Window, value uint32) {
	if window != nil {
		// The field holds two packed words in the color picker.
		*(*uintptr)(unsafe.Pointer(&window.WidgetData)) = uintptr(value)
	}
}

func colorSelectionRGB(window *gui.Window) [3]byte {
	value := colorSelectionPacked(window)
	index := (value >> 16) + 32*uint32(uint16(value))
	data := memmap.Slice(0x5D4594, CharacterClothingPaletteOffset_713A28+3*uintptr(index))
	return [3]byte{data[0], data[1], data[2]}
}

func Nox_client_selColorSetEquipmentPalette(index int) bool {
	if index < 0 || index >= 32 {
		return false
	}
	equipment := colorSelectSwatches[5:]
	for _, window := range equipment {
		if window == nil {
			return false
		}
	}
	for _, window := range equipment {
		value := colorSelectionPacked(window)
		setColorSelectionPacked(window, value&0xffff|uint32(index)<<16)
	}
	return true
}

func showCharacterColor() int32 {
	GetClient().GameAddStateCode(client.StateColorSelect)
	colorSelectProfile = ClientHostProfile_431770()
	colorSelectProfile.SetIsFemale(0)
	root := Nox_new_window_from_file("SelColor.wnd", colorSelectionEvent)
	colorSelectRoot = root
	if root == nil {
		return 0
	}
	root.SetMessageProcC(colorSelectionIDs.event)
	root.SetInputProcC(MenuEscapeCallback_4A18E0())
	animation := CreateMenuSlideAnimation_43C5B0(root, 0, 0, 0, -440, 0, 20, 0, -40)
	colorSelectAnimation = animation
	if animation == nil {
		return 0
	}
	animation.StateID = client.StateColorSelect
	animation.SlideOutStartCallback = colorSelectionIDs.startOut
	animation.SlideOutDoneCallback = colorSelectionIDs.doneOut
	initializeColorSelectionControls_4A5E90()
	for _, ids := range [...][2]uint{{720, 729}, {761, 792}} {
		for id := ids[0]; id <= ids[1]; id++ {
			root.ChildByID(id).SetDrawC(colorSelectionIDs.swatchDraw)
		}
	}
	if legacyWords.colorSelectionUseDefaults_5B0D7C != 0 {
		name := loadLocalizedString("DefaultName", colorSelectionStringsFile)
		gui.ReplaceEntryFieldText_4887EC(colorSelectName, name)
	}
	palette := root.ChildByID(760)
	colorSelectPalette = palette
	palette.SetMessageProcC(colorSelectionIDs.event)
	palette.SetInputProcC(colorSelectionIDs.paletteEvent)
	palette.SetParent(nil)
	LoadPlayerDollTextures_4BFAD0()
	root.ChildByID(740).SetDrawC(colorSelectionIDs.modelDraw)
	return 1
}

func initializeColorSelectionControls_4A5E90() int32 {
	InitCharacterClothingColors_4A5E90()
	for i := range colorSelectSwatches {
		win := colorSelectRoot.ChildByID(uint(720 + i))
		colorSelectSwatches[i] = win
		value := uint32(589825)
		if i == 0 {
			value = 131074
		}
		if i >= 5 {
			value = uint32(memmap.Uint16(0x587000, 171372+uintptr(2*(i-5)))) << 16
		}
		setColorSelectionPacked(win, value)
	}
	for i, id := range [...]uint{711, 712, 713, 714} {
		colorSelectPreviewControls[i] = colorSelectRoot.ChildByID(id)
	}
	colorSelectName = colorSelectRoot.ChildByID(751)
	result := int32(legacyWords.colorSelectionUseDefaults_5B0D7C)
	if result == 0 {
		return populateCharacterNameAndSwatches_4A60D0()
	}
	return result
}

func populateCharacterNameAndSwatches_4A60D0() int32 {
	name := colorSelectProfile.NameBuffer()
	gui.ReplaceEntryFieldTextUTF16(colorSelectName, name[:])
	colors := colorSelectProfile.Colors
	for i, rgb := range [...]types.RGB{colors.Skin, colors.Hair, colors.Mustache, colors.Goatee, colors.Beard} {
		group := int32(1)
		if i == 0 {
			group = 2
		}
		matchCharacterColorSwatch_4A61E0(colorSelectSwatches[i], group, &[3]byte{rgb.R, rgb.G, rgb.B})
	}
	var result int32
	for i, index := range [...]byte{colors.Pants, colors.Shirt1, colors.Shirt2, colors.Shoes1, colors.Shoes2} {
		result = int32(uint32(index) << 16)
		setColorSelectionPacked(colorSelectSwatches[i+5], uint32(result))
	}
	return result
}

func matchCharacterColorSwatch_4A61E0(win *gui.Window, group int32, rgb *[3]byte) uintptr {
	index := uint32(0)
	p := memmap.PtrOff(0x5D4594, uintptr(1307797+96*int64(group)))
	result := uintptr(p)
	for index < 32 {
		if *(*byte)(unsafe.Add(p, -1)) == rgb[0] && *(*byte)(p) == rgb[1] && *(*byte)(unsafe.Add(p, 1)) == rgb[2] {
			break
		}
		index++
		p = unsafe.Add(p, 3)
		result = uintptr(p)
	}
	if index < 32 && group == 1 {
		colorSelectRoot.ChildByID(win.ID() - 10).SetEnabled(true)
		w := colorSelectRoot.ChildByID(win.ID() + 10)
		if w != nil {
			w.DrawData().StateFlags |= 6
		}
		result = uintptr(w.C())
	}
	if index == 32 && group == 1 {
		result = uintptr(colorSelectRoot.ChildByID(win.ID() - 10).SetEnabled(false))
		index = 9
	}
	setColorSelectionPacked(win, uint32(uint16(group))|uint32(uint16(index))<<16)
	return result
}

func colorSelectionStartOut() int32 {
	colorSelectAnimation.SetState(gui.AnimOut)
	SetMenuAnimationState_43BE40(2)
	Nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	storeCharacterColorProfile_4A68C0()
	return 1
}

func colorSelectionDoneOut() int32 {
	done := colorSelectAnimation.AfterSlideOutCallback
	colorSelectAnimation.Free()
	colorSelectRoot.Destroy()
	colorSelectPalette.Destroy()
	colorSelectAnimation = nil
	colorSelectRoot = nil
	colorSelectPalette = nil
	colorSelectName = nil
	clear(colorSelectSwatches[:])
	clear(colorSelectPreviewControls[:])
	if done != nil {
		gui.CallAnimationProc(done)
	} else {
		ResetScreenParticles_431510()
		GetClient().Cli().GUI.Draw()
		FinishPlayerSelection_4A5104()
	}
	return 1
}

func colorSelectionName(dst []uint16) {
	name := gui.EntryFieldTextBuffer(colorSelectName)
	if len(name) == 0 {
		name = alloc.String16Units(loadLocalizedString("DefaultName", colorSelectionStringsFile))
	} else if name[0] == 0 {
		alloc.StrCopyZero16P(name, loadLocalizedString("DefaultName", colorSelectionStringsFile))
	}
	alloc.StrCopyZero16S(dst, name)
	if !normalizeCharacterColorProfileName_4A6B50(dst) {
		alloc.StrCopyZero16P(dst, loadLocalizedString("DefaultName", colorSelectionStringsFile))
	}
}

func captureColorSelection() server.PlayerColors {
	var colors server.PlayerColors
	skin := colorSelectionRGB(colorSelectSwatches[0])
	colors.Skin = types.RGB{R: skin[0], G: skin[1], B: skin[2]}
	for i, feature := range [...]*types.RGB{&colors.Hair, &colors.Mustache, &colors.Goatee, &colors.Beard} {
		*feature = colors.Skin
		if colorSelectPreviewControls[i].GetFlags().IsEnabled() {
			rgb := colorSelectionRGB(colorSelectSwatches[i+1])
			*feature = types.RGB{R: rgb[0], G: rgb[1], B: rgb[2]}
		}
	}
	for i, index := range [...]*byte{&colors.Pants, &colors.Shirt1, &colors.Shirt2, &colors.Shoes1, &colors.Shoes2} {
		*index = byte(colorSelectionPacked(colorSelectSwatches[i+5]) >> 16)
	}
	return colors
}

func storeCharacterColorProfile_4A68C0() {
	name := colorSelectProfile.NameBuffer()
	colorSelectionName(name[:])
	colorSelectProfile.SetNameBuffer(name)
	colorSelectProfile.Colors = captureColorSelection()
}

func colorSelectionSaveName(name [25]uint16, coop bool) string {
	if coop {
		return "Player.plr"
	}
	// GAME.EXE 004A7986 formats the wide name as a narrow %.6s.
	var prefixBytes [6]byte
	for i, unit := range name[:len(prefixBytes)/2] {
		binary.LittleEndian.PutUint16(prefixBytes[2*i:], unit)
	}
	prefix := alloc.GoStringS(prefixBytes[:])
	for i := range 100 {
		name := fmt.Sprintf("%s%02d.plr", prefix, i)
		file, err := ifs.Open(name)
		if err != nil {
			return name
		}
		file.Close()
	}
	return ""
}

func saveCharacterColorSelection_4A75C0() bool {
	var save server.SaveGameInfo
	coop := noxflags.HasGame(noxflags.GameModeCoop)
	if coop {
		Nox_savegame_rm("WORKING", false)
	}
	colorSelectionName(save.Player.NameBuf[:])
	save.PlayerLevel = 1
	save.Player.PlayerClassVal = byte(colorSelectProfile.PlayerClass())
	save.Player.SetColors(captureColorSelection())

	root := datapath.Data()
	path := root + "\\Save\\"
	if coop {
		path += "WORKING\\"
	}
	if len(path) >= len(save.PathBuf) {
		return false
	}
	ifs.Mkdir(path)
	ifs.Chdir(path)
	filename := colorSelectionSaveName(save.Player.NameBuf, coop)
	ifs.Chdir(root)
	if filename == "" || len(path)+len(filename) >= len(save.PathBuf) {
		return false
	}
	alloc.StrCopyZero(save.PathBuf[:], path+filename)
	if coop {
		firstMap := [...]string{"War01a.map", "Wiz01a.map", "Con01a.map"}
		if class := int(save.Player.PlayerClassVal); class < len(firstMap) {
			SetCurrentMapFilename_409D70(firstMap[class])
		}
	}
	return WriteClientPlayerSave_41CEE0(&save, true) == nil
}

func colorSelectionEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	senderWord, packedMousePos := ev.EventArgsC()
	if result := handleColorSelectionEvent_4A7330(ev.EventCode(), senderWord, packedMousePos); result != 0 {
		return gui.RawEventResp(result)
	}
	return nil
}

func handleColorSelectionEvent_4A7330(event int, senderWord, packedMousePos uintptr) uintptr {
	if event == 16389 {
		Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	}
	if event != 16391 {
		return 0
	}
	child := (*gui.Window)(alloc.PointerFromNativeWord(senderWord))
	id := child.ID()
	switch {
	case id >= 720 && id <= 729:
		colorSelectPaletteButton = uint32(id)
		group := uint16(0)
		if id == 720 {
			group = 2
		} else if id <= 724 {
			group = 1
		}
		populateCharacterColorPalette_4A7530(group)
		showCharacterColorPalette_4A7580(int32(uint16(packedMousePos)), int32(packedMousePos>>16))
	case id >= 731 && id <= 734:
		w := colorSelectRoot.ChildByID(id - 20)
		if w != nil {
			w.SetEnabled(!w.GetFlags().IsEnabled())
		}
	case id >= 761 && id <= 792:
		closeCharacterColorPalette_4A72D0(uint16(id - 761))
	case id == 799:
		client := GetClient()
		if memmap.Uint32(0x5D4594, characterSelectionExtraPopOffset_713B9C) == 1 {
			client.GamePopState()
		}
		client.GamePopState()
		client.GamePopState()
		legacyWords.colorSelectionUseDefaults_5B0D7C = 1
		if saveCharacterColorSelection_4A75C0() {
			firstMap := [...]string{"war01a.map", "wiz01a.map", "con01a.map"}
			if class := int(colorSelectProfile.PlayerClass()); class < len(firstMap) {
				SetCurrentMapFilename_409D70(firstMap[class])
			}
			SetMainMenuLoadingTextHidden_4A24C0(0)
			colorSelectionStartOut()
			colorSelectAnimation.AfterSlideOutCallback = nil
		}
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	return 1
}

func closeCharacterColorPalette_4A72D0(index uint16) *gui.Window {
	colorSelectPalette.StackPop()
	colorSelectPalette.Hide()
	if index >= 32 {
		return nil
	}
	win := colorSelectPalette.ChildByID(uint(colorSelectPaletteButton))
	if win != nil {
		setColorSelectionPacked(win, uint32(memmap.Uint16(0x5D4594, 1307788))|uint32(index)<<16)
	}
	return win
}

func populateCharacterColorPalette_4A7530(group uint16) *gui.Window {
	*memmap.PtrUint32(0x5D4594, 1307788) = uint32(group)
	var win *gui.Window
	for id := uint(761); id <= 792; id++ {
		win = colorSelectPalette.ChildByID(id)
		if win != nil {
			setColorSelectionPacked(win, uint32(group)|uint32(id-761)<<16)
		}
	}
	return win
}

func showCharacterColorPalette_4A7580(x, y int32) int32 {
	win := colorSelectPalette
	win.ShowModal()
	win.StackPush()
	if win == nil {
		return -2
	}
	size := win.Size()
	win.SetPos(image.Pt(int(int32(int64(x)-int64(size.X))), int(int32(int64(y)-int64(size.Y)/2))))
	return 0
}

func handleColorPaletteOutsidePress_4A7270(win *gui.Window, event int, packedMousePos, _ uintptr) uintptr {
	if event != 5 {
		return 0
	}
	pos, size := win.GlobalPos(), win.Size()
	x, y := int32(uint16(packedMousePos)), int32(packedMousePos>>16)
	left, top := int32(pos.X), int32(pos.Y)
	if x >= left && x <= left+int32(size.X) && y >= top && y <= top+int32(size.Y) {
		return 0
	}
	closeCharacterColorPalette_4A72D0(0xDEAD)
	return 1
}

func packColorSelectionRGB(win *gui.Window) uint32 {
	rgb := colorSelectionRGB(win)
	return noxcolor.RGB5551Color(rgb[0], rgb[1], rgb[2]).Color32()
}

func drawColorSelectionSwatch_4A6D20(win *gui.Window, _ *gui.WindowData) int {
	r := GetClient().R2()
	p, size := win.GlobalPos(), win.Size()
	packed := packColorSelectionRGB(win)
	r.Data().SetColor2Packed(packed)
	r.DrawRectFilledOpaquePacked(int(int32(p.X)), int(int32(p.Y)), int(int32(size.X)), int(int32(size.Y)), packed)
	return 1
}

func drawColorSelectionModel_4A6DC0(win *gui.Window, _ *gui.WindowData) int {
	r := GetClient().R2()
	data := r.Data()
	pos := win.GlobalPos()
	pos = image.Pt(int(int32(pos.X)), int(int32(pos.Y)))
	drawLayer := func(off uintptr) {
		handle := noxrender.ImageHandle(*memmap.PtrPtr(playerDollImageStorageBase, off))
		r.DrawImageAt(r.GetBag().AsImage(handle), pos)
	}
	body := packColorSelectionRGB(colorSelectSwatches[0])
	SetPackedMaterial_4341D0(data, 6, body)
	SetPackedMaterial_4341D0(data, 1, packColorSelectionRGB(colorSelectSwatches[1]))
	for _, layer := range [...]struct{ control, swatch, material int }{{2, 3, 2}, {-1, 0, 3}, {3, 4, 4}, {1, 2, 5}} {
		color := body
		if layer.control >= 0 && colorSelectPreviewControls[layer.control].Flags.IsEnabled() {
			color = packColorSelectionRGB(colorSelectSwatches[layer.swatch])
		}
		SetPackedMaterial_4341D0(data, layer.material, color)
	}
	variant := uintptr(colorSelectProfile.FemaleFlag())
	off := playerDollBaldImagesOffset_973A38 + 4*variant
	if colorSelectPreviewControls[0].Flags.IsEnabled() {
		off = playerDollBaseImagesOffset_973A30 + 4*variant
	}
	drawLayer(off)
	for _, layer := range [...]struct {
		index  uintptr
		mod    *server.Modifier
		swatch int
	}{{0, streetSneakersModifier_713B98, 8}, {2, streetPantsModifier_713B90, 5}, {10, streetShirtModifier_713B94, 6}} {
		var material, accent int32
		for i := 1; i < 8; i++ {
			var red, green, blue int32
			if layer.mod != nil {
				rgb := layer.mod.Colors[i]
				red, green, blue = int32(rgb.R), int32(rgb.G), int32(rgb.B)
			}
			SetMaterialRGB_4340A0(data, int32(i), red, green, blue)
		}
		if layer.mod != nil {
			material = layer.mod.MaterialIndex
			if layer.index == 0 {
				accent = layer.mod.EffectivenessIndex
			} else {
				accent = layer.mod.PrimaryEnchantmentIndex
			}
		}
		SetPackedMaterial_4341D0(data, int(material), packColorSelectionRGB(colorSelectSwatches[layer.swatch]))
		if layer.index != 2 {
			SetPackedMaterial_4341D0(data, int(accent), packColorSelectionRGB(colorSelectSwatches[layer.swatch+1]))
		}
		drawLayer(playerDollArmorImagesOffset_973A40 + 4*playerDollArmorLayers*variant + 4*layer.index)
	}
	return 1
}

func normalizeCharacterColorProfileName_4A6B50(name []uint16) bool {
	n := alloc.StrLenS(name)
	first := 0
	for first < n && isCharacterProfileSpace(name[first]) {
		first++
	}
	if first == n {
		return false
	}
	switch name[first] {
	case '*', '?', '<', '>', '\\', '/', ':', '"', '|':
		name[first] = '-'
	}
	length := copy(name, name[first:n])
	name[length] = 0
	for length > 0 && isCharacterProfileSpace(name[length-1]) {
		length--
	}
	name[length] = 0
	return true
}

func isCharacterProfileSpace(unit uint16) bool {
	// 0056683B reads the default CRT table below 256 and asks Windows for wider units.
	if unit < 256 {
		return unit == ' ' || (unit >= '\t' && unit <= '\r')
	}
	return unicode.IsSpace(rune(unit))
}
