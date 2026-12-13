//go:build cgo

package legacy

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestShopConstructorsNativeCABI50E87050E8F050E970(t *testing.T) {
	for route := range 2 {
		t.Run(fmt.Sprintf("route%d", route), func(t *testing.T) {
			world := server.NewHigh(nil, nil, strman.New())
			defer world.Close()
			if !world.Objs.InitHigh(32) {
				t.Fatal("fixture object pool")
			}
			defer world.Objs.FreeObjects()
			defer world.FreeObjectTypes()
			defer world.TradeFree50E300()
			world.FreeObjectTypes()
			price := 27
			for _, name := range []string{"Gold", "CShopStock", "Diamond"} {
				if err := world.Types.ReadObjectType(&things.Thing{Name: name, Price: &price}); err != nil {
					t.Fatal(err)
				}
			}
			player, info := game4ConsumerPlayer(t, 0)
			info.PlayerInd = 31
			regularType := uint16(world.Types.ByID("CShopStock").Ind())
			diamondType := uint16(world.Types.ByID("Diamond").Ind())
			init := game4ConsumerValue(t, server.ShopkeeperInitData{Count: 1, BuyMultiplier: 1, SellMultiplier: 1})
			init.Items[0] = server.ShopkeeperItemDefinition{TypeInd: uint32(regularType), Count: 3}
			merchant := game4ConsumerValue(t, server.Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(init)})
			other := game4ConsumerValue(t, server.Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(init)})

			quest, loads := false, 0
			load := func(session *server.TradeSession) {
				loads++
				if quest {
					count, complete := world.LoadQuestShopItemsNative50E970(session, server.QuestShopItemLoadRuntime50E970{
						AnkhCutoffStage: 3, QuestStage: 3, DelayedDelete: func(*server.Object) {},
					})
					if count != 5 || complete {
						t.Fatalf("partial Quest fixture stock count = %d, complete = %t", count, complete)
					}
					return
				}
				count, complete := world.LoadRegularShopItemsNative50E970(session, server.ShopItemLoadRuntime50E970{})
				if count != 3 || !complete {
					t.Fatalf("regular fixture stock count = %d, complete = %t", count, complete)
				}
			}
			game4ConsumerServices(t, game4TradeServices{world: world, load: load, open: func(unit, keeper *server.Object) *server.TradeSession {
				if unit != player || keeper != merchant && keeper != other {
					t.Fatalf("open received unexpected participants %p and %p", unit, keeper)
				}
				session, reused := world.OpenShopSessionNative50E8F0(unit, keeper, quest, info.Index())
				if !reused {
					load(session)
				}
				return session
			}})

			first := cfixture.ShopConstructorAllocateFixture(route)
			second := cfixture.ShopConstructorAllocateFixture(route)
			checkShopConstructorSession(t, world, first)
			checkShopConstructorSession(t, world, second)
			if second == first || second.Next != first || first.Prev != second || second.Prev != nil ||
				first.FirstTrader != nil || first.SecondTrader != nil || first.ShopMode != 0 ||
				second.FirstGoldOffer == first.FirstGoldOffer || second.SecondGoldOffer == first.SecondGoldOffer {
				t.Fatal("empty session allocation order or Gold ownership")
			}
			first.FirstTrader, first.SecondTrader, first.ShopMode = merchant, player, 1
			cfixture.ShopConstructorLoadFixture(route, first)
			checkShopConstructorStock(t, first, regularType, 3)

			regular := cfixture.ShopConstructorOpenFixture(route, player, merchant)
			checkShopConstructorSession(t, world, regular)
			if regular.FirstTrader != player || regular.SecondTrader != merchant || regular.ShopMode != 1 || loads != 2 {
				t.Fatal("fresh shop participants or initial stock loading")
			}
			checkShopConstructorStock(t, regular, regularType, 3)
			stock := regular.ShopItems
			if !world.CacheQuestShopSessionNative50F4C0(info.Index(), regular) {
				t.Fatal("Quest fixture cache")
			}
			quest = true
			reused := cfixture.ShopConstructorOpenFixture(route, player, other)
			if reused != regular || reused.FirstTrader != player || reused.SecondTrader != other || reused.ShopMode != 1 ||
				reused.ShopItems != stock || loads != 2 || world.ClearQuestShopSessionNative510E20(info.Index()) {
				t.Fatal("cached session or stock changed during reopening")
			}
			second.FirstTrader, second.SecondTrader, second.ShopMode = player, merchant, 1
			cfixture.ShopConstructorLoadFixture(route, second)
			checkShopConstructorStock(t, second, diamondType, 5)
		})
	}
}

func checkShopConstructorSession(t *testing.T, world *server.Server, session *server.TradeSession) {
	t.Helper()
	if !world.IsTradeSessionNative(session) || session.FirstGoldOffer == nil || session.SecondGoldOffer == nil || session.FirstGoldOffer == session.SecondGoldOffer {
		t.Fatal("session and its two private Gold objects")
	}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, ptr := range []unsafe.Pointer{unsafe.Pointer(session), unsafe.Pointer(session.FirstGoldOffer), unsafe.Pointer(session.SecondGoldOffer)} {
			if uintptr(ptr) <= 0xffffffff {
				t.Fatalf("fixture did not exercise the full address of %p", ptr)
			}
		}
	}
}

func checkShopConstructorStock(t *testing.T, session *server.TradeSession, typeIndex uint16, count int) {
	t.Helper()
	node := session.ShopItems
	var previous *server.TradeItem
	for i := 0; i < count; i++ {
		if node == nil || node.Item.TypeInd != typeIndex || node.Cost != 27 || node.Prev != previous {
			t.Fatalf("invalid stock node %d of %d", i, count)
		}
		previous, node = node, node.Next
	}
	if node != nil {
		t.Fatalf("stock contains more than %d nodes", count)
	}
}
