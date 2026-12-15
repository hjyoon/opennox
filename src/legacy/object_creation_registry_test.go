package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectInitRegistrationSizesByName(t *testing.T) {
	// GAME.EXE records 005C9AE8 and 005C9AF8 both select 004F0040.
	// ShopkeeperInit uses the size of the Go shopkeeper record at runtime.
	for _, tc := range []struct {
		name    string
		address unsafe.Pointer
		size    uintptr
	}{
		{"MonsterInit", objectCreationIDs.initMonster, 0},
		{"ShopkeeperInit", objectCreationIDs.initMonster, unsafe.Sizeof(server.ShopkeeperInitData{})},
		{"SkullInit", objectCreationIDs.initSkull, unsafe.Sizeof(server.DirectionInitData{})},
		{"DirectionInit", objectCreationIDs.initDirection, unsafe.Sizeof(server.DirectionInitData{})},
		{"GoldInit", objectCreationIDs.initGold, unsafe.Sizeof(server.GoldInitData{})},
	} {
		address, size, ok := server.ObjectInitHandler(tc.name)
		if !ok || address != tc.address || size != tc.size {
			t.Errorf("%s = %p/%d/%t, want %p/%d/true", tc.name, address, size, ok, tc.address, tc.size)
		}
	}
}

func TestNamedObjectInitRowsPreserveInstanceOwnership(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	if !world.Objs.Init(2) {
		t.Fatal("allocate object pool")
	}
	t.Cleanup(world.Objs.FreeObjects)
	for _, name := range []string{"ShopkeeperInit", "MonsterInit"} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name, OnInit: &things.ProcFunc{Name: name}}); err != nil {
			t.Fatal(err)
		}
	}
	shopType, monsterType := world.Types.ByID("ShopkeeperInit"), world.Types.ByID("MonsterInit")
	if shopType.Init != monsterType.Init || shopType.Init != objectCreationIDs.initMonster ||
		shopType.InitDataSize != 1724 || shopType.InitData == nil ||
		monsterType.InitDataSize != 0 || monsterType.InitData != nil {
		t.Fatal("archive INIT row lost its own data layout")
	}
	template := (*server.ShopkeeperInitData)(shopType.InitData)
	template.SellMultiplier = 0.625
	shop, monster := world.Objs.NewObject(shopType), world.Objs.NewObject(monsterType)
	if shop == nil || monster == nil || shop.Init != monster.Init || monster.InitData != nil || shop.InitData == nil {
		t.Fatal("instance did not inherit its named INIT row")
	}
	record := shop.InitDataShopkeeper()
	if record == template || record.SellMultiplier != template.SellMultiplier {
		t.Fatal("shop does not own a copy of its fixed-width record")
	}
	owned := shop.InitData
	world.Objs.FreeObject(shop)
	if _, live := alloc.AllocationSize(owned); live {
		t.Fatal("the instance INIT record survived release")
	}
	if _, live := alloc.AllocationSize(shopType.InitData); !live {
		t.Fatal("releasing the instance freed the type's INIT record")
	}
}
