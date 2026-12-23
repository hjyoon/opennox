package legacy

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxfont"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type serverFilterLayoutTestRender struct {
	Render2
	fonts   *noxrender.RenderFonts
	measure func(font.Face) int
}

func (r serverFilterLayoutTestRender) GetFonts() *noxrender.RenderFonts { return r.fonts }
func (r serverFilterLayoutTestRender) FontHeight(face font.Face) int    { return r.measure(face) }

func TestServerFilterLayoutOriginal4532E0(t *testing.T) {
	type layoutEvent struct {
		Message, Window string
		Width, Height   int
	}
	var fixture struct {
		GameExeSHA256 string
		Initial       map[string][4]int
		Cases         []struct {
			Name, Family, ChangeAt, ResultPanel string
			Replace                             []string
			FontHeight                          int
			MoveNamesY                          *int
			Events                              []layoutEvent
			Offsets                             map[string][14]int
			Sizes                               map[string][2]int
		}
	}
	raw, err := os.ReadFile("testdata/server_filter_layout_original_4532e0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original equipment and spell layout cases")
	}

	// GAME.EXE ran both layout functions and the resize function with
	// independently observed font measurements and window callbacks.
	var fonts noxrender.RenderFonts
	loadRenderTestFonts(t, &fonts)
	fontNames := map[string]string{
		"names-a": noxfont.DefaultName, "names-b": noxfont.LargeName,
		"classes-a": noxfont.NumbersName, "classes-b": noxfont.SmallName,
	}
	fontForList := make(map[string]unsafe.Pointer)
	listForFace := make(map[font.Face]string)
	for role, name := range fontNames {
		handle := fonts.FontPtrByName(name)
		face := fonts.AsFont(handle)
		if face == nil || listForFace[face] != "" {
			t.Fatalf("missing distinct font for %s", role)
		}
		fontForList[role], listForFace[face] = handle, role
	}
	savedClient, savedWindows := GetClient, *serverWindows
	t.Cleanup(func() { GetClient, *serverWindows = savedClient, savedWindows })

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			panel, names := &serverWindows.objectFilter, &serverWindows.objectList
			layout, firstID := layoutServerObjectFilters_4532E0, uint(1520)
			switch tc.Family {
			case "equipment":
			case "spells":
				panel, names = &serverWindows.spellFilter, &serverWindows.spellNames
				layout, firstID = layoutServerSpellFilter_453B00, 1120
			default:
				t.Fatalf("unknown filter family %q", tc.Family)
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			panels := make(map[string]*gui.Window)
			lists := make(map[string]*gui.Window)
			boxes := make(map[string][14]*gui.Window)
			for _, role := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 280, 300, nil)
				panels[role] = root
				var children [14]*gui.Window
				for i := range children {
					child := g.NewWindowRaw(root, gui.StatusEnabled, 15+i, 110+i, 15, 10, nil)
					child.SetID(firstID + uint(i))
					children[i] = child
				}
				boxes[role] = children
			}
			notify := func(phase string) {
				if phase != tc.ChangeAt {
					return
				}
				for _, part := range tc.Replace {
					switch part {
					case "panel":
						*panel = panels["b"]
					case "names":
						*names = lists["names-b"]
					case "classes":
						serverWindows.spellClasses = lists["classes-b"]
					default:
						t.Errorf("unknown fixture control %q", part)
					}
				}
				if tc.MoveNamesY != nil {
					(*names).Off.Y = *tc.MoveNamesY
				}
			}
			var events []layoutEvent
			for _, role := range []string{"names-a", "names-b", "classes-a", "classes-b"} {
				d := fixture.Initial[role]
				list := g.NewWindowRaw(nil, gui.StatusEnabled, d[2], d[3], d[0], d[1], func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() != gui.EventWindowResized {
						return nil
					}
					first, second := event.EventArgsC()
					size := image.Pt(int(int32(first)), int(int32(second)))
					if win.Size() != size || win.End() != win.Offs().Add(size) {
						t.Errorf("%s received a resize before its bounds were updated", role)
					}
					events = append(events, layoutEvent{"resize", role, size.X, size.Y})
					notify("resize:" + role)
					return nil
				})
				list.DrawData().SetFont(fontForList[role])
				lists[role] = list
			}
			*panel, *names, serverWindows.spellClasses = panels["a"], lists["names-a"], lists["classes-a"]
			render := serverFilterLayoutTestRender{fonts: &fonts, measure: func(face font.Face) int {
				events = append(events, layoutEvent{Message: "font", Window: listForFace[face]})
				notify("font")
				return tc.FontHeight
			}}
			GetClient = func() Client {
				return clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: render}
			}

			wantBoxes := boxes[tc.ResultPanel]
			if result := layout(); result != wantBoxes[len(wantBoxes)-1] {
				t.Errorf("last checkbox = %p, want the last control of panel %s", result, tc.ResultPanel)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("layout events = %v, want %v", events, tc.Events)
			}
			for role, win := range lists {
				size := tc.Sizes[role]
				want := image.Pt(size[0], size[1])
				if size := win.Size(); size != want {
					t.Errorf("%s size = %v, want %v", role, size, want)
				}
			}
			for role, children := range boxes {
				var offsets [14]int
				for i, child := range children {
					x, y := child.Off.X, child.Off.Y
					offsets[i] = y
					if x != 15+i {
						t.Errorf("panel %s checkbox %d moved horizontally to %d", role, i, x)
					}
				}
				if offsets != tc.Offsets[role] {
					t.Errorf("panel %s checkbox offsets = %v, want %v", role, offsets, tc.Offsets[role])
				}
			}
		})
	}
}
