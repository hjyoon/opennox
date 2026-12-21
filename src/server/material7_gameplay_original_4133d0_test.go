package server

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/sound"
)

func TestMaterial7GameplayOriginal4133D0(t *testing.T) {
	var original struct {
		OriginalSHA256 string
		Special        uint32
		Cases          []struct {
			Name        string
			Warm        int
			Source      bool
			Definitions []struct {
				Slot     int
				Name     string
				Index    uint32
				Category int
			}
			Items []struct {
				Slot, Primary int
				Class         object.Class
				Subclass      object.SubClass
				Material      uint16
				Equipped      bool
			}
			Result struct {
				Direct        []int
				DirectCache   int
				Sound         sound.ID
				SoundCache    int
				Electric      uint32
				ElectricCache int
			}
		}
	}
	raw, err := os.ReadFile("testdata/material7_gameplay_original_4133d0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &original); err != nil {
		t.Fatal(err)
	}
	if original.OriginalSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Cases) != 20 || original.Special != 0x3e19999a {
		t.Fatal("incomplete original Material7 gameplay observations")
	}
	for _, sample := range original.Cases {
		t.Run(sample.Name, func(t *testing.T) {
			s := New(nil, nil, strman.New())
			t.Cleanup(s.Close)
			definitions := make(map[int]*ModifierEff, len(sample.Definitions))
			last := [3]*ModifierEff{}
			for _, def := range sample.Definitions {
				name := append([]byte(def.Name), 0)
				effect := &ModifierEff{name: &name[0], index: def.Index}
				definitions[def.Slot] = effect
				if def.Category < 0 {
					continue
				}
				if prev := last[def.Category]; prev != nil {
					prev.next = effect
				} else {
					s.Modif.effectsByCategory_611C54[def.Category] = effect
				}
				last[def.Category] = effect
			}
			player := &Object{serverHandle: s.handle}
			items := make([]Object, len(sample.Items))
			link := &player.InvFirstItem
			for i, data := range sample.Items {
				attrs := &ModifierInitData{}
				attrs.Modifiers[0] = definitions[data.Primary]
				attrs.Modifiers[MaterialModifierSlot] = definitions[data.Slot]
				item := &items[i]
				*item = Object{serverHandle: s.handle, ObjClass: data.Class, ObjSubClass: data.Subclass,
					Material: data.Material, InitData: unsafe.Pointer(attrs)}
				if data.Equipped {
					item.ObjFlags |= object.FlagEquipped
				}
				*link = item
				link = &item.InvNextItem
			}
			cache := s.Modif.Material7CacheCell4133D0()
			checkCache := func(entry string, slot int) {
				t.Helper()
				if *cache != definitions[slot] {
					t.Fatalf("%s cache = %p, want descriptor at fixture slot %d (%p)", entry, *cache, slot, definitions[slot])
				}
			}

			*cache = definitions[sample.Warm]
			if len(sample.Result.Direct) != len(items) {
				t.Fatal("incomplete direct Material7 results")
			}
			for i := range items {
				if got, want := s.Modif.ItemHasMaterial7Modifier_4133D0(&items[i]), sample.Result.Direct[i] != 0; got != want {
					t.Fatalf("Material7 item %d = %t, original %t", i, got, want)
				}
			}
			checkCache("Material7", sample.Result.DirectCache)

			*cache = definitions[sample.Warm]
			var source *Object
			if sample.Source {
				source = &Object{Material: uint16(object.MaterialStone)}
			}
			if got := PlayPlayerDamageSound_5328B0(player, source); got != 1 {
				t.Fatalf("player hit sound returned %d, original 1", got)
			}
			if got := takeMaterialSound532930(t, &s.Audio, player); got != sample.Result.Sound {
				t.Fatalf("player hit sound = %d, original %d", got, sample.Result.Sound)
			}
			checkCache("player hit sound", sample.Result.SoundCache)

			*cache = definitions[sample.Warm]
			scale := PlayerDamageElectricArmorScale4E2220(player,
				func() float32 { return math.Float32frombits(original.Special) },
				s.Modif.ItemHasMaterial7Modifier_4133D0, func(*Object) float32 {
					t.Fatal("original fixture should use the fixed coefficient")
					return 0
				})
			if got := math.Float32bits(scale); got != sample.Result.Electric {
				t.Fatalf("electric armor scale = %#08x, original %#08x", got, sample.Result.Electric)
			}
			checkCache("electric armor", sample.Result.ElectricCache)
		})
	}
}
