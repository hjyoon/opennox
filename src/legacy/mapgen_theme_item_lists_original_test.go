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
	line := memmap.PtrUint32(0x5D4594, 0x833A74-0x5D4594)
	savedLine := *line
	scratch := unsafe.Slice(mapgenTokenScratch(), 256)
	savedScratch := append([]byte(nil), scratch...)
	savedTemplate := mapArchive.itemSetTemplate
	mapArchive.itemSetTemplate = 0
	t.Cleanup(func() {
		*line = savedLine
		copy(scratch, savedScratch)
		mapArchive.itemSetTemplate = savedTemplate
	})

	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			file := openMapgenThemeTestTokens(t, sample.Tokens)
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
					t.Errorf("released unknown item-set allocation %p", p)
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

			const itemListsOffset = 0x44c / 4
			var words [mapgenThemeWordCount]legacyInt32
			for i := range words[:itemListsOffset] {
				words[i] = legacyInt32(0x96000000 + uint32(i))
			}
			theme := (*mapgenThemeRecord)(unsafe.Pointer(&words[0]))
			*line = 0
			if got := mapgenReadThemeSections(theme, file); got != sample.Accepted {
				t.Errorf("accepted = %t, want %t", got, sample.Accepted)
			}
			if got, want := *line, uint32(min(sample.Reads, len(sample.Tokens))); got != want {
				t.Errorf("consumed %d token lines, want %d", got, want)
			}
			for i, got := range words[:itemListsOffset] {
				if want := 0x96000000 + uint32(i); uint32(got) != want {
					t.Errorf("unrelated word at +0x%x = %#x, want %#x", 4*i, uint32(got), want)
				}
			}
			if mapArchive.itemSetTemplate != 0 {
				t.Error("item-set template remained after parsing")
				mapgenClearItemSetTemplate()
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
			mapgenFreeTheme(theme)
			if len(live) != 0 {
				t.Errorf("theme cleanup left %d allocations", len(live))
			}
		})
	}
}
