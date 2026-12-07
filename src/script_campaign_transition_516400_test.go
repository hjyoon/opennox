package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestClassicEndGameRetainsCampaignWord_516E10(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	noxflags.ResetGame()
	oldClient := noxClient
	noxClient = &Client{r: &NoxRender{NoxRender: new(noxrender.NoxRender)}}
	originalIndex, originalProgress := endingCampaignIndex_5D304C, campaignProgressFlags_83AB90
	originalQuit, originalGUI := shutdownRequested_69DF38, renderGUIEnabled_59ABBC
	originalSuppression, originalDeadline := legacy.WorldDrawSuppressed_85B7C4(), legacy.TimedPauseDeadline_611CF4()
	t.Cleanup(func() {
		noxClient = oldClient
		endingCampaignIndex_5D304C, campaignProgressFlags_83AB90 = originalIndex, originalProgress
		shutdownRequested_69DF38, renderGUIEnabled_59ABBC = originalQuit, originalGUI
		legacy.SetWorldDrawSuppressed_85B7C4(originalSuppression)
		legacy.SetTimedPauseDeadline_611CF4(originalDeadline)
	})
	for _, offset := range []uintptr{
		legacy.InGameHUDHiddenOffset_6E0174, hudRestoreSpellbookOffset_6E0160, hudRestoreMinimapOffset_6E0164,
		hudRestoreServerOptionsOffset_6E0168, hudRestoreInventoryOffset_6E016C,
	} {
		word := memmap.PtrUint32(0x5D4594, offset)
		old := *word
		*word = 0
		t.Cleanup(func() { *word = old })
	}

	const campaign uint32 = 0x84000022
	campaignProgressFlags_83AB90 = 0x80
	runClassicMapTargetBuiltin(t, world, "Campaign", "", asm.BuiltinEndGame, 0, campaign)
	if index, flags := uint32(endingCampaignIndex_5D304C), campaignProgressFlags_83AB90; index != campaign || flags != 0x84 {
		t.Fatalf("EndGame(%#x) stored index %#x and flags %#x, want index %#x and flags 0x84", campaign, index, flags, campaign)
	}
}
