package opennox

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectDisplayNameMatchesGAMEEXE_4E39F0(t *testing.T) {
	data, err := os.ReadFile("testdata/object_display_name_original_4e39f0.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalogs         map[string]map[string][]string
		Cases            []struct {
			Label, TypeID, Catalog, Name     string
			ObjectID                         *string
			ShopMerchantFirst                bool
			Seed, NextRNG                    int
			ShopTitle, PeerTitle, StoryTitle string
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != 36 {
		t.Fatal("unexpected GAME.EXE object display-name reference")
	}

	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	assets := t.TempDir()
	for name, labels := range original.Catalogs {
		entries := make([]strman.Entry, 0, len(labels))
		for key, values := range labels {
			entry := strman.Entry{ID: strman.ID(key)}
			for _, value := range values {
				entry.Vals = append(entry.Vals, strman.Variant{Str: value})
			}
			entries = append(entries, entry)
		}
		catalog, err := json.Marshal(struct {
			Entries []strman.Entry `json:"entries"`
		}{entries})
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(assets, name+".json")
		if err := os.WriteFile(path, catalog, 0600); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = strman.New()
		if err := catalogs[name].ReadJSON(path); err != nil {
			t.Fatal(err)
		}
	}

	world := scriptNSRoamFlagServer515C80(t)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	if got := world.LocalizedObjectDisplayName_4E39F0(nil); got != "" {
		t.Fatalf("absent NPC name = %q, want empty", got)
	}
	t.Run("missing type uses the empty NPC key", func(t *testing.T) {
		world.Strings().ReplaceWith(catalogs["single"])
		unknown := &server.Object{TypeInd: 0xffff}
		if got, want := world.LocalizedObjectDisplayName_4E39F0(unknown), original.Catalogs["single"]["NPC:"][0]; got != want {
			t.Fatalf("missing NPC type name = %q, want %q", got, want)
		}
	})
	for _, tc := range original.Cases {
		t.Run(tc.Label, func(t *testing.T) {
			catalog := catalogs[tc.Catalog]
			if catalog == nil {
				t.Fatalf("unknown catalog %q", tc.Catalog)
			}
			world.Strings().ReplaceWith(catalog)
			if world.Types.ByID(tc.TypeID) == nil {
				if err := world.Types.ReadObjectType(&things.Thing{Name: tc.TypeID}); err != nil {
					t.Fatal(err)
				}
			}
			npc, _ := scriptNSRoamFlagFixture515C80(t)
			npc.TypeInd = uint16(world.Types.IndByID(tc.TypeID))
			shopData := new(server.ShopkeeperInitData)
			copy(shopData.ShopText[:], "Shop:Stock")
			npc.InitData = unsafe.Pointer(shopData)
			if tc.ObjectID != nil {
				id, free := alloc.CStringHigh(*tc.ObjectID)
				t.Cleanup(free)
				npc.IDPtr = unsafe.Pointer(id)
			}
			const recipient = 37
			playerUpdate := &server.PlayerUpdateData{Player: &server.Player{PlayerInd: recipient}}
			player := &server.Object{ObjClass: object.ClassPlayer, ObjFlags: object.FlagNoUpdate, UpdateData: unsafe.Pointer(playerUpdate)}
			shop := server.TradeSession{FirstTrader: player, SecondTrader: npc}
			if tc.ShopMerchantFirst {
				shop.FirstTrader, shop.SecondTrader = npc, player
			}
			peer := server.TradeSession{FirstTrader: player, SecondTrader: npc}
			checkRandom := func(t *testing.T) {
				t.Helper()
				if logic, other := world.Rand.Logic.Index(), world.Rand.Other.Index(); logic != tc.NextRNG || other != 211 {
					t.Errorf("logic/other RNG indices = %d/%d, GAME.EXE = %d/211", logic, other, tc.NextRNG)
				}
			}
			t.Run("name", func(t *testing.T) {
				world.Rand.Logic.Reset(tc.Seed)
				world.Rand.Other.Reset(211)
				if got := world.LocalizedObjectDisplayName_4E39F0(npc); got != tc.Name {
					t.Errorf("object display name = %q, GAME.EXE = %q", got, tc.Name)
				}
				checkRandom(t)
			})

			for _, route := range []struct {
				name, title string
				code        [2]byte
				size, start int
				mode        int
				send        func()
			}{
				{"shop", tc.ShopTitle, [2]byte{byte(netmsg.MSG_TRADE), 0x0d}, 86, 4, server.ImportantPacketSequenced, func() { world.SendShopStartNative50F0F0(&shop) }},
				{"peer", tc.PeerTitle, [2]byte{byte(netmsg.MSG_TRADE), 0x0c}, 52, 2, server.ImportantPacketSequenced, func() { world.SendTradeStartNative50F1A0(player, &peer) }},
				{"story", tc.StoryTitle, [2]byte{byte(netmsg.MSG_DIALOG), 3}, 135, 34, server.ImportantPacketUnsequenced, func() { world.sendScriptStoryDialog_548DE0(player, npc, 53, "Story:Key") }},
			} {
				t.Run(route.name, func(t *testing.T) {
					world.Rand.Logic.Reset(tc.Seed)
					world.Rand.Other.Reset(211)
					calls := 0
					oldSend := world.NetSendPacketXxx
					t.Cleanup(func() { world.NetSendPacketXxx = oldSend })
					world.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, mode int) int {
						calls++
						if index != recipient || related != nil || remove != 1 || mode != route.mode || len(packet) != route.size || [2]byte(packet) != route.code {
							t.Fatalf("unexpected dialog packet %x for recipient %d and queue mode %d", packet, index, mode)
						}
						end := route.start + len(route.title)/2
						if got := hex.EncodeToString(packet[route.start:end]); got != route.title {
							t.Errorf("name field = %s, GAME.EXE = %s", got, route.title)
						}
						if route.name == "shop" {
							for i, b := range packet[end:54] {
								if b != 0 {
									t.Fatalf("shop name padding at byte %d = %#x", end+i, b)
								}
							}
						}
						if route.name == "story" && playerUpdate.DialogWith != npc {
							t.Error("story packet queued before setting the active NPC")
						}
						return 701
					}
					route.send()
					if calls != 1 {
						t.Errorf("sent %d packets, GAME.EXE sent one", calls)
					}
					checkRandom(t)
				})
			}
		})
	}
}
