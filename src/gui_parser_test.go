package opennox

import (
	"strings"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestGUIParserWidgetOptionsReuseParserStorage(t *testing.T) {
	parser := newGUIParser(nil, strman.New(), strings.NewReader(""))
	for _, tc := range []struct {
		kind string
		data string
	}{
		{"HORZSLIDER", "0 100"},
		{"SCROLLLISTBOX", "40 12 1 0 1 0 0"},
		{"ENTRYFIELD", "32 120 1 2"},
		{"STATICTEXT", "1 0 Menu:Options"},
		{"RADIOBUTTON", "1"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			var text gui.TextSources
			data, ok := parser.parseWidgetDataField_4A10A0(tc.kind, tc.data, &text)
			require.True(t, ok)
			require.False(t, alloc.TryFreePtr(data.CWidgetData()), "parsing allocated a foreign widget record")
			reused, ok := parser.parseWidgetDataField_4A10A0(tc.kind, tc.data, &text)
			require.True(t, ok)
			require.Same(t, data, reused)
		})
	}
}
