package legacy

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerOptionMapSelectionUsesSignedPE32Index(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	text := alloc.InternCString16("\tcastle\t2-8")
	var selection, requestedRow uintptr
	var reads int
	list := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		switch event.EventCode() {
		case gui.EventListGetSelection:
			return gui.RawEventResp(selection)
		case gui.EventListGetItemText:
			reads++
			requestedRow, _ = event.EventArgsC()
			return gui.RawEventResp(uintptr(unsafe.Pointer(text)))
		default:
			return nil
		}
	})
	previous := serverOptionChildren.mapList_6D3D74
	serverOptionChildren.mapList_6D3D74 = list
	t.Cleanup(func() { serverOptionChildren.mapList_6D3D74 = previous })
	for _, word := range []uint32{0xffffffff, 0x80000000} {
		selection = uintptr(word)
		if name := selectedServerOptionMapName_458454(); name != "" || reads != 0 {
			t.Fatalf("selection %#08x read %d rows and returned %q", word, reads, name)
		}
	}
	selection = 4
	if name := selectedServerOptionMapName_458454(); name != "castle" || requestedRow != 4 || reads != 1 {
		t.Fatalf("selection read %d rows, requested row %d, name %q", reads, requestedRow, name)
	}
}

func TestServerOptionMapRowKeepsLocalizedTextWithinBuffer(t *testing.T) {
	entry := Nox_map_list_item{MinRecommendedPlayers: 2, MaxRecommendedPlayers: 255}
	copy(entry.Name[:], "castle")
	var record struct {
		row   [serverOptionMapRowCapacity]uint16
		guard uint16
	}
	record.guard = 0x7bad
	prefix := "castle\t2-255"
	longLabel := "%S\t%d-%d" + strings.Repeat(" ", serverOptionMapRowCapacity)
	formatServerOptionMapRow_458357(&record.row, alloc.InternCString16(longLabel), &entry)
	if got := alloc.GoString16(&record.row[0]); len(got) != serverOptionMapRowCapacity-1 || !strings.HasPrefix(got, prefix) {
		t.Fatalf("localized row = %q", got)
	}
	if record.guard != 0x7bad {
		t.Fatalf("row changed the following code unit to %#x", record.guard)
	}
	formatServerOptionMapRow_458357(&record.row, alloc.InternCString16("%S\t%d-%d"), &entry)
	if got := alloc.GoString16(&record.row[0]); got != prefix {
		t.Fatalf("formatted row = %q, want %q", got, prefix)
	}
}
