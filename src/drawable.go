package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func (c *Client) CreateNetworkDrawable_48E970(typeID int, code uint16, x, y int) *client.Drawable {
	netcode := netCodeWithoutHighBit_578B30(code)
	dr := c.Objs.ByNetCode(code)
	if dr != nil {
		c.SetDrawablePosition_49AA90(dr, x, y)
	} else {
		c.Log.Debug("new object", "type", typeID, "netcode", netcode)
		dr = c.LoadAndLinkDrawable_45A360(typeID, image.Pt(x, y))
		if dr == nil {
			c.MarkDrawableLoadError_4356E0()
			return nil
		}
		dr.NetCode32 = uint32(netcode)
		if typeID == c.Things.IndByID("Crown") || typeID == c.Things.IndByID("GameBall") || dr.Class().Has(object.ClassFlag) {
			c.Objs.AddMinimapMarkerReasons_459DD0(dr, ntype.MinimapMarkerObject)
		}
	}
	dr.SetActive()
	c.Objs.CancelDrawableExpiry_49BA10(dr)
	c.Objs.Ext.Attach(dr)
	dr.LastActivationFrame = c.Server.Frame()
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

func (c *Client) NewDrawableForThing_45A240(typeID int) *client.Drawable {
	dr := c.Objs.New()
	if dr == nil {
		dr = c.reclaimEvictableDrawable_45A330()
	}
	if dr == nil {
		return nil
	}
	if c.LinkDrawableThing_44D0C0(dr, typeID) == 0 {
		return nil
	}
	draw := dr.DrawFuncPtr
	if draw == legacy.Get_nox_thing_static_random_draw() {
		initialFrame := c.srv.Rand.Other.Int(0, staticRandomDrawFrameCount(dr.DrawData)-1)
		dr.SetAnimationFrame_45AB80(initialFrame)
	} else if draw == legacy.Get_nox_thing_red_spark_draw() || draw == legacy.Get_nox_thing_blue_spark_draw() ||
		draw == legacy.Get_nox_thing_yellow_spark_draw() || draw == legacy.Get_nox_thing_green_spark_draw() ||
		draw == legacy.Get_nox_thing_cyan_spark_draw() {
		dr.Elevation = 35
		dr.VerticalSpeed = 2
	} else {
		dr.SetAnimationFrame_45AB80(0)
	}
	dr.AnimationStartFrame = c.srv.Frame()
	dr.LastVisibleDrawFrame = c.srv.Frame()
	c.Objs.Count++
	dr.FadingFromSight = 0
	dr.PreviouslyVisible = 0
	return dr
}

func (c *Client) LoadAndLinkDrawable_45A360(typeID int, pos image.Point) *client.Drawable {
	dr := c.NewDrawableForThing_45A240(typeID)
	if dr == nil {
		return nil
	}
	dr.Buffs = 0
	dr.NetCode32 = 0
	if dr.ClientUpdateFuncPtr != nil {
		c.Objs.LinkUpdatingDrawable_49BC80(dr)
	}
	if dr.Flags().Has(object.FlagSightDestroy) {
		c.Objs.LinkOffscreenCleanupDrawable_49BAB0(dr)
	}
	if dr.AmbientLoopSoundID != 0 {
		c.Objs.LinkAmbientLoopDrawable_459F40(dr)
	}
	dr.WorldPosition.X = pos.X
	dr.PreviousPositionX = uint32(pos.X)
	dr.WorldPosition.Y = pos.Y
	dr.PreviousPositionY = uint32(pos.Y)
	dr.LastActivationFrame = c.srv.Frame()
	dr.NextDrawable = c.Objs.DrawableHead_6D3DC0
	dr.PreviousDrawable = nil
	if c.Objs.DrawableHead_6D3DC0 != nil {
		c.Objs.DrawableHead_6D3DC0.PreviousDrawable = dr
	}
	c.Objs.DrawableHead_6D3DC0 = dr
	c.Objs.UpdateDrawableSpatialCell_49AA00(dr)
	if dr.Flags().Has(object.FlagShadow) {
		oldSightHead := c.Objs.SightOccluderHead_6D3DBC
		dr.PreviousSightOccluder = nil
		dr.NextSightOccluder = oldSightHead
		if oldSightHead != nil {
			oldSightHead.PreviousSightOccluder = dr
		}
		c.Objs.SightOccluderHead_6D3DBC = dr
	}
	if dr.Class().Has(object.ClassPlayer) {
		c.Objs.LinkPlayerDrawable_459ED0(dr)
	}
	dr.ObjFlags |= object.FlagEnabled
	dr.SetActive()
	dr.FadingFromSight = 0
	dr.PreviouslyVisible = 0
	maybeAttachSpriteTrail_45A480(dr)
	return dr
}

func (c *Client) DestroyDrawable(code uint16) {
	dr := c.Objs.ByNetCode(code)
	if dr == nil {
		return
	}
	if hasSelfRemovingAnimation48EA70(dr, legacy.Get_nox_thing_animate_draw(), animateDrawKindNative48EA70) {
		return
	}
	if !netCodeHasHighBit_578B70(code) {
		c.DeleteDrawable_45A4E0(dr)
	} else {
		c.DeactivateDrawable_45A9A0(dr)
	}
}

// maybeAttachSpriteTrail_45A480 selects airborne chakrams and shuriken.
// GAME.EXE PE32 file offset 0x05A480.
func maybeAttachSpriteTrail_45A480(drawable *client.Drawable) {
	if drawable.Class().Has(object.ClassWeapon) &&
		drawable.SubClass().AsWeapon()&(object.WeaponChakram|object.WeaponShuriken) != 0 &&
		drawable.Flags().Has(object.FlagAirborne) {
		attachSpriteTrail_495F70(drawable)
	}
}

const drawableFXNativeSize = 80 + 6*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[drawableFXNativeSize-unsafe.Sizeof(client.DrawableFX{})]

// initDrawableEffectPool_495AB0 allocates 128 effect records and initializes
// the list head. GAME.EXE PE32 file offset 0x095AB0.
func initDrawableEffectPool_495AB0() int32 {
	const drawableEffectCapacity = 128
	pool := alloc.NewClassT("DrawableFX", client.DrawableFX{}, drawableEffectCapacity)
	*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectPoolOffset_6FA430) = pool.UPtr()
	if pool.Class == nil {
		return 0
	}
	*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectHeadOffset_6FA434) = nil
	return 1
}

func drawableEffectPool_6FA430() alloc.ClassT[client.DrawableFX] {
	return alloc.AsClassT[client.DrawableFX](*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectPoolOffset_6FA430))
}

// freeDrawableEffectPool_495AE0 releases the effect pool and clears its slots.
// GAME.EXE PE32 file offset 0x095AE0.
func freeDrawableEffectPool_495AE0() {
	drawableEffectPool_6FA430().Free()
	*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectPoolOffset_6FA430) = nil
	*memmap.PtrPtr(0x5D4594, legacy.DrawableEffectHeadOffset_6FA434) = nil
}

// attachSpriteTrail_495F70 allocates and links a single sprite trail per
// drawable. GAME.EXE PE32 file offset 0x095F70.
func attachSpriteTrail_495F70(drawable *client.Drawable) {
	if drawable == nil || drawable.HasEffect_496020(client.DrawableEffectSpriteTrail) {
		return
	}
	if effect := drawableEffectPool_6FA430().NewObject(); effect != nil {
		effect.Kind = client.DrawableEffectSpriteTrail
		effect.ReservedWord = 0
		legacy.LinkDrawableEffect_495FC0(effect, drawable)
	}
}

// DeleteAllDrawables_45A5E0 saves each successor before deleting its current
// drawable. GAME.EXE PE32 file offset 0x05A5E0.
func (c *Client) DeleteAllDrawables_45A5E0(preservePlayers bool) {
	for drawable := c.Objs.DrawableHead_6D3DC0; drawable != nil; {
		playerClass := drawable.Class().Has(object.ClassPlayer)
		next := drawable.NextDrawable
		if !playerClass || !preservePlayers || !c.Objs.MatchesActivePlayerNetCode_45A630(drawable) {
			c.DeleteDrawable_45A4E0(drawable)
		}
		drawable = next
	}
}

func (c *Client) reclaimEvictableDrawable_45A330() *client.Drawable {
	if c.Objs.EvictableTail_6D3DCC == nil {
		return nil
	}
	c.DeleteDrawable_45A4E0(c.Objs.EvictableTail_6D3DCC)
	return c.Objs.New()
}

// DeleteDrawable_45A4E0 detaches the drawable from the scene and its auxiliary
// lists before releasing it. GAME.EXE PE32 file offset 0x05A4E0.
func (c *Client) DeleteDrawable_45A4E0(drawable *client.Drawable) {
	if drawable.PreviousDrawable != nil {
		drawable.PreviousDrawable.NextDrawable = drawable.NextDrawable
	} else {
		c.Objs.DrawableHead_6D3DC0 = drawable.NextDrawable
	}
	if drawable.NextDrawable != nil {
		drawable.NextDrawable.PreviousDrawable = drawable.PreviousDrawable
	}
	c.Objs.UnlinkDrawableSpatialCell_49A9B0(drawable)
	c.clearDrawableCursorReferences_476F10(drawable)
	if drawable.Flags().Has(object.FlagShadow) {
		if drawable.PreviousSightOccluder != nil {
			drawable.PreviousSightOccluder.NextSightOccluder = drawable.NextSightOccluder
		} else {
			c.Objs.SightOccluderHead_6D3DBC = drawable.NextSightOccluder
		}
		if drawable.NextSightOccluder != nil {
			drawable.NextSightOccluder.PreviousSightOccluder = drawable.PreviousSightOccluder
		}
	}
	c.Objs.UnlinkEvictableDrawable_45A160(drawable)
	c.Objs.UnlinkUpdatingDrawable_49BCD0(drawable)
	c.Objs.UnlinkOffscreenCleanupDrawable_49BAF0(drawable)
	c.Objs.CancelDrawableExpiry_49BA10(drawable)
	c.Objs.RemoveMinimapMarkerReasons_459E30(drawable, ntype.MinimapMarkerObject|ntype.MinimapMarkerCamping)
	c.unlinkAmbientLoopDrawable_459F70(drawable)
	if drawable.Class().Has(object.ClassPlayer) {
		c.Objs.UnlinkPlayerDrawable_459F00(drawable)
	}
	if drawable.HasTeam() {
		legacy.Nox_xxx_netChangeTeamMb_419570(drawable.TeamPtr(), drawable.NetCode32)
	}
	c.FreeDrawable_45A4B0(drawable)
}

// unlinkAmbientLoopDrawable_459F70 detaches playback and the source's list
// links. The GAME.EXE entry is at PE32 file offset 0x059F70.
func (c *Client) unlinkAmbientLoopDrawable_459F70(source *client.Drawable) {
	nativeAudioFX.stopDrawableLoop(source)
	if next := source.NextAmbientLoopDrawable; next != nil {
		next.PreviousAmbientLoopDrawable = source.PreviousAmbientLoopDrawable
	} else if source.PreviousAmbientLoopDrawable == nil && c.Objs.AmbientLoopListHead_6D3DC4 != source {
		return
	}
	if previous := source.PreviousAmbientLoopDrawable; previous != nil {
		previous.NextAmbientLoopDrawable = source.NextAmbientLoopDrawable
	} else {
		c.Objs.AmbientLoopListHead_6D3DC4 = source.NextAmbientLoopDrawable
	}
	source.NextAmbientLoopDrawable = nil
	source.PreviousAmbientLoopDrawable = nil
}

// deleteExpiredDrawables_49BA70 removes due entries from the expiry list.
// GAME.EXE starts at PE32 file offset 0x09BA70.
func (c *Client) deleteExpiredDrawables_49BA70() {
	var next *client.Drawable
	for drawable := c.Objs.ExpiryHead_712940; drawable != nil; drawable = next {
		next = drawable.NextExpiringDrawable
		if drawable.ExpiryFrame > c.srv.Frame() {
			break
		}
		c.DeleteDrawable_45A4E0(drawable)
	}
}

// GAME.EXE 004361B3 records the scene's game frame at 0069A920.
const lastSceneDrawFrameOffset_69A920 = 0x69A920 - 0x5D4594

// lastSceneDrawFrame_435590 reads that stamp at PE32 file offset 0x035590.
func (c *Client) lastSceneDrawFrame_435590() uint32 {
	if c == noxClient {
		return memmap.Uint32(0x5D4594, lastSceneDrawFrameOffset_69A920)
	}
	return c.lastSceneDrawFrame_69A920
}

// deleteOffscreenDrawables_49BB40 removes entries that missed the latest scene
// draw. GAME.EXE starts at PE32 file offset 0x09BB40.
func (c *Client) deleteOffscreenDrawables_49BB40() {
	var next *client.Drawable
	for drawable := c.Objs.OffscreenCleanupHead_712944; drawable != nil; drawable = next {
		next = drawable.NextOffscreenCleanup
		if drawable.LastVisibleDrawFrame < c.lastSceneDrawFrame_435590() {
			c.DeleteDrawable_45A4E0(drawable)
		}
	}
}

func (c *Client) clearDrawableCursorReferences_476F10(dr *client.Drawable) {
	if legacy.CursorHighlight_6E0154() == dr {
		legacy.SetCursorHighlight_6E0154(nil)
	}
	if legacy.CursorInteractionDrawable_6E0158() == dr {
		legacy.SetCursorInteractionDrawable_6E0158(nil)
	}
}

func (c *Client) FreeDrawable_45A4B0(dr *client.Drawable) int {
	nativeAudioFX.stopDrawableLoop(dr)
	c.freeDrawableEffects_495B00(dr)
	c.Objs.Ext.Detach(dr)
	c.Objs.Alloc.FreeObjectFirst(dr)
	c.Objs.Count--
	return c.Objs.Count
}

// freeDrawableEffects_495B00 unlinks each effect before returning the record
// to the pool. GAME.EXE PE32 file offset 0x095B00.
func (c *Client) freeDrawableEffects_495B00(drawable *client.Drawable) {
	pool := drawableEffectPool_6FA430()
	for effect := drawable.EffectListHead; effect != nil; {
		next := effect.NextOnDrawable
		if next != nil && !pool.HasActiveObject(next.C()) {
			// Remove a stale link before unlinking can use it as a neighbor.
			effect.NextOnDrawable = nil
			next = nil
		}
		legacy.UnlinkDrawableEffect_495B50(effect)
		pool.FreeObjectFirst(effect)
		effect = next
	}
	drawable.EffectListHead = nil
}

func (c *Client) DeleteStaleDrawables_45A670(cutoffFrame uint32) {
	// GAME.EXE 0045A6A5 excludes these classes from activation-frame cleanup.
	const persistentClasses = object.ClassClientPersist | object.ClassImmobile | object.MaskUnits
	if c.summonEffectType_6D3DE0 == 0 {
		c.summonEffectType_6D3DE0 = c.Things.IndByID("SummonEffect")
	}
	var next *client.Drawable
	for dr := c.Objs.DrawableHead_6D3DC0; dr != nil; dr = next {
		next = dr.NextDrawable
		if !dr.Class().HasAny(persistentClasses) {
			if !c.IsDurationRayDrawable(dr) && !legacy.ClientTransientRayContains(dr) {
				if int(dr.TypeIDVal) != c.summonEffectType_6D3DE0 && dr.LastActivationFrame < cutoffFrame {
					c.DeleteDrawable_45A4E0(dr)
				}
			}
		}
	}
}

// updateAmbientLoopDrawables_45AB40 updates the sources traversed by GAME.EXE
// starting at PE32 file offset 0x05AB40.
func (c *Client) updateAmbientLoopDrawables_45AB40() {
	nativeAudioFX.updateDrawableLoops(c.Objs.FirstAmbientLoopDrawable_45A090(), c.ClientPlayerUnit(), c.Viewport(), nox_win_width)
}

// updateClientDrawables_49BD70 saves the next drawable before invoking callbacks.
// GAME.EXE starts at PE32 file offset 0x09BD70.
func (c *Client) updateClientDrawables_49BD70(viewport *noxrender.Viewport) {
	if isGamePaused_413A50() {
		return
	}
	var next *client.Drawable
	for drawable := c.Objs.FirstUpdatingDrawable_49BD40(); drawable != nil; drawable = next {
		next = drawable.NextUpdatingDrawable
		if c.callDrawableUpdate49BD70(viewport, drawable) != 0 {
			c.callDrawableSecondaryUpdate49BD70(viewport, drawable)
		}
	}
}
