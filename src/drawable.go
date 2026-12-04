package opennox

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func (c *Client) Nox_xxx_spriteCreate_48E970(typeID int, code uint16, x, y int) *client.Drawable {
	netcode := nox_xxx_netClearHighBit_578B30(code)
	dr := c.Objs.ByNetCode(code)
	if dr != nil {
		c.Nox_xxx_updateSpritePosition_49AA90(dr, x, y)
	} else {
		c.Log.Debug("new object", "type", typeID, "netcode", netcode)
		dr = c.Nox_xxx_spriteLoadAdd_45A360_drawable(typeID, image.Pt(x, y))
		if dr == nil {
			c.Nox_xxx_spriteLoadError_4356E0()
			return nil
		}
		dr.NetCode32 = uint32(netcode)
		if typeID == c.Things.IndByID("Crown") || typeID == c.Things.IndByID("GameBall") || dr.Class().Has(object.ClassFlag) {
			c.Objs.MinimapAdd(dr, 1)
		}
	}
	dr.SetActive()
	c.Objs.DeadlineRemove(dr)
	c.Objs.Ext.Attach(dr)
	dr.Field_80 = c.Server.Frame()
	dr.HiddenByServer = 0
	return dr
}

// nativeStaticRandomDrawData mirrors nox_static_random_draw_data_t. The images
// slot must retain native pointer alignment so count follows it on every ABI.
type nativeStaticRandomDrawData struct {
	size   uint32
	images *noxrender.ImageHandle
	count  uint8
}

func staticRandomDrawFrameCount(data unsafe.Pointer) int {
	return int((*nativeStaticRandomDrawData)(data).count)
}

func staticRandomDrawImage(data unsafe.Pointer, index int) (noxrender.ImageHandle, bool) {
	if data == nil || index < 0 {
		return nil, false
	}
	d := (*nativeStaticRandomDrawData)(data)
	if d.images == nil || index >= int(d.count) {
		return nil, false
	}
	img := unsafe.Slice(d.images, int(d.count))[index]
	return img, img != nil
}

func (c *Client) Nox_new_drawable_for_thing(typeID int) *client.Drawable {
	dr := c.Objs.New()
	if dr == nil {
		dr = c.nox_xxx_spriteFromCache_45A330_drawable()
	}
	if dr == nil {
		return nil
	}
	if c.DrawableLinkThing(dr, typeID) == 0 {
		return nil
	}
	draw := dr.DrawFuncPtr
	if draw == legacy.Get_nox_thing_static_random_draw() {
		v4 := c.srv.Rand.Other.Int(0, staticRandomDrawFrameCount(dr.DrawData)-1)
		dr.SetFrameMB(v4)
	} else if draw == legacy.Get_nox_thing_red_spark_draw() || draw == legacy.Get_nox_thing_blue_spark_draw() ||
		draw == legacy.Get_nox_thing_yellow_spark_draw() || draw == legacy.Get_nox_thing_green_spark_draw() ||
		draw == legacy.Get_nox_thing_cyan_spark_draw() {
		dr.ZVal = 35
		dr.VelZ = 2
	} else {
		dr.SetFrameMB(0)
	}
	dr.AnimStart = c.srv.Frame()
	dr.LastVisibleDrawFrame = c.srv.Frame()
	c.Objs.Count++
	dr.FadingOut = 0
	dr.WasVisible = 0
	return dr
}

func (c *Client) Nox_xxx_spriteLoadAdd_45A360_drawable(typeID int, pos image.Point) *client.Drawable {
	dr := c.Nox_new_drawable_for_thing(typeID)
	if dr == nil {
		return nil
	}
	dr.Buffs = 0
	dr.NetCode32 = 0
	if dr.ClientUpdateFuncPtr != nil {
		c.Objs.List5Add(dr)
	}
	if dr.Flags()&0x200000 != 0 {
		c.Objs.List6Add(dr)
	}
	if dr.AudioLoop != 0 {
		c.Objs.List8Add(dr)
	}
	dr.PosVec.X = pos.X
	dr.PreviousPositionX = uint32(pos.X)
	dr.PosVec.Y = pos.Y
	dr.PreviousPositionY = uint32(pos.Y)
	dr.Field_80 = c.srv.Frame()
	dr.NextDrawable = c.Objs.List1
	dr.PreviousDrawable = nil
	if c.Objs.List1 != nil {
		c.Objs.List1.PreviousDrawable = dr
	}
	c.Objs.List1 = dr
	c.Objs.AddIndex2D(dr)
	if dr.Flags()&0x10000 != 0 {
		v6 := c.Objs.List2
		dr.PreviousSightOccluder = nil
		dr.NextSightOccluder = v6
		if v6 != nil {
			v6.PreviousSightOccluder = dr
		}
		c.Objs.List2 = dr
	}
	if dr.Class()&0x4 != 0 {
		c.Objs.PlayerListAdd(dr)
	}
	dr.ObjFlags |= 0x1000000
	dr.SetActive()
	dr.FadingOut = 0
	dr.WasVisible = 0
	maybeAttachSpriteTrail_45A480(dr)
	return dr
}

func (c *Client) DestroyDrawable(code uint16) {
	dr := c.Objs.ByNetCode(code)
	if dr == nil {
		return
	}
	if dr.DrawFuncPtr == legacy.Get_nox_thing_animate_draw() {
		if dd := dr.DrawData; dd != nil {
			if animateDrawKindNative48EA70(dd) == 1 {
				return
			}
		}
	}
	if !nox_xxx_netTestHighBit_578B70(code) {
		c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	} else {
		c.Nox_xxx_cliDestroyObj_45A9A0(dr)
	}
}

func maybeAttachSpriteTrail_45A480(dr *client.Drawable) {
	if dr.Class()&0x1000000 != 0 && dr.SubClass()&0xC0 != 0 {
		if dr.Flags()&0x4000 != 0 {
			attachSpriteTrail_495F70(dr)
		}
	}
}

const drawableFXNativeSize = 80 + 6*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[drawableFXNativeSize-unsafe.Sizeof(client.DrawableFX{})]

func initDrawableEffectPool_495AB0() int32 {
	// GAME.EXE uses 006FA430 for the effect pool and 006FA434 for the global list head.
	pool := alloc.NewClassT("DrawableFX", client.DrawableFX{}, 128)
	*memmap.PtrPtr(0x5D4594, 1203868) = pool.UPtr()
	if pool.Class == nil {
		return 0
	}
	*memmap.PtrPtr(0x5D4594, 1203872) = nil
	return 1
}

func freeDrawableEffectPool_495AE0() {
	pool := alloc.AsClassT[client.DrawableFX](*memmap.PtrPtr(0x5D4594, 1203868))
	pool.Free()
	*memmap.PtrPtr(0x5D4594, 1203868) = nil
	*memmap.PtrPtr(0x5D4594, 1203872) = nil
}

func attachSpriteTrail_495F70(dr *client.Drawable) {
	pool := alloc.AsClassT[client.DrawableFX](*memmap.PtrPtr(0x5D4594, 1203868))
	if dr != nil && !dr.HasEffect_496020(1) {
		effect := pool.NewObject()
		if effect != nil {
			effect.Kind = 1
			effect.ReservedWord = 0
			legacy.LinkDrawableEffect_495FC0(effect, dr)
		}
	}
}

func (c *Client) Nox_xxx_spriteDeleteAll_45A5E0(a1 bool) {
	var next *client.Drawable
	for dr := c.Objs.List1; dr != nil; dr = next {
		next = dr.NextDrawable
		if dr.Class()&0x4 == 0 || !a1 || !c.Objs.IsPlayer(dr) {
			c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		}
	}
}

func (c *Client) nox_xxx_spriteFromCache_45A330_drawable() *client.Drawable {
	if c.Objs.List4 == nil {
		return nil
	}
	c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(c.Objs.List4)
	return c.Objs.New()
}

func (c *Client) Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr *client.Drawable) {
	//c.Objs.Ext.Delete(dr)
	if dr.PreviousDrawable != nil {
		dr.PreviousDrawable.NextDrawable = dr.NextDrawable
	} else {
		c.Objs.List1 = dr.NextDrawable
	}
	if dr.NextDrawable != nil {
		dr.NextDrawable.PreviousDrawable = dr.PreviousDrawable
	}
	c.Objs.Index2DRemove(dr, dr.SetExt())
	c.nox_xxx_clientDeleteSprite_476F10_drawable(dr)
	if dr.Flags()&0x10000 != 0 {
		if dr.PreviousSightOccluder != nil {
			dr.PreviousSightOccluder.NextSightOccluder = dr.NextSightOccluder
		} else {
			c.Objs.List2 = dr.NextSightOccluder
		}
		if dr.NextSightOccluder != nil {
			dr.NextSightOccluder.PreviousSightOccluder = dr.PreviousSightOccluder
		}
	}
	c.Objs.List34Delete(dr)
	c.Objs.List5Delete(dr)
	c.Objs.List6Delete(dr)
	c.Objs.DeadlineRemove(dr)
	c.Objs.RemoveHealthBar(dr, 3)
	c.sub_459F70(dr)
	if dr.Class()&0x4 != 0 {
		c.Objs.PlayerListDelete(dr)
	}
	if dr.HasTeam() {
		legacy.Nox_xxx_netChangeTeamMb_419570(dr.TeamPtr(), dr.NetCode32)
	}
	c.Nox_xxx_spriteDelete_45A4B0(dr)
}

func (c *Client) sub_459F70(dr *client.Drawable) {
	nativeAudioFX.stopDrawableLoop(dr)
	if v2 := dr.NextAudioDrawable; v2 != nil {
		v2.PreviousAudioDrawable = dr.PreviousAudioDrawable
	} else if dr.PreviousAudioDrawable == nil && c.Objs.List8 != dr {
		return
	}
	if v3 := dr.PreviousAudioDrawable; v3 != nil {
		v3.NextAudioDrawable = dr.NextAudioDrawable
	} else {
		c.Objs.List8 = dr.NextAudioDrawable
	}
	dr.NextAudioDrawable = nil
	dr.PreviousAudioDrawable = nil
}

func (c *Client) sub_49BA70() {
	var next *client.Drawable
	for dr := c.Objs.DeadlineList; dr != nil; dr = next {
		next = dr.NextExpiringDrawable
		if dr.Deadline > c.srv.Frame() {
			break
		}
		c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
	}
}

func sub_435590() uint32 {
	return memmap.Uint32(0x5D4594, 811916)
}

func (c *Client) sub_49BB40() {
	var next *client.Drawable
	for dr := c.Objs.List6; dr != nil; dr = next {
		next = dr.Field_83
		if dr.LastVisibleDrawFrame < sub_435590() {
			c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		}
	}
}

func (c *Client) nox_xxx_clientDeleteSprite_476F10_drawable(dr *client.Drawable) {
	if legacy.CursorHighlight_6E0154() == dr {
		legacy.SetCursorHighlight_6E0154(nil)
	}
	if legacy.CursorInteractionDrawable_6E0158() == dr {
		legacy.SetCursorInteractionDrawable_6E0158(nil)
	}
}

func (c *Client) Nox_xxx_spriteDelete_45A4B0(dr *client.Drawable) int {
	nativeAudioFX.stopDrawableLoop(dr)
	c.freeDrawableEffects_495B00(dr)
	c.Objs.Alloc.FreeObjectFirst(dr)
	c.Objs.Count--
	return c.Objs.Count
}

func (c *Client) freeDrawableEffects_495B00(dr *client.Drawable) {
	var next *client.DrawableFX
	pool := alloc.AsClassT[client.DrawableFX](*memmap.PtrPtr(0x5D4594, 1203868))
	for effect := dr.EffectListHead; effect != nil; effect = next {
		next = effect.NextOnDrawable
		if uintptr(next.C()) < math.MaxUint16 {
			// FIXME: Sometimes this pointer contains garbage.
			//        Equip throwable like shuriken or chakram and fire it. Once it hits, this will eventually trigger.
			next = nil
		}
		legacy.UnlinkDrawableEffect_495B50(effect)
		pool.FreeObjectFirst(effect)
	}
	dr.EffectListHead = nil
}

func (c *Client) Sub_45A670(a1 uint32) {
	if c.dword_5d4594_1046604 == 0 {
		c.dword_5d4594_1046604 = c.Things.IndByID("SummonEffect")
	}
	var next *client.Drawable
	for dr := c.Objs.List1; dr != nil; dr = next {
		next = dr.NextDrawable
		if dr.Class()&0x20400006 == 0 {
			if !c.IsDurationRayDrawable(dr) && !legacy.ClientTransientRayContains(dr) {
				if int(dr.TypeIDVal) != c.dword_5d4594_1046604 && dr.Field_80 < a1 {
					c.Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
				}
			}
		}
	}
}

func (c *Client) sub_45AB40() {
	nativeAudioFX.updateDrawableLoops(c.Objs.FirstList8(), c.ClientPlayerUnit(), c.Viewport(), nox_win_width)
}

func (c *Client) sub_49BD70(vp *noxrender.Viewport) {
	if nox_xxx_checkGameFlagPause_413A50() {
		return
	}
	var next *client.Drawable
	for it := c.Objs.FirstList5(); it != nil; it = next {
		next = it.NextUpdatingDrawable
		if c.callDrawableUpdate49BD70(vp, it) != 0 {
			c.callDrawableSecondaryUpdate49BD70(vp, it)
		}
	}
}
