package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
)

func TestQuestShopStartupCutoffOriginal50E970(t *testing.T) {
	s := NewHigh(nil, nil, strman.New())
	if !s.Objs.InitHigh(4) {
		t.Fatal("object pool initialization failed")
	}
	defer s.Objs.FreeObjects()
	s.FreeObjectTypes()
	defer s.FreeObjectTypes()
	defer s.Close()
	price := 40
	if err := s.Types.ReadObjectType(&things.Thing{Name: "AnkhTradable", Price: &price}); err != nil {
		t.Fatal(err)
	}
	init := nativeTradeTestValue(t, ShopkeeperInitData{BuyMultiplier: 1})
	merchant := nativeTradeTestValue(t, Object{ObjClass: object.ClassMonster, InitData: unsafe.Pointer(init)})
	player := nativeTradeTestValue(t, Object{ObjClass: object.ClassPlayer})
	for _, tc := range []struct {
		name   string
		stage  int32
		cutoff balance.Float
		want   int
	}{
		{"stage below cutoff", 1, 2.99999999, 1},
		{"stage at stored cutoff", 2, 2.99999999, 0},
		{"stage at truncated cutoff", 3, 3.5, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.Balance.file = &balance.File{Global: balance.Config{"shopankhcutoffstage": tc.cutoff}}
			session := s.NewShopSessionNative50E8F0(player, merchant)
			loaded, _ := s.LoadQuestShopItemsNative50E970(session, QuestShopItemLoadRuntime50E970{
				QuestStage:      tc.stage,
				AnkhCutoffStage: s.Balance.Float32("ShopAnkhCutoffStage"),
				DelayedDelete:   func(*Object) {},
			})
			if loaded != tc.want || (session.ShopItems != nil) != (tc.want != 0) {
				t.Fatalf("stage %d with cutoff %v loaded %d items, want %d", tc.stage, tc.cutoff, loaded, tc.want)
			}
		})
	}
}
