package client

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestDrawableNetCode32PreservesHighBits(t *testing.T) {
	dynamic := &Drawable{NetCode32: 0x80001234}
	static := &Drawable{NetCode32: 0x80001234, ObjClass: 0x20000000, NextDrawable: dynamic}
	low := &Drawable{NetCode32: 0x1234, NextDrawable: static}
	drawables := clientDrawables{DrawableHead_6D3DC0: low}
	if got := drawables.ByNetCode32(0x80001234); got != dynamic {
		t.Fatalf("dynamic DWORD code returned %p, want %p", got, dynamic)
	}
	if got := drawables.ByNetCode32(0x80009234); got != static {
		t.Fatalf("static DWORD code returned %p, want %p", got, static)
	}
	if got := drawables.ByNetCode(0x1234); got != low {
		t.Fatalf("WORD code returned %p, want %p", got, low)
	}
}

func TestDrawableMinimapFieldsNativeLayout(t *testing.T) {
	var drawable Drawable
	wantPosX := uintptr(12)
	wantPosY := uintptr(16)
	wantDoorFrame := uintptr(299)
	wantDrawFunc := uintptr(300)
	wantMarkerReasons := uintptr(0x11C)
	wantMinimapNext := uintptr(0x198)
	pointerSize := unsafe.Sizeof(uintptr(0))
	if pointerSize == 8 {
		wantPosX = 16
		wantPosY = 24
		wantDoorFrame = 327
		wantDrawFunc = 328
		wantMarkerReasons = 0x138
		wantMinimapNext = 0x200
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"PosVec.X", unsafe.Offsetof(drawable.WorldPosition) + unsafe.Offsetof(drawable.WorldPosition.X), wantPosX},
		{"PosVec.Y", unsafe.Offsetof(drawable.WorldPosition) + unsafe.Offsetof(drawable.WorldPosition.Y), wantPosY},
		{"AngleOrIdleState", unsafe.Offsetof(drawable.AngleOrIdleState), wantDoorFrame},
		{"DrawFuncPtr", unsafe.Offsetof(drawable.DrawFuncPtr), wantDrawFunc},
		{"MinimapMarkerReasons", unsafe.Offsetof(drawable.MinimapMarkerReasons), wantMarkerReasons},
		{"NextMinimapDrawable", unsafe.Offsetof(drawable.NextMinimapDrawable), wantMinimapNext},
		{"PreviousMinimapDrawable", unsafe.Offsetof(drawable.PreviousMinimapDrawable), wantMinimapNext + pointerSize},
		{"NextPlayerDrawable", unsafe.Offsetof(drawable.NextPlayerDrawable), wantMinimapNext + 2*pointerSize},
		{"PreviousPlayerDrawable", unsafe.Offsetof(drawable.PreviousPlayerDrawable), wantMinimapNext + 3*pointerSize},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("Drawable.%s offset = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestDrawableColorLightDataNativeLayout(t *testing.T) {
	var dr Drawable
	if got, want := unsafe.Offsetof(dr.ColorLightRotationEnd)-unsafe.Offsetof(dr.ColorLightHeader)+unsafe.Sizeof(dr.ColorLightRotationEnd), uintptr(100); got != want {
		t.Fatalf("color-light data span = %d, want %d", got, want)
	}
	data := dr.ColorLightData()
	if got, want := unsafe.Pointer(&data[0]), unsafe.Pointer(&dr.ColorLightHeader); got != want {
		t.Fatalf("color-light data starts at %p, want %p", got, want)
	}
	data[0] = 0x12
	data[99] = 0x34
	if byte(dr.ColorLightHeader) != 0x12 || byte(dr.ColorLightRotationEnd>>24) != 0x34 {
		t.Fatalf("color-light data endpoints = %#x and %#x, want first and last bytes updated", dr.ColorLightHeader, dr.ColorLightRotationEnd)
	}
	if (*Drawable)(nil).ColorLightData() != nil {
		t.Fatal("nil drawable returned color-light data")
	}
}

func TestDrawableAnimationNativeLayout(t *testing.T) {
	pointerSize := unsafe.Sizeof(uintptr(0))
	var drawable Drawable
	var monsterFacing DrawableUnionMonster
	var nativeFieldShift, nativeFrameShift uintptr
	unionOffset := uintptr(0x1B0)
	if pointerSize == 8 {
		nativeFieldShift = 28
		nativeFrameShift = 36
		unionOffset = 0x230
	}
	fields := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"AnimationState", unsafe.Offsetof(drawable.AnimationState), 0x114 + nativeFieldShift},
		{"XStatusFlags", unsafe.Offsetof(drawable.XStatusFlags), 0x118 + nativeFieldShift},
		{"LastNetworkUpdateFrame", unsafe.Offsetof(drawable.LastNetworkUpdateFrame), 0x120 + nativeFieldShift},
		{"AnimationDirection", unsafe.Offsetof(drawable.AnimationDirection), 0x129 + nativeFieldShift},
		{"AngleOrIdleState", unsafe.Offsetof(drawable.AngleOrIdleState), 0x12B + nativeFieldShift},
		{"DrawData", unsafe.Offsetof(drawable.DrawData), 0x134 + nativeFrameShift - pointerSize},
		{"AnimationFrame", unsafe.Offsetof(drawable.AnimationFrame), 0x134 + nativeFrameShift},
		{"PreviousAnimationFrame", unsafe.Offsetof(drawable.PreviousAnimationFrame), 0x138 + nativeFrameShift},
		{"AnimationStartFrame", unsafe.Offsetof(drawable.AnimationStartFrame), 0x13C + nativeFrameShift},
		{"UnionMonster().AcceptedDirection", unsafe.Offsetof(drawable.Union) + unsafe.Offsetof(monsterFacing.AcceptedDirection), unionOffset},
		{"UnionMonster().LastDirectionChangeFrame", unsafe.Offsetof(drawable.Union) + unsafe.Offsetof(monsterFacing.LastDirectionChangeFrame), unionOffset + 4},
	}
	for _, field := range fields {
		if field.got != field.want {
			t.Errorf("Drawable.%s offset = %#x, want %#x", field.name, field.got, field.want)
		}
	}

	want := struct {
		vector, state, monster, equip, player, drawData uintptr
	}{
		vector: 48, state: 148, monster: 772,
		equip: 40, player: 264, drawData: 14524,
	}
	if pointerSize == 8 {
		want = struct {
			vector, state, monster, equip, player, drawData uintptr
		}{
			vector: 88, state: 272, monster: 1416,
			equip: 80, player: 520, drawData: 28608,
		}
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"AnimationVector", unsafe.Sizeof(AnimationVector{}), want.vector},
		{"AnimationStateDrawData", unsafe.Sizeof(AnimationStateDrawData{}), want.state},
		{"MonsterDrawData", unsafe.Sizeof(MonsterDrawData{}), want.monster},
		{"PlayerEquipAnimation", unsafe.Sizeof(PlayerEquipAnimation{}), want.equip},
		{"PlayerAnimation", unsafe.Sizeof(PlayerAnimation{}), want.player},
		{"PlayerDrawData", unsafe.Sizeof(PlayerDrawData{}), want.drawData},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s size = %d, want %d", check.name, check.got, check.want)
		}
	}

	var state AnimationStateDrawData
	var monster MonsterDrawData
	var vector AnimationVector
	vectorFields := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"AnimationVector.Frames", unsafe.Offsetof(vector.Frames), pointerSize},
		{"AnimationVector.FrameCount", unsafe.Offsetof(vector.FrameCount), 10 * pointerSize},
		{"AnimationVector.FrameDelay", unsafe.Offsetof(vector.FrameDelay), 10*pointerSize + 2},
		{"AnimationVector.Kind", unsafe.Offsetof(vector.Kind), 10*pointerSize + 4},
		{"AnimationStateDrawData.Anim", unsafe.Offsetof(state.Anim), pointerSize},
		{"MonsterDrawData.Anim", unsafe.Offsetof(monster.Anim), pointerSize},
	}
	for _, field := range vectorFields {
		if field.got != field.want {
			t.Errorf("%s offset = %#x, want %#x", field.name, field.got, field.want)
		}
	}

	stride := uintptr(unsafe.Pointer(&state.Anim[1])) - uintptr(unsafe.Pointer(&state.Anim[0]))
	if stride != unsafe.Sizeof(AnimationVector{}) {
		t.Fatalf("animation state stride = %d, want native vector size %d", stride, unsafe.Sizeof(AnimationVector{}))
	}
}

func TestDrawableDoorUnionPreservesNativeHandles(t *testing.T) {
	if got, want := unsafe.Sizeof(DrawableUnion{}), unsafe.Sizeof(DrawableUnionDoor{}); got != want {
		t.Fatalf("drawable union size = %d, door view = %d", got, want)
	}
	if got, want := unsafe.Alignof(DrawableUnion{}), unsafe.Alignof(uintptr(0)); got != want {
		t.Fatalf("drawable union alignment = %d, want native pointer alignment %d", got, want)
	}
	var (
		union DrawableUnion
		bytes [4]byte
	)
	door := (*DrawableUnionDoor)(unsafe.Pointer(&union))
	door.SilverLockSEImage = noxrender.ImageHandle(unsafe.Pointer(&bytes[0]))
	door.SilverLockSWImage = noxrender.ImageHandle(unsafe.Pointer(&bytes[1]))
	door.GoldLockSWImage = noxrender.ImageHandle(unsafe.Pointer(&bytes[2]))
	door.GoldLockSEImage = noxrender.ImageHandle(unsafe.Pointer(&bytes[3]))
	if door.SilverLockSEImage != noxrender.ImageHandle(unsafe.Pointer(&bytes[0])) ||
		door.SilverLockSWImage != noxrender.ImageHandle(unsafe.Pointer(&bytes[1])) ||
		door.GoldLockSWImage != noxrender.ImageHandle(unsafe.Pointer(&bytes[2])) ||
		door.GoldLockSEImage != noxrender.ImageHandle(unsafe.Pointer(&bytes[3])) {
		t.Fatal("door image handles did not round-trip at native pointer width")
	}
	runtime.KeepAlive(bytes)
}

func TestDrawableItemUnionPreservesNativeModifierPointers(t *testing.T) {
	var item DrawableUnionItem
	ptrSize := unsafe.Sizeof(uintptr(0))
	if got, want := unsafe.Sizeof(item), unsafe.Sizeof(DrawableUnion{}); got != want {
		t.Fatalf("item union size = %d, drawable union = %d", got, want)
	}
	modifierOffsets := [...]uintptr{
		unsafe.Offsetof(item.EffectivenessModifier), unsafe.Offsetof(item.MaterialModifier),
		unsafe.Offsetof(item.FirstEnchantment), unsafe.Offsetof(item.SecondEnchantment),
	}
	for slot, offset := range modifierOffsets {
		if want := uintptr(slot) * ptrSize; offset != want {
			t.Fatalf("item modifier %d offset = %d, want %d", slot, offset, want)
		}
	}
	if got, want := unsafe.Offsetof(item.CurrentCharges), 4*ptrSize; got != want {
		t.Fatalf("item state offset = %d, want %d", got, want)
	}
}

func TestDrawableFXNativeLayout(t *testing.T) {
	var fx DrawableFX
	wantOwner := uintptr(60)
	wantNext := uintptr(64)
	wantPrev := uintptr(68)
	wantGlobalNext := uintptr(72)
	wantGlobalPrev := uintptr(76)
	wantSize := uintptr(80)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantOwner = 64
		wantNext = 72
		wantPrev = 80
		wantGlobalNext = 88
		wantGlobalPrev = 96
		wantSize = 104
	}
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Owner", unsafe.Offsetof(fx.Owner), wantOwner},
		{"NextOnDrawable", unsafe.Offsetof(fx.NextOnDrawable), wantNext},
		{"PreviousOnDrawable", unsafe.Offsetof(fx.PreviousOnDrawable), wantPrev},
		{"GlobalNext", unsafe.Offsetof(fx.GlobalNext), wantGlobalNext},
		{"GlobalPrev", unsafe.Offsetof(fx.GlobalPrev), wantGlobalPrev},
		{"size", unsafe.Sizeof(fx), wantSize},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("DrawableFX %s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestDrawableRayPayloadNativeLayout(t *testing.T) {
	var drawable Drawable
	ray := drawable.UnionRay()
	if unsafe.Pointer(ray) != unsafe.Pointer(&drawable.Union) || unsafe.Sizeof(*ray) != 13 {
		t.Fatal("ray view must cover the first 13 bytes of the drawable union")
	}
	if unsafe.Offsetof(ray.UsesNetCodes) != 0 || unsafe.Offsetof(ray.EffectParameter) != 1 ||
		unsafe.Offsetof(ray.SourceEndpoint) != 5 || unsafe.Offsetof(ray.TargetEndpoint) != 9 {
		t.Fatal("ray fields must retain their unaligned PE32 offsets")
	}
}

func TestDrawableNativeLayout(t *testing.T) {
	var dr Drawable
	pointerSize := unsafe.Sizeof(uintptr(0))
	if pointerSize == 4 && unsafe.Offsetof(dr.ExpiryFrame) != 0x164 {
		t.Errorf("Drawable.ExpiryFrame = %#x, want PE32 offset 0x164", unsafe.Offsetof(dr.ExpiryFrame))
	}
	wantAmbientNext, wantAmbientSound, wantAmbientSerial := uintptr(0x1A8), uintptr(0x1EC), uintptr(0x1F4)
	wantSightBoundary, wantSightFade := uintptr(0x084), uintptr(0x1E0)
	if pointerSize == 8 {
		wantAmbientNext, wantAmbientSound, wantAmbientSerial = 544, 656, 672
		wantSightBoundary, wantSightFade = 144, 644
	}
	fixedOffsets := []struct {
		name      string
		off, want uintptr
	}{
		{"OnVisibleSightBoundary", unsafe.Offsetof(dr.OnVisibleSightBoundary), wantSightBoundary},
		{"FadingFromSight", unsafe.Offsetof(dr.FadingFromSight), wantSightFade},
		{"PreviouslyVisible", unsafe.Offsetof(dr.PreviouslyVisible), wantSightFade + 4},
		{"HiddenByServer", unsafe.Offsetof(dr.HiddenByServer), wantSightFade + 8},
		{"NextAmbientLoopDrawable", unsafe.Offsetof(dr.NextAmbientLoopDrawable), wantAmbientNext},
		{"PreviousAmbientLoopDrawable", unsafe.Offsetof(dr.PreviousAmbientLoopDrawable), wantAmbientNext + pointerSize},
		{"AmbientLoopSoundID", unsafe.Offsetof(dr.AmbientLoopSoundID), wantAmbientSound},
		{"LegacyAmbientEventSerial", unsafe.Offsetof(dr.LegacyAmbientEventSerial), wantAmbientSerial},
		{"LegacyAmbientEventDefinition", unsafe.Offsetof(dr.LegacyAmbientEventDefinition), wantAmbientSerial + 4},
	}
	for _, field := range fixedOffsets {
		if field.off != field.want {
			t.Errorf("Drawable.%s offset = %#x, want %#x", field.name, field.off, field.want)
		}
	}
	checks := []struct {
		name string
		off  uintptr
	}{
		{"Field_0", unsafe.Offsetof(dr.ImageAnchorAndBoundsFlag)},
		{"Field_2", unsafe.Offsetof(dr.LastDrawnImage)},
		{"PosVec", unsafe.Offsetof(dr.WorldPosition)},
		{"Field_5", unsafe.Offsetof(dr.PositionUpdateFrame)},
		{"TeamVal", unsafe.Offsetof(dr.TeamVal)},
		{"Field_8", unsafe.Offsetof(dr.PreviousPositionX)},
		{"Shape", unsafe.Offsetof(dr.Shape)},
		{"ZSizeMin", unsafe.Offsetof(dr.ZSizeMin)},
		{"TypeIDVal", unsafe.Offsetof(dr.TypeIDVal)},
		{"LightColor", unsafe.Offsetof(dr.LightColor)},
		{"LightDirectionMode", unsafe.Offsetof(dr.LightDirectionMode)},
		{"ColorLightCurveDelays", unsafe.Offsetof(dr.ColorLightCurveDelays)},
		{"AngleOrIdleState", unsafe.Offsetof(dr.AngleOrIdleState)},
		{"DrawFuncPtr", unsafe.Offsetof(dr.DrawFuncPtr)},
		{"DrawData", unsafe.Offsetof(dr.DrawData)},
		{"NextOffscreenCleanup", unsafe.Offsetof(dr.NextOffscreenCleanup)},
		{"PreviousOffscreenCleanup", unsafe.Offsetof(dr.PreviousOffscreenCleanup)},
		{"Field_85", unsafe.Offsetof(dr.LastVisibleDrawFrame)},
		{"Field_87", unsafe.Offsetof(dr.NextExpiringDrawable)},
		{"Field_88", unsafe.Offsetof(dr.PreviousExpiringDrawable)},
		{"ExpiryFrame", unsafe.Offsetof(dr.ExpiryFrame)},
		{"Field_90", unsafe.Offsetof(dr.NextSightOccluder)},
		{"Field_94", unsafe.Offsetof(dr.NextUpdatingDrawable)},
		{"Field_95", unsafe.Offsetof(dr.PreviousUpdatingDrawable)},
		{"InClientUpdateList", unsafe.Offsetof(dr.InClientUpdateList)},
		{"NextEvictableDrawable", unsafe.Offsetof(dr.NextEvictableDrawable)},
		{"Field_99", unsafe.Offsetof(dr.SpatialCellHeadSlot)},
		{"Field_100", unsafe.Offsetof(dr.NextInSpatialCell)},
		{"NextMinimapDrawable", unsafe.Offsetof(dr.NextMinimapDrawable)},
		{"NextPlayerDrawable", unsafe.Offsetof(dr.NextPlayerDrawable)},
		{"NextAmbientLoopDrawable", unsafe.Offsetof(dr.NextAmbientLoopDrawable)},
		{"Union", unsafe.Offsetof(dr.Union)},
		{"InventoryCopyTail", unsafe.Offsetof(dr.InventoryCopyTail)},
		{"EffectListHead", unsafe.Offsetof(dr.EffectListHead)},
		{"ClientUpdateFuncPtr", unsafe.Offsetof(dr.ClientUpdateFuncPtr)},
		{"PredictionVelocityXBits", unsafe.Offsetof(dr.PredictionVelocityXBits)},
		{"ParticleEffectHandle", unsafe.Offsetof(dr.ParticleEffectHandle)},
		{"LegacyAmbientEventSerial", unsafe.Offsetof(dr.LegacyAmbientEventSerial)},
		{"LegacyAmbientEventDefinition", unsafe.Offsetof(dr.LegacyAmbientEventDefinition)},
		{"clientHandle", unsafe.Offsetof(dr.clientHandle)},
	}
	for _, check := range checks {
		t.Logf("%s offset = %d", check.name, check.off)
	}
	t.Logf("Drawable size = %d, align = %d", unsafe.Sizeof(dr), unsafe.Alignof(dr))
}
