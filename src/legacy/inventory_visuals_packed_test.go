package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type inventoryPackedText struct {
	Text string
	At   [4]int
	Ink  uint32
}

type inventoryPackedRect struct {
	Kind      string
	At        [4]int
	Word      uint32
	Alpha     bool
	AlphaByte uint8
}

type inventoryPackedTestRenderer struct {
	meterRasterTestRenderer
	texts []inventoryPackedText
	rects []inventoryPackedRect
}

func (*inventoryPackedTestRenderer) DrawImageAt(*noxrender.Image, image.Point) {}

func (*inventoryPackedTestRenderer) GetStringSizeWrapped(_ font.Face, label string, _ int) image.Point {
	return image.Pt(utf8.RuneCountInString(label)*5, 12)
}

func (r *inventoryPackedTestRenderer) DrawString(_ font.Face, label string, at image.Point) int {
	r.texts = append(r.texts, inventoryPackedText{label, [4]int{at.X, at.Y}, r.Data().TextColorPacked()})
	return 1
}

func (r *inventoryPackedTestRenderer) DrawStringWrappedUTF16(_ font.Face, units []uint16, rect image.Rectangle, style noxrender.TextStyle) int {
	if style != noxrender.TextPlain {
		panic("unexpected highlighted inventory caption")
	}
	r.texts = append(r.texts, inventoryPackedText{string(utf16.Decode(units)),
		[4]int{rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy()}, r.Data().TextColorPacked()})
	return 1
}

func (r *inventoryPackedTestRenderer) noteRectangle(kind string, at [4]int, word uint32) {
	r.rects = append(r.rects, inventoryPackedRect{kind, at, word, r.Data().IsAlphaEnabled(), r.Data().Alpha()})
}

func (r *inventoryPackedTestRenderer) DrawRectFilledOpaque(x, y, w, h int, col color.Color) {
	word := uint32(noxcolor.ToRGBA5551Color(col))
	r.noteRectangle("fill", [4]int{x, y, w, h}, word|(word<<16))
	r.meterRasterTestRenderer.DrawRectFilledOpaque(x, y, w, h, col)
}

func (r *inventoryPackedTestRenderer) DrawRectFilledOpaquePacked(x, y, w, h int, word uint32) {
	r.noteRectangle("fill", [4]int{x, y, w, h}, word)
	r.meterRasterTestRenderer.DrawRectFilledOpaquePacked(x, y, w, h, word)
}

func (r *inventoryPackedTestRenderer) DrawRectFilledAlpha(x, y, w, h int) {
	r.noteRectangle("dim", [4]int{x, y, w, h}, r.Data().Color2Packed())
	r.meterRasterTestRenderer.DrawRectFilledAlpha(x, y, w, h)
}

type inventoryPackedTestClient struct {
	clientMeterWindowTestClient
	withBinding bool
}

func (c *inventoryPackedTestClient) GetCtrlEvent() CtrlEventHandler { return c }
func (*inventoryPackedTestClient) Reset()                           {}
func (c *inventoryPackedTestClient) BindingTitle_42E8E0(event keybind.Event, bindingIndex int) string {
	if event != 35 || bindingIndex != 1 {
		panic("unexpected alternate weapon binding")
	}
	if c.withBinding {
		return "V"
	}
	return ""
}

func TestInventoryPackedColorsAgainstGAMEEXE(t *testing.T) {
	const width, height = 128, 160
	const red, yellow, white, blue = 0x03E07C00, 0x001F7FE0, 0x001F7FFF, 0x0218029F
	const initialLine, initialInk = 0x01230123, 0x07770777
	type inventoryCase struct {
		Kind                string
		Point, ItemPosition [2]int
		Stride              int
		Clip                [4]int
		Clipping, WithKey   bool
		Palette             [4]uint32
		Current, Maximum    uint16
		Count               uint8
		Class               object.Class
		Charges, MaxCharges int16
		Mode, Gold          uint32
		Texts               []inventoryPackedText
		Rects               []inventoryPackedRect
		Ink, Line           uint32
		Alpha               bool
		AlphaByte           uint8
		FrameSHA256         string
	}
	base := inventoryCase{
		Point: [2]int{5, 10}, Stride: width, Clip: [4]int{0, 0, width, height},
		Palette: [4]uint32{red, yellow, white, blue}, Line: initialLine, Ink: white,
		AlphaByte: 73, FrameSHA256: "9797ccb0f9e460eadb427df2a8cd7ac746b53a1178e7ffad828dfc9530c4a085",
	}
	tray, title, alternate := base, base, base
	tray.Kind, tray.Current, tray.Maximum, tray.Count = "tray", 24, 100, 32
	tray.Class, tray.Gold, tray.MaxCharges = 0x1000, 250, 10
	tray.ItemPosition, tray.AlphaByte, tray.Ink, tray.Line = [2]int{90, 35}, 128, blue, red
	tray.Texts = []inventoryPackedText{
		{"250", [4]int{33, 46}, yellow}, {"32", [4]int{71, 16}, white}, {"0", [4]int{104, 16}, blue},
	}
	tray.Rects = []inventoryPackedRect{{"fill", [4]int{65, 10, 50, 50}, red, true, 64}}
	tray.FrameSHA256 = "bfcbaccf655caacf214d4259489be1c750be59dc569db94f09e455b2bab90e6d"
	title.Kind, title.Texts = "title", []inventoryPackedText{{"Novice 마법사", [4]int{18, 27, 196}, white}}
	alternate.Kind, alternate.WithKey = "alternate", true
	alternate.Texts = []inventoryPackedText{{"V", [4]int{27, 51}, white}}
	cases := []inventoryCase{tray, title, alternate}
	if path := os.Getenv("NOX_ORIGINAL_INVENTORY_PACKED_COLORS"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE inventory fixture")
		}
	}

	renderer := inventoryPackedTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{noxrender.NewRender(nil, nil)}}
	t.Cleanup(renderer.Part.Free)
	loadRenderTestFonts(t, renderer.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	renderer.SetData(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	win := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 34, 34, nil)
	front := &inventoryPackedTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: &renderer}}

	critical := memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8)
	criticalThreshold := memmap.PtrFloat64(0x581450, criticalWeaponDurabilityOffset_5839D8)
	titleBuf := memmap.PtrT[[32]uint16](0x5D4594, inventoryPlayerTitleOffset_6D7C50)
	oldCritical, oldTitle, oldMinimap := *critical, *titleBuf, MinimapVisible_473670
	oldThreshold := *criticalThreshold
	oldGrid, oldPalette, oldClient := *inventoryGrid, *clientRenderColors, GetClient
	oldScroll, oldMode, oldGold := legacyWords.inventoryPanelScrollY_6D7C04, inventoryOwner.interactionMode_6D4A9C, clientUIWords.localPlayerGold_6D7C2C
	oldShield, oldAlternate, oldEquipped := inventoryAlternateHands.shield, savedAlternateWeaponCell(), clientItemStorageNative.equippedItemCode
	t.Cleanup(func() {
		*critical, *titleBuf, MinimapVisible_473670 = oldCritical, oldTitle, oldMinimap
		*criticalThreshold = oldThreshold
		*inventoryGrid, *clientRenderColors, GetClient = oldGrid, oldPalette, oldClient
		legacyWords.inventoryPanelScrollY_6D7C04, inventoryOwner.interactionMode_6D4A9C, clientUIWords.localPlayerGold_6D7C2C = oldScroll, oldMode, oldGold
		inventoryAlternateHands.shield, clientItemStorageNative.equippedItemCode = oldShield, oldEquipped
		storeAlternateInventoryCell_6D7BE4(oldAlternate)
	})
	clear(inventoryGrid[:])
	// The gameplay loader copies this read-only GAME.EXE word before the inventory opens.
	*criticalThreshold = 0.25
	clear(titleBuf[:])
	copy(titleBuf[:], utf16.Encode([]rune("Novice 마법사")))
	inventoryAlternateHands.shield = 0
	storeAlternateInventoryCell_6D7BE4(nil)
	clientItemStorageNative.equippedItemCode = 17
	legacyWords.inventoryPanelScrollY_6D7C04 = 0
	MinimapVisible_473670 = func() int { return 0 }
	GetClient = func() Client { return front }

	bounds := image.Rect(0, 0, width, height)
	bytes := make([]byte, 2*(width+1)*height)
	mismatches := make(map[string]int)
	differences, checkedPixels := 0, 0
	for _, tc := range cases {
		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*height), Stride: tc.Stride, Rect: bounds}
		for i := range frame.Pix {
			frame.Pix[i] = 0x2424
		}
		renderer.SetPixBuffer(frame)
		renderer.rects, renderer.texts = renderer.rects[:0], renderer.texts[:0]
		data.SetRenderBounds(bounds)
		data.SetRenderClipRect_49F6F0(image.Pt(tc.Clip[0], tc.Clip[1]), image.Pt(tc.Clip[2]-tc.Clip[0], tc.Clip[3]-tc.Clip[1]))
		data.SetClip(tc.Clipping)
		data.SetAlphaEnabled(false)
		data.SetAlpha(73)
		data.SetTextColorPacked(initialInk)
		data.SetColor2Packed(initialLine)
		*critical, clientRenderColors.yellow, clientRenderColors.white, clientRenderColors.skyBlue = tc.Palette[0], tc.Palette[1], tc.Palette[2], tc.Palette[3]
		inventoryOwner.interactionMode_6D4A9C, clientUIWords.localPlayerGold_6D7C2C = tc.Mode, tc.Gold
		front.withBinding = tc.WithKey
		x, y := int32(tc.Point[0]), int32(tc.Point[1])
		drawable := client.Drawable{ObjClass: tc.Class, ItemDurability: tc.Current, ItemMaxDurability: tc.Maximum}
		item := (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
		item.CurrentCharges, item.MaxCharges = tc.Charges, tc.MaxCharges
		switch tc.Kind {
		case "tray":
			*saveInventoryCell(0, 0) = inventoryCell{drawable: &drawable, count: tc.Count}
			drawInventoryTray(x, y)
		case "title":
			drawInventoryPlayerTitle_4636BB(&renderer, x, y)
		case "alternate":
			win.SetPos(image.Pt(int(x), int(y)))
			drawInventoryAlternateWeapon_4625D0(win)
		default:
			t.Fatalf("unknown inventory draw %q", tc.Kind)
		}
		for i, pixel := range frame.Pix {
			binary.LittleEndian.PutUint16(bytes[2*i:], pixel)
		}
		digest := sha256.Sum256(bytes[:2*len(frame.Pix)])
		pixels := hex.EncodeToString(digest[:]) == tc.FrameSHA256
		rects, text := slices.Equal(renderer.rects, tc.Rects), slices.Equal(renderer.texts, tc.Texts)
		position := drawable.WorldPosition == image.Pt(tc.ItemPosition[0], tc.ItemPosition[1])
		checkedPixels += len(frame.Pix)
		if !pixels || !rects || !text || !position || data.TextColorPacked() != tc.Ink ||
			data.Color2Packed() != tc.Line || data.IsAlphaEnabled() != tc.Alpha || data.Alpha() != tc.AlphaByte {
			mismatches[tc.Kind]++
			differences++
			if mismatches[tc.Kind] <= 3 {
				t.Logf("%s point %v mode=%d class=%x current=%d/%d: frame=%t draws=%t text=%t position=%t, colors %08x/%08x want %08x/%08x, alpha %t/%d want %t/%d",
					tc.Kind, tc.Point, tc.Mode, tc.Class, tc.Current, tc.Maximum, pixels, rects, text, position,
					data.TextColorPacked(), data.Color2Packed(), tc.Ink, tc.Line, data.IsAlphaEnabled(), data.Alpha(), tc.Alpha, tc.AlphaByte)
				if !rects || !text {
					t.Logf("draws got %v want %v; text got %v want %v", renderer.rects, tc.Rects, renderer.texts, tc.Texts)
				}
			}
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d inventory draws differ from GAME.EXE: %v", differences, len(cases), mismatches)
	}
	t.Logf("matched %d inventory draws and %d pixel words", len(cases), checkedPixels)
}

type inventoryOverlayTestRenderer struct {
	inventoryPackedTestRenderer
	images [][2]int
}

func (r *inventoryOverlayTestRenderer) DrawImageAt(_ *noxrender.Image, pos image.Point) {
	r.images = append(r.images, [2]int{pos.X, pos.Y})
}

func TestInventoryOverlaysAgainstGAMEEXE(t *testing.T) {
	const palette, initialInk = 0x001F7FFF, 0x07770777
	initialBounds := [8]int32{1, 2, 3, 4, 5, 6, 7, 8}
	type overlayCase struct {
		Kind                 string
		Point                [2]int
		Palette              uint32
		Opened               uint8
		HasKey, Quest, Lives bool
		Sharing              uint32
		Count                int32
		Ink                  uint32
		Texts                []inventoryPackedText
		Images               [][2]int
		Bounds               [8]int32
	}
	hud := overlayCase{Kind: "hud", Point: [2]int{4, 12}, Palette: palette, Ink: palette,
		Images: [][2]int{{4, 12}}, Bounds: initialBounds}
	bound := hud
	bound.HasKey = true
	bound.Texts = []inventoryPackedText{{"V", [4]int{23, 114}, palette}}
	quest := overlayCase{Kind: "status", Point: [2]int{4, 12}, Palette: palette, Quest: true, Lives: true,
		Sharing: 1, Count: 4, Ink: palette, Texts: []inventoryPackedText{{"X 4", [4]int{30, 26}, palette}},
		Images: [][2]int{{-48, -36}, {12, -36}}, Bounds: [8]int32{-20, -3, 40, 37, 46, 2, 106, 42}}
	cases := []overlayCase{hud, bound, quest}
	if path := os.Getenv("NOX_ORIGINAL_INVENTORY_OVERLAYS"); path != "" {
		payload, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(payload, &cases); err != nil {
			t.Fatal(err)
		}
		if len(cases) == 0 {
			t.Fatal("empty GAME.EXE inventory overlay fixture")
		}
	}

	render := &inventoryOverlayTestRenderer{
		inventoryPackedTestRenderer: inventoryPackedTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{noxrender.NewRender(nil, nil)}},
	}
	t.Cleanup(render.Part.Free)
	loadRenderTestFonts(t, render.GetFonts())
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	win := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 34, 122, nil)
	front := &inventoryPackedTestClient{clientMeterWindowTestClient: clientMeterWindowTestClient{render: render}}

	animation := memmap.PtrUint8(0x5D4594, inventoryAnimationStateOffset_6D4AA0)
	bounds := memmap.PtrT[[8]int32](0x5D4594, inventoryExtraLivesBoundsOffset_6D4A68)
	lives := memmap.PtrInt32(0x5D4594, inventoryExtraLivesCountOffset_6D4B30)
	yellow := memmap.PtrUint32(0x852978, defaultPaleYellowColorOffset_852978)
	itemEnchants := memmap.PtrUint8(0x5D4594, inventoryItemEnchantmentsOffset_6D7C1C)
	playerEnchants := memmap.PtrUint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)
	oldAnimation, oldBounds, oldLives, oldYellow, oldWhite := *animation, *bounds, *lives, *yellow, clientRenderColors.white
	oldItemEnchants, oldPlayerEnchants := *itemEnchants, *playerEnchants
	oldClient, oldFrame, oldLifeImage, oldSharing := GetClient, gameFrameHook, inventoryExtraLives, serverKeySharingMode_716624
	oldQuest := noxflags.GetGame() & noxflags.GameModeQuest
	t.Cleanup(func() {
		*animation, *bounds, *lives, *yellow, clientRenderColors.white = oldAnimation, oldBounds, oldLives, oldYellow, oldWhite
		*itemEnchants, *playerEnchants = oldItemEnchants, oldPlayerEnchants
		GetClient, gameFrameHook, inventoryExtraLives, serverKeySharingMode_716624 = oldClient, oldFrame, oldLifeImage, oldSharing
		noxflags.UnsetGame(noxflags.GameModeQuest)
		noxflags.SetGame(oldQuest)
	})
	*itemEnchants, *playerEnchants = 0, 0
	GetClient = func() Client { return front }
	gameFrameHook = func() uint32 { return 5 }
	var frames [3]noxrender.ImageHandle
	lifeAnim := &ImageRefAnim{FrameImages: &frames[0], FrameCount: uint8(len(frames))}
	lifeImage := &ImageRef{RefKind: ImageRefAnimated, IndexOrAnimation: unsafe.Pointer(lifeAnim)}

	differences, texts, images := 0, 0, 0
	for _, tc := range cases {
		render.texts, render.images = render.texts[:0], render.images[:0]
		data.SetTextColorPacked(initialInk)
		clientRenderColors.white, *yellow = tc.Palette, tc.Palette
		*animation, *bounds, *lives = tc.Opened, initialBounds, tc.Count
		serverKeySharingMode_716624 = tc.Sharing
		noxflags.UnsetGame(noxflags.GameModeQuest)
		if tc.Quest {
			noxflags.SetGame(noxflags.GameModeQuest)
		}
		inventoryExtraLives = nil
		if tc.Lives {
			inventoryExtraLives = lifeImage
		}
		front.withBinding = tc.HasKey
		x, y := tc.Point[0], tc.Point[1]
		switch tc.Kind {
		case "hud":
			win.SetPos(image.Pt(x, y))
			if drawInventoryHUD_466580(win, win.DrawData()) != 1 {
				t.Fatal("inventory HUD did not handle draw")
			}
		case "status":
			clientInventoryDrawStatusIcons(render, int32(x), int32(y))
		default:
			t.Fatalf("unknown inventory overlay %q", tc.Kind)
		}
		texts += len(tc.Texts)
		images += len(tc.Images)
		if slices.Equal(render.texts, tc.Texts) && slices.Equal(render.images, tc.Images) &&
			data.TextColorPacked() == tc.Ink && *bounds == tc.Bounds {
			continue
		}
		differences++
		if differences <= 6 {
			t.Logf("%s at %v: text=%v want %v, images=%v want %v, color=%08x want %08x, bounds=%v want %v",
				tc.Kind, tc.Point, render.texts, tc.Texts, render.images, tc.Images, data.TextColorPacked(), tc.Ink, *bounds, tc.Bounds)
		}
	}
	if differences != 0 {
		t.Fatalf("%d of %d inventory overlays differ from GAME.EXE", differences, len(cases))
	}
	t.Logf("matched %d inventory overlays, %d text and %d image calls", len(cases), texts, images)
}
