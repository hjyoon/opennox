package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// The fixture executes the original name tables, versioned fields, and suffix.
// It supplies the inventory loader's result when the suffix calls it.
func TestOriginalMapRewardMarkerTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_REWARD_MARKER_XFER", "testdata/map_reward_marker_xfer_original.json", 37)
}

func runOriginalMapRewardMarkerXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase, transferInventory func(uint16, *server.Object, int32) int32) (int32, []uint32) {
	t.Helper()
	initial := tc.Initial
	data := &server.RewardMarkerInitData{
		CategoryMask: initial[0], ReservedMapWordC0: initial[2], ReservedMapWordC4: initial[3],
		ReservedMapWordC8: initial[4], ReservedMapWordCC: initial[5], ReservedMapWordD0: initial[6],
		ChanceMode: initial[7], PlacementFlags: initial[8],
	}
	var rewardFlags [4]byte
	binary.LittleEndian.PutUint32(rewardFlags[:], initial[1])
	data.RewardFlags = rewardFlags[0]
	copy(data.ReservedRewardFlags[:], rewardFlags[1:])

	// Entries following the nine fixed fields are category, ID, and value.
	for entries := initial[9:]; len(entries) != 0; entries = entries[3:] {
		list, id := rewardMarkerXferList4F74D0(entries[0]), int(entries[1])
		*rewardMarkerXferListValue4F74D0(data, list, id) = uint8(entries[2])
	}
	obj.InitData = unsafe.Pointer(data)
	deps := rewardMarkerXferRuntimeDeps4F74D0(cf)
	deps.transferInventory = transferInventory
	result := rewardMarkerXferNative4F74D0(cf, obj, deps)

	rewardFlags[0] = data.RewardFlags
	copy(rewardFlags[1:], data.ReservedRewardFlags[:])
	fields := []uint32{
		data.CategoryMask, binary.LittleEndian.Uint32(rewardFlags[:]),
		data.ReservedMapWordC0, data.ReservedMapWordC4, data.ReservedMapWordC8,
		data.ReservedMapWordCC, data.ReservedMapWordD0, data.ChanceMode, data.PlacementFlags,
	}
	for _, list := range [...]rewardMarkerXferList4F74D0{
		rewardMarkerXferSpells4F74D0, rewardMarkerXferAbilities4F74D0, rewardMarkerXferGuides4F74D0,
	} {
		for id := range rewardMarkerXferListSize4F74D0(list) {
			if value := *rewardMarkerXferListValue4F74D0(data, list, id); value != 0 {
				fields = append(fields, uint32(list), uint32(id), uint32(value))
			}
		}
	}
	return result, fields
}
