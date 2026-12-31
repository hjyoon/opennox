package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func setMapgenDecorKeywords(t *testing.T, offset uintptr, names ...string) {
	t.Helper()
	for i, name := range append(names, "") {
		slot := memmap.PtrPtr(0x587000, offset+4*uintptr(i))
		old := *slot
		t.Cleanup(func() { *slot = old })
		if name == "" {
			*slot = nil
		} else {
			*slot = unsafe.Pointer(alloc.InternCString(name))
		}
	}
}

func trackMapgenThemeAllocations(t *testing.T) map[unsafe.Pointer]struct{} {
	t.Helper()
	savedAllocate, savedRelease := game4SupportAllocationService, game4SupportReleaseService
	live := make(map[unsafe.Pointer]struct{})
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		p := alloc.CallocC(count, size)
		if p != nil {
			live[p] = struct{}{}
		}
		return p
	}
	game4SupportReleaseService = func(p unsafe.Pointer) {
		if _, ok := live[p]; !ok {
			t.Errorf("released unknown theme allocation %p", p)
			return
		}
		delete(live, p)
		alloc.FreeWithCRT(p)
	}
	t.Cleanup(func() {
		game4SupportAllocationService, game4SupportReleaseService = savedAllocate, savedRelease
		for p := range live {
			forgetMapgenPointer(p)
			alloc.FreeWithCRT(p)
		}
	})
	return live
}

func TestMapgenThemeReleasesSharedDecor520D50(t *testing.T) {
	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	setMapgenDecorKeywords(t, mapgenDecorEntryNames, "OBJECT", "AREAMAP", "CLEAR_COLLIDES")
	live := trackMapgenThemeAllocations(t)
	var theme mapgenThemeRecord
	reader := mapgenThemeReader{file: openMapgenThemeTestTokens(t, []string{
		"DECOR", "TEMPLATE", "Base", "WALL_FLOOR", "StoneWall", "StoneFloor",
		"DECOR_SET", "1", "1", "CLEAR_COLLIDES", "END", "END",
		"DECOR", "ROOM", "Chamber", "COPY", "Base", "END",
		"DECOR", "HALL", "Passage", "COPY", "Base", "END",
		"DECOR", "BACKDROP", "Background", "COPY", "Base", "END",
	})}
	if !reader.readSections(&theme) {
		t.Fatalf("could not parse decor on line %d", reader.line)
	}
	var shared legacyUint32
	for _, slot := range []int{mapgenDecorTemplateSlot, mapgenDecorRoomSlot, mapgenDecorHallSlot, mapgenDecorBackdropSlot} {
		list := theme.decorLists[slot]
		def := mapgenResolveDecorDefinition(list.head)
		if list.count != 1 || def == nil || def.wall_floors_token == 0 {
			t.Fatalf("missing decor for slot %d", slot)
		}
		set := mapgenResolveDecorSet(def.decor_sets_token)
		if set == nil || set.entries_token == 0 {
			t.Fatalf("missing entries in slot %d", slot)
		}
		if slot == mapgenDecorTemplateSlot {
			shared = set.entries_token
		} else if set.entries_token != shared || set.shares_entries == 0 {
			t.Fatalf("slot %d does not share the template's entries", slot)
		}
	}
	mapgenFreeTheme_520D50(&theme)
	for i, list := range theme.decorLists {
		if list.head != 0 || list.count != 0 {
			t.Errorf("slot %d retained head %d or count %d", i, list.head, list.count)
		}
	}
	if len(live) != 0 {
		t.Errorf("theme cleanup retained %d allocations", len(live))
	}
	mapgenFreeTheme_520D50(&theme)
}

func TestMapgenThemeItemListsAgainstGameEXE(t *testing.T) {
	// The original section dispatcher at 0051E349 called both item readers
	// with controlled token and allocation services.
	raw, err := os.ReadFile("testdata/mapgen_theme_item_lists_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name     string
		Tokens   []string
		Accepted bool
		Reads    int
		Lists    [2][]struct {
			Object, Lookup string
			Modifiers      [4][]string
		}
	}
	if err := json.Unmarshal(raw, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 6 {
		t.Fatalf("original item list cases = %d, want 6", len(samples))
	}

	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			file := openMapgenThemeTestTokens(t, sample.Tokens)
			reader := mapgenThemeReader{file: file}
			live := trackMapgenThemeAllocations(t)

			const itemListsOffset = 0x44c / 4
			var words [mapgenThemeWordCount]legacyInt32
			for i := range words[:itemListsOffset] {
				words[i] = legacyInt32(0x96000000 + uint32(i))
			}
			theme := (*mapgenThemeRecord)(unsafe.Pointer(&words[0]))
			if got := reader.readSections(theme); got != sample.Accepted {
				t.Errorf("accepted = %t, want %t", got, sample.Accepted)
			}
			if got, want := reader.line, uint32(min(sample.Reads, len(sample.Tokens))); got != want {
				t.Errorf("consumed %d token lines, want %d", got, want)
			}
			for i, got := range words[:itemListsOffset] {
				if want := 0x96000000 + uint32(i); uint32(got) != want {
					t.Errorf("unrelated word at +0x%x = %#x, want %#x", 4*i, uint32(got), want)
				}
			}
			if reader.itemSetTemplate != 0 {
				t.Error("item-set template remained after parsing")
				reader.clearItemSetTemplate()
			}
			owned := 0
			for listIndex, want := range sample.Lists {
				offset := itemListsOffset + 2*listIndex
				if got := int(words[offset+1]); got != len(want) {
					t.Errorf("list %d count = %d, want %d", listIndex, got, len(want))
				}
				token := legacyUint32(words[offset])
				for _, expected := range want {
					item := mapgenResolveItemSetEntry(token)
					if _, ok := live[unsafe.Pointer(item)]; !ok {
						t.Errorf("list %d has no live entry for %q", listIndex, expected.Lookup)
						break
					}
					owned++
					if object, lookup := mapgenDecorString(&item.object_name[0]), mapgenDecorString(&item.lookup_name[0]); object != expected.Object || lookup != expected.Lookup {
						t.Errorf("entry = %q/%q, want %q/%q", object, lookup, expected.Object, expected.Lookup)
					}
					for slot, names := range expected.Modifiers {
						if got := int(item.modifier_counts[slot]); got != len(names) {
							t.Errorf("%s slot %d count = %d, want %d", expected.Lookup, slot, got, len(names))
							continue
						}
						ptr := resolveMapgenPointer(uintptr(item.modifier_tokens[slot]))
						if len(names) == 0 {
							continue
						}
						if _, ok := live[ptr]; !ok {
							t.Errorf("%s slot %d has no live modifier list", expected.Lookup, slot)
							continue
						}
						owned++
						for i, actual := range unsafe.Slice((*mapgenItemModifierName)(ptr), len(names)) {
							if got := alloc.GoStringS(actual[:]); got != names[i] {
								t.Errorf("%s slot %d modifier %d = %q, want %q", expected.Lookup, slot, i, got, names[i])
							}
						}
					}
					token = item.next_token
				}
				if token != 0 {
					t.Errorf("list %d has an extra entry at token %#x", listIndex, uint32(token))
				}
			}
			if len(live) != owned {
				t.Errorf("%d live allocations, want %d published allocations", len(live), owned)
			}
			clear(words[:itemListsOffset])
			mapgenFreeTheme_520D50(theme)
			if len(live) != 0 {
				t.Errorf("theme cleanup left %d allocations", len(live))
			}
		})
	}
}
