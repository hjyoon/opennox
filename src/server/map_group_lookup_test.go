package server

import "testing"

func TestMapGroupLookupUsesScriptNameComponentsAndKind(t *testing.T) {
	var groups ServerMapGroups
	register := func(index uint32, kind MapGroupKind, name string) *MapGroup {
		group := &MapGroup{GroupIndex: index, kind: byte(kind)}
		group.SetID(name)
		groups.RegisterMapGroup_57C3B0(group)
		return group
	}
	register(1, MapGroupWalls, "Vault:Gate")
	objectGroup := register(2, MapGroupObjects, "Vault:Gate")
	waypointGroup := register(3, MapGroupWaypoints, "Lever")
	deepName := register(4, MapGroupWalls, "Room:hall:Trap")
	newestWallGroup := register(5, MapGroupWalls, "Vault:Gate")
	parent := register(6, MapGroupGroups, "Vault:Network")
	parent.Items = &MapGroupItem{IndexOrWallXWord: waypointGroup.Index(), NextItem: &MapGroupItem{IndexOrWallXWord: newestWallGroup.Index()}}

	for _, tc := range []struct {
		name string
		kind MapGroupKind
		want *MapGroup
	}{
		{"vault:Gate", MapGroupWalls, newestWallGroup},
		{"Vault:Gate", MapGroupObjects, objectGroup},
		{"Vault:gate", MapGroupWalls, nil},
		{"castle:Lever", MapGroupWaypoints, waypointGroup},
		{"Lever\x00extra", MapGroupWaypoints, waypointGroup},
		{"hall:Trap", MapGroupWalls, nil},
		{"room:hall:Trap", MapGroupWalls, deepName},
		{"Network", MapGroupWaypoints, parent},
		{"Network", MapGroupWalls, nil},
	} {
		if got := groups.GroupByID(tc.name, tc.kind); got != tc.want {
			t.Errorf("lookup %q, kind %d = %p, want %p", tc.name, tc.kind, got, tc.want)
		}
	}
}

func TestNextMapGroupIndexUsesOriginalWrapAndListOrder(t *testing.T) {
	var groups ServerMapGroups
	groups.RegisterMapGroup_57C3B0(&MapGroup{GroupIndex: ^uint32(0)})
	groups.RegisterMapGroup_57C3B0(&MapGroup{GroupIndex: 3})
	if next := groups.NextMapGroupIndex(); next != 0 {
		t.Fatalf("next index = %d, want wrap to zero after the last group", next)
	}
}

func TestMapGroupFreeClearsReleasedPools(t *testing.T) {
	var groups ServerMapGroups
	groups.Init()
	groups.Free()
	if groups.AllocGroup.Class != nil || groups.AllocItem.Class != nil {
		t.Fatal("map group state retained a released allocator")
	}
}
