//go:build !server

package opennox

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var topEffectOriginalDrawToken byte

func init() {
	client.RegisterDraw("TopEffectOriginalTest", unsafe.Pointer(&topEffectOriginalDrawToken), client.DrawDataNone, nil)
}

func TestMapOverlayReleaseKeepsOriginalPoolOrder4B8220(t *testing.T) {
	s := server.New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	base := client.NewClient(nil, nil, s)
	t.Cleanup(base.Close)
	t.Cleanup(func() { alloc.FreePtr(base.Viewport().C()) })
	cl := &Client{Client: base}
	for mask := range 8 {
		t.Run(fmt.Sprintf("cached_%03b", mask), func(t *testing.T) {
			base.Objs.Init(3)
			t.Cleanup(base.Objs.Free)
			var markers [3]*client.Drawable
			for i := range markers {
				if mask&(1<<i) != 0 {
					markers[i] = base.Objs.New()
					if markers[i] == nil {
						t.Fatal("could not allocate overlay")
					}
					base.Objs.Count++
				}
			}
			cl.info.flag, cl.info.skull, cl.info.crown = markers[0], markers[1], markers[2]
			cl.freeMapOverlayDrawables_4B8220()
			if cl.info != (clientDrawInfo{}) || base.Objs.Count != 0 {
				t.Fatal("overlay cache or active count remained after map cleanup")
			}
			// The original pushes each record to the front of the pool.
			for _, want := range [3]*client.Drawable{markers[2], markers[1], markers[0]} {
				if want != nil {
					if got := base.Objs.New(); got != want {
						t.Errorf("next pooled drawable = %p, want %p", got, want)
					}
				}
			}
		})
	}
}

func TestCarriedFlagDrawKeepsOriginalPositionAndPayload(t *testing.T) {
	const appearanceWord = 0x1375bde4
	previousSize := videoCanvasSize()
	t.Cleanup(func() { setVideoCanvasSize(previousSize) })
	setVideoCanvasSize(image.Pt(768, 672))
	callback := unsafe.Pointer(&topEffectOriginalDrawToken)
	t.Cleanup(func() { client.BindDrawGo(callback, nil) })
	flag := &client.Drawable{ObjClass: object.ClassFlag, DrawFuncPtr: callback}
	cl := &Client{info: clientDrawInfo{flag: flag}}
	vp := &noxrender.Viewport{Screen: image.Rectangle{Min: image.Pt(-1, 1)}}
	carrier := &client.Drawable{WorldPosition: image.Pt(2048, math.MinInt32+1)}
	var effects [4]byte
	modifiers := [4]unsafe.Pointer{unsafe.Pointer(&effects[0]), unsafe.Pointer(&effects[1]), unsafe.Pointer(&effects[2])}
	var weapons server.EquipWeaponData
	weapons[7] = server.EquipmentData{AppearanceBit: 1, ModifierEffects: modifiers, TrailingWord: appearanceWord}
	weapons[18] = server.EquipmentData{AppearanceBit: 1, ModifierEffects: [4]unsafe.Pointer{unsafe.Pointer(&effects[3])}}

	calls := 0
	client.BindDrawGo(callback, func(canvas *noxrender.Viewport, drawn *client.Drawable) int32 {
		calls++
		if drawn != flag || drawn.Pos() != image.Pt(2062, math.MaxInt32-22) ||
			canvas.Screen != image.Rect(0, 0, 768, 672) || canvas.World.Min != (image.Point{}) || canvas.Size != image.Pt(768, 672) {
			t.Errorf("flag draw at %v with viewport %+v", drawn.Pos(), canvas)
		}
		item := drawn.UnionItem()
		gotModifiers := [4]unsafe.Pointer{item.EffectivenessModifier, item.MaterialModifier, item.FirstEnchantment, item.SecondEnchantment}
		gotWord := uint32(uint16(item.CurrentCharges)) | uint32(uint16(item.MaxCharges))<<16
		if gotModifiers != modifiers || gotWord != appearanceWord {
			t.Errorf("flag payload %v and %#x, want %v and %#x", gotModifiers, gotWord, modifiers, appearanceWord)
		}
		return 1
	})
	cl.DrawFlagOn(vp, carrier, &weapons)
	clear(weapons[:])
	cl.DrawFlagOn(vp, carrier, &weapons)
	if calls != 2 {
		t.Fatalf("flag draw count %d, want 2", calls)
	}
}

func TestMonsterAndNPCTopEffectsMatchGAMEEXE(t *testing.T) {
	data, err := os.ReadFile("testdata/monster_and_npc_top_effects_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		OriginalSHA string         `json:"original_sha256"`
		Entries     map[string]int `json:"entry_counts"`
		Rows        []struct {
			Name    string
			Draw    string
			Buffs   uint32
			Frames  uint16
			Tracked bool
			Events  []string
			Result  int
		}
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.OriginalSHA != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Rows) != 24 || reference.Entries["0x4bc180"] != 12 || reference.Entries["0x4b9050"] != 12 {
		t.Fatal("missing original MonsterDraw and NPCDraw cases")
	}

	const code = 0x1234
	const backgroundWord = 0x0861
	const fillWord = 0x1c23
	gameFlags, gameplayFlags := noxflags.GetGame(), noxflags.GetGamePlay()
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameMapEditor)
	noxflags.UnsetGamePlay(noxflags.GameplayUseTeams)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(gameFlags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(gameplayFlags)
	})
	allyTable := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 0x6F98A8-0x5D4594)), 0x200)
	previousAllies := slices.Clone(allyTable)
	clear(allyTable)
	t.Cleanup(func() { copy(allyTable, previousAllies) })
	oldBackground := legacy.Get_nox_color_black_2650656()
	red := memmap.PtrUint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	oldRed := *red
	legacy.Set_nox_color_black_2650656(backgroundWord<<16 | backgroundWord)
	*red = fillWord<<16 | fillWord
	t.Cleanup(func() {
		legacy.Set_nox_color_black_2650656(oldBackground)
		*red = oldRed
	})

	s := server.New(nil, nil, strman.New())
	t.Cleanup(s.Close)
	s.SetFrame(10)
	s.NPCs.Init()
	if s.NPCs.Allocate_49A300(code) == nil {
		t.Fatal("could not allocate NPC")
	}
	base := client.NewClient(nil, nil, s)
	t.Cleanup(base.Close)
	viewport := base.Viewport()
	t.Cleanup(func() { alloc.FreePtr(viewport.C()) })
	viewport.Screen.Min, viewport.World.Min = image.Pt(7, 11), image.Pt(13, 23)
	base.Objs.Init(4)
	t.Cleanup(base.Objs.Free)
	local, subject, skull, crown := base.Objs.New(), base.Objs.New(), base.Objs.New(), base.Objs.New()
	if local == nil || subject == nil || skull == nil || crown == nil {
		t.Fatal("could not allocate four drawables")
	}
	subject.NetCode32, subject.TypeIDVal = code, 77
	subject.WorldPosition = image.Pt(63, 123)
	playerData := new(client.PlayerDrawData)
	monsterData := new(client.MonsterDrawData)
	var frame noxrender.ImageHandle
	monsterData.Anim[0].Frames[0] = &frame
	monsterData.Anim[0].Kind = client.AnimSlave
	playerData.Anim[0].Naked = &client.PlayerEquipAnimation{Frames: [9]*noxrender.ImageHandle{&frame}}
	playerData.Anim[0].Base.Kind = client.AnimSlave
	local.DrawData, subject.DrawData = unsafe.Pointer(playerData), unsafe.Pointer(monsterData)
	localSlot := memmap.PtrPtr(0x852978, 8)
	previousLocal := *localSlot
	*localSlot = local.C()
	t.Cleanup(func() { *localSlot = previousLocal })

	r := base.Render()
	t.Cleanup(r.Part.Free)
	renderData, freeRenderData := noxrender.NewRenderData()
	t.Cleanup(freeRenderData)
	r.SetData(renderData)
	pixels := noximage.NewImage16(image.Rect(0, 0, 128, 144))
	r.SetPixBuffer(pixels)
	renderData.SetClip(false)
	cl := &Client{Client: base, r: NewNoxRender(r)}
	cl.info.skull, cl.info.crown = skull, crown
	previousClient := noxClient
	noxClient = cl
	t.Cleanup(func() { noxClient = previousClient })

	// The original fixture declares null body images and supplies the cached
	// head-effect callbacks. Check actual Go health-bar pixels around those calls.
	sample := func(y int) uint16 { return pixels.Pix[y*pixels.Stride+57] }
	callback := unsafe.Pointer(&topEffectOriginalDrawToken)
	skull.DrawFuncPtr, crown.DrawFuncPtr = callback, callback
	t.Cleanup(func() { client.BindDrawGo(callback, nil) })
	for _, tc := range reference.Rows {
		t.Run(tc.Name, func(t *testing.T) {
			clear(pixels.Pix)
			legacy.UnregisterAllyHealth_4950C0(code)
			if tc.Tracked && legacy.RegisterAllyHealth_495060(code, 2, 5) == 0 {
				t.Fatal("could not track ally health")
			}
			subject.Buffs = tc.Buffs
			monsterData.Anim[0].FrameCount, playerData.Anim[0].Base.FrameCount = tc.Frames, tc.Frames
			var events []string
			client.BindDrawGo(callback, func(effectViewport *noxrender.Viewport, effect *client.Drawable) int32 {
				if effectViewport != viewport {
					t.Error("NPC effect did not use the active game viewport returned by 00437250")
				}
				if effect.Pos() != image.Pt(57, 61) || sample(96) != 0 {
					t.Errorf("effect position or ordering: pos=%v, health background=%#x", effect.Pos(), sample(96))
				}
				if effect == skull {
					events = append(events, "skull")
				} else if effect == crown {
					events = append(events, "crown")
				} else {
					t.Fatal("unexpected effect drawable")
				}
				return 1
			})
			draw := cl.DrawMonster
			if tc.Draw == "npc" {
				draw = cl.DrawNPC
			}
			if got := draw(viewport, subject); got != tc.Result {
				t.Errorf("draw returned %d, want %d", got, tc.Result)
			}
			if sample(96) == backgroundWord && sample(114) == fillWord {
				events = append(events, "health")
			} else if sample(96) != 0 || sample(114) != 0 {
				t.Errorf("unexpected health bar pixels %#x and %#x", sample(96), sample(114))
			}
			var expected []string
			for _, event := range tc.Events {
				if event != "body" {
					expected = append(expected, event)
				}
			}
			if !slices.Equal(events, expected) {
				t.Errorf("top effects and health = %v, want original %v", events, expected)
			}
		})
	}
}
