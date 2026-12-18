package legacy

// The original server option tables contain nine language slots and a null
// terminator. Slots 2, 6 and 8 use the layout for taller fonts.
type serverOptionWindowFiles struct {
	regular string
	tall    string
}

func (files serverOptionWindowFiles) forLanguage(language int) string {
	switch language {
	case 0, 1, 3, 4, 5, 7:
		return files.regular
	case 2, 6, 8:
		return files.tall
	default:
		return ""
	}
}

// The server option and Chat help constructors use language 2 when the
// default font exceeds ten pixels. Otherwise they read 0058D5C0.
// See GAME.EXE 004541F2, 00457575, 0049C571, 004AD331 and 004BDFEC.
func serverOptionWindowLanguage() int {
	language := GetServer().S().Strings().Lang()
	render := GetClient().R2()
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		return 2
	}
	return language
}
