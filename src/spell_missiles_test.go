package opennox

import (
	"testing"

	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/server"
)

func TestMissileVolleyDirection54022E(t *testing.T) {
	options := (*things.MissilesSpellConf)(nil).Level(1)
	if options.Spread != 16 {
		t.Fatalf("default spread = %d, want 16", options.Spread)
	}
	// Run 00540229 through 00540284 for all 256 facings and five slots.
	for facing := range 256 {
		for slot, offset := range [...]int{0, -16, 16, -32, 32} {
			want := server.Dir16((facing + offset) & 255)
			if got := missileVolleyDirection_54022E(server.Dir16(facing), slot, options.Spread); got != want {
				t.Fatalf("facing %d, slot %d: got %d, want %d", facing, slot, got, want)
			}
		}
	}
}

func TestMissileVolleyCustomPairs54022E(t *testing.T) {
	conf := &things.MissilesSpellConf{MissilesSpell: things.MissilesSpell{Count: 7, Spread: 9}}
	options := conf.Level(1)
	want := [...]server.Dir16{4, 251, 13, 242, 22, 233, 31}
	if options.Count != len(want) {
		t.Fatalf("custom count = %d, want %d", options.Count, len(want))
	}
	for slot, direction := range want {
		if got := missileVolleyDirection_54022E(4, slot, options.Spread); got != direction {
			t.Fatalf("custom slot %d: got %d, want %d", slot, got, direction)
		}
	}
}
