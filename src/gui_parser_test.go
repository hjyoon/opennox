package opennox

import (
	"fmt"
	"strings"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestGUIParserParentStack4A18C0(t *testing.T) {
	previous := noxClient
	noxClient = &Client{r: &NoxRender{NoxRender: new(noxrender.NoxRender)}}
	t.Cleanup(func() { noxClient = previous })
	// GAME.EXE stops pushing after nine parents. Check the actual widget
	// tree on either side of the limit and the stack left by the parser.
	for _, depth := range []int{1, 9, 10, 12} {
		t.Run(fmt.Sprintf("parents-%d", depth), func(t *testing.T) {
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			var src strings.Builder
			for i := 1; i <= depth; i++ {
				fmt.Fprintf(&src, "WINDOW\n%d 0 0 100 100 USER;\nSTATUS = ENABLED;\nCHILD\n", i)
			}
			src.WriteString("WINDOW\n100 1 1 10 10 USER;\nSTATUS = ENABLED;\nEND\n")
			src.WriteString(strings.Repeat("END\nEND\n", depth))
			p := newGUIParser(g, strman.New(), strings.NewReader(src.String()))
			root := p.ParseRoot(nil)
			require.NotNil(t, root)
			win := root.ChildByID(100)
			require.NotNil(t, win)
			for i := depth; i > 0; i-- {
				win = win.Parent()
				require.NotNil(t, win)
				require.Equal(t, i, int(win.ID()))
			}
			require.Same(t, root, win)
			require.Nil(t, p.peekParentWindow_4A14F0())
			require.Nil(t, p.popParentWindow_4A18A0())
		})
	}
}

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
