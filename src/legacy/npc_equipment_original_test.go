package legacy

import (
	_ "embed"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

//go:embed testdata/npc_equipment_original_52ba70_v1.json.gz
var npcEquipmentOriginal52BA70 []byte

type npcEquipmentOriginalCase52BA70 struct {
	Input struct {
		Name   string
		Owner  int
		Chain  []int
		Fields [7][3]uint32
	}
	Before, After [7][3]uint32
	Writes        []struct {
		Slot          int
		Before, After uint32
	}
	Return uint32 `json:"return_u32"`
}

func npcEquipmentOriginalCases52BA70(t *testing.T) []npcEquipmentOriginalCase52BA70 {
	t.Helper()
	var cases []npcEquipmentOriginalCase52BA70
	npcVoiceOriginalDecode(t, npcEquipmentOriginal52BA70, "470e5ce4f5c69b195289b72b8640a5006c8bcff7bed60335e4e4a2ca3c775182", "14eb472f955e3efbe2d88085d575c5c5b1c0bb6240603f23d5c91d417ed3b149", 1233, &cases)
	return cases
}

func TestNPCNormalizeEquippedOriginal52BA70(t *testing.T) {
	for _, row := range npcEquipmentOriginalCases52BA70(t) {
		t.Run(row.Input.Name, func(t *testing.T) {
			var items [7]server.Object
			for i, fields := range row.Before {
				item := &items[i]
				item.ObjClass = object.Class(fields[0])
				item.ObjSubClass = object.SubClass(fields[1])
				item.ObjFlags = object.Flags(fields[2])
			}
			var owner *server.Object
			if row.Input.Owner >= 0 {
				owner = &items[row.Input.Owner]
			}
			if len(row.Input.Chain) > 0 {
				items[6].InvFirstItem = &items[row.Input.Chain[0]]
				for i, index := range row.Input.Chain[1:] {
					items[row.Input.Chain[i]].InvNextItem = &items[index]
				}
			}
			want := items
			for i, fields := range row.After {
				want[i].ObjClass = object.Class(fields[0])
				want[i].ObjSubClass = object.SubClass(fields[1])
				want[i].ObjFlags = object.Flags(fields[2])
			}
			npcNormalizeEquipped52BA70(owner)
			for i := range items {
				if items[i] != want[i] {
					t.Errorf("item %d flags = %#x, want %#x, or unrelated fields changed", i, items[i].ObjFlags, want[i].ObjFlags)
				}
			}
		})
	}
}
