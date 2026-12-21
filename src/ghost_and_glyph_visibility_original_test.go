//go:build !server

package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"os/exec"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

// The original draw and raster functions draw a four-pixel packed RGB555
// sprite. The data provider and world light are declared services in the replay.
func TestGhostAndGlyphVisibilityMatchesGAMEEXE(t *testing.T) {
	// Keep the Ghost thing cache and the sprite handle bank private to this test.
	const child = "OPENNOX_TEST_ORIGINAL_GHOST_AND_GLYPH_VISIBILITY"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestGhostAndGlyphVisibilityMatchesGAMEEXE$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("draw replay: %v\n%s", err, log)
		}
		return
	}
	var ref struct {
		OriginalSHA        string `json:"original_sha256"`
		Counts             map[string]int
		Background, Source [4]uint16
		Highlight          uint32
		Rows               []struct {
			Name, Draw                 string
			DX, DY                     int
			Center                     [2]int
			Infrared, Observer, Editor bool
			NoViewer                   bool `json:"no_viewer"`
			Client, Empty, Invisible   bool
			VisibleFlag                bool `json:"visible_flag"`
			Elapsed, Depth             uint32
			Tints                      []uint32
			Raster                     []struct{ X, Y int }
			GlyphAnimation             []struct {
				Alpha    byte
				Colorize bool
			} `json:"glyph_animation"`
			FinalAlpha        byte `json:"final_alpha"`
			FinalAlphaEnabled bool `json:"final_alpha_enabled"`
			FinalColorize     bool `json:"final_colorize"`
			Pixels            [4]uint16
			Result            int
		}
	}
	data, err := os.ReadFile("testdata/ghost_and_glyph_visibility_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &ref); err != nil {
		t.Fatal(err)
	}
	if ref.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(ref.Rows) != 30 || ref.Counts["0x4bc180"] != 18 || ref.Counts["0x4b9c70"] != 12 || ref.Counts["0x4c7670"] != 25 {
		t.Fatal("missing original draw and pixel observations")
	}

	t.Chdir(t.TempDir())
	blobdata.InitData()
	payload := make([]byte, 17)
	binary.LittleEndian.PutUint32(payload, 4)
	binary.LittleEndian.PutUint32(payload[4:], 1)
	payload = append(payload, 2, 4)
	for _, color := range ref.Source {
		payload = binary.LittleEndian.AppendUint16(payload, color)
	}
	index := make([]byte, 24)
	binary.LittleEndian.PutUint32(index, 0xfaedbcea)
	binary.LittleEndian.PutUint32(index[8:], 1)
	for _, value := range []uint32{0, uint32(len(payload)), 1} {
		index = binary.LittleEndian.AppendUint32(index, value)
	}
	index = append(index, 5, 'p', 'i', 'x', 'e', 'l', 4)
	index = binary.LittleEndian.AppendUint32(index, uint32(len(payload)))
	index = binary.LittleEndian.AppendUint32(index, uint32(len(payload)))
	if err := os.WriteFile("video.bag", payload, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("video.idx", index, 0600); err != nil {
		t.Fatal(err)
	}
	handles.Init()
	t.Cleanup(handles.Release)
	s := server.New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.SetTickRate(30)
	s.SetFrame(102)
	cl := client.NewClient(nil, nil, s)
	t.Cleanup(cl.Close)
	cl.Objs.Init(4)
	t.Cleanup(cl.Objs.Free)
	cl.Things.Nox_things_free_44C580_B()
	t.Cleanup(cl.Things.Nox_things_free_44C580_B)
	render := cl.Render()
	t.Cleanup(render.Part.Free)
	display, freeDisplay := noxrender.NewRenderData()
	t.Cleanup(freeDisplay)
	render.SetData(display)
	pix := noximage.NewImage16(image.Rect(0, 0, 192, 192))
	render.SetPixBuffer(pix)
	if err := render.GetBag().ReadVideoBag(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(render.GetBag().Free)
	c := &Client{Client: cl, srv: &Server{Server: s}, r: NewNoxRender(render)}
	noxClient, noxServer = c, c.srv
	c.tiles.lightsOutBuf = []uint32{255, 255, 255, 255, 255, 255}
	noxflags.SetEngine(noxflags.EngineNoSoftLights)
	legacy.SetClientHighlightColor_853BAC(ref.Highlight)
	imageHandle := render.GetBag().ImageByIndex(0).C()
	if imageHandle == nil {
		t.Fatal("missing compressed RGB555 sprite")
	}
	readType := func(id string, attributes []byte) *client.ObjectType {
		t.Helper()
		raw := append([]byte{byte(len(id))}, id...)
		raw = append(raw, attributes...)
		raw = append(raw, 0)
		buffer, _ := alloc.CloneSlice(raw)
		file := binfile.NewMemFile(unsafe.Pointer(&buffer[0]), len(buffer))
		defer file.Free()
		if err := c.Things.ReadType(file, make([]byte, 256)); err != nil {
			t.Fatal(err)
		}
		return c.Things.TypeByID(id)
	}
	ghostType := readType("Ghost", nil)
	glyphAttributes := []byte{4, 'D', 'R', 'A', 'W', 9, 'G', 'l', 'y', 'p', 'h', 'D', 'r', 'a', 'w'}
	// The length-prefixed thing name takes six bytes before the DRAW attribute.
	for (6+len(glyphAttributes))%8 != 0 {
		glyphAttributes = append(glyphAttributes, 0)
	}
	glyphAttributes = append(glyphAttributes, make([]byte, 8)...)
	glyphAttributes = append(glyphAttributes, 1, 0, 5, 'S', 'l', 'a', 'v', 'e')
	glyphAttributes = binary.LittleEndian.AppendUint32(glyphAttributes, 0)
	glyphType := readType("Glyph", glyphAttributes)
	if ghostType == nil || glyphType == nil || glyphType.DrawFunc != legacy.Get_nox_thing_glyph_draw() || glyphType.DrawData == nil {
		t.Fatal("missing ghost and glyph DRAW records")
	}
	t.Cleanup(func() { legacy.FreeDrawDataByKind_44C650(glyphType.DrawData, client.DrawDataAnimated) })
	viewport := cl.Viewport()
	t.Cleanup(func() { alloc.FreePtr(viewport.C()) })
	viewport.Screen = pix.Rect.Add(image.Pt(8, 9))
	viewport.World.Min = image.Pt(1120, 913)
	local, subject := cl.Objs.New(), cl.Objs.New()
	if local == nil || subject == nil {
		t.Fatal("could not allocate drawables")
	}
	const sampleStart = 96*192 + 88
	const now = 102
	monsterData := new(client.MonsterDrawData)
	monsterData.Anim[0] = client.AnimationVector{Frames: [9]*noxrender.ImageHandle{&imageHandle}, Kind: client.AnimSlave}
	for _, tc := range ref.Rows {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			if tc.Editor {
				noxflags.SetGame(noxflags.GameMapEditor)
			}
			if tc.Client {
				noxflags.SetGame(noxflags.GameClient)
			}
			local.Buffs = 0
			if tc.Infrared {
				local.Buffs = 1 << server.ENCHANT_INFRAVISION
			}
			subject.WorldPosition = image.Pt(1200, 1000)
			local.WorldPosition = subject.Pos().Sub(image.Pt(tc.DX, tc.DY))
			c.setClientPlayerUnit(local)
			if tc.NoViewer {
				c.setClientPlayerUnit(nil)
			}
			legacy.SetLocalClientPlayer_853BB0(nil)
			if tc.Observer {
				legacy.SetLocalClientPlayer_853BB0(&server.Player{StatusFlags: server.PlayerStatusObserver})
			}
			viewport.Size = image.Pt(2*(80+tc.Center[0]), 2*(87+tc.Center[1]))
			subject.TypeIDVal, subject.ObjClass = uint32(ghostType.Index()), object.ClassMonster
			subject.ObjFlags, subject.Buffs = 0, 0
			subject.DrawData, subject.DrawFuncPtr = unsafe.Pointer(monsterData), nil
			subject.PositionUpdateFrame, subject.PreviousPositionFrame = now, now-2
			subject.PreviousPositionX, subject.PreviousPositionY = 1200, 1000
			subject.FadingFromSight, subject.LastVisibleDrawFrame = 0, now-tc.Elapsed
			if tc.Elapsed != 0 {
				subject.FadingFromSight = 1
			}
			if tc.Invisible {
				subject.Buffs = 1 << server.ENCHANT_INVISIBLE
			}
			monsterData.Anim[0].FrameCount = 1
			if tc.Empty {
				monsterData.Anim[0].FrameCount = 0
			}
			draw := func() int { return c.DrawMonster(viewport, subject) }
			switch tc.Draw {
			case "monster":
				subject.TypeIDVal = uint32(glyphType.Index())
			case "glyph":
				subject.TypeIDVal, subject.ObjClass = uint32(glyphType.Index()), 0
				subject.DrawFuncPtr, subject.DrawData = glyphType.DrawFunc, glyphType.DrawData
				if tc.VisibleFlag {
					subject.ObjFlags |= object.FlagSelected
				}
				var viewer *client.Drawable
				if !tc.NoViewer {
					viewer = local
				}
				state := legacy.GlyphDrawStateFor(subject, viewer, tc.Client, tc.Depth)
				if state.Visible != (len(tc.GlyphAnimation) != 0) {
					t.Errorf("glyph visibility = %t, want %t", state.Visible, len(tc.GlyphAnimation) != 0)
				} else if state.Visible && tc.Client && !tc.NoViewer {
					want := tc.GlyphAnimation[0]
					if state.Alpha != want.Alpha || state.Colorize != want.Colorize {
						t.Errorf("glyph alpha/tint = %d/%t, want %d/%t", state.Alpha, state.Colorize, want.Alpha, want.Colorize)
					}
				}
				draw = func() int { return c.callDrawableDraw4B6B80(subject, viewport) }
			}
			// OpenNox draws into a 16-bit RGB555 game backbuffer.
			if tc.Depth != 16 {
				return
			}
			display.Reset()
			display.SetAlpha(0)
			display.SetClip(false)
			subject.LastDrawnImage, subject.ImageAnchorAndBoundsFlag = nil, 0
			copy(pix.Pix[sampleStart:sampleStart+4], ref.Background[:])
			if result := draw(); result != tc.Result {
				t.Errorf("draw returned %d, want %d", result, tc.Result)
			}
			if painted := subject.LastDrawnImage != nil; painted != (len(tc.Raster) != 0) {
				t.Errorf("sprite reached raster = %t, want %t", painted, len(tc.Raster) != 0)
			}
			if tc.Draw != "glyph" || tc.Client && !tc.NoViewer {
				if got := pix.Pix[sampleStart : sampleStart+4]; !slices.Equal(got, tc.Pixels[:]) {
					t.Errorf("original RGB555 pixels %04x, got %04x", tc.Pixels, got)
				}
				if got := display.Alpha(); got != tc.FinalAlpha {
					t.Errorf("final alpha = %d, want %d", got, tc.FinalAlpha)
				}
			} else if got := display.Alpha(); got != byte(uintptr(subject.C())) {
				t.Errorf("glyph fallback alpha = %d, want low drawable byte", got)
			}
			if display.IsAlphaEnabled() != tc.FinalAlphaEnabled || display.ColorizationEnabled() != tc.FinalColorize {
				t.Error("draw left different alpha or colorization flags")
			}

			// Observe the original pre-animation tint before the sprite can
			// overwrite the multiplier with world light or another enchantment.
			if len(tc.Tints) != 0 {
				if tc.Draw == "glyph" {
					subject.DrawData = nil
				} else {
					monsterData.Anim[0].Frames[0] = new(noxrender.ImageHandle)
					defer func() { monsterData.Anim[0].Frames[0] = &imageHandle }()
				}
				display.Reset()
				draw()
				if got, want := display.SpriteColorMultiplier(), noxrender.SplitColor16(uint16(tc.Tints[0])); got != want {
					t.Errorf("pre-animation palette multiplier %+v, want %+v", got, want)
				}
			}
		})
	}
}
