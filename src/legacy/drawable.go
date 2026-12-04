package legacy

/*
#include "defs.h"
extern int nox_drawable_count;
int sub_4523D0(void* a1);
#include "audio_ambient_native_45a9b0.h"
*/
import "C"
import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"

	"github.com/opennox/opennox/v1/common/ntype"
)

func asDrawable(p *nox_drawable) *client.Drawable {
	return (*client.Drawable)(unsafe.Pointer(p))
}

func drawableItemData(p *nox_drawable) *client.DrawableUnionItem {
	return (*client.DrawableUnionItem)(unsafe.Pointer(&asDrawable(p).Union))
}

type nox_drawable = C.nox_drawable

//export nox_xxx_sprite_49AA00_drawable
func nox_xxx_sprite_49AA00_drawable(d *nox_drawable) {
	GetClient().Cli().Objs.UpdateDrawableSpatialCell_49AA00(asDrawable(d))
}

//export nox_xxx_forEachSprite_49AB00
func nox_xxx_forEachSprite_49AB00(a1 *C.int4, cfnc unsafe.Pointer, data unsafe.Pointer) {
	if cfnc == nil {
		return
	}
	rect := image.Rect(int(a1.field_0), int(a1.field_4), int(a1.field_8), int(a1.field_C))
	GetClient().Cli().Objs.ForEachDrawableInRect_49AB00(rect, func(dr *client.Drawable) {
		callDrawableVisitor(cfnc, (*nox_drawable)(dr.C()), data)
	})
}

//export nox_drawable_find_49ABF0
func nox_drawable_find_49ABF0(pt *C.nox_point, r_cgo int32) *nox_drawable {
	r := int(r_cgo)
	return (*nox_drawable)(GetClient().Nox_drawable_find(image.Point{X: int(pt.x), Y: int(pt.y)}, r).C())
}

//export nox_xxx_spriteLoadAdd_45A360_drawable
func nox_xxx_spriteLoadAdd_45A360_drawable(id_cgo, x_cgo, y_cgo int32) *nox_drawable {
	id := int(id_cgo)
	x := int(x_cgo)
	y := int(y_cgo)
	return (*nox_drawable)(GetClient().LoadAndLinkDrawable_45A360(id, image.Pt(x, y)).C())
}

//export nox_xxx_sprite_45A110_drawable
func nox_xxx_sprite_45A110_drawable(dr *nox_drawable) {
	GetClient().Cli().Objs.LinkEvictableDrawable_45A110(asDrawable(dr))
}

//export nox_xxx_netSpriteByCodeStatic_45A720
func nox_xxx_netSpriteByCodeStatic_45A720(id_cgo int32) *nox_drawable {
	id := int(id_cgo)
	return (*nox_drawable)(GetClient().Cli().Objs.ByNetCodeStatic(id).C())
}

//export nox_xxx_netSpriteByCodeDynamic_45A6F0
func nox_xxx_netSpriteByCodeDynamic_45A6F0(id_cgo int32) *nox_drawable {
	id := int(id_cgo)
	return (*nox_drawable)(GetClient().Cli().Objs.ByNetCodeDynamic(id).C())
}

//export nox_xxx_cliRemoveHealthbar_459E30
func nox_xxx_cliRemoveHealthbar_459E30(dr *nox_drawable, v uint8) {
	GetClient().Cli().Objs.RemoveMinimapReasons_459E30(asDrawable(dr), v)
}

//export sub_45A670
func sub_45A670(a1 uint32) {
	GetClient().DeleteStaleDrawables_45A670(a1)
}

//export nox_xxx_spriteTransparentDecay_49B950
func nox_xxx_spriteTransparentDecay_49B950(dr *nox_drawable, a2_cgo int32) {
	a2 := int(a2_cgo)
	GetClient().Cli().Objs.ScheduleDrawableExpiry_49B950(asDrawable(dr), a2)
}

//export sub_459DD0
func sub_459DD0(dr *nox_drawable, a2 uint8) {
	GetClient().Cli().Objs.AddMinimapReasons_459DD0(asDrawable(dr), a2)
}

//export nox_xxx_spriteToList_49BC80_drawable
func nox_xxx_spriteToList_49BC80_drawable(dr *nox_drawable) {
	GetClient().Cli().Objs.LinkUpdatingDrawable_49BC80(asDrawable(dr))
}

//export nox_xxx_spriteDelete_45A4B0
func nox_xxx_spriteDelete_45A4B0(dr *nox_drawable) int32 {
	return int32(GetClient().FreeDrawable_45A4B0(asDrawable(dr)))
}

//export nox_new_drawable_for_thing
func nox_new_drawable_for_thing(i_cgo int32) *nox_drawable {
	i := int(i_cgo)
	return (*nox_drawable)(GetClient().NewDrawableForThing_45A240(i).C())
}

//export nox_xxx_spriteDeleteStatic_45A4E0_drawable
func nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *nox_drawable) {
	GetClient().DeleteDrawable_45A4E0(asDrawable(dr))
}

//export nox_xxx_cliDestroyObj_45A9A0
func nox_xxx_cliDestroyObj_45A9A0(dr *nox_drawable) {
	GetClient().Cli().DeactivateDrawable_45A9A0(asDrawable(dr))
}

//export nox_xxx_spriteToSightDestroyList_49BAB0_drawable
func nox_xxx_spriteToSightDestroyList_49BAB0_drawable(dr *nox_drawable) {
	GetClient().Cli().Objs.LinkOffscreenCleanupDrawable_49BAB0(asDrawable(dr))
}

//export sub_45A060
func sub_45A060() *nox_drawable {
	return (*nox_drawable)(GetClient().Cli().Objs.FirstDrawable_45A060().C())
}

//export nox_xxx_cliFirstMinimapObj_459EB0
func nox_xxx_cliFirstMinimapObj_459EB0() *nox_drawable {
	return (*nox_drawable)(GetClient().Cli().Objs.FirstMinimapDrawable_459EB0().C())
}

//export nox_xxx_cliGetSpritePlayer_45A000
func nox_xxx_cliGetSpritePlayer_45A000() *nox_drawable {
	return (*nox_drawable)(GetClient().Cli().Objs.FirstPlayerDrawable_45A000().C())
}

//export sub_49BCD0
func sub_49BCD0(dr *nox_drawable) {
	GetClient().Cli().Objs.UnlinkUpdatingDrawable_49BCD0(asDrawable(dr))
}

//export nox_xxx_client_4984B0_drawable
func nox_xxx_client_4984B0_drawable(dr *nox_drawable) int32 {
	return int32(bool2int(GetClient().DrawableInSight_4984B0(asDrawable(dr))))
}

//export sub_4992B0
func sub_4992B0(a_cgo, b_cgo int32) int32 {
	a := int(a_cgo)
	b := int(b_cgo)
	return int32(GetClient().Cli().Sight.SightContainsPoint_4992B0(a, b))
}

//export sub_498C20
func sub_498C20(a, b *C.nox_point, a3 int32) int32 {
	p1, p2 := (*ntype.Point32)(unsafe.Pointer(a)), (*ntype.Point32)(unsafe.Pointer(b))
	var startPoint, endPoint *image.Point
	if p1 != nil {
		v := p1.Point()
		startPoint = &v
	}
	if p2 != nil {
		v := p2.Point()
		endPoint = &v
	}
	return GetClient().Cli().Sight.FindSightCrossings_498C20(startPoint, endPoint, a3)
}

//export sub_499290
func sub_499290(a1_cgo int32) C.nox_point {
	crossingIndex := int(a1_cgo)
	p := GetClient().Cli().Sight.SightCrossingAt_499290(crossingIndex)
	return C.nox_point{x: C.int(p.X), y: C.int(p.Y)}
}

//export nox_xxx_updateSpritePosition_49AA90
func nox_xxx_updateSpritePosition_49AA90(dr *nox_drawable, x_cgo, y_cgo int32) {
	x := int(x_cgo)
	y := int(y_cgo)
	GetClient().Cli().SetDrawablePosition_49AA90(asDrawable(dr), x, y)
}

//export nox_xxx_spriteCreate_48E970
func nox_xxx_spriteCreate_48E970(typeID_cgo int32, code uint16, x_cgo, y_cgo int32) *nox_drawable {
	typeID := int(typeID_cgo)
	x := int(x_cgo)
	y := int(y_cgo)
	return (*nox_drawable)(GetClient().CreateNetworkDrawable_48E970(typeID, code, x, y).C())
}

//export nox_xxx_spriteLoadError_4356E0
func nox_xxx_spriteLoadError_4356E0() {
	GetClient().Cli().MarkDrawableLoadError_4356E0()
}

func Sub_4523D0(p unsafe.Pointer) {
	C.sub_4523D0(p)
}
