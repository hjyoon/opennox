package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestOptionsAuditListFirst(t *testing.T) {
	items := []gui.ScrollListBoxItem{{ContentBottom: 18}, {ContentBottom: 36}, {ContentBottom: 54}}
	data := gui.ScrollListBoxData{Items: &items[0], ItemCount: uint16(len(items))}
	win := gui.Window{WidgetData: unsafe.Pointer(&data)}
	for _, tc := range []struct {
		offset uint16
		want   int
	}{{0, 0}, {17, 0}, {18, 1}, {19, 1}, {35, 1}, {36, 2}, {53, 2}, {54, 0}} {
		data.ScrollOffset = tc.offset
		if got := optionsAuditListFirst(&win); got != tc.want {
			t.Errorf("offset=%d: first=%d, want %d", tc.offset, got, tc.want)
		}
	}
	for _, win := range []*gui.Window{nil, {}, {WidgetData: unsafe.Pointer(&gui.ScrollListBoxData{})}} {
		if got := optionsAuditListFirst(win); got != 0 {
			t.Errorf("empty list first=%d, want 0", got)
		}
	}
}

func TestOptionsAuditListTextBounds(t *testing.T) {
	items := []gui.ScrollListBoxItem{{Text: [256]uint16{'F', '1', '0'}}}
	data := gui.ScrollListBoxData{Items: &items[0], ItemCount: 1}
	win := gui.Window{WidgetData: unsafe.Pointer(&data)}
	for _, tc := range []struct {
		index int
		want  string
	}{{-1, ""}, {0, "F10"}, {1, ""}, {2, ""}} {
		if got := optionsAuditListText(&win, tc.index); got != tc.want {
			t.Errorf("index=%d: text=%q, want %q", tc.index, got, tc.want)
		}
	}
	if got := optionsAuditListText(nil, 0); got != "" {
		t.Errorf("nil list text=%q, want empty", got)
	}
}

func TestOptionsAuditInputColumnFirst(t *testing.T) {
	items := []gui.ScrollListBoxItem{{ContentBottom: 18}, {ContentBottom: 36}, {ContentBottom: 54}}
	data := gui.ScrollListBoxData{Items: &items[0], ItemCount: uint16(len(items)), ContentHeight: 54}
	for _, tc := range []struct {
		viewport uint16
		ownerRow int
		want     int
	}{{17, 2, 2}, {19, 0, 0}, {19, 1, 1}, {19, 2, 1}, {65, 2, 0}} {
		data.ViewportHeight = tc.viewport
		if got := optionsAuditInputColumnFirst(&data, tc.ownerRow); got != tc.want {
			t.Errorf("viewport=%d owner row=%d: first=%d, want %d", tc.viewport, tc.ownerRow, got, tc.want)
		}
	}
}

func TestAuditClientOptionsRejectsInvalidMode(t *testing.T) {
	for _, mode := range []int{-1, 2, 99} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("mode=%d did not panic", mode)
				}
			}()
			new(e2eScenario).AuditClientOptions(mode, "invalid test mode")
		}()
	}
}

func TestOptionsAuditInputExitControl(t *testing.T) {
	for _, tc := range []struct {
		mode int
		id   uint
		name string
	}{{0, 152, "Back"}, {1, 932, "Back"}} {
		id, name := optionsAuditInputExitControl(tc.mode)
		if id != tc.id || name != tc.name {
			t.Errorf("mode=%d: exit=(%d, %q), want (%d, %q)", tc.mode, id, name, tc.id, tc.name)
		}
	}
	for _, mode := range []int{-1, 2, 99} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("mode=%d did not panic", mode)
				}
			}()
			optionsAuditInputExitControl(mode)
		}()
	}
}

func TestOptionsAuditLegacyVideoPersistenceScope(t *testing.T) {
	for id, want := range map[uint]string{
		2012: "SoftShadowEdge", 2014: "TranslucentConsole", 2015: "RenderGlow",
		2016: "FadeObjects", 2020: "DrawFrontWalls", 2021: "TranslucentFrontWalls",
		2022: "HighResFrontWalls", 2031: "HighResFloors", 2032: "LockHighResFloors",
		2033: "TexturedFloors", 2040: "RenderGUI", 2041: "RenderBubbles",
	} {
		if got := optionsAuditLegacyVideoKey(id); got != want {
			t.Errorf("video %d: legacy key=%q, want %q", id, got, want)
		}
	}
	for _, id := range []uint{0, 2010, 2017, 2050, 2051, 2052, 2099} {
		if got := optionsAuditLegacyVideoKey(id); got != "" {
			t.Errorf("video %d: invented legacy persistence key %q", id, got)
		}
	}
}
