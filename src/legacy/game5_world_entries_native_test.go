//go:build cgo

package legacy

import (
	"bytes"
	"encoding/binary"
	"image"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestGame5SecretWallPublicCStateAndAudio(t *testing.T) {
	s := npcReflectLegacyServer4E17B0(t)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("wall owner")
	}
	defer s.Walls.Free()
	// A valid empty-sprite wall definition with the stock secret-wall sound.
	var definition bytes.Buffer
	put := func(v uint32) {
		if err := binary.Write(&definition, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	string8 := func(v string) { definition.WriteByte(byte(len(v))); definition.WriteString(v) }
	align64 := func() {
		for definition.Len()%8 != 0 {
			definition.WriteByte(0)
		}
		definition.Write(make([]byte, 8))
	}
	put(0)
	string8("Game5Wall")
	put(0)
	put(0)
	put(0)
	definition.Write([]byte{0, 100})
	align64()
	string8("SecretWallOpen")
	string8("SecretWallClose")
	string8("")
	definition.WriteByte(0)
	for i := 0; i < 15; i++ {
		align64()
	}
	put(0x454e4420)
	data, _ := alloc.MakeHigh([]byte{}, definition.Len())
	copy(data, definition.Bytes())
	mf := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	if err := s.Walls.ReadWall(mf); err != nil {
		mf.Free()
		t.Fatal(err)
	}
	mf.Free()
	wall := s.Walls.CreateAtGrid(image.Pt(37, 91))
	if wall == nil {
		t.Fatal("wall allocation")
	}
	wall.WallFlags = 4
	wall.TileIndex = 0
	secret, free := alloc.NewHigh(server.SecretWall{})
	defer free()
	wall.SetData(unsafe.Pointer(secret))
	defer wall.SetData(nil)
	owner := game5HighObject(t, 17)
	owner.ObjClass = object.ClassPlayer
	s.Audio.Init(s)
	defer s.Audio.Free()
	id := sound.SoundSecretWallOpen
	if !s.Audio.ReadAVNT(&doorSoundFile53AC50{name: id.String(), playerAttackHammerAudioFile538960: playerAttackHammerAudioFile538960{data: []byte{7, 1, 'x', 0, 0}}}) {
		t.Fatal("audio definition")
	}
	// Audio position words from GAME.EXE 005481A4.
	for _, tc := range []struct {
		grid         [2]int32
		positionBits [2]uint32
	}{
		{grid: [2]int32{48, 62}, positionBits: [2]uint32{0x448b7000, 0x44b3b000}},
		{grid: [2]int32{math.MaxInt32, math.MinInt32}, positionBits: [2]uint32{0x4effffff, 0xceffffff}},
		{grid: [2]int32{186737709, -186737709}, positionBits: [2]uint32{0x41b40000, 0x3f000000}},
	} {
		secret.GridX, secret.GridY = tc.grid[0], tc.grid[1]
		secret.Flags = 2
		secret.State = 1
		secret.SlideProgress = 255
		expected := *secret
		expected.State = 4
		expected.SlideProgress = 0
		want := types.Ptf(math.Float32frombits(tc.positionBits[0]), math.Float32frombits(tc.positionBits[1]))
		s.Audio.Reset()
		cfixture.Game5SecretWallTouchC([2]int32{37, 91}, owner)
		cfixture.Game5SecretWallTouchC([2]int32{37, 91}, owner)
		if *secret != expected {
			t.Fatal("native secret-wall stores", *secret, expected)
		}
		n := 0
		s.Audio.EachEvent(func(ev *server.AudioEvent) {
			n++
			if ev.Sound != id || ev.Pos != want || ev.Obj != nil || ev.Kind != 0 || ev.Code != 0 {
				t.Fatal("actual audio queue", *ev, want)
			}
		})
		if n != 1 {
			t.Fatal("repeated contact sound count", n)
		}
	}
}

func TestGame5PickupCursor57B450KeepsPublicCIntegerResult(t *testing.T) {
	pickupGlyphType := memmap.PtrUint32(0x5D4594, pickupGlyphTypeOffset_83C87C)
	localDrawable := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	oldType, oldDrawable, oldPlayer := *pickupGlyphType, *localDrawable, LocalClientPlayer_853BB0()
	oldMask, oldCheat := ItemAllowedClassMask_57B370, cheatEquipAll.Load()
	drawable, freeDrawable := alloc.NewHigh(client.Drawable{})
	t.Cleanup(freeDrawable)
	localPlayer, freePlayer := alloc.NewHigh(server.Player{})
	t.Cleanup(freePlayer)
	t.Cleanup(func() {
		*pickupGlyphType, *localDrawable = oldType, oldDrawable
		SetLocalClientPlayer_853BB0(oldPlayer)
		ItemAllowedClassMask_57B370 = oldMask
		CheatEquipAll(oldCheat)
	})

	*pickupGlyphType, *localDrawable = 1, unsafe.Pointer(drawable)
	SetLocalClientPlayer_853BB0(localPlayer)
	CheatEquipAll(false)
	drawable.TypeIDVal, drawable.ObjClass, drawable.ObjSubClass = 0x8000002a, object.ClassArmor, 0x18
	maskCalls := 0
	ItemAllowedClassMask_57B370 = func(itemClass object.Class, itemSubclass object.SubClass, typeIndex int) byte {
		if itemClass != drawable.ObjClass || itemSubclass != drawable.ObjSubClass || typeIndex != int(int32(drawable.TypeIDVal)) {
			t.Errorf("definition lookup arguments %#x, %#x, %#x", itemClass, itemSubclass, typeIndex)
		}
		maskCalls++
		return 1 << player.Wizard
	}
	if got := cfixture.Game5PickupCursorC(nil); got != 0 || maskCalls != 0 {
		t.Fatalf("missing drawable = %d after %d class lookups", got, maskCalls)
	}
	localPlayer.Info().SetPlayerClass(player.Warrior)
	if got := cfixture.Game5PickupCursorC(unsafe.Pointer(drawable)); got != 0 {
		t.Fatalf("warrior pickup cursor = %d, want 0", got)
	}
	localPlayer.Info().SetPlayerClass(player.Wizard)
	if got := cfixture.Game5PickupCursorC(unsafe.Pointer(drawable)); got != 1 || maskCalls != 2 {
		t.Fatalf("wizard pickup cursor = %d after %d class lookups, want 1 after 2 lookups", got, maskCalls)
	}
}

func TestGame5CursorNativeProjectionAndPublicC(t *testing.T) {
	s := npcReflectLegacyServer4E17B0(t)
	s.Map.Init()
	defer func() {
		serverCursorScan.owner = nil
		serverCursorScan.target = nil
	}()
	defer s.Map.Free()
	source := game5HighObject(t, 1)
	source.ObjClass = object.ClassPlayer
	update, freeUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	defer freeUpdate()
	player, freePlayer := alloc.NewHigh(server.Player{})
	defer freePlayer()
	update.Player = player
	source.UpdateData = unsafe.Pointer(update)
	defer func() { source.UpdateData = nil; update.Player = nil }()
	player.SetCursorPos(image.Pt(100, 80))
	if got := cfixture.Game5CursorFindC(source); got != nil {
		t.Fatal("empty native cursor query", got)
	}
	cfixture.Game5CursorScanC(source, &types.Pointf{X: 100, Y: 80}) // Source is excluded before vision lookup.
	obj := game5HighObject(t, 2)
	obj.WorldPosition = types.Ptf(100, 100)
	obj.Elevation = 20
	obj.Shape.Kind = 2
	obj.Shape.Circle.Radius = 10
	for _, tc := range []struct {
		point types.Pointf
		want  bool
	}{
		{types.Ptf(100, 80), true}, {types.Ptf(109, 80), true}, {types.Ptf(110, 80), false},
		{types.Ptf(100, 89), true}, {types.Ptf(100, 90), false}, {types.Ptf(100, 71), true},
		{types.Ptf(100, 70), false}, {types.Ptf(109, 89), false},
	} {
		if got := cursorHitsServerObjectProjection_54B0A6(obj, &tc.point); got != tc.want {
			t.Fatal("projected circle boundary", tc.point, got, tc.want)
		}
	}
	obj.Shape.Kind = 3
	obj.Shape.Box.Width = 20
	obj.Shape.Box.Height = 20
	obj.Shape.Box.Calc()
	center := types.Ptf(100, 80)
	if !cursorHitsServerObjectProjection_54B0A6(obj, &center) {
		t.Fatal("native box projection")
	}
	obj.ObjFlags = 0x20
	cfixture.Game5CursorScanC(obj, &center)
	if serverCursorScan.target != nil {
		t.Fatal("disabled cursor candidate selected")
	}
}
