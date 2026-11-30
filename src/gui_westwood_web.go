package opennox

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
)

const (
	westwoodClansURL  = "https://xwis.net/nox/clans/"
	westwoodLadderURL = "https://noxforum.one/ladder"
)

func (st *westwoodLobbyScreen) openWebPage(url string) {
	// GAME.EXE 447FE7 and 44801C open the web pages from the lobby.
	st.run("", func(ctx context.Context) westwoodLobbyResult {
		return westwoodLobbyResult{err: openWestwoodWebPage(ctx, url)}
	}, nil)
}

func openWestwoodWebPage(ctx context.Context, url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.CommandContext(ctx, "open", url).Run()
	case "windows":
		return exec.CommandContext(ctx, "rundll32.exe", "url.dll,FileProtocolHandler", url).Run()
	case "linux", "freebsd", "openbsd", "netbsd", "dragonfly":
		return exec.CommandContext(ctx, "xdg-open", url).Run()
	default:
		return errors.New("browser launcher unavailable")
	}
}
