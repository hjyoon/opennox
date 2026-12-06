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
func nox_xxx_forEachSprite_49AB00(worldBounds *C.int4, visitor unsafe.Pointer, visitorContext unsafe.Pointer) {
	if visitor == nil {
		return
	}
	bounds := image.Rectangle{
		Min: image.Pt(int(worldBounds.field_0), int(worldBounds.field_4)),
		Max: image.Pt(int(worldBounds.field_8), int(worldBounds.field_C)),
	}
	GetClient().Cli().Objs.ForEachDrawableInRect_49AB00(bounds, func(drawable *client.Drawable) {
		callDrawableVisitor(visitor, (*nox_drawable)(drawable.C()), visitorContext)
	})
}

//export nox_drawable_find_49ABF0
func nox_drawable_find_49ABF0(worldPoint *C.nox_point, radius int32) *nox_drawable {
	return (*nox_drawable)(GetClient().Nox_drawable_find(image.Pt(int(worldPoint.x), int(worldPoint.y)), int(radius)).C())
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
func nox_xxx_cliRemoveHealthbar_459E30(dr *nox_drawable, reasonMask uint8) {
	GetClient().Cli().Objs.RemoveMinimapMarkerReasons_459E30(asDrawable(dr), reasonMask)
}

//export sub_45A670
func sub_45A670(cutoffFrame uint32) {
	GetClient().DeleteStaleDrawables_45A670(cutoffFrame)
}

//export nox_xxx_spriteTransparentDecay_49B950
func nox_xxx_spriteTransparentDecay_49B950(dr *nox_drawable, lifetimeFrames int32) {
	GetClient().Cli().Objs.ScheduleDrawableExpiry_49B950(asDrawable(dr), int(lifetimeFrames))
}

//export sub_459DD0
func sub_459DD0(dr *nox_drawable, reasonMask uint8) {
	GetClient().Cli().Objs.AddMinimapMarkerReasons_459DD0(asDrawable(dr), reasonMask)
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
func sub_4992B0(screenX, screenY int32) int32 {
	return int32(GetClient().Cli().Sight.SightContainsPoint_4992B0(int(screenX), int(screenY)))
}

//export sub_498C20
func sub_498C20(segmentStart, segmentEnd *C.nox_point, enabled int32) int32 {
	var screenStart, screenEnd *image.Point
	if segmentStart != nil {
		point := (*ntype.Point32)(unsafe.Pointer(segmentStart)).Point()
		screenStart = &point
	}
	if segmentEnd != nil {
		point := (*ntype.Point32)(unsafe.Pointer(segmentEnd)).Point()
		screenEnd = &point
	}
	return GetClient().Cli().Sight.FindSightCrossings_498C20(screenStart, screenEnd, enabled)
}

//export sub_499290
func sub_499290(crossingIndex int32) C.nox_point {
	screenCrossing := GetClient().Cli().Sight.SightCrossingAt_499290(int(crossingIndex))
	return C.nox_point{x: C.int(screenCrossing.X), y: C.int(screenCrossing.Y)}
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
