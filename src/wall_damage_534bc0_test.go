package opennox

import (
	"encoding/binary"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func loadDamageTestWallDefinition(t *testing.T, s *Server, name string) {
	t.Helper()
	definition := make([]byte, 4)
	definition = append(definition, byte(len(name)))
	definition = append(definition, name...)
	// Wall and material flags, reserved byte, and starting health.
	definition = append(definition, make([]byte, 13)...)
	definition = append(definition, 20)
	appendAlignedZero := func() {
		for len(definition)%8 != 0 {
			definition = append(definition, 0)
		}
		definition = binary.LittleEndian.AppendUint64(definition, 0)
	}
	appendAlignedZero()                         // No brick types.
	definition = append(definition, 0, 0, 0, 1) // Default sounds and variation period.
	for dir := server.WallDirUp; dir <= server.WallDirLeftHalfArrowUp; dir++ {
		appendAlignedZero() // No sprites.
	}
	definition = binary.LittleEndian.AppendUint32(definition, 0x454e4420)

	path := filepath.Join(t.TempDir(), "wall-definition")
	if err := os.WriteFile(path, definition, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := binfile.LoadMemFile(path, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Free()
	if err := s.Walls.ReadWall(file); err != nil {
		t.Fatal(err)
	}
}

func TestQuestWallDamage534BC0AndOcclusion534FC0(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Close)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize the map wall grid")
	}
	t.Cleanup(s.Walls.Free)
	t.Cleanup(s.Walls.ClearBreakable)
	s.Walls.ResetDefs()
	loadDamageTestWallDefinition(t, s, "StoneWall")
	loadDamageTestWallDefinition(t, s, "MagicWallSystemUseOnly")
	s.spells.walls.initializeMagicWallPool_4FF730(s)
	t.Cleanup(s.spells.walls.releaseMagicWallPool_4FF770)

	flags := (noxflags.GameModeQuest | noxflags.GameHost) &^ noxflags.GetGame()
	noxflags.SetGame(flags)
	t.Cleanup(func() { noxflags.UnsetGame(flags) })
	player := &server.Object{ObjClass: object.ClassPlayer}
	projectile := &server.Object{ObjClass: object.ClassMissile, ObjOwner: player}
	target := image.Pt(50, 62)
	stone := s.Walls.CreateAtGrid(target)
	stone.Direction, stone.Health, stone.WallFlags, stone.ReplicationID = byte(server.WallDirCross), 20, wall.FlagBreakable, 17
	s.Walls.AddBreakable(stone)
	if result := s.DamageWallAt_534BC0(target.X, target.Y, 1, 0, projectile); result != 0 || stone.Health != 19 {
		t.Fatalf("ordinary wall after a Quest player hit: broke %d, health %d", result, stone.Health)
	}

	magic := image.Pt(52, 62)
	if s.spells.walls.placeMagicWallSegment_4FFD00(nil, magic.X, magic.Y, byte(server.WallDirCross)) != 1 {
		t.Fatal("cannot place a Quest magic wall")
	}
	monster := &server.Object{ObjClass: object.ClassMonster}
	if result := s.DamageWallAt_534BC0(magic.X, magic.Y, 1, 0, monster); result != 0 {
		t.Fatal("the monster's one-point hit broke a magic wall")
	}
	if tile := s.Walls.GetWallAtGrid(magic); tile == nil || tile.Health != 19 {
		t.Fatal("the monster's one-point hit must leave 19 health")
	}
	if result := s.DamageWallAt_534BC0(magic.X, magic.Y, 1, 0, projectile); result != 1 || s.Walls.GetWallAtGrid(magic) != nil {
		t.Fatalf("player-owned hit must remove the Quest magic wall, got %d", result)
	}

	blocker := image.Pt(48, 62)
	s.Walls.CreateAtGrid(blocker).Direction = byte(server.WallDirCross)
	origin := stone.Pos().Sub(types.Ptf(69, 0))
	bounds := image.Rectangle{Min: target, Max: target}
	if hit := s.DamageWallsInArea_534FC0(bounds, origin, 100, 19, 0, nil); hit || stone.Health != 19 {
		t.Fatalf("wall behind another wall: hit %t, health %d", hit, stone.Health)
	}
	s.Walls.DeleteAtGrid(blocker)
	if hit := s.DamageWallsInArea_534FC0(bounds, origin, 100, 19, 0, nil); !hit || stone.Health != 0 || !stone.WallFlags.Has(wall.FlagBroken) {
		t.Fatalf("visible wall hit: hit %t, health %d, flags %v", hit, stone.Health, stone.WallFlags)
	}
}
