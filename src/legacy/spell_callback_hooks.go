package legacy

import "github.com/opennox/opennox/v1/server"

var (
	// The engine supplies missile ownership and glyph detonation services.
	ReflectSpellMissile_52BE40 func(missile, owner *server.Object)
	GlyphDeath_54DF30          func(glyph *server.Object)
)
