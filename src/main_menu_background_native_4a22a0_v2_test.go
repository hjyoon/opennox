//go:build !server

package opennox

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func mainMenuBackgroundFixture4A22A0(t *testing.T) (*Client, *gui.Window, *noximage.Image16, *render.Renderer, *headless.Seat) {
	t.Helper()
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	r := noxrender.NewRender(nil, s)
	t.Cleanup(r.Part.Free)
	d, free := noxrender.NewRenderDataHigh()
	t.Cleanup(free)
	r.SetData(d)
	pix := noximage.NewImage16(image.Rect(0, 0, 24, 20))
	r.SetPixBuffer(pix)
	d.SetClip(true)
	d.SetImageClipBounds(pix.Rect)
	d.SetPrimitiveClipBounds(image.Rect(0, 0, 23, 19))
	d.SetColor2(noxcolor.RGBA5551(0x001f))
	g := gui.NewHigh(r)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 5, 7, 18, 12, nil)
	win := g.NewWindowRaw(parent, gui.StatusEnabled, 3, 4, 4, 3, nil)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(win)) <= 0xffffffff {
		t.Fatal("actual window is not a native-width C-owned record")
	}
	c := &Client{Client: &client.Client{Server: s, GUI: g}, srv: &Server{Server: s}, r: NewNoxRender(r)}
	previousClient, previousEyes := noxClient, mainMenuEyes
	noxClient, mainMenuEyes = c, nil
	t.Cleanup(func() { noxClient, mainMenuEyes = previousClient, previousEyes })
	sc := headless.New(pix.Size())
	t.Cleanup(func() { _ = sc.Close() })
	window, err := render.New(sc)
	if err != nil {
		t.Fatal(err)
	}
	return c, win, pix, window, sc
}

func TestMainMenuBackgroundOriginal4A22A0OpaqueColorState(t *testing.T) {
	for _, background := range []uint32{0, 0x7c007c00, 0x03e003e0, 0x7fff7fff, 0x13574e21, 0x80010002} {
		for _, clipped := range []bool{false, true} {
			for _, empty := range []bool{false, true} {
				t.Run(fmt.Sprintf("color-%08x/clip-%t/empty-%t", background, clipped, empty), func(t *testing.T) {
					c, win, pix, output, sc := mainMenuBackgroundFixture4A22A0(t)
					draw, free := gui.NewWindowData()
					t.Cleanup(free)
					draw.BgColorVal = background
					if empty {
						win.SizeVal.X = 0
					}
					visible := image.Rect(8, 11, 12, 14)
					if clipped {
						clip := image.Rect(9, 12, 12, 14)
						c.r.Data().SetImageClipBounds(clip)
						visible = visible.Intersect(clip)
					}
					beforeWindow := *win
					beforeDraw := *draw
					want := make([]uint16, len(pix.Pix))
					if !empty {
						for y := visible.Min.Y; y < visible.Max.Y; y++ {
							for x := visible.Min.X; x < visible.Max.X; x++ {
								shift := 16 * ((x - visible.Min.X) & 1)
								want[pix.PixOffset(x, y)] = uint16(background >> shift)
							}
						}
					}
					if got := drawMainMenuBackground_4A22A0(win, draw); got != 1 {
						t.Fatalf("original callback return=%d want=1", got)
					}
					if got := c.r.Data().Color2Packed(); got != background {
						t.Errorf("004A2321 primitive color = %08x, want %08x", got, background)
					}
					if *win != beforeWindow || *draw != beforeDraw || c.srv.Rand.Other.Index() != 0 || !slices.Equal(pix.Pix, want) {
						t.Fatal("original native window/data/RNG or complete background raster differs")
					}
					presentParticleRegistration4B01B0(t, pix, output, sc, want, 0)
					t.Log("MENU BACKGROUND COLOR: original persistent color state and one real complete raster/upload frame")
				})
			}
		}
	}
}

func TestMainMenuBackgroundOriginal4A22A0UsesLiveWindowSpriteState(t *testing.T) {
	fixture := t.TempDir()
	previousData := datapath.Data()
	datapath.SetData(fixture)
	t.Cleanup(func() { datapath.SetData(previousData) })
	aux := filepath.Join(fixture, "auxdir")
	if err := os.Mkdir(aux, 0700); err != nil {
		t.Fatal(err)
	}
	writeTestIndexedSpritePCX(t, filepath.Join(aux, "menu-bg.pcx"), [3]byte{0, 248, 0})
	writeTestIndexedSpritePCX(t, filepath.Join(aux, "menu-highlight.pcx"), [3]byte{248, 0, 0})
	handles.InitHigh()
	t.Cleanup(handles.Release)
	for _, highlighted := range []bool{false, true} {
		t.Run(fmt.Sprintf("highlight-%t", highlighted), func(t *testing.T) {
			c, win, pix, output, seat := mainMenuBackgroundFixture4A22A0(t)
			t.Cleanup(c.r.Bag.Free)
			background := c.r.Bag.LoadExternalImage(3, "menu-bg.pcx")
			highlight := c.r.Bag.LoadExternalImage(3, "menu-highlight.pcx")
			if background == nil || highlight == nil {
				t.Fatal("could not load menu background test images")
			}
			win.Flags |= gui.StatusImage
			win.DrawData().SetImagePoint(image.Pt(2, 3))
			win.DrawData().SetStateFlags(2, highlighted)
			draw, free := gui.NewWindowData()
			t.Cleanup(free)
			draw.Window = win
			draw.SetImagePoint(image.Pt(6, -4))
			draw.SetStateFlags(2, !highlighted)
			draw.SetBackgroundImage(background)
			draw.SetHighlightImage(highlight)
			pixel := uint16(0x03e0)
			if highlighted {
				pixel = 0x7c00
			}
			want := make([]uint16, len(pix.Pix))
			for y := 14; y < 18; y++ {
				for x := 10; x < 14; x++ {
					if x != 10 || y != 14 {
						want[pix.PixOffset(x, y)] = pixel
					}
				}
			}
			if drawMainMenuBackground_4A22A0(win, draw) != 1 || !slices.Equal(pix.Pix, want) {
				t.Fatal("menu background did not select the supplied image using the live window state")
			}
			presentParticleRegistration4B01B0(t, pix, output, seat, want, 0)
		})
	}
}

func TestMainMenuBackgroundOriginal4A22A0ConsumesNilSpriteParameters(t *testing.T) {
	for _, background := range []bool{false, true} {
		t.Run(fmt.Sprintf("background-%t", background), func(t *testing.T) {
			_, win, pix, output, seat := mainMenuBackgroundFixture4A22A0(t)
			draw, free := gui.NewWindowData()
			t.Cleanup(free)
			draw.Window = win
			if background {
				win.Flags |= gui.StatusImage
			} else {
				mainMenuEyes = newMainMenuEyes()[:1]
				mainMenuEyes[0].hidden = false
				mainMenuEyes[0].blinkTicks = 0
			}
			const spriteParametersPendingOffset = 0x973F90 - 0x973F18
			pending := memmap.PtrUint32(0x973F18, spriteParametersPendingOffset)
			old := *pending
			t.Cleanup(func() { *pending = old })
			*pending = 1
			if drawMainMenuBackground_4A22A0(win, draw) != 1 || *pending != 0 {
				t.Fatalf("missing menu sprite left draw parameters pending: %d", *pending)
			}
			presentParticleRegistration4B01B0(t, pix, output, seat, make([]uint16, len(pix.Pix)), 0)
		})
	}
}

func TestMainMenuBackgroundOriginal4A22A0TransparentPreservesColor(t *testing.T) {
	c, win, pix, output, sc := mainMenuBackgroundFixture4A22A0(t)
	draw, free := gui.NewWindowData()
	t.Cleanup(free)
	draw.BgColorVal = 0x80000000 // original sentinel, not an arbitrary zero color.
	if drawMainMenuBackground_4A22A0(win, draw) != 1 || uint16(noxcolor.ToRGBA5551Color(c.r.Data().Color2())) != 0x001f {
		t.Fatal("original transparent branch must not change color2")
	}
	presentParticleRegistration4B01B0(t, pix, output, sc, make([]uint16, len(pix.Pix)), 0)
}

func TestMainMenuBackgroundOriginal4A22A0PartialEyeLoad(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		for _, blink := range []uint32{0, 1, 2} {
			t.Run(fmt.Sprintf("hidden-%t/blink-%d", hidden, blink), func(t *testing.T) {
				c, win, pix, output, sc := mainMenuBackgroundFixture4A22A0(t)
				draw, free := gui.NewWindowData()
				t.Cleanup(free)
				draw.BgColorVal = 0x80000000
				payload := make([]byte, 25)
				binary.LittleEndian.PutUint32(payload, 2)
				binary.LittleEndian.PutUint32(payload[4:], 2)
				for i := 17; i < len(payload); i += 2 {
					binary.LittleEndian.PutUint16(payload[i:], 0x7fff)
				}
				img := noxrender.NewRawImage(2, payload)
				t.Cleanup(img.Free)
				mainMenuEyes = newMainMenuEyes()[:2]
				mainMenuEyes[0].image = nil
				mainMenuEyes[0].phaseTicks = 17
				mainMenuEyes[0].blinkCooldown = 9
				mainMenuEyes[1].image = img
				mainMenuEyes[1].spec.X, mainMenuEyes[1].spec.Y = 15, 3
				mainMenuEyes[1].hidden = hidden
				mainMenuEyes[1].blinkTicks = blink
				mainMenuEyes[1].phaseTicks = 5
				mainMenuEyes[1].blinkCooldown = 7
				before := append([]mainMenuEye(nil), mainMenuEyes...)
				want := make([]uint16, len(pix.Pix))
				if !hidden && blink == 0 {
					for y := 3; y < 5; y++ {
						for x := 15; x < 17; x++ {
							want[y*24+x] = 0x7fff
						}
					}
				}
				if drawMainMenuBackground_4A22A0(win, draw) != 1 {
					t.Fatal("original partial load callback return differs")
				}
				if !slices.Equal(mainMenuEyes, before) || c.srv.Rand.Other.Index() != 0 {
					t.Fatal("004A2347 skips all eye update/RNG when first image is nil")
				}
				presentParticleRegistration4B01B0(t, pix, output, sc, want, 0)
				t.Log("MENU PARTIAL IMAGE: original separate draw pass, no eye-state/RNG update, one real raster/upload frame")
			})
		}
	}
}
