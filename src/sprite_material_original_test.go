package opennox

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The color-setting sections of 004B8270 and 004B9050 supply these calls.
// The transcript includes raw material words and the distinct poison tests.
func TestSpriteMaterialCallsMatchGAMEEXE(t *testing.T) {
	raw, err := os.ReadFile("testdata/sprite_material_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var transcript struct {
		Executable string
		Colors     [6]uint32
		White      uint32
		Blue       uint32
		Reset      [6][2]uint32
		Cases      []struct {
			Mode, Frame, Buffs, Poison uint32
			Player, NPC                [6][2]uint32
		}
	}
	if err := json.Unmarshal(raw, &transcript); err != nil {
		t.Fatal(err)
	}
	if transcript.Executable != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(transcript.Cases) != 72 {
		t.Fatal("invalid original sprite material transcript")
	}
	mode := memmap.PtrUint32(0x973F18, 0x974860-0x973F18)
	beforeMode := *mode
	beforeWhite, beforeBlue := legacy.Get_nox_color_white_2523948(), legacy.Get_nox_color_blue_2650684()
	t.Cleanup(func() {
		*mode = beforeMode
		legacy.Set_nox_color_white_2523948(beforeWhite)
		legacy.Set_nox_color_blue_2650684(beforeBlue)
	})
	legacy.Set_nox_color_white_2523948(transcript.White)
	legacy.Set_nox_color_blue_2650684(transcript.Blue)

	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	render := new(noxrender.NoxRender)
	data := new(noxrender.RenderData)
	render.SetData(data)
	c := &Client{Client: &client.Client{Server: world}, r: NewNoxRender(render)}

	input := transcript.Colors
	player := server.PlayerUnitColors{
		Skin: input[5], Hair: input[0], Mustache: input[4],
		Goatee: input[1], Beard: input[3], ThirdMaterial: input[2],
	}
	compare := func(row int, label string, calls [6][2]uint32) {
		t.Helper()
		for _, call := range calls {
			slot, want := int(call[0]), call[1]
			if got := data.MaterialPacked(slot); got != want {
				t.Errorf("row %d %s material %d = %#08x, GAME.EXE %#08x", row, label, slot, got, want)
			}
		}
	}
	for index, tc := range transcript.Cases {
		*mode = tc.Mode
		world.SetFrame(tc.Frame)
		drawable := &client.Drawable{Buffs: tc.Buffs}
		*data = noxrender.RenderData{}
		playerStatus := tc.Poison * playerPoisonStatusBit_4B893F
		c.setSpriteBodyMaterials(drawable, playerStatus&playerPoisonStatusBit_4B893F != 0, player.SpriteMaterialPalette())
		compare(index, "player", tc.Player)
		*data = noxrender.RenderData{}
		c.setSpriteBodyMaterials(drawable, tc.Poison == 1, input)
		compare(index, "NPC", tc.NPC)

		retained := data.MaterialPacked(6)
		legacy.ResetSpriteMaterials_4A9A10(data)
		compare(index, "reset", transcript.Reset)
		if got := data.MaterialPacked(6); got != retained {
			t.Errorf("row %d reset changed material 6 from %#08x to %#08x", index, retained, got)
		}
	}
	t.Logf("original sprite palette routes=%d, reset checks=%d", len(transcript.Cases)*2, len(transcript.Cases))
}

func TestDrawPlayerResetsMaterialsOnlyAfterVisiblePath_4B88F9(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	base := client.NewClient(nil, nil, world)
	t.Cleanup(base.Close)
	t.Cleanup(func() { alloc.FreePtr(base.Viewport().C()) })
	base.Objs.Init(1)
	t.Cleanup(base.Objs.Free)
	render := base.Render()
	t.Cleanup(render.Part.Free)
	data := new(noxrender.RenderData)
	render.SetData(data)
	c := &Client{Client: base, r: NewNoxRender(render)}
	player := world.Players.NewRaw(23)
	if player == nil {
		t.Fatal("player allocation failed")
	}
	player.Colors = server.PlayerUnitColors{
		Hair: 0xBEEF7C00, Goatee: 0xFEDC03E0, ThirdMaterial: 0x00007FFF, Skin: 0xDEAD001F,
	}

	localDrawable := memmap.PtrPtr(0x852978, 8)
	beforeDrawable, beforeCode := *localDrawable, legacy.ClientPlayerNetCode()
	beforeClient, beforePlayer := noxClient, legacy.LocalClientPlayer_853BB0()
	beforeWhite, beforeHost := legacy.Get_nox_color_white_2523948(), noxflags.GetGame()&noxflags.GameHost
	noxClient = c
	noxflags.UnsetGame(noxflags.GameHost)
	*localDrawable = nil
	legacy.ClientSetPlayerNetCode(0)
	legacy.SetLocalClientPlayer_853BB0(nil)
	const white = 0xC1237FFF
	legacy.Set_nox_color_white_2523948(white)
	t.Cleanup(func() {
		noxClient = beforeClient
		noxflags.SetGame(beforeHost)
		*localDrawable = beforeDrawable
		legacy.ClientSetPlayerNetCode(beforeCode)
		legacy.SetLocalClientPlayer_853BB0(beforePlayer)
		legacy.Set_nox_color_white_2523948(beforeWhite)
	})

	// A nonnil frame selects the equipment and visibility paths. A nil viewport
	// keeps this test independent of image assets and world lighting.
	drawable := base.Objs.New()
	if drawable == nil {
		t.Fatal("drawable allocation failed")
	}
	frame := noxrender.ImageHandle(drawable.C())
	animation := client.PlayerDrawData{}
	walk := &animation.Anim[server.PlayerAnimWalk]
	walk.Base.FrameCount = 1
	walk.Base.Kind = client.AnimSlave
	walk.Naked = &client.PlayerEquipAnimation{Frames: [9]*noxrender.ImageHandle{&frame}}
	drawable.NetCode32 = 23
	drawable.DrawData = unsafe.Pointer(&animation)
	drawable.AnimationState = server.PlayerAnimWalk
	body := player.Colors.SpriteMaterialPalette()
	const oldSlotZero = 0x438503E0
	for _, buffs := range []uint32{0, 1} {
		*data = noxrender.RenderData{}
		legacy.SetPackedMaterial_4341D0(data, 0, oldSlotZero)
		drawable.Buffs = buffs
		if got := c.DrawPlayer(nil, drawable); got != 1 {
			t.Fatalf("draw with buffs %#x returned %d", buffs, got)
		}
		want := [7]uint32{oldSlotZero, body[0], body[1], body[2], body[3], body[4], body[5]}
		if buffs == 0 {
			for slot := 0; slot < 6; slot++ {
				want[slot] = white
			}
		}
		for slot, expected := range want {
			if got := data.MaterialPacked(slot); got != expected {
				t.Errorf("buffs %#x material %d = %#08x, want %#08x", buffs, slot, got, expected)
			}
		}
	}
	runtime.KeepAlive(&animation)
}
