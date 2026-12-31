package opennox

import (
	"context"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/opennox/libs/console"

	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	noxCmdList.Register(&console.Command{
		Token:  "spells",
		HelpID: "listspellshelp",
		Flags:  console.ClientServer | console.WorldScoped,
		Func:   consoleListSpells_441210,
	})
}

// consoleListSpells_441210 walks the valid spell IDs in order. GAME.EXE 00441210
// selects the availability label and reads the ordinary mana cost for each row.
func consoleListSpells_441210(ctx context.Context, c *console.Console, args []string) bool {
	s := consoleCommandServer(ctx)
	if s == nil {
		return true
	}
	if len(args) == 1 && strings.EqualFold(args[0], "ids") {
		consoleListSpellIDs(c, s)
		return true
	}
	const source = "ParseCmd.c"
	allowed := utf16.Encode([]rune(s.OriginalLocalizedText_40F1D0("allowed", source)))
	disallowed := utf16.Encode([]rune(s.OriginalLocalizedText_40F1D0("disallowed", source)))
	var text [512]uint16
	for id := s.Spells.FirstValid(); id != 0; id = s.Spells.NextValid(id) {
		sp := s.Spells.DefByInd(id)
		state := disallowed
		if sp.IsEnabled() {
			state = allowed
		}
		mana := s.Spells.ManaCost(id, 1)
		format := s.OriginalLocalizedText_40F1D0("SpellFmt", source)
		legacy.FormatWideSpellListRow_441210(text[:], format, sp.Title, mana, state)
		c.Print(console.ColorRed, legacy.GoWStringSlice(text[:slices.Index(text[:], 0)]))
	}
	return true
}

func consoleListSpellIDs(c *console.Console, s *Server) {
	for _, sp := range s.Spells.Defs() {
		state := "X"
		if !sp.IsValid() {
			state = "INVALID"
		} else if sp.Enabled {
			state = "ok"
		}
		c.Printf(console.ColorRed, "%3d\t%-40.40s\t%-40.40q\tcost: %-3d\t%-8s", sp.ID, sp.ID.String(), sp.Title, sp.Def.ManaCost, state)
	}
}
