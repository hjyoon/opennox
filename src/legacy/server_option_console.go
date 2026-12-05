package legacy

import noxflags "github.com/opennox/opennox/v1/common/flags"

func ConsoleMenuServerOptions(_, _ int, _ func(int) *uint16) bool {
	if !noxflags.HasGame(noxflags.GameRoundEnded) && noxflags.HasGame(noxflags.GameOnline) {
		Nox_xxx_guiServerOptsLoad_457500()
	}
	return true
}
