package legacy

import (
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestOriginalMapValueTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_VALUE_XFER", "testdata/map_value_xfer_original.json", 60)
}

func runOriginalMapValueXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase) (int32, []uint32) {
	t.Helper()
	noxflags.SetGame(tc.Flags)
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
	case "default":
		result = Nox_xxx_XFerDefaultNative4F49A0(cf, obj)
	case "spell-page-pedestal":
		data := &server.AwardSpellCollideData{Spell: tc.Initial[0]}
		obj.CollideData = unsafe.Pointer(data)
		result = Nox_xxx_XFerSpellPagePedestalNative4F4A20(cf, obj)
		fields = []uint32{data.Spell}
	case "gold":
		data := &server.GoldInitData{Amount: tc.Initial[0]}
		obj.InitData = unsafe.Pointer(data)
		deps := goldXferRuntimeDeps4F6EC0()
		deps.transferInventory = transferInventory
		result = goldXferNative4F6EC0(cf, obj, deps)
		fields = []uint32{data.Amount}
	case "obelisk":
		data := &server.ObeliskUpdateData{Mana: int32(tc.Initial[0])}
		obj.UpdateData = unsafe.Pointer(data)
		target := new(client.Drawable)
		first := new(client.Drawable)
		switch tc.Source {
		case "first":
			first = target
		case "last":
			first.NextMinimapDrawable = target
		}
		var notices []uint32
		deps := obeliskXferRuntimeDeps4F6F60()
		deps.transferInventory = transferInventory
		deps.syncManaLevel = func(owner *server.Object, level float32) {
			if owner != obj {
				t.Fatal("updated mana level for a different object")
			}
			notices = append(notices, math.Float32bits(level))
		}
		deps.staticDrawable = func(extent uint32) *client.Drawable {
			if extent != obj.Extent {
				t.Fatalf("minimap lookup extent = %x, want %x", extent, obj.Extent)
			}
			return target
		}
		deps.firstMinimap = func() *client.Drawable { return first }
		result = obeliskXferNative4F6F60(cf, obj, deps)
		fields = append([]uint32{uint32(data.Mana)}, notices...)
	case "toxic-cloud":
		data := &server.ToxicCloudUpdateData{Duration: int32(tc.Initial[0])}
		obj.UpdateData = unsafe.Pointer(data)
		deps := toxicCloudXferRuntimeDeps4F70A0()
		deps.transferInventory = transferInventory
		result = toxicCloudXferNative4F70A0(cf, obj, deps)
		fields = []uint32{uint32(data.Duration)}
	}
	if !slices.Equal(inventory, tc.InventoryCall) {
		t.Errorf("inventory calls [version count] = %v, want %v", inventory, tc.InventoryCall)
	}
	return result, fields
}
