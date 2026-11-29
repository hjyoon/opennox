package legacy

import "github.com/opennox/opennox/v1/server"

var (
	// The engine supplies missile ownership and glyph detonation services.
	Nox_xxx_changeOwner_52BE40 func(missile, owner *server.Object)
	Nox_xxx_dieGlyph_54DF30    func(glyph *server.Object)
)
