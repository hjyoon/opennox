package gui

import "testing"

func TestHideWindowMarksOriginalViewportMarginsDirty46AC00(t *testing.T) {
	for _, test := range []struct {
		name                  string
		inset                 int
		flags                 StatusFlags
		priorDirty, wantDirty int
	}{
		{"visible with margins", 5, StatusEnabled, 0, 1},
		{"visible with no margins", 0, StatusEnabled, 0, 0},
		{"already hidden with margins", 5, StatusEnabled | StatusHidden, 3, 3},
		{"visible with pending margin repaint", 5, StatusEnabled, 3, 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			g := New(nil)
			t.Cleanup(g.DestroyAll)
			win := g.NewWindowRaw(nil, test.flags, 0, 0, 16, 16, nil)
			g.ViewportInset_973F40 = test.inset
			g.ViewportMarginsDirty_973F78 = test.priorDirty

			win.Hide()

			if got := win.GetFlags(); got != test.flags|StatusHidden {
				t.Errorf("flags = %#x, want %#x", uint32(got), uint32(test.flags|StatusHidden))
			}
			if got := g.ViewportInset_973F40; got != test.inset {
				t.Errorf("viewport inset = %d, want %d", got, test.inset)
			}
			if got := g.ViewportMarginsDirty_973F78; got != test.wantDirty {
				t.Errorf("viewport margins dirty = %d, want %d", got, test.wantDirty)
			}
		})
	}
}
