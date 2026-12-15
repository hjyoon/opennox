package legacy

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestStatsHeader426150MatchesOriginalPE32(t *testing.T) {
	settings := unsafe.Slice((*byte)(serverSettingsAddress_416640()), 109)
	game := unsafe.Slice((*byte)(gameSettingsRecordPointer_416590(0)), 124)
	header := memmap.Slice(0x5D4594, 0x666B48-0x5D4594)[:640]
	sku := memmap.PtrUint32(0x587000, wolProductSKUOffset_595AA8)
	previousSettings, previousGame, previousHeader := bytes.Clone(settings), bytes.Clone(game), bytes.Clone(header)
	previousSKU, previousFlags := *sku, noxflags.GetGame()
	t.Cleanup(func() {
		copy(settings, previousSettings)
		copy(game, previousGame)
		copy(header, previousHeader)
		*sku = previousSKU
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
	})

	var first, second, third server.Team
	first.SetPrivateTeamID(1)
	third.SetPrivateTeamID(3)
	restoreTeams := pushTeamEntriesRuntime417CF0(&teamEntriesRuntime417CF0{
		FirstTeam: func() *server.Team { return &first },
		NextTeam: func(current *server.Team) *server.Team {
			switch current {
			case &first:
				return &second
			case &second:
				return &third
			default:
				return nil
			}
		},
	})
	t.Cleanup(restoreTeams)

	// Each digest covers 128 full headers from GAME.EXE 00426150, using all
	// combinations of the five match modes and two ladder bits. The source
	// settings, header padding and rule records are prefilled before each call.
	const untouched = "46c1b2873fd6a75341a8af41c2b8265e6bada2d9773a86d411b4b1b16837170c"
	for _, tc := range []struct {
		flags  noxflags.GameFlag
		digest string
	}{
		{0, untouched},
		{noxflags.GameModeQuest, untouched},
		{noxflags.GameOnline, "47d802adf2d520cd718a73074835776e51d4681ef3d5f833609abe937ba6fde6"},
		{noxflags.GameOnline | noxflags.GameModeQuest, untouched},
	} {
		noxflags.ResetGame()
		noxflags.SetGame(tc.flags)
		digest := sha256.New()
		for selector := range 32 {
			var mode uint16
			for bit, mask := range [...]uint16{0x100, 0x20, 0x40, 0x10, 0x400} {
				if selector&(1<<bit) != 0 {
					mode |= mask
				}
			}
			for ladder := range 4 {
				variant := 4*selector + ladder
				for i := range settings {
					settings[i] = byte(13*i + 37*variant + 7)
				}
				for i := range game {
					game[i] = byte(17*i + 19*variant + 1)
				}
				copy(game[:24], "ABCDEFGHIJKLMNOPQRSTUVWX")
				if variant&1 != 0 {
					game[3], game[14] = 0, 0
				}
				binary.LittleEndian.PutUint16(game[52:54], mode|uint16(ladder<<14)|8)
				for i := range header {
					header[i] = byte(7*i + 31*variant + 0x55)
				}
				*sku = 0xA0120000 + uint32(variant)
				fillSessionStatsHeader_426150()
				_, _ = digest.Write(header)
			}
		}
		if got := fmt.Sprintf("%x", digest.Sum(nil)); got != tc.digest {
			t.Errorf("game flags %#x header digest = %s, want PE32 %s", uint32(tc.flags), got, tc.digest)
		}
	}
}
