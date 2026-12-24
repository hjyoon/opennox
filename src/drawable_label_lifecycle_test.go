package opennox

import (
	"image/color"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestDrawableRecycleKeepsLabelWithItsNetworkCode(t *testing.T) {
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	front := client.NewClient(nil, nil, srv)
	t.Cleanup(front.Close)
	t.Cleanup(func() { alloc.FreePtr(front.Viewport().C()) })
	front.Objs.Init(1)
	t.Cleanup(front.Objs.Free)
	c := &Client{Client: front}

	const labeledCode, otherCode = 111, 222
	const name = "Labeled sword"
	tint := color.RGBA{R: 128, G: 64, B: 32, A: 255}
	label := front.Objs.Ext.SetByNetCode(labeledCode)
	label.DisplayName = name
	label.DisplayNameColor = tint

	allocate := func(code uint32) *client.Drawable {
		drawable := front.Objs.New()
		if drawable == nil {
			t.Fatal("drawable pool exhausted")
		}
		front.Objs.Count++
		drawable.NetCode32 = code
		front.Objs.Ext.Attach(drawable)
		return drawable
	}

	first := allocate(labeledCode)
	if extension := first.GetExt(); extension == nil || extension.Data != label {
		t.Fatal("the first drawable did not receive its network label")
	}
	c.FreeDrawable_45A4B0(first)

	second := allocate(otherCode)
	if second != first {
		t.Fatal("the fixture must reuse the same drawable record")
	}
	if extension := second.GetExt(); extension != nil {
		t.Errorf("the reused record has a stale label attachment: %+v", extension.Data)
	}
	c.FreeDrawable_45A4B0(second)

	returned := allocate(labeledCode)
	if extension := returned.GetExt(); extension == nil || extension.Data == nil || extension.Data.DisplayName != name || extension.Data.DisplayNameColor != tint {
		t.Fatal("the returning network code lost its name or color")
	}
	c.FreeDrawable_45A4B0(returned)
}
