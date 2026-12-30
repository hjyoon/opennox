package legacy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
)

func TestCountCampaignSaveFilesIgnoresBlockedSlotPaths4DC550(t *testing.T) {
	previous := datapath.Data()
	t.Cleanup(func() { datapath.SetData(previous) })
	for _, slot := range []string{common.SaveAuto, "SAVE0000"} {
		t.Run(slot, func(t *testing.T) {
			datapath.SetData(t.TempDir())
			if err := os.Mkdir(datapath.Save(), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(datapath.Save(), slot), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := CountCampaignSaveFiles_4DC550(); got != 0 {
				t.Fatalf("count with %s blocked by a file = %d, want 0", slot, got)
			}
		})
	}
}
