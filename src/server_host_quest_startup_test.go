package opennox

import (
	"fmt"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

// Exercise the actual native mode words and C setters, not a fake startup
// service. The real-process probe separately verifies the Quest transition.
func TestDedicatedHostQuestSelectionAndFreshHostResets(t *testing.T) {
	for _, quest := range []bool{false, true} {
		for _, stale := range []uint32{0, 1, 0xffffffff} {
			t.Run(fmt.Sprintf("quest_%t/stale_%08x", quest, stale), func(t *testing.T) {
				consoleCommandTestFlags(t)
				oldJoin, oldResume := legacy.LobbyHostSelectionActive_69B55C(), soloQuestSelection_750450
				offsets := []uintptr{1049688, 1556104, 1556152, 1556160, 1556164}
				oldWords := make([]uint32, len(offsets))
				for i, off := range offsets {
					oldWords[i] = memmap.Uint32(0x5D4594, off)
				}
				t.Cleanup(func() {
					legacy.SetLobbyHostSelectionActive_69B55C(oldJoin)
					soloQuestSelection_750450 = oldResume
					for i, off := range offsets {
						*memmap.PtrUint32(0x5D4594, off) = oldWords[i]
					}
				})
				for _, off := range offsets {
					*memmap.PtrUint32(0x5D4594, off) = stale
				}
				legacy.SetLobbyHostSelectionActive_69B55C(0)
				soloQuestSelection_750450 = true
				base := noxflags.GameHost | noxflags.GameClient | noxflags.GameOnline |
					noxflags.GameModeCTF | noxflags.GameModeCoop | noxflags.GameNotQuest | noxflags.GameWOLDirectLaunch
				if stale == 0 {
					base &^= noxflags.GameNotQuest
				}
				noxflags.SetGame(base)
				noxflags.SetEngine(noxflags.EngineNoRendering | noxflags.EngineAdmin | noxflags.EngineGodMode)
				engine := noxflags.GetEngine()
				s := new(Server)
				s.setQuestStartDelay_4D6FB0(13)
				s.setQuestMapName("pending-map")
				s.initDedicatedHostQuest(quest)
				want := base &^ noxflags.GameModeCoop
				if quest {
					want &^= noxflags.GameNotQuest
				} else {
					want |= noxflags.GameNotQuest
				}
				if noxflags.GetGame() != want || noxflags.GetEngine() != engine {
					t.Fatalf("host mode changed unrelated flags: game=%v want=%v engine=%v", noxflags.GetGame(), want, noxflags.GetEngine())
				}
				if legacy.LobbyHostSelectionActive_69B55C() != 1 || s.questModeSelected_4D6F50() != quest || memmap.Uint32(0x5D4594, 1556160) != uint32(bool2int(quest)) {
					t.Fatal("dedicated entry did not establish the selected host Quest mode")
				}
				if soloQuestSelection_750450 || memmap.Uint32(0x5D4594, 1049688) != 0 || memmap.Uint32(0x5D4594, 1556104) != 0 || memmap.Uint32(0x5D4594, 1556164) != 0 {
					t.Fatal("fresh-host reset differs from startServer")
				}
				if memmap.Uint32(0x5D4594, 1556152) != stale || s.questStartDelay_4D6FC0() != 13 || s.getQuestMapName() != "pending-map" {
					t.Fatal("mode selection overwrote the separate transition request or saved closed state")
				}
			})
		}
	}
}
