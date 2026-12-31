package gui

import (
	"image"
	"testing"
)

func TestOverlappingRoots_46C610(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	for _, seed := range []uint32{0, 0x12345678} {
		before := g.Last()
		template := WindowData{StateFlags: seed, BgColorVal: seed, TextColorVal: seed}
		if !g.createOverlappingClientWindows_46C610(template) {
			t.Fatal("creation failed")
		}
		second := g.Last()
		first := second.Prev()
		if first == nil || first.Prev() != before || first.Next() != second || second.Next() != nil {
			t.Fatal("wrong list order")
		}
		for i, win := range []*Window{first, second} {
			pos := 100 + 50*i
			if win.Parent() != nil || win.GetFlags() != 12 || win.Offs() != image.Pt(pos, pos) || win.Size() != image.Pt(200, 200) {
				t.Fatalf("unexpected root %d geometry or status", i)
			}
			template.BgColorVal = uint32(4 << i)
			if *win.DrawData() != template {
				t.Fatalf("changed unrelated fields on root %d", i)
			}
		}
	}
}
