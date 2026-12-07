package opennox

import (
	"image"
	"testing"

	"github.com/opennox/noxscript/ns/asm"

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
