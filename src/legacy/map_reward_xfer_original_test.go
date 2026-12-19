package legacy

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE executes the object record and its native name tables. The trace
// supplies the inventory transfer result so both outcomes can be checked.
func TestOriginalMapRewardTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_REWARD_XFER", "testdata/map_reward_xfer_original.json", 55)
}

func runOriginalMapRewardXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase) (int32, []uint32) {
	t.Helper()
	var lookups []string
	var inventory []uint32
	transferInventory := func(version uint16, owner *server.Object, count int32) int32 {
		if owner != obj {
			t.Fatal("transferred inventory for a different object")
		}
		inventory = append(inventory, uint32(version), uint32(count))
		return tc.InventoryResult
	}

	var result int32
	var fields []uint32
	switch tc.Kind {
	case "spell-reward":
		data := &server.SpellRewardUseData{Spell: uint8(tc.Initial[0])}
		obj.UseData.Ptr = data.UseDataPtr()
		deps := spellRewardXferRuntimeDeps4F5F30()
		lookup := deps.spellID
		deps.spellID = func(name string) uint8 {
			lookups = append(lookups, name)
			return lookup(name)
		}
		deps.transferInventory = transferInventory
		result = spellRewardXferNative4F5F30(cf, obj, deps)
		fields = []uint32{uint32(data.Spell)}
	case "ability-reward":
		data := &server.AbilityRewardUseData{Ability: uint8(tc.Initial[0])}
		obj.UseData.Ptr = data.UseDataPtr()
		deps := abilityRewardXferRuntimeDeps4F6240()
		lookup := deps.abilityID
		deps.abilityID = func(name string) int32 {
			lookups = append(lookups, name)
			return lookup(name)
		}
		deps.transferInventory = transferInventory
		result = abilityRewardXferNative4F6240(cf, obj, deps)
		fields = []uint32{uint32(data.Ability)}
	case "field-guide":
		data := &server.FieldGuideUseData{}
		decodeMapFixtureBytes(t, data.CreatureBuf[:], tc.InitialText)
		obj.UseData.Ptr = data.UseDataPtr()
		deps := fieldGuideXferRuntimeDeps4F6390()
		deps.transferInventory = transferInventory
		result = fieldGuideXferNative4F6390(cf, obj, deps)
		checkMapFixtureBytes(t, data.CreatureBuf[:], tc.Text)
	}
	if !slices.Equal(lookups, tc.Lookups) {
		t.Errorf("reward name lookups = %q, want %q", lookups, tc.Lookups)
	}
	if !slices.Equal(inventory, tc.RewardInventory) {
		t.Errorf("reward inventory calls [version count] = %v, want %v", inventory, tc.RewardInventory)
	}
	return result, fields
}
