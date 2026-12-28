package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00500330 allows fifteen records in the staging array at 00753978.
const maxStagedMagicWalls_753978 = 15

const magicWallDefinitionName = "MagicWallSystemUseOnly"

type spellWall struct {
	s                       *Server
	magicWallPool_753968    alloc.ClassT[server.MagicWall]
	activeMagicWalls_75396C *server.MagicWall
	halfSpanByLevel_5BC2F4  []int                  // GAME.EXE PE32 file offset 0x1BC2F4.
	savedMagicWalls_753978  []server.MagicWallSave // Original count at 00753970.
	// GAME.EXE keeps these caches across wall definition and map reloads.
	damageTileIndex_833E80  int32
	destroyTileIndex_833E84 int32
	placementTiles_753A68   struct {
		magic             byte // GAME.EXE 00753A68.
		invisible         byte // GAME.EXE 00753A69.
		invisibleBlocking byte // GAME.EXE 00753A6A.
	}
}

func (sp *spellWall) createSavedMagicWallSpell_5002D0(playerUnit *server.Object) {
	pl := playerUnit.ControllingPlayer()
	acceptArgs := server.SpellAcceptArg{
		Obj: playerUnit,
		Pos: pl.CursorPos(),
	}
	sp.s.spells.duration.New(spell.SPELL_WALL, playerUnit, playerUnit, playerUnit, &acceptArgs, 3, nil, nil, nil, 0)
}

// initializeMagicWallPool_4FF730 allocates the server's magic wall records
// and clears the save staging count. GAME.EXE PE32 offset 0xFF730.
func (sp *spellWall) initializeMagicWallPool_4FF730(gameServer *Server) {
	sp.s = gameServer
	sp.savedMagicWalls_753978 = nil
	sp.halfSpanByLevel_5BC2F4 = []int{7, 3, 4, 5, 6, 7}
	maxWallSpan := sp.halfSpanByLevel_5BC2F4[0]*2 + 1
	sp.magicWallPool_753968 = alloc.NewClassT("MagicWall", server.MagicWall{}, maxWallSpan*common.MaxPlayers)
}

// releaseMagicWallPool_4FF770 frees the pool at session shutdown. GAME.EXE
// clears the allocator, active-list head, and save count at PE32 offset 0xFF770.
func (sp *spellWall) releaseMagicWallPool_4FF770() {
	sp.magicWallPool_753968.Free()
	sp.magicWallPool_753968.Class = nil
	sp.activeMagicWalls_75396C = nil
	sp.savedMagicWalls_753978 = nil
}

// resetMagicWallPoolForMap_4FF790 returns the active records to the pool.
// GAME.EXE PE32 file offset 0xFF790 leaves the staged save records available.
func (sp *spellWall) resetMagicWallPoolForMap_4FF790() {
	sp.magicWallPool_753968.FreeAllObjects()
	sp.activeMagicWalls_75396C = nil
}

func (sp *spellWall) allocateMagicWall_4FFE80(spell *server.DurSpell, wallTile *server.Wall, overlaysExistingWall uint32, restoreTileIndex byte, restoreDirection byte, restoreVariation byte) *server.MagicWall {
	record := sp.magicWallPool_753968.NewObject()
	if record == nil {
		return nil
	}
	record.Wall = wallTile
	record.OverlaysExistingWall = overlaysExistingWall
	record.OverlayDirection = wallTile.Direction
	record.RestoreTileIndex = restoreTileIndex
	record.RestoreDirection = restoreDirection
	record.RestoreVariation = restoreVariation
	record.Spell = spell
	record.ReplicatedPlayers = 0
	record.Next = sp.activeMagicWalls_75396C
	record.Previous = nil
	if sp.activeMagicWalls_75396C != nil {
		sp.activeMagicWalls_75396C.Previous = record
	}
	sp.activeMagicWalls_75396C = record
	return record
}

func (sp *spellWall) removeMagicWall_4FF870(record *server.MagicWall) {
	sp.sendMagicWallRestoreOrRemove_4FF900(record)
	if noxflags.HasGame(noxflags.GameHost) {
		if wallTile := record.Wall; record.OverlaysExistingWall != 0 {
			wallTile.TileIndex = record.RestoreTileIndex
			record.Wall.Direction = record.RestoreDirection
			record.Wall.Variation = record.RestoreVariation
		} else {
			sp.s.Walls.DeleteAtGrid(image.Pt(int(wallTile.GridX), int(wallTile.GridY)))
		}
	}
	if prev := record.Previous; prev != nil {
		prev.Next = record.Next
	} else {
		sp.activeMagicWalls_75396C = record.Next
	}
	if next := record.Next; next != nil {
		next.Previous = record.Previous
	}
	sp.magicWallPool_753968.FreeObjectFirst(record)
}

func (sp *spellWall) sendMagicWallRestoreOrRemove_4FF900(record *server.MagicWall) {
	for playerIndex := range common.MaxPlayers {
		if record.ReplicatedPlayers&(1<<playerIndex) == 0 {
			continue
		}
		if record.OverlaysExistingWall != 0 {
			wallTile := record.Wall
			packet := newMagicWallChangePacket(
				record.RestoreTileIndex, record.RestoreDirection, record.RestoreVariation, wallTile.GridX, wallTile.GridY)
			sp.s.QueueUnsequencedImportantPacket_4E5420(playerIndex, packet[:], nil, 1)
			continue
		}
		wallTile := record.Wall
		packet := newMagicWallRemovePacket(wallTile.GridX, wallTile.GridY)
		sp.s.QueueUnsequencedImportantPacket_4E5420(playerIndex, packet[:], nil, 1)
	}
}

func mapWallSaveHost(world *server.Server) *Server {
	if host := serverHostFromWorld(world); host != nil {
		return host
	}
	if world == nil || noxServer != nil && noxServer.Server == world {
		return noxServer
	}
	return nil
}

// applyWallDirectionsForSave_5004D0 exposes the base directions for map serialization.
// GAME.EXE PE32 file offset 0x1004D0.
func (sp *spellWall) applyWallDirectionsForSave_5004D0() {
	for overlay := sp.activeMagicWalls_75396C; overlay != nil; overlay = overlay.Next {
		if overlay.OverlaysExistingWall == 1 {
			overlay.Wall.Direction = overlay.RestoreDirection
		}
	}
}

// restoreMagicWallDirections_5004F0 reapplies the active overlay directions.
// GAME.EXE PE32 file offset 0x1004F0.
func (sp *spellWall) restoreMagicWallDirections_5004F0() {
	for overlay := sp.activeMagicWalls_75396C; overlay != nil; overlay = overlay.Next {
		if overlay.OverlaysExistingWall == 1 {
			overlay.Wall.Direction = overlay.OverlayDirection
		}
	}
}

// ClearMagicWallRecipientBits_4FF990 clears delivery bits on this match's walls.
func (s *Server) ClearMagicWallRecipientBits_4FF990(bits uint32) {
	s.spells.walls.clearMagicWallRecipientBits_4FF990(bits)
}

func (sp *spellWall) clearMagicWallRecipientBits_4FF990(bits uint32) {
	for it := sp.activeMagicWalls_75396C; it != nil; it = it.Next {
		it.ReplicatedPlayers &^= bits
	}
}

func (sp *spellWall) removeMagicWallAt_4FF840(wallTile *server.Wall) {
	it := sp.activeMagicWalls_75396C
	if it == nil {
		return
	}
	for {
		next := it.Next
		if it.Wall == wallTile {
			sp.removeMagicWall_4FF870(it)
		}
		it = next
		if next == nil {
			break
		}
	}
}

func (sp *spellWall) replicateMagicWallsToPlayer_4FF7B0(player *server.Player) {
	if player.PlayerInd == server.HostPlayerIndex {
		return
	}
	// GAME.EXE 004FF7C5 uses the low five bits of the slot as the shift count.
	recipientBit := uint32(1) << (player.PlayerInd & 31)
	for record := sp.activeMagicWalls_75396C; record != nil; record = record.Next {
		if player.StatusFlags&server.PlayerStatusMapReady == 0 || record.ReplicatedPlayers&recipientBit != 0 {
			continue
		}
		wallTile := record.Wall
		packet := newMagicWallChangePacket(wallTile.TileIndex, wallTile.Direction, wallTile.Variation, wallTile.GridX, wallTile.GridY)
		sp.s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
		record.ReplicatedPlayers |= recipientBit
	}
}

func (sp *spellWall) transferMagicWallSave_5000B0(file *cryptfile.CryptFile, playerUnit *server.Object) int {
	if file.ReadOnly() {
		version, _ := file.ReadU16()
		if version > 1 || int16(version) <= 0 {
			return 0
		}
		wallCount, _ := file.ReadU8()
		if wallCount == 0 {
			return 1
		}
		sp.createSavedMagicWallSpell_5002D0(playerUnit)
		sp.savedMagicWalls_753978 = make([]server.MagicWallSave, 0, min(int(wallCount), maxStagedMagicWalls_753978))
		for i := 0; i < int(wallCount); i++ {
			overlaysExistingWall, _ := file.ReadU32()
			x, _ := file.ReadU8()
			y, _ := file.ReadU8()
			restoreTileIndex, _ := file.ReadU8()
			restoreDirection, _ := file.ReadU8()
			restoreVariation, _ := file.ReadU8()
			tileIndex, _ := file.ReadU8()
			variation, _ := file.ReadU8()
			direction, _ := file.ReadU8()
			health, _ := file.ReadU8()
			// The transfer consumes every record before 00500330 checks the staging count.
			if len(sp.savedMagicWalls_753978) == maxStagedMagicWalls_753978 {
				continue
			}
			sp.savedMagicWalls_753978 = append(sp.savedMagicWalls_753978, server.MagicWallSave{
				GridX: x, GridY: y,
				OverlaysExistingWall: overlaysExistingWall,
				RestoreTileIndex:     restoreTileIndex,
				RestoreDirection:     restoreDirection,
				RestoreVariation:     restoreVariation,
				TileIndex:            tileIndex,
				Variation:            variation,
				Direction:            direction,
				Health:               health,
			})
		}
		return 1
	} else {
		file.WriteU16(1)
		wallCount := 0
		for it := sp.activeMagicWalls_75396C; it != nil; it = it.Next {
			wallCount++
		}
		if wallCount > 0xff {
			return 0
		}
		file.WriteU8(byte(wallCount))
		for it := sp.activeMagicWalls_75396C; it != nil; it = it.Next {
			file.WriteU32(it.OverlaysExistingWall)
			file.WriteU8(it.Wall.GridX)
			file.WriteU8(it.Wall.GridY)
			file.WriteU8(it.RestoreTileIndex)
			file.WriteU8(it.RestoreDirection)
			file.WriteU8(it.RestoreVariation)
			file.WriteU8(it.Wall.TileIndex)
			file.WriteU8(it.Wall.Variation)
			file.WriteU8(it.Wall.Direction)
			file.WriteU8(it.Wall.Health)
		}
		return 1
	}
}

var _ = [1]struct{}{}[16-unsafe.Sizeof(server.MagicWallSave{})]

// associateSavedWalls_5003B0 binds loaded wall tiles to the caster's active
// wall spell. The original server tick calls it for the host at 004D2D59.
func (sp *spellWall) associateSavedWalls_5003B0(caster *server.Object) int32 {
	if len(sp.savedMagicWalls_753978) == 0 {
		return 1
	}
	var wallSpell *server.DurSpell
	for it := sp.s.Spells.Dur.ListHead_753954; it != nil; it = it.Next {
		if spell.ID(it.Spell) == spell.SPELL_WALL && it.Caster == caster && it.StateFlags&server.DurationSpellPendingRemoval == 0 {
			wallSpell = it
			break
		}
	}
	if wallSpell == nil {
		return 0
	}
	wallSpell.Create = legacy.SpellWallCreatePointer_4FFA90()
	wallSpell.Update = legacy.SpellWallUpdatePointer_500070()
	wallSpell.Destroy = legacy.SpellWallDestroyPointer_500080()
	wallSpell.Target = nil

	for _, savedWall := range sp.savedMagicWalls_753978 {
		wallTile := sp.s.Walls.GetWallAtGrid(image.Pt(int(savedWall.GridX), int(savedWall.GridY)))
		if wallTile != nil {
			wallTile.Direction = savedWall.Direction
		} else {
			wallTile = sp.s.Walls.CreateAtGrid(image.Pt(int(savedWall.GridX), int(savedWall.GridY)))
			if wallTile == nil {
				return 0
			}
			wallTile.WallFlags |= wall.FlagBreakable
			wallTile.TileIndex = savedWall.TileIndex
			wallTile.Variation = savedWall.Variation
			wallTile.Direction = savedWall.Direction
			wallTile.Health = savedWall.Health
		}
		sp.allocateMagicWall_4FFE80(wallSpell, wallTile, savedWall.OverlaysExistingWall, savedWall.RestoreTileIndex, savedWall.RestoreDirection, savedWall.RestoreVariation)
	}
	sp.savedMagicWalls_753978 = nil
	return 1
}

// Create corresponds to the original duration spell callback at 004FFA90.
func (sp *spellWall) Create(spl *server.DurSpell) int {
	durationFrames := sp.s.SecToFrames(60 * int(spl.Level+5))
	caster := spl.Caster
	if caster == nil || caster.ObjFlags&0x8020 != 0 {
		return 1
	}
	origin, aim := spl.CastOrigin, spl.AimPos
	if !sp.s.MapTraceRayThroughNearbyWindows_5374B0(origin, aim) {
		if !caster.Class().Has(object.ClassPlayer) {
			return 1
		}
		ud := caster.UpdateDataPlayer()
		sp.s.NetInformTextMsg(ud.Player.PlayerIndex(), 0, 2)
		return 1
	}
	// GAME.EXE 004FFB3F and 004FFB4B spill both deltas toward zero before the angle lookup.
	aimAngle := server.ScriptSpellAimDirection_514F67(origin, aim)
	aimDirection := int(server.DirectionOctant509EA0(int32(aimAngle)))
	centerX := int(server.X87TruncateSignedQwordLow_566DCC(float64(spl.AimPos.X)) / common.GridStep)
	centerY := int(server.X87TruncateSignedQwordLow_566DCC(float64(spl.AimPos.Y)) / common.GridStep)
	if (centerX+centerY)&1 != 0 {
		centerX++
	}
	centerWallDirection := wallDirectionFromAim_4FFA40(aimDirection)
	if sp.placeMagicWallSegment_4FFD00(spl, centerX, centerY, centerWallDirection) != 0 {
		for _, oppositeSide := range [2]bool{false, true} {
			x, y := centerX, centerY
			for i := 0; i < sp.halfSpanByLevel_5BC2F4[spl.Level]; i++ {
				// GAME.EXE 004FFBF7/004FFC14 and 004FFC87/004FFC99 keep the low coordinate byte.
				x = int(byte(stepMagicWallX_4FFEF0(aimDirection, centerX, x, oppositeSide)))
				y = int(byte(stepMagicWallY_4FFFB0(aimDirection, centerY, y, oppositeSide)))
				wallDirection := magicWallDirectionAt_4FF9B0(aimDirection, centerX, centerY, x, y)
				if sp.placeMagicWallSegment_4FFD00(spl, x, y, wallDirection) == 0 {
					break
				}
			}
		}
	}
	spl.ExpirationFrame = sp.s.Frame() + durationFrames
	return 0
}

func magicWallDirectionAt_4FF9B0(aimDirection int, centerX, centerY, cellX, cellY int) byte {
	dir := wallDirectionFromAim_4FFA40(aimDirection)
	switch aimDirection {
	case 1:
		if cellY != centerY {
			dir = wallDirectionFromAim_4FFA40(7)
		}
	case 7:
		if cellY != centerY {
			dir = wallDirectionFromAim_4FFA40(1)
		}
	case 3:
		if cellX != centerX {
			dir = wallDirectionFromAim_4FFA40(5)
		}
	default:
		if aimDirection == 5 && cellX != centerX {
			dir = wallDirectionFromAim_4FFA40(3)
		}
	}
	return dir
}

func wallDirectionFromAim_4FFA40(aimDirection int) byte {
	switch aimDirection {
	case 1:
		return 7
	case 2, 6:
		return 1
	case 3:
		return 8
	case 5:
		return 10
	case 7:
		return 9
	default:
		return 0
	}
}

func stepMagicWallX_4FFEF0(aimDirection int, centerX, cellX int, oppositeSide bool) int {
	if !oppositeSide {
		switch aimDirection {
		case 0, 1, 2:
			return cellX + 1
		case 6, 7, 8:
			return cellX - 1
		case 3:
			if cellX != centerX {
				return cellX - 1
			}
			return cellX + 1
		case 5:
			if cellX == centerX {
				return cellX - 1
			}
			return cellX + 1
		default:
			return cellX
		}
	}
	switch aimDirection {
	case 0, 1, 2:
		return cellX - 1
	case 6, 7, 8:
		return cellX + 1
	case 3:
		if cellX != centerX {
			return cellX - 1
		}
		return cellX + 1
	case 5:
		if cellX == centerX {
			return cellX - 1
		}
		return cellX + 1
	default:
		return cellX
	}
}
func stepMagicWallY_4FFFB0(aimDirection int, centerY, cellY int, oppositeSide bool) int {
	if !oppositeSide {
		switch aimDirection {
		case 0, 3, 6:
			return cellY - 1
		case 2, 5, 8:
			return cellY + 1
		case 1:
			if cellY != centerY {
				return cellY + 1
			}
			return cellY - 1
		case 7:
			if cellY != centerY {
				return cellY - 1
			}
			return cellY + 1
		default:
			return cellY
		}
	}
	switch aimDirection {
	case 0, 3, 6:
		return cellY + 1
	case 2, 5, 8:
		return cellY - 1
	case 1:
		if cellY != centerY {
			return cellY + 1
		}
		return cellY - 1
	case 7:
		if cellY != centerY {
			return cellY - 1
		}
		return cellY + 1
	default:
		return cellY
	}
}

func (sp *spellWall) placeMagicWallSegment_4FFD00(spl *server.DurSpell, x, y int, dir uint8) int32 {
	walls := &sp.s.Walls
	tiles := &sp.placementTiles_753A68
	if tiles.magic == 0 {
		// GAME.EXE 004FFD03–004FFD49 resolves all three indexes when the magic tile is zero.
		tiles.magic = byte(walls.DefIndByName(magicWallDefinitionName))
		tiles.invisible = byte(walls.DefIndByName("InvisibleWallSet"))
		tiles.invisibleBlocking = byte(walls.DefIndByName("InvisibleBlockingWallSet"))
	}
	grid := image.Pt(x, y)
	if wallTile := walls.GetWallAtGrid(grid); wallTile != nil {
		if tile := wallTile.TileIndex; tile == tiles.magic || tile == tiles.invisible || tile == tiles.invisibleBlocking {
			return 0
		}
		if wallTile.WallFlags.HasAny(wall.FlagDoor | wall.FlagSecret | wall.FlagBreakable) {
			return 0
		}
		// GAME.EXE 004FFDB0–004FFDC1 saves the base shape before merging the segment.
		restoreTile, restoreDirection, restoreVariation := wallTile.TileIndex, wallTile.Direction, wallTile.Variation
		wallTile.Direction = legacy.WallMergeDirections(restoreDirection, dir)
		wallTile.Variation = 0
		sp.allocateMagicWall_4FFE80(spl, wallTile, 1, restoreTile, restoreDirection, restoreVariation)
		return 0
	}
	wallTile := walls.CreateAtGrid(grid)
	if wallTile == nil {
		return 0
	}
	wallTile.TileIndex = tiles.magic
	wallTile.Direction = dir
	definition := walls.DefinitionSlot_410D40(int(wallTile.TileIndex))
	if dir == byte(server.WallDirUp) || dir == byte(server.WallDirDown) {
		wallTile.Variation = wallTile.GridX % definition.VariationPeriod
	} else {
		wallTile.Variation = 0
	}
	wallTile.WallFlags |= wall.FlagBreakable
	wallTile.Health = definition.Health
	sp.allocateMagicWall_4FFE80(spl, wallTile, 0, 0, 0, 0)
	return 1
}

// Update corresponds to the original duration spell callback at 00500070.
func (sp *spellWall) Update(spl *server.DurSpell) int {
	return 0
}

// Destroy corresponds to the original duration spell callback at 00500080.
func (sp *spellWall) Destroy(spl *server.DurSpell) {
	var next *server.MagicWall
	for it := sp.activeMagicWalls_75396C; it != nil; it = next {
		next = it.Next
		if it.Spell == spl {
			sp.removeMagicWall_4FF870(it)
		}
	}
}
