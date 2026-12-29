package opennox

import (
	"image"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/server"
)

func loadTestWallAudio(t *testing.T, s *Server, ids ...sound.ID) {
	t.Helper()
	s.Audio.Init(s.Server)
	t.Cleanup(s.Audio.Free)
	wire := appendAudioU32(nil, uint32(len(ids)))
	for _, id := range ids {
		wire = appendAudioString8(wire, id.String())
		wire = append(wire, make([]byte, 9)...)
		wire = appendAudioString8(wire, "Fixture")
		wire = append(wire, 0)
	}
	path := filepath.Join(t.TempDir(), "wall-audio")
	if err := os.WriteFile(path, wire, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := binfile.LoadMemFile(path, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Free()
	if !s.Audio.ReadAUD(file) {
		t.Fatal("cannot load the wall audio fixture")
	}
}

func TestWallAudioNames_40AF50(t *testing.T) {
	s := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(s.Close)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize the map wall grid")
	}
	t.Cleanup(s.Walls.Free)
	t.Cleanup(s.Walls.ClearBreakable)
	s.Walls.ResetDefs()
	loadTestWallDefinition(t, s, "StoneWall")
	loadTestWallAudio(t, s, sound.SoundLock, sound.SoundSecretWallOpen, sound.SoundSecretWallClose, sound.SoundWallDestroyed)

	type emission struct {
		id  sound.ID
		pos types.Pointf
	}
	var emitted []emission
	s.Audio.OnSound(func(id sound.ID, kind int, obj *server.Object, pos types.Pointf) {
		if kind != 0 || obj != nil {
			t.Errorf("wall sound kind=%d source=%p", kind, obj)
		}
		emitted = append(emitted, emission{id, pos})
	})
	pos := types.Ptf(81.5, -36.25)
	for i, test := range []struct {
		name string
		ids  []sound.ID
	}{
		{"lOcK\x00tail", []sound.ID{sound.SoundLock, sound.SoundLock, sound.SoundLock}},
		{"LocK", nil},
		{"", []sound.ID{sound.SoundSecretWallOpen, sound.SoundSecretWallClose, sound.SoundWallDestroyed}},
	} {
		t.Run(test.name, func(t *testing.T) {
			s.Audio.Reset()
			emitted = nil
			grid := image.Pt(50+2*i, 62)
			tile := s.Walls.CreateAtGrid(grid)
			tile.Health, tile.WallFlags, tile.ReplicationID = 1, wall.FlagBreakable, uint16(i+1)
			s.Walls.AddBreakable(tile)
			def := s.Walls.DefByInd(int(tile.TileIndex))
			for _, name := range [][]byte{def.OpenSoundName[:], def.CloseSoundName[:], def.BreakSoundName[:]} {
				clear(name)
				copy(name, test.name)
			}
			s.PlaySecretWallMotionSound(tile, true, pos)
			s.PlaySecretWallMotionSound(tile, false, pos)
			if got := s.DamageWallAt_534BC0(grid.X, grid.Y, 1, 0, nil); got != 1 {
				t.Fatalf("wall did not break: %d", got)
			}
			var want []emission
			positions := [3]types.Pointf{pos, pos, server.WallDamageCellCenter_534C83(grid)}
			for j, id := range test.ids {
				want = append(want, emission{id, positions[j]})
			}
			if !slices.Equal(emitted, want) {
				t.Errorf("wall sounds = %v, want %v", emitted, want)
			}
		})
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
	loadTestWallDefinition(t, s, "StoneWall")
	loadTestWallDefinition(t, s, "MagicWallSystemUseOnly")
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

func TestWallDamageAreaRetainsSelectedCells534FC0(t *testing.T) {
	s, _ := newMagicWallFixtureServer(t)
	t.Cleanup(s.Walls.ClearBreakable)
	flags := (noxflags.GameModeQuest | noxflags.GameHost) &^ noxflags.GetGame()
	noxflags.SetGame(flags)
	t.Cleanup(func() { noxflags.UnsetGame(flags) })
	player := s.Players.ResetInd(3)
	update := &server.PlayerUpdateData{Player: player}
	player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}

	place := func(cell image.Point, id uint16, health byte) *server.Wall {
		t.Helper()
		tile := s.Walls.CreateAtGrid(cell)
		if tile == nil {
			t.Fatalf("cannot create wall at %v", cell)
		}
		tile.Direction = byte(server.WallDirCross)
		tile.Health, tile.ReplicationID, tile.WallFlags = health, id, wall.FlagBreakable
		s.Walls.AddBreakable(tile)
		return tile
	}
	firstCell, secondCell, lateCell := image.Pt(48, 62), image.Pt(54, 62), image.Pt(50, 64)
	first := place(firstCell, 35, 1)
	second := place(secondCell, 36, 20)
	var late *server.Wall
	s.NetSendPacketXxx = func(index int, packet []byte, related *server.Object, remove, mode int) int {
		want := []byte{byte(netmsg.MSG_DESTROY_WALL), 35, 0}
		if index != player.Index() || !slices.Equal(packet, want) || related != nil ||
			remove != 1 || mode != server.ImportantPacketUnsequenced {
			t.Fatalf("wall destruction packet = %v to %d", packet, index)
		}
		second.Health = 10
		late = place(lateCell, 37, 20)
		return 1
	}
	bounds := image.Rectangle{Min: firstCell, Max: image.Pt(secondCell.X, lateCell.Y)}
	origin := server.WallDamageCellCenter_534C83(image.Pt(51, 57))
	if !s.DamageWallsInArea_534FC0(bounds, origin, 300, 1, object.DamageCrush, nil) {
		t.Fatal("area did not select any walls")
	}
	if !first.WallFlags.Has(wall.FlagBroken) || second.Health != 9 || late == nil || late.Health != 20 {
		t.Fatalf("first wall flags = %v, second health = %d, late wall = %+v", first.WallFlags, second.Health, late)
	}
}
