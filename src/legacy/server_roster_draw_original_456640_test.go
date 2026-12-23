package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type rosterDrawTestRenderer struct {
	ruleListDrawTestRenderer
}

func (r *rosterDrawTestRenderer) DrawRectFilledAlpha(x, y, w, h int) {
	r.calls = append(r.calls, "dim")
	r.meterRasterTestRenderer.DrawRectFilledAlpha(x, y, w, h)
}

func TestServerRosterDrawOriginal456640(t *testing.T) {
	// The capture executes the original window traversal, dimming, flag
	// checks and button setters with controlled list replies.
	var fixture struct {
		GameExeSHA256 string
		Width, Height int
		Cases         []struct {
			Name, SwapOn, FrameSHA256 string
			GameFlags                 noxflags.GameFlag
			PrivateChat, Image        bool
			TeamA, TeamB              []int32
			PlayerA, PlayerB          int32
			Initial, After            [4]bool
			PanelColor                uint32
			Pos, Size                 [2]int
			Stride                    int
			Clip                      *[4]int
			AlphaEnabled              bool
			ImagePosition             *[2]int
			Events                    []string
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_draw_original_456640.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing roster vectors for GAME.EXE")
	}
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	oldSettingsFlags, oldFlags := settings.GameFlags, noxflags.GetGame()
	oldClient, oldWindows := GetClient, *serverWindows
	t.Cleanup(func() {
		GetClient, *serverWindows = oldClient, oldWindows
		settings.GameFlags = oldSettingsFlags
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			r := noxrender.NewRender(nil, nil)
			t.Cleanup(r.Part.Free)
			data, release := noxrender.NewRenderDataHigh()
			t.Cleanup(release)
			r.SetData(data)
			render := &rosterDrawTestRenderer{ruleListDrawTestRenderer{meterRasterTestRenderer: meterRasterTestRenderer{r}}}
			g := gui.NewHigh(r)
			t.Cleanup(g.DestroyAll)
			testClient := clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: render}
			GetClient = func() Client { return testClient }
			noxflags.ResetGame()
			noxflags.SetGame(tc.GameFlags)
			settings.GameFlags = 0
			if tc.PrivateChat {
				settings.GameFlags = uint16(noxflags.GameClanLadder)
			}

			bounds := image.Rect(0, 0, fixture.Width, fixture.Height)
			frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*fixture.Height), Stride: tc.Stride, Rect: bounds}
			for i := range frame.Pix {
				frame.Pix[i] = uint16((i*41 + 0x81f) & 0x7fff)
			}
			r.SetPixBuffer(frame)
			data.SetClip(tc.Clip != nil)
			if c := tc.Clip; c != nil {
				data.SetImageClipBounds(image.Rect(c[0], c[1], c[2], c[3]))
				data.SetPrimitiveClipBounds(image.Rect(c[0], c[1], c[2]-1, c[3]-1))
			}
			data.SetAlphaEnabled(tc.AlphaEnabled)
			data.SetAlpha(95)
			data.SetColor2Packed(0x03e07c00)

			status := gui.StatusEnabled
			if tc.Image {
				status |= gui.StatusImage
			}
			rosterA := g.NewWindowRaw(nil, status, tc.Pos[0], tc.Pos[1], tc.Size[0], tc.Size[1], nil)
			rosterB := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			rosterA.DrawData().BgColorVal = tc.PanelColor
			rosterA.SetDraw(drawServerRoster_456640)
			serverWindows.players = rosterA

			makeButton := func(parent *gui.Window, id uint, enabled bool) *gui.Window {
				win := g.NewWindowRaw(parent, 0, 0, 0, 0, 0, nil)
				win.SetID(id)
				win.SetEnabled(enabled)
				return win
			}
			assignA := makeButton(rosterA, serverRosterAssignTeamID, tc.Initial[0])
			assignB := makeButton(rosterB, serverRosterAssignTeamID, tc.Initial[1])
			serverWindows.joinTeam = makeButton(rosterA, serverRosterJoinTeamID, tc.Initial[2])
			serverWindows.renameTeam = makeButton(rosterA, serverRosterRenameTeamID, tc.Initial[3])

			makeList := func(win *gui.Window, id uint, role string, next func() gui.WindowEventResp) {
				list := g.NewWindowRaw(win, gui.StatusEnabled, 0, 0, 0, 0, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() != gui.EventListGetSelection {
						return nil
					}
					render.calls = append(render.calls, role)
					if tc.SwapOn == role {
						serverWindows.players = rosterB
					}
					return next()
				})
				list.SetID(id)
			}
			makeTeamList := func(win *gui.Window, role string, indices []int32) {
				read := 0
				makeList(win, serverRosterTeamListID, role, func() gui.WindowEventResp {
					index := indices[min(read, len(indices)-1)]
					read++
					return gui.RawEventResp(uint32(index))
				})
			}
			makePlayerList := func(win *gui.Window, role string, index int32) {
				selection, free := alloc.NewHigh(int32(0))
				t.Cleanup(free)
				*selection = index
				makeList(win, serverRosterPlayerListID, role, func() gui.WindowEventResp {
					return gui.RawEventResp(uintptr(unsafe.Pointer(selection)))
				})
			}
			makePlayerList(rosterA, "player_a", tc.PlayerA)
			makePlayerList(rosterB, "player_b", tc.PlayerB)
			makeTeamList(rosterA, "team_a", tc.TeamA)
			makeTeamList(rosterB, "team_b", tc.TeamB)

			rosterA.Draw()
			if !slices.Equal(render.calls, tc.Events) {
				t.Errorf("roster draw and selection calls %v, original %v", render.calls, tc.Events)
			}
			if c := tc.ImagePosition; c != nil {
				pos := image.Pt(c[0], c[1])
				if render.imagePosition == nil || *render.imagePosition != pos {
					t.Errorf("roster image call = %v, original at %v", render.imagePosition, pos)
				}
			}
			for i, button := range []*gui.Window{assignA, assignB, serverWindows.joinTeam, serverWindows.renameTeam} {
				if button.Flags.IsEnabled() != tc.After[i] {
					t.Errorf("roster button %d enabled = %t, original %t", i, button.Flags.IsEnabled(), tc.After[i])
				}
			}
			raster := make([]byte, len(frame.Pix)*2)
			for i, pixel := range frame.Pix {
				binary.LittleEndian.PutUint16(raster[2*i:], pixel)
			}
			sum := sha256.Sum256(raster)
			if got := hex.EncodeToString(sum[:]); got != tc.FrameSHA256 {
				t.Errorf("roster raster %s, original %s", got, tc.FrameSHA256)
			}
		})
	}
}
