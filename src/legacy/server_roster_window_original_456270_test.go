package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type rosterWindowTestRender struct {
	Render2
	height int
}

func (r rosterWindowTestRender) GetFonts() *noxrender.RenderFonts { return &noxrender.RenderFonts{} }
func (r rosterWindowTestRender) FontHeight(font.Face) int         { return r.height }

func TestServerRosterWindowOriginal456270(t *testing.T) {
	// The capture runs GAME.EXE from 00456270 to the window loader and records
	// the resource address and whether an already-open window prevents loading.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Language, FontHeight int
			Existing, Loads      bool
			Resource, Callback   string
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_window_original_456270.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing roster window vectors for GAME.EXE")
	}
	world := teamPacketTestWorld(t)
	oldClient, oldLoader := GetClient, Nox_new_window_from_file
	t.Cleanup(func() { GetClient, Nox_new_window_from_file = oldClient, oldLoader })
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	existing := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
	labels := filepath.Join(t.TempDir(), "catalog.json")
	for _, tc := range fixture.Cases {
		name := fmt.Sprintf("language_%d_height_%d_existing_%t", tc.Language, tc.FontHeight, tc.Existing)
		t.Run(name, func(t *testing.T) {
			catalog := fmt.Appendf(nil, `{"lang":%d,"entries":[]}`, tc.Language)
			if err := os.WriteFile(labels, catalog, 0600); err != nil {
				t.Fatal(err)
			}
			if err := world.Strings().ReadJSON(labels); err != nil {
				t.Fatal(err)
			}
			GetClient = func() Client {
				return clientMeterWindowTestClient{render: rosterWindowTestRender{height: tc.FontHeight}}
			}
			serverWindows.players = nil
			if tc.Existing {
				serverWindows.players = existing
			}
			var resources []string
			Nox_new_window_from_file = func(file string, initializer gui.WindowFunc) *gui.Window {
				resources = append(resources, file)
				if tc.Callback != "4567C0" || initializer == nil {
					t.Error("missing original roster initializer binding")
				}
				return nil
			}
			if root := openServerRoster_456270(nil); root != nil {
				t.Errorf("roster window returned %p after a failed or skipped load", root)
			}
			if tc.Loads {
				resource := tc.Resource
				if resource == "" {
					// The original null language slot already fell back in OpenNox.
					resource = "players.wnd"
				}
				if len(resources) != 1 || resources[0] != resource {
					t.Errorf("roster resource = %q, want %q", resources, resource)
				}
			} else if len(resources) != 0 || serverWindows.players != existing {
				t.Errorf("an open roster was replaced, resources loaded %q", resources)
			}
		})
	}
}
