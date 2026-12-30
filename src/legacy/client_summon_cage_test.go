package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type summonCageDrawClient struct {
	Client
	client *client.Client
	render *summonCageDrawRenderer
	mouse  image.Point
}

func (c *summonCageDrawClient) Cli() *client.Client      { return c.client }
func (c *summonCageDrawClient) R2() Render2              { return c.render }
func (c *summonCageDrawClient) GetMousePos() image.Point { return c.mouse }

type summonCageDrawRenderer struct {
	Render2
	data   noxrender.RenderData
	fonts  noxrender.RenderFonts
	bag    noxrender.RenderSprites
	onRect func(image.Rectangle, uint32)
}

func (r *summonCageDrawRenderer) Data() *noxrender.RenderData      { return &r.data }
func (r *summonCageDrawRenderer) GetBag() *noxrender.RenderSprites { return &r.bag }
func (r *summonCageDrawRenderer) GetFonts() *noxrender.RenderFonts { return &r.fonts }
func (*summonCageDrawRenderer) FontHeight(font.Face) int           { return 12 }
func (r *summonCageDrawRenderer) DrawRectFilledOpaquePacked(x, y, w, h int, fill uint32) {
	r.onRect(image.Rect(x, y, x+w, y+h), fill)
}

func TestSummonCage4C1FE0ReadsFillAndMouseAfterDrawing(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 30, 40, 87, 115, nil)
	grid := g.NewWindowRaw(root, gui.StatusEnabled, 5, 38, 76, 76, nil)
	button := g.NewWindowRaw(nil, gui.StatusEnabled, 57, 52, 34, 34, nil)
	records := memmap.PtrT[[summonRecordCount]summonRecord](0x5D4594, summonRecordsOffset_716DF0)
	health := clientAllyHealthRecords_6F98A8()
	cell := summonGridCell(0, 0)
	phase := memmap.PtrUint8(0x5D4594, summonCagePhaseOffset_716E84)
	hover := memmap.PtrUint32(0x5D4594, summonGridHoverMarkerOffset_716E90)
	imageSlot := memmap.PtrPtr(0x5D4594, summonCageBottomImageOffset_716DB8)
	fillColor := memmap.PtrUint32(0x85B3FC, summonHealthFillColorOffset_85B7A8)
	oldOwner, oldX, oldY, oldPhase := summonWindowOwner, summonCageX_716DB0, summonCageY_716DB4, *phase
	oldRecords, oldHealth, oldCell := *records, *health, *cell
	oldHover, oldImage, oldFill, oldClient := *hover, *imageSlot, *fillColor, GetClient
	t.Cleanup(func() {
		summonWindowOwner, summonCageX_716DB0, summonCageY_716DB4, *phase = oldOwner, oldX, oldY, oldPhase
		*records, *health, *cell = oldRecords, oldHealth, oldCell
		*hover, *imageSlot, *fillColor, GetClient = oldHover, oldImage, oldFill, oldClient
	})
	summonWindowOwner.root, summonWindowOwner.grid, summonWindowOwner.button, summonWindowOwner.popup = root, grid, button, nil
	summonCageX_716DB0, summonCageY_716DB4, *phase = 30, 40, summonCageShown
	*hover, *imageSlot = 0, nil
	*records = [summonRecordCount]summonRecord{{netCode: 21, activeMarker: 1, footprint: summonFootprintSmall, pendingCellHighlight: 1}}
	*cell = &records[0]
	*health = [clientAllyHealthCount]clientAllyHealthRecord{{netCode: 21, currentHP: 25, maximumHP: 100, registrationState: allyHealthSlotRegistered}}
	const initialFill, updatedFill = 0x00140014, 0x001F0320
	*fillColor = initialFill

	render := &summonCageDrawRenderer{}
	front := &summonCageDrawClient{client: &client.Client{GUI: g}, render: render}
	drawable := &client.Drawable{NetCode32: 21}
	front.client.Objs.DrawableHead_6D3DC0 = drawable
	GetClient = func() Client { return front }
	var calls int
	render.onRect = func(bounds image.Rectangle, fill uint32) {
		calls++
		switch calls {
		case 2:
			if bounds != image.Rect(69, 80, 71, 114) {
				t.Fatalf("summon health background = %v", bounds)
			}
			*fillColor = updatedFill
			front.mouse = image.Pt(41, 84)
		case 3:
			if bounds != image.Rect(69, 106, 71, 114) || fill != updatedFill {
				t.Fatalf("summon health fill = %v, %v", bounds, fill)
			}
		}
	}
	if result := drawSummonCage_4C1FE0(grid, nil); result != 1 || calls != 3 {
		t.Fatalf("summon cage result %d, rectangle calls %d", result, calls)
	}
	if *hover != 1 || !drawable.ObjFlags.Has(object.FlagSelected) {
		t.Fatalf("summon hover used the previous mouse position: marker=%d flags=%v", *hover, drawable.ObjFlags)
	}
}

func TestSummonFallbackCircleKeepsPackedColor_4C220E(t *testing.T) {
	const outline uint32 = 0x80017c00
	const fill uint32 = 0x135703e0
	outlineWord := memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C)
	fillWord := memmap.PtrUint32(0x85B3FC, summonMutedColorOffset_85B7B8)
	health := clientAllyHealthRecords_6F98A8()
	oldOutline, oldFill, oldHealth, oldClient := *outlineWord, *fillWord, *health, GetClient
	t.Cleanup(func() {
		*outlineWord, *fillWord, *health, GetClient = oldOutline, oldFill, oldHealth, oldClient
	})
	*outlineWord, *fillWord = outline, fill
	*health = [clientAllyHealthCount]clientAllyHealthRecord{}

	frame := noximage.NewImage16(image.Rect(0, 0, 64, 64))
	r := noxrender.NewRender(nil, nil)
	t.Cleanup(r.Part.Free)
	r.SetData(&noxrender.RenderData{})
	r.SetPixBuffer(frame)
	GetClient = func() Client {
		return clientMeterWindowTestClient{front: &client.Client{}, render: meterRasterTestRenderer{NoxRender: r}}
	}
	drawSummonCell(&summonRecord{netCode: 21, footprint: summonFootprintSmall}, 0, 0)

	if got := r.Data().Color2Packed(); got != outline {
		t.Errorf("secondary color after fallback = %08x, want %08x", got, outline)
	}
	const center = summonGridCellPixels / 2
	if got := frame.RGBA5551At(center+9, center).Color16(); got != 0x7c00 {
		t.Errorf("summon outline pixel = %04x, want 7c00", got)
	}
}
