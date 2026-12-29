package opennox

import (
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptWallGroupsVisitOriginalTargets(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	previousServer := noxServer
	noxServer = world
	t.Cleanup(func() { noxServer = previousServer })
	if world.Walls.InitHigh() == 0 {
		t.Fatal("initialize wall grid")
	}
	t.Cleanup(world.Walls.Free)
	world.Walls.NoWallSounds = true

	var walls []*server.SecretWall
	for _, x := range []int{2, 6, 8} {
		tile := world.Walls.CreateAtGrid(image.Pt(x, 0))
		if tile == nil {
			t.Fatalf("create wall at X=%d", x)
		}
		secret := &server.SecretWall{Wall: tile, GridX: int32(x)}
		tile.AttachSecret(secret, uint16(x))
		walls = append(walls, secret)
	}
	const (
		wallsWithChild = 300
		mixedGroup     = 0x80010001
		repeatedGroup  = 0x80010002
		cyclicGroup    = 12
	)
	registerClassicMapTargetTestGroups(t, world, []classicMapTargetTestGroup{
		{wallsWithChild, server.MapGroupWalls, "walls", []uint32{2, 6}},
		{2, server.MapGroupWalls, "child", []uint32{8}},
		{51, server.MapGroupWaypoints, "waypoints", nil},
		{mixedGroup, server.MapGroupGroups, "mixed", []uint32{51, wallsWithChild}},
		{repeatedGroup, server.MapGroupGroups, "repeated", []uint32{wallsWithChild, 2}},
		{cyclicGroup, server.MapGroupWalls, "cyclic", []uint32{cyclicGroup, 2}},
	})
	for _, test := range []struct {
		name    string
		builtin asm.Builtin
		group   uint32
		start   byte
		want    [3]byte
	}{
		{"wall X also resolves a child group", asm.BuiltinWallGroupOpen, wallsWithChild, server.SecretWallClosed, [3]byte{4, 4, 4}},
		{"first group member can be another kind", asm.BuiltinWallGroupClose, mixedGroup, server.SecretWallOpen, [3]byte{2, 2, 2}},
		{"repeated child toggles again", asm.BuiltinWallGroupToggle, repeatedGroup, server.SecretWallClosed, [3]byte{4, 4, 2}},
		{"self edge leaves other group members reachable", asm.BuiltinWallGroupOpen, cyclicGroup, server.SecretWallClosed, [3]byte{4, 1, 4}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, secret := range walls {
				secret.State = test.start
			}
			runClassicMapTargetBuiltin(t, world, "WallGroupAction", "", test.builtin, 0, test.group)
			for i, secret := range walls {
				if secret.State != test.want[i] {
					t.Errorf("wall at X=%d has state %d, want %d", secret.GridX, secret.State, test.want[i])
				}
			}
		})
	}
}

func TestScriptWallOperationsUseTheirOwnWorld(t *testing.T) {
	world, activeWorld := newClassicMapTargetTestServer(t), newClassicMapTargetTestServer(t)
	previousServer := noxServer
	noxServer = activeWorld
	t.Cleanup(func() { noxServer = previousServer })

	secretGrid, breakableGrid := image.Pt(52, 0), image.Pt(54, 0)
	var secrets [2]*server.SecretWall
	var breakables [2]*server.Wall
	var emissions [2][]sound.ID
	for i, host := range []*Server{world, activeWorld} {
		if host.Walls.InitHigh() == 0 {
			t.Fatal("initialize wall grid")
		}
		t.Cleanup(host.Walls.Free)
		t.Cleanup(host.Walls.ClearBreakable)
		loadTestWallAudio(t, host, sound.SoundSecretWallOpen, sound.SoundSecretWallClose, sound.SoundWallDestroyed)
		host.Audio.OnSound(func(id sound.ID, kind int, obj *server.Object, pos types.Pointf) {
			emissions[i] = append(emissions[i], id)
		})
		host.Audio.Reset()

		tile := host.Walls.CreateAtGrid(secretGrid)
		secrets[i] = &server.SecretWall{Wall: tile, GridX: int32(secretGrid.X), State: server.SecretWallClosed}
		tile.AttachSecret(secrets[i], 10)
		tile = host.Walls.CreateAtGrid(breakableGrid)
		tile.Health, tile.WallFlags, tile.ReplicationID = 20, wall.FlagBreakable, 11
		host.Walls.AddBreakable(tile)
		breakables[i] = tile
	}

	const group = 200
	registerClassicMapTargetTestGroups(t, world, []classicMapTargetTestGroup{
		{group, server.MapGroupWalls, "secret", []uint32{uint32(secretGrid.X)}},
	})
	activeWorld.Walls.NoWallSounds = true
	runClassicMapTargetBuiltin(t, world, "OpenSecret", "", asm.BuiltinWallGroupOpen, 0, group)
	if secrets[0].State != server.SecretWallOpening || secrets[1].State != server.SecretWallClosed {
		t.Errorf("open changed states to %d and %d", secrets[0].State, secrets[1].State)
	}
	if !slices.Equal(emissions[0], []sound.ID{sound.SoundSecretWallOpen}) || len(emissions[1]) != 0 {
		t.Errorf("open sound went to script/active worlds %v", emissions)
	}

	activeWorld.Walls.NoWallSounds = false
	scriptAPI := world.NoxScript()
	scriptAPI.NoWallSound(true)
	handle := scriptAPI.Wall(secretGrid.X, secretGrid.Y)
	if resolved := scriptAPI.WallByHandle(handle); resolved != handle {
		t.Fatal("lookup changed the wall handle")
	}
	if !handle.Toggle() || secrets[0].State != server.SecretWallClosing || secrets[1].State != server.SecretWallClosed {
		t.Errorf("toggle changed states to %d and %d", secrets[0].State, secrets[1].State)
	}
	if !slices.Equal(emissions[0], []sound.ID{sound.SoundSecretWallOpen}) || len(emissions[1]) != 0 {
		t.Errorf("muted toggle changed script/active world sounds to %v", emissions)
	}

	compat := noxScriptImpl{s: world}
	compat.WallAtGrid(breakableGrid).Destroy()
	if breakables[0].Health != 0 || !breakables[0].Flags().Has(wall.FlagBroken) ||
		breakables[1].Health != 20 || breakables[1].Flags().Has(wall.FlagBroken) {
		t.Errorf("break changed script/active walls to health %d/%d, flags %s/%s",
			breakables[0].Health, breakables[1].Health, breakables[0].Flags(), breakables[1].Flags())
	}
	if !slices.Equal(emissions[0], []sound.ID{sound.SoundSecretWallOpen, sound.SoundWallDestroyed}) || len(emissions[1]) != 0 {
		t.Errorf("break changed script/active world sounds to %v", emissions)
	}
}
