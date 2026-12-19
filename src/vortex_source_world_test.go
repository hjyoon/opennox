//go:build !server

package opennox

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestVortexSourceWorldUsesReloadedThingIndex(t *testing.T) {
	s := server.New(nil, nil, strman.New())
	defer s.Close()
	cl := client.NewClient(nil, nil, s)
	defer cl.Close()
	defer alloc.Free(cl.Viewport())
	cl.Objs.Init(4)
	defer cl.Objs.Free()
	c := &Client{Client: cl, srv: &Server{Server: s}, r: NewNoxRender(cl.Render())}
	savedTOC := mapObjectTypeCodes_6896C0
	defer func() { mapObjectTypeCodes_6896C0 = savedTOC }()
	defer c.Nox_things_free_44C580()
	c.Nox_things_free_44C580()

	r := cl.Render()
	defer r.Part.Free()
	r.Part.RenderGlow = true
	data, freeData := noxrender.NewRenderData()
	defer freeData()
	r.SetData(data)
	pix := noximage.NewImage16(image.Rect(0, 0, 160, 160))
	r.SetPixBuffer(pix)
	data.SetClip(true)
	data.SetImageClipBounds(pix.Rect)
	data.SetPrimitiveClipBounds(pix.Rect)
	vp := cl.Viewport()
	vp.Screen, vp.World, vp.Size = pix.Rect, image.Rect(100, 200, 260, 360), pix.Size()

	fixture := filepath.Join(t.TempDir(), "thing")
	readThing := func(name string) *client.ObjectType {
		t.Helper()
		record := append([]byte{byte(len(name))}, name...)
		record = append(record, 0) // End of the attribute list.
		if err := os.WriteFile(fixture, record, 0600); err != nil {
			t.Fatal(err)
		}
		file, err := binfile.LoadMemFile(fixture, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Free()
		if err := cl.Things.ReadType(file, make([]byte, 512)); err != nil {
			t.Fatal(err)
		}
		return cl.Things.TypeByID(name)
	}

	center := image.Pt(164, 264)
	for pass := range 2 {
		if pass == 1 {
			c.Nox_things_free_44C580()
			readThing("OtherEffect")
		}
		orbType := readThing("WhiteVortexOrb")
		orbType.DrawFunc = legacy.Get_nox_thing_vortex_draw()
		sourceType := readThing("VortexSource")
		sourceType.DrawFunc = nil
		sourceType.ClientUpdate = legacy.Get_nox_xxx_updDrawVortexSource_4CC950()

		source := c.LoadAndLinkDrawable_45A360(sourceType.Index(), center)
		if source == nil {
			t.Fatal("could not load VortexSource")
		}
		s.Rand.Other.Reset(14)
		if result := c.callDrawableUpdate49BD70(vp, source); result != 1 {
			t.Fatalf("pass %d: VortexSource update returned %d", pass, result)
		}
		orb := cl.Objs.DrawableHead_6D3DC0
		if orb == nil || orb == source || orb.NextDrawable != source ||
			orb.ThingTypeIndex() != uint32(pass+1) || cl.Objs.OffscreenCleanupHead_712944 != orb {
			t.Fatalf("pass %d: VortexSource did not link its orb using the current thing table", pass)
		}
		clear(pix.Pix)
		if result, handled := c.callBubbleVortexDraw4B7540(orb, vp); !handled || result != 1 {
			t.Fatalf("pass %d: orb draw returned %d, handled=%t", pass, result, handled)
		}
		lit := 0
		for _, pixel := range pix.Pix {
			lit += bool2int(pixel != 0)
		}
		if lit == 0 {
			t.Fatalf("pass %d: the live orb did not draw any pixels", pass)
		}
		t.Logf("pass %d: linked orb type %d, drew %d pixels", pass, orb.ThingTypeIndex(), lit)
		c.DeleteDrawable_45A4E0(orb)
		c.DeleteDrawable_45A4E0(source)
	}
}
