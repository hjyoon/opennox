package server

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/opennox/libs/common"
)

func TestCheckNameUsesExactUTF16Units_4DDA00(t *testing.T) {
	roster := serverPlayers{list: make([]Player, common.MaxPlayers)}
	other := roster.ResetInd(0)
	player := roster.ResetInd(1)
	other.NameFinal[0], player.NameFinal[0] = 0xd801, 0xd800
	binary.LittleEndian.PutUint16(player.Info().nameUTF16[:], player.NameFinal[0])

	roster.CheckName(player)
	if player.Info().NameSuff() != "" || player.NameFinal[0] != 0xd800 {
		t.Fatal("distinct UTF-16 units must remain distinct during name comparison")
	}

	other.NameFinal[0] = 0xd800
	roster.CheckName(player)
	want := []uint16{0xd800, ' ', '2', 0}
	if got := player.NameFinal[:len(want)]; !slices.Equal(got, want) {
		t.Fatalf("duplicate name units are %04x, want %04x", got, want)
	}
}
