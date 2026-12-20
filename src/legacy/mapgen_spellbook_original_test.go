package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenSpellbookAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005220E0 chooses the spell after allocation and calls
	// 00527DB0. The fixture runs the transfer check and byte store.
	type event struct {
		Kind, Name string
		Values     []int32
	}
	data, err := os.ReadFile("testdata/mapgen_spellbook_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Expression             string
		Spells                       []uint32
		Draw                         int32
		LookupID                     uint32
		Allocated, Transfers, Result bool
		Replacement                  *[]uint32
		NameAfterAllocate            *string
		UseData                      [4]byte
		Calls                        []event
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 20 {
		t.Fatalf("original comparison has %d spellbooks, want 20", len(cases))
	}
	totalCalls := 0
	for _, sample := range cases {
		totalCalls += len(sample.Calls)
		t.Run(sample.Name, func(t *testing.T) {
			var theme [mapgenThemeWordCount]legacyUint32
			installSpells := func(spells []uint32) {
				theme[0x448/4] = legacyUint32(len(spells))
				for i, id := range spells {
					theme[0x224/4+i] = legacyUint32(id)
				}
			}
			installSpells(sample.Spells)
			expression := sample.Expression
			use := [4]byte{0xB7, 0x31, 0x63, 0x94}
			book := &server.Object{}
			book.UseData.Ptr = unsafe.Pointer(&use[0])
			var calls []event
			got := mapGenMakeSpellbook5220E0((*mapgenDecorPopulationTheme)(unsafe.Pointer(&theme)), func() string { return expression }, mapGenSpellbookRuntime5220E0{
				allocate: func() *server.Object {
					calls = append(calls, event{Kind: "allocate", Name: "SpellBook"})
					if sample.Replacement != nil {
						installSpells(*sample.Replacement)
					}
					if sample.NameAfterAllocate != nil {
						expression = *sample.NameAfterAllocate
					}
					if sample.Allocated {
						return book
					}
					return nil
				},
				release: func(object *server.Object) {
					if object != book {
						t.Fatal("spellbook release used a different object")
					}
					calls = append(calls, event{Kind: "release"})
				},
				random: func(low, high int32) int32 {
					calls = append(calls, event{Kind: "roll", Values: []int32{low, high, sample.Draw}})
					return sample.Draw
				},
				spellID: func() int {
					calls = append(calls, event{Kind: "lookup", Name: expression})
					return int(sample.LookupID)
				},
				finish: func(object *server.Object, id byte) {
					if object != book {
						t.Fatal("spellbook finish used a different object")
					}
					calls = append(calls, event{Kind: "finish", Values: []int32{int32(id)}})
					written := mapGenFinishSpellbook527DB0(object, id, func(*server.Object) bool {
						calls = append(calls, event{Kind: "type-name"}, event{Kind: "type-definition", Name: "SpellBook"})
						return sample.Transfers
					})
					if written != sample.Transfers {
						t.Errorf("spellbook transfer store = %t, want %t", written, sample.Transfers)
					}
				},
			})
			var want *server.Object
			if sample.Result {
				want = book
			}
			if got != want || use != sample.UseData {
				t.Errorf("spellbook = %p with use data %x, want %p with %x", got, use, want, sample.UseData)
			}
			if !slices.EqualFunc(calls, sample.Calls, func(got, want event) bool {
				return got.Kind == want.Kind && got.Name == want.Name && slices.Equal(got.Values, want.Values)
			}) {
				t.Errorf("service calls %+v, want %+v", calls, sample.Calls)
			}
		})
	}
	if totalCalls != 78 {
		t.Fatalf("original comparison has %d calls, want 78", totalCalls)
	}
}
