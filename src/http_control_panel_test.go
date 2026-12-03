package opennox

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	octl "github.com/szhublox/opennoxcontrol"
)

type controlPanelGame struct {
	players    int
	mapChanged string
	command    string
}

func (g *controlPanelGame) GameInfo() (octl.Info, error) {
	return octl.Info{Map: "so_lod", PlayerInfo: octl.PlayerInfo{Cur: g.players}}, nil
}

func (g *controlPanelGame) ListMaps() ([]octl.Map, error) {
	return []octl.Map{{Name: "so_lod"}, {Name: "so_beach"}}, nil
}

func (g *controlPanelGame) ChangeMap(name string) error {
	g.mapChanged = name
	return nil
}

func (g *controlPanelGame) Command(cmd string) error {
	g.command = cmd
	return nil
}

func TestHTTPControlPanelPermissions(t *testing.T) {
	for _, opts := range []octl.Options{{}, {AllowCommands: true}, {AllowMapChange: true}, {AllowCommands: true, AllowMapChange: true}} {
		for players := range 2 {
			t.Run(fmt.Sprintf("commands=%t/maps=%t/players=%d", opts.AllowCommands, opts.AllowMapChange, players), func(t *testing.T) {
				game := &controlPanelGame{players: players}
				handler := newHTTPControlPanel(game, opts)
				wantMap := opts.AllowMapChange && (players == 0 || opts.AllowCommands)
				page := httptest.NewRecorder()
				handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
				html := page.Body.String()
				if page.Code != http.StatusOK || strings.Contains(html, `action="/map/"`) != wantMap ||
					strings.Contains(html, `action="/cmd/"`) != opts.AllowCommands {
					t.Fatalf("wrong controls shown: %s", html)
				}
				post := func(path, data string) {
					req := httptest.NewRequest(http.MethodPost, path, strings.NewReader("data="+data))
					req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
					handler.ServeHTTP(httptest.NewRecorder(), req)
				}
				post("/map/", "so_beach")
				post("/cmd/", "status")
				if (game.mapChanged == "so_beach") != wantMap || (game.command == "status") != opts.AllowCommands {
					t.Fatalf("unexpected control execution: map=%q command=%q", game.mapChanged, game.command)
				}
			})
		}
	}
}
