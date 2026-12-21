package opennox

import (
	"image"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

// DamageWallAt_534BC0 applies a hit and reports whether the wall broke.
// GAME.EXE 00534BC0, PE32 offset 0x133BC0.
func (s *Server) DamageWallAt_534BC0(gridX, gridY int, damage int, _ object.DamageType, source *server.Object) int {
	gridPosition := image.Pt(gridX, gridY)
	wallTile := s.Walls.GetWallAtGrid(gridPosition)
	magicWalls := &s.spells.walls
	if magicWalls.damageTileIndex_833E80 == 0 {
		magicWalls.damageTileIndex_833E80 = int32(s.Walls.DefIndByName(magicWallDefinitionName))
	}
	if wallTile == nil || wallTile.WallFlags.Has(wall.FlagBroken) {
		return 0
	}
	if !wallTile.WallFlags.Has(wall.FlagBreakable) {
		s.PlaySolidWallHit_532FE0(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).Material, source)
		return 0
	}

	effectiveDamage := int32(damage)
	// GAME.EXE 00534C35 checks MagicWallSystemUseOnly before following the owner chain.
	if noxflags.HasGame(noxflags.GameModeQuest) && source != nil && int32(wallTile.TileIndex) == magicWalls.damageTileIndex_833E80 {
		if owner := source.FindOwnerChainPlayer(); owner != nil && owner.Class().Has(object.ClassPlayer) {
			effectiveDamage = 99_999_999 // Immediate magic-wall destruction at 00534C4A.
		}
	}
	remainingHealth := int32(wallTile.Health) - effectiveDamage
	if remainingHealth <= 0 {
		return s.destroyBreakableWall_534DA0(gridPosition)
	}

	wallTile.Health = byte(remainingHealth)
	wallCenter := server.WallDamageCellCenter_534C83(gridPosition)
	if brickCount := int(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BrickCount); brickCount != 0 {
		brickIndex := s.Rand.Logic.IntClamp(0, brickCount-1)
		brickType := s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BrickObject(brickIndex)
		if brick := s.NewObjectByTypeID(brickType); brick != nil {
			s.CreateObjectAt(brick, nil, wallCenter)
			force := s.RollWallDebrisForce_534D15(10, 20)
			asObjectS(brick).applyForce(wallCenter, float64(force))
		}
	}
	s.PlayBreakableWallHit_533010(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).Material, source)
	return 0
}

// destroyBreakableWall_534DA0 clears the wall and sends its destruction effects.
// GAME.EXE 00534DA0, PE32 offset 0x133DA0.
func (s *Server) destroyBreakableWall_534DA0(gridPosition image.Point) int {
	wallTile := s.Walls.GetWallAtGrid(gridPosition)
	magicWalls := &s.spells.walls
	if magicWalls.destroyTileIndex_833E84 == 0 {
		magicWalls.destroyTileIndex_833E84 = int32(s.Walls.DefIndByName(magicWallDefinitionName))
	}
	if wallTile == nil || !wallTile.WallFlags.Has(wall.FlagBreakable) || wallTile.WallFlags.Has(wall.FlagBroken) {
		return 0
	}

	wallTile.Health = 0
	wallCenter := server.WallDamageCellCenter_534C83(gridPosition)
	breakSound := sound.ByLegacyName_40AF50(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BreakSound())
	s.Audio.EventPos(breakSound, wallCenter, 0, 0)
	s.SendPointFX_522FF0(netmsg.MSG_FX_SMOKE_BLAST, wallCenter)
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		s.scatterWallDebris_534E61(wallTile, wallCenter)
	}
	// GAME.EXE 00534F6B reads the destruction cache after the effects.
	if int32(wallTile.TileIndex) == magicWalls.destroyTileIndex_833E84 {
		magicWalls.removeMagicWallAt_4FF840(wallTile)
	} else {
		s.Walls.BreakByID(wallTile.ReplicationID)
		s.SendDestroyedWall_4DF0A0(wallTile, server.WallDestroyBroadcastRecipient_4DF0B3)
	}
	return 1
}

// scatterWallDebris_534E61 follows the ordered draws and brick-type cycle at 00534E61.
func (s *Server) scatterWallDebris_534E61(wallTile *server.Wall, wallCenter types.Pointf) {
	brickCount := int(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BrickCount)
	if brickCount == 0 {
		return
	}
	brickIndex := s.Rand.Logic.IntClamp(0, brickCount-1)
	pieces := s.Rand.Logic.IntClamp(3, 6)
	for range pieces {
		brickType := s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BrickObject(brickIndex)
		if brick := s.NewObjectByTypeID(brickType); brick != nil {
			s.CreateObjectAt(brick, nil, s.RollWallDebrisPosition_534EE1(wallCenter))
			force := s.RollWallDebrisForce_534D15(4, 10)
			asObjectS(brick).applyForce(wallCenter, float64(force))
		}
		brickIndex++
		if brickIndex >= int(s.Walls.DefinitionSlot_410D40(int(wallTile.TileIndex)).BrickCount) {
			brickIndex = 0
		}
	}
}

// DamageWallsInArea_534FC0 applies area damage for callers with value inputs.
func (s *Server) DamageWallsInArea_534FC0(gridBounds image.Rectangle, origin types.Pointf, radius float32, damage int, damageType object.DamageType, source *server.Object) bool {
	bounds := ntype.MapRegionBoundsFromRectangle(gridBounds)
	return s.DamageWallsInAreaNative_534FC0(&bounds, &origin, radius, int32(damage), damageType, source)
}

// DamageWallsInAreaNative_534FC0 selects all targets before applying damage in
// grid order. GAME.EXE 00534FC0, PE32 offset 0x134FC0.
func (s *Server) DamageWallsInAreaNative_534FC0(bounds *ntype.MapRegionBounds, origin *types.Pointf, radius float32, damage int32, damageType object.DamageType, source *server.Object) bool {
	var targets [server.WallDamageTargetLimit_5351A8]image.Point
	count := s.SelectWallDamageTargetsNative_534FC0(bounds, origin, radius, source, &targets)
	for _, cell := range targets[:count] {
		s.DamageWallAt_534BC0(cell.X, cell.Y, int(damage), damageType, source)
	}
	return count != 0
}
