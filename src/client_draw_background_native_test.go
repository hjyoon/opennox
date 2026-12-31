//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func newWorldBackgroundTestClient(t *testing.T) *Client {
	t.Helper()
	pix := noximage.NewImage16(image.Rect(0, 0, 64, 48))
	data := new(noxrender.RenderData)
	data.SetRenderBounds(pix.Rect)
	data.SetClip(true)
	data.SetBackgroundColorPacked(nox_color_green.Color32())
	data.SetColor2(nox_color_red)
	data.SetAlpha(96)
	core := noxrender.NewRender(nil, nil)
	t.Cleanup(core.Part.Free)
	core.SetData(data)
	core.SetPixBuffer(pix)
	render := NewNoxRender(core)
	render.SetFullRenderClip_437290()
	render.ClearScreen(defaultBlue_85B470)
	return &Client{Client: &client.Client{GUI: &gui.GUI{}}, r: render}
}

func setWorldPaletteForTest(t *testing.T, black, white, border uint32) {
	t.Helper()
	blackWord := legacy.Get_nox_color_black_2650656_ptr()
	whiteWord := legacy.Get_nox_color_white_2523948_ptr()
	borderWord := memmap.PtrUint32(0x85B3FC, legacy.DefaultGrayColorOffset_85B7B8)
	oldBlack, oldWhite, oldBorder := *blackWord, *whiteWord, *borderWord
	*blackWord, *whiteWord, *borderWord = black, white, border
	t.Cleanup(func() { *blackWord, *whiteWord, *borderWord = oldBlack, oldWhite, oldBorder })
}

func TestWorldBackdropMatchesGAMEEXE_4759E5(t *testing.T) {
	const black, white = 0x13574e21, 0x1d6d73de
	setWorldPaletteForTest(t, black, white, 0)
	pendingFlash := memmap.PtrUint32(0x5D4594, legacy.WorldWhiteFlashPendingOffset_6E00DC)
	previousFlash, previousQuest := *pendingFlash, legacy.QuestStartOverlayActive_750424()
	t.Cleanup(func() {
		*pendingFlash = previousFlash
		legacy.SetQuestStartOverlayActive_750424(previousQuest)
	})
	for _, tc := range []struct {
		name       string
		quest      int
		suppressed bool
		flash      uint32
		drawn      bool
		pixels     uint32
		flashAfter uint32
	}{
		{name: "normal", pixels: 0x001f001f},
		{name: "quest takes precedence over the flash", quest: 1, flash: 1, drawn: true, pixels: black, flashAfter: 1},
		{name: "suppression takes precedence over the flash", suppressed: true, flash: 1, drawn: true, pixels: black, flashAfter: 1},
		{name: "white flash", flash: 1, drawn: true, pixels: white},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newWorldBackgroundTestClient(t)
			data := c.r.Data()
			insetClip := image.Rect(6, 5, 56, 41)
			c.r.Data().SetRenderClipRect_49F6F0(insetClip.Min, insetClip.Size())
			legacy.SetQuestStartOverlayActive_750424(tc.quest)
			*pendingFlash = tc.flash

			if drawn := c.drawWorldBackground_4759E5(tc.suppressed); drawn != tc.drawn {
				t.Fatalf("handled background = %t, want %t", drawn, tc.drawn)
			}
			for i, pixel := range c.r.PixBuffer().Pix {
				if want := uint16(tc.pixels >> (16 * (i & 1))); pixel != want {
					t.Fatalf("pixel %d = %#04x, want %#04x", i, pixel, want)
				}
			}
			wantColor, wantClip, wantDirty := nox_color_green.Color32(), insetClip, 0
			if tc.drawn {
				wantColor, wantClip, wantDirty = black, c.r.PixBufferRect(), 1
			}
			if data.BackgroundColorPacked() != wantColor || data.ImageClipBounds() != wantClip || c.GUI.ViewportMarginsDirty_973F78 != wantDirty || *pendingFlash != tc.flashAfter {
				t.Fatalf("background = %08x, clip = %v, dirty = %d, flash = %d", data.BackgroundColorPacked(), data.ImageClipBounds(), c.GUI.ViewportMarginsDirty_973F78, *pendingFlash)
			}
		})
	}
}

func TestWorldFloorFallbackUsesBackground_475AC8(t *testing.T) {
	const background uint32 = 0x13574e21
	const initial uint16 = 0x001f
	for _, tc := range []struct {
		name    string
		surface image.Rectangle
		visible image.Rectangle
	}{
		{"tight native width", image.Rect(0, 0, 64, 48), image.Rect(0, 0, 64, 48)},
		{"padded native width", image.Rect(0, 0, 71, 50), image.Rect(3, 1, 67, 49)},
		{"odd OpenNox width", image.Rect(0, 0, 65, 48), image.Rect(0, 0, 65, 48)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newWorldBackgroundTestClient(t)
			surface := noximage.NewImage16(tc.surface)
			for i := range surface.Pix {
				surface.Pix[i] = initial
			}
			c.r.SetPixBuffer(surface.SubImage(tc.visible))
			data := c.r.Data()
			data.SetRenderBounds(tc.visible)
			data.SetBackgroundColorPacked(background)
			data.SetAlphaEnabled(true)
			clip := image.Rect(6, 5, 56, 41)
			data.SetRenderClipRect_49F6F0(clip.Min, clip.Size())
			c.drawWorldFloor_475AB3(nil, false)
			for y := tc.surface.Min.Y; y < tc.surface.Max.Y; y++ {
				for x, pixel := range surface.Row(y) {
					want := initial
					if image.Pt(x, y).In(tc.visible) {
						want = uint16(background >> (16 * ((x - tc.visible.Min.X) & 1)))
					}
					if pixel != want {
						t.Fatalf("first differing pixel on row %d at x=%d: %#04x, want %#04x", y, x, pixel, want)
					}
				}
			}
			if data.BackgroundColorPacked() != background || data.ImageClipBounds() != clip || !data.IsAlphaEnabled() {
				t.Fatalf("floor fallback changed background, clip, or alpha: %08x, %v, %t",
					data.BackgroundColorPacked(), data.ImageClipBounds(), data.IsAlphaEnabled())
			}
		})
	}
}

func TestMovieCompletionClearsPackedBackground_4B0600(t *testing.T) {
	c := newWorldBackgroundTestClient(t)
	const background = 0x13574e21
	c.r.Data().SetBackgroundColorPacked(background)
	oldClient := noxClient
	oldActive, oldCount, oldCallback := moviePlaybackActive_714A54, queuedMovieCount_714A4C, movieCompletionCallback_714A48
	t.Cleanup(func() {
		noxClient = oldClient
		moviePlaybackActive_714A54, queuedMovieCount_714A4C, movieCompletionCallback_714A48 = oldActive, oldCount, oldCallback
	})
	noxClient = c
	moviePlaybackActive_714A54, queuedMovieCount_714A4C = true, 3
	calls := 0
	movieCompletionCallback_714A48 = func() {
		calls++
		pixels := c.r.PixBuffer().Row(0)
		if moviePlaybackActive_714A54 || queuedMovieCount_714A4C != 0 || pixels[0] != 0x4e21 || pixels[1] != 0x1357 {
			t.Errorf("state at completion: active=%t queued=%d pixels=%04x", moviePlaybackActive_714A54, queuedMovieCount_714A4C, pixels[:2])
		}
	}
	finishMoviePlayback_4B05D0()
	finishMoviePlayback_4B05D0()
	if calls != 1 {
		t.Errorf("completion callbacks = %d, want 1", calls)
	}
}

func TestSceneWithoutConnectedPlayerSelectsBlack_43635F(t *testing.T) {
	const black = 0x13574e21
	setWorldPaletteForTest(t, black, 0, 0)
	player := memmap.PtrPtr(0x852978, 8)
	previousConnected, previousPlayer := legacy.ClientConnectionWord_43C700(), *player
	t.Cleanup(func() {
		legacy.SwapClientConnectionWord_69B828(previousConnected)
		*player = previousPlayer
	})

	t.Run("missing player", func(t *testing.T) {
		c := newWorldBackgroundTestClient(t)
		legacy.SwapClientConnectionWord_69B828(1)
		*player = nil
		c.drawWorldOrBlank_436339(nil)
		requireSceneBackground(t, c, black)
	})
	t.Run("disconnected", func(t *testing.T) {
		c := newWorldBackgroundTestClient(t)
		legacy.SwapClientConnectionWord_69B828(0)
		c.setClientPlayerUnit(new(client.Drawable))
		c.drawWorldOrBlank_436339(nil)
		requireSceneBackground(t, c, black)
	})
}

func TestScenePublishesPlayerLookupResult_436232(t *testing.T) {
	player := memmap.PtrPtr(0x852978, 8)
	oldPlayer, oldNetCode := *player, legacy.ClientPlayerNetCode()
	t.Cleanup(func() {
		*player = oldPlayer
		legacy.ClientSetPlayerNetCode(oldNetCode)
	})
	c := &Client{Client: &client.Client{}}
	c.Debug.DrawCnt = 1
	current := &client.Drawable{NetCode32: 17}
	stale := &client.Drawable{NetCode32: 19}
	c.Objs.DrawableHead_6D3DC0 = current
	for _, tc := range []struct {
		name string
		code int
		want *client.Drawable
	}{
		{name: "no local network code", want: stale},
		{name: "current drawable", code: 17, want: current},
		{name: "drawable no longer in the list", code: 19},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy.ClientSetPlayerNetCode(tc.code)
			c.setClientPlayerUnit(stale)
			c.publishScenePlayerDrawable_436232()
			if got := c.ClientPlayerUnit(); got != tc.want {
				t.Errorf("local player drawable = %p, want %p", got, tc.want)
			}
		})
	}
}

func requireSceneBackground(t *testing.T, c *Client, packed uint32) {
	t.Helper()
	if c.r.Data().BackgroundColorPacked() != packed {
		t.Fatalf("active scene background = %08x, want %08x", c.r.Data().BackgroundColorPacked(), packed)
	}
	for i, pixel := range c.r.PixBuffer().Pix {
		if want := uint16(packed >> (16 * (i & 1))); pixel != want {
			t.Fatalf("pixel %d = %#04x, want %#04x", i, pixel, want)
		}
	}
}

func TestWorldViewportMatchesGAMEEXE_475810(t *testing.T) {
	setWorldPaletteForTest(t, 0, 0x7fff7fff, 0x39ce39ce)
	crownIndex := memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094)
	recordPosition := memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C)
	previousCrown, previousRecordPosition := *crownIndex, *recordPosition
	t.Cleanup(func() { *crownIndex, *recordPosition = previousCrown, previousRecordPosition })
	*crownIndex = 7

	for _, tc := range []struct {
		name          string
		dirty         int
		alpha         bool
		previousInset int
		full          bool
	}{
		{name: "full", dirty: 1, full: true},
		{name: "inset clean with alpha", alpha: true},
		{name: "inset dirty", dirty: 1},
		{name: "inset dirty with alpha", dirty: 1, alpha: true},
		{name: "erase previous inset cursor", full: true, previousInset: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newWorldBackgroundTestClient(t)
			data := c.r.Data()
			data.SetAlphaEnabled(tc.alpha)
			c.GUI.ViewportMarginsDirty_973F78 = tc.dirty
			c.GUI.ViewportInset_973F40 = tc.previousInset
			*recordPosition = 1
			clip := image.Rect(6, 5, 56, 41)
			if tc.full {
				clip = c.r.PixBufferRect()
			}
			inclusiveViewport := clip
			inclusiveViewport.Max = inclusiveViewport.Max.Sub(image.Pt(1, 1))
			viewport := &noxrender.Viewport{Screen: inclusiveViewport, Size: clip.Size()}
			c.prepareWorldViewport_475810(viewport)

			wantColor, wantInset, wantDirty := nox_color_gray2, 1, 0
			if tc.full {
				wantColor, wantInset, wantDirty = nox_color_red, 0, tc.dirty
				if tc.previousInset != 0 {
					wantColor = nox_color_black_2650656
				}
			}
			if data.Color2() != wantColor || data.ImageClipBounds() != clip || data.PrimitiveClipBounds() != inclusiveViewport ||
				data.IsAlphaEnabled() != tc.alpha || c.GUI.ViewportInset_973F40 != wantInset || c.GUI.ViewportMarginsDirty_973F78 != wantDirty || *recordPosition != 0 {
				t.Fatalf("viewport render state differs: color=%v clip=%v primitiveClip=%v alpha=%t inset=%d dirty=%d record=%d",
					data.Color2(), data.ImageClipBounds(), data.PrimitiveClipBounds(), data.IsAlphaEnabled(), c.GUI.ViewportInset_973F40, c.GUI.ViewportMarginsDirty_973F78, *recordPosition)
			}
			for y := 0; y < 48; y++ {
				for x, pixel := range c.r.PixBuffer().Row(y) {
					want := uint16(0x001f)
					inBlackMargin := !tc.full && tc.dirty != 0 && !image.Pt(x, y).In(image.Rect(6, 5, 56, 40))
					inCursorClear := tc.previousInset != 0 && x >= 32 && y >= 32
					if inBlackMargin || inCursorClear {
						want = 0
						if tc.alpha {
							want = 0x100f
						}
					}
					border := image.Rect(4, 3, 58, 42)
					if !tc.full && image.Pt(x, y).In(border) && !image.Pt(x, y).In(border.Inset(1)) {
						want = 0x39ce
					}
					if pixel != want {
						t.Fatalf("pixel (%d,%d) = %#04x, want %#04x", x, y, pixel, want)
					}
				}
			}
		})
	}
}

func TestWorldViewportReadsLivePackedColors_475810(t *testing.T) {
	const black, border = 0x13574e21, 0x528c1b57
	setWorldPaletteForTest(t, black, 0, border)
	crownIndex := memmap.PtrUint32(0x5D4594, crownDrawableTypeIndexOffset_6E0094)
	recordPosition := memmap.PtrUint32(0x973F18, legacy.RecordImagePositionOffset_973F5C)
	previousCrown, previousRecordPosition := *crownIndex, *recordPosition
	*crownIndex = 7
	t.Cleanup(func() { *crownIndex, *recordPosition = previousCrown, previousRecordPosition })
	c := newWorldBackgroundTestClient(t)
	c.GUI.ViewportMarginsDirty_973F78 = 1
	viewport := &noxrender.Viewport{Screen: image.Rect(6, 5, 55, 40), Size: image.Pt(50, 36)}
	c.prepareWorldViewport_475810(viewport)
	if got := c.r.Data().Color2Packed(); got != border {
		t.Errorf("secondary color = %08x, want %08x", got, border)
	}
	for _, tc := range []struct {
		x, y int
		want uint16
	}{
		{0, 0, 0x4e21}, {1, 0, 0x1357}, // Margin fill at 00475885.
		{4, 3, 0x1b57}, {5, 3, 0x528c}, // Horizontal border at 00475901.
		{4, 5, 0x1b57}, {12, 10, 0x001f},
	} {
		if got := c.r.PixBuffer().Row(tc.y)[tc.x]; got != tc.want {
			t.Errorf("pixel (%d,%d) = %04x, want %04x", tc.x, tc.y, got, tc.want)
		}
	}
}
