package opennox

import (
	"context"
	_ "embed"
	"html/template"
	"io"
	"log/slog"
	"net/http"

	octl "github.com/szhublox/opennoxcontrol"
	"github.com/szhublox/opennoxcontrol/assets"
)

//go:embed http_control_panel.gohtml
var httpControlPage string

var httpControlTemplate = template.Must(template.Must(template.ParseFS(
	assets.Templates(), "header.gohtml", "footer.gohtml",
)).Parse(httpControlPage))

func init() {
	var opts octl.Options
	configBoolPtr("server.control.allow_cmds", "NOX_SERVER_HTTP_ALLOWS_CMDS", false, &opts.AllowCommands)
	configBoolPtr("server.control.allow_map_change", "NOX_SERVER_HTTP_ALLOWS_MAP_CHANGE", false, &opts.AllowMapChange)
	registerOnDataPathSet(func() {
		game := &gameControlHTTP{
			log: noxServer.Log,
			// enforce these flags from our side as well
			allowCmds:      opts.AllowCommands,
			allowMapChange: opts.AllowMapChange,
		}
		noxServer.HTTP().Handle("/", newHTTPControlPanel(game, opts))
	})
}

func newHTTPControlPanel(game octl.Game, opts octl.Options) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets.Static()))))
	canChangeMap := func(info octl.Info) bool {
		return opts.AllowMapChange && (opts.AllowCommands || info.PlayerInfo.Cur == 0)
	}
	const back = `<html><head><meta http-equiv="Refresh" content="0; url=/" /></head></html>`

	var maps []octl.Map
	if opts.AllowMapChange {
		maps, _ = game.ListMaps()
		mux.HandleFunc("/map/", func(w http.ResponseWriter, r *http.Request) {
			info, err := game.GameInfo()
			if err == nil && canChangeMap(info) {
				if name := r.FormValue("data"); name != "" {
					_ = game.ChangeMap(name)
				}
			}
			_, _ = io.WriteString(w, back)
		})
	}
	if opts.AllowCommands {
		mux.HandleFunc("/cmd/", func(w http.ResponseWriter, r *http.Request) {
			_ = game.Command(r.FormValue("data"))
			_, _ = io.WriteString(w, back)
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		info, err := game.GameInfo()
		if err != nil {
			http.Error(w, "Couldn't get game data.", http.StatusServiceUnavailable)
			return
		}
		page := struct {
			Info         octl.Info
			Opts         octl.Options
			Maps         []octl.Map
			CanChangeMap bool
		}{Info: info, Opts: opts, Maps: maps, CanChangeMap: canChangeMap(info)}
		if err := httpControlTemplate.ExecuteTemplate(w, "root", page); err != nil {
			slog.Error("render server control panel", "err", err)
		}
	})
	return mux
}

type gameControlHTTP struct {
	log            *slog.Logger
	allowCmds      bool
	allowMapChange bool
}

func (g *gameControlHTTP) GameInfo() (octl.Info, error) {
	resp, err := getGameInfo(context.Background())
	if err != nil {
		return octl.Info{}, err
	}
	var list []octl.Player
	for _, p := range resp.Players.List {
		list = append(list, octl.Player{
			Name: p.Name, Class: p.Class,
		})
	}
	return octl.Info{
		Name: resp.Name,
		Map:  resp.Map,
		Mode: resp.Mode,
		Vers: resp.Vers,
		PlayerInfo: octl.PlayerInfo{
			Cur:  resp.Players.Cur,
			Max:  resp.Players.Max,
			List: list,
		},
	}, nil
}

func (g *gameControlHTTP) ListMaps() ([]octl.Map, error) {
	list, err := scanMaps(g.log)
	var out []octl.Map
	for _, l := range list {
		out = append(out, octl.Map{
			Name:       l.Filename,
			Summary:    l.Summary,
			Flags:      int(l.Flags),
			MinPlayers: int(l.MinPlayers),
			MaxPlayers: int(l.MaxPlayers),
		})
	}
	return out, err
}

func (g *gameControlHTTP) ChangeMap(name string) error {
	if g.allowMapChange {
		queueServerMapLoad(name)
	}
	return nil
}

func (g *gameControlHTTP) Command(cmd string) error {
	if g.allowCmds {
		queueServerCmd(cmd)
	}
	return nil
}
