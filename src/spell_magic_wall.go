package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type spellWall struct {
	s         *Server
	alloc     alloc.ClassT[server.MagicWall] // Original allocator slot 00753968.
	list      *server.MagicWall              // Original list head 0075396C.
	lvlLength []int
	saved     []server.MagicWallSave // Original staging count and buffer at 00753970 and 00753978.
}

func (sp *spellWall) createSavedMagicWallSpell_5002D0(playerUnit *server.Object) {
	pl := playerUnit.ControllingPlayer()
	acceptArgs := server.SpellAcceptArg{
		Obj: playerUnit,
		Pos: pl.CursorPos(),
	}
	sp.s.spells.duration.New(spell.SPELL_WALL, playerUnit, playerUnit, playerUnit, &acceptArgs, 3, nil, nil, nil, 0)
}

func (sp *spellWall) Init(srv *Server) {
	sp.s = srv
	sp.saved = nil
	sp.lvlLength = []int{
		7, // def?
		3, // lvl 1
		4, // lvl 2
		5, // lvl 3
		6, // lvl 4
		7, // lvl 5
	}
	sp.alloc = alloc.NewClassT("MagicWall", server.MagicWall{}, (sp.lvlLength[0]*2+1)*common.MaxPlayers)
}

func (sp *spellWall) Free() {
	sp.alloc.Free()
	sp.list = nil
	sp.saved = nil
}

func (sp *spellWall) Reset() {
	sp.alloc.FreeAllObjects()
	sp.list = nil
}

func (sp *spellWall) allocateMagicWall_4FFE80(spell *server.DurSpell, wallTile *server.Wall, overlaysExistingWall uint32, restoreTileIndex byte, restoreDirection byte, restoreVariation byte) *server.MagicWall {
	record := sp.alloc.NewObject()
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
	record.Next = sp.list
	record.Previous = nil
	if sp.list != nil {
		sp.list.Previous = record
	}
	sp.list = record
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
		sp.list = record.Next
	}
	if next := record.Next; next != nil {
		next.Previous = record.Previous
	}
	sp.alloc.FreeObjectFirst(record)
}

func (sp *spellWall) sendMagicWallRestoreOrRemove_4FF900(record *server.MagicWall) {
	for i := 0; i < common.MaxPlayers; i++ {
		if record.ReplicatedPlayers&(1<<i) != 0 {
			if record.OverlaysExistingWall != 0 {
				wallTile := record.Wall
				var buf [6]byte
				buf[0] = byte(netmsg.MSG_CHANGE_OR_ADD_WALL_MAGIC)
				buf[1] = record.RestoreTileIndex
				buf[2] = record.RestoreDirection
				buf[3] = record.RestoreVariation
				buf[4] = wallTile.GridX
				buf[5] = wallTile.GridY
				sp.s.QueueUnsequencedImportantPacket_4E5420(i, buf[:6], nil, 1)
			} else {
				wallTile := record.Wall
				var buf [3]byte
				buf[0] = byte(netmsg.MSG_REMOVE_WALL_MAGIC)
				buf[1] = wallTile.GridX
				buf[2] = wallTile.GridY
				sp.s.QueueUnsequencedImportantPacket_4E5420(i, buf[:3], nil, 1)
			}
		}
	}
}

func (sp *spellWall) applySavedWallDirections_5004D0() {
	for it := sp.list; it != nil; it = it.Next {
		if it.OverlaysExistingWall == 1 {
			it.Wall.Direction = it.RestoreDirection
		}
	}
}

func (sp *spellWall) applyMagicWallDirections_5004F0() {
	for it := sp.list; it != nil; it = it.Next {
		if it.OverlaysExistingWall == 1 {
			it.Wall.Direction = it.OverlayDirection
		}
	}
}

func (sp *spellWall) clearMagicWallRecipientBits_4FF990(bits uint32) {
	for it := sp.list; it != nil; it = it.Next {
		it.ReplicatedPlayers &^= bits
	}
}

func (sp *spellWall) removeMagicWallAt_4FF840(wallTile *server.Wall) {
	it := sp.list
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
	recipientBit := uint32(1) << player.PlayerInd
	for record := sp.list; record != nil; record = record.Next {
		if player.StatusFlags&0x10 != 0 {
			if record.ReplicatedPlayers&recipientBit == 0 {
				wallTile := record.Wall
				var buf [6]byte
				buf[0] = byte(netmsg.MSG_CHANGE_OR_ADD_WALL_MAGIC)
				buf[1] = wallTile.TileIndex
				buf[2] = wallTile.Direction
				buf[3] = wallTile.Variation
				buf[4] = wallTile.GridX
				buf[5] = wallTile.GridY
				sp.s.QueueUnsequencedImportantPacket_4E5420(player.Index(), buf[:6], nil, 1)
				record.ReplicatedPlayers |= recipientBit
			}
		}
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
		sp.saved = nil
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
			sp.saved = append(sp.saved, server.MagicWallSave{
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
		for it := sp.list; it != nil; it = it.Next {
			wallCount++
		}
		if wallCount > 0xff {
			return 0
		}
		file.WriteU8(byte(wallCount))
		for it := sp.list; it != nil; it = it.Next {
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

func (sp *spellWall) associateSavedWalls_5003B0(caster *server.Object) int32 {
	if len(sp.saved) == 0 {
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

	for _, savedWall := range sp.saved {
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
	sp.saved = nil
	return 1
}

// Create corresponds to the original duration spell callback at 004FFA90.
func (sp *spellWall) Create(spl *server.DurSpell) int {
	durationFrames := sp.s.SecToFrames(60 * int(spl.Level+5))
	caster := spl.Caster
	if caster == nil || caster.ObjFlags&0x8020 != 0 {
		return 1
	}
	if !sp.s.MapTraceRayThroughNearbyWindows_5374B0(spl.CastOrigin, spl.AimPos) {
		if !caster.Class().Has(object.ClassPlayer) {
			return 1
		}
		ud := caster.UpdateDataPlayer()
		sp.s.NetInformTextMsg(ud.Player.PlayerIndex(), 0, 2)
		return 1
	}
	dpos := spl.AimPos.Sub(spl.CastOrigin)
	aimAngle := legacy.Nox_xxx_math_509ED0(dpos)
	aimDirection := legacy.Nox_xxx_math_509EA0(aimAngle)
	x1 := int(spl.AimPos.X) / common.GridStep
	y1 := int(spl.AimPos.Y) / common.GridStep
	if ((x1 + y1) & 1) == 1 {
		x1++
	}
	centerX := x1
	centerY := y1
	centerWallDirection := wallDirectionFromAim_4FFA40(aimDirection)
	if sp.placeMagicWallSegment_4FFD00(spl, x1, y1, centerWallDirection) != 0 {
		for i := 0; i < sp.lvlLength[spl.Level]; i++ {
			x1 = stepMagicWallX_4FFEF0(aimDirection, centerX, x1, false)
			y1 = stepMagicWallY_4FFFB0(aimDirection, centerY, y1, false)
			wallDirection := magicWallDirectionAt_4FF9B0(aimDirection, centerX, centerY, x1, y1)
			if sp.placeMagicWallSegment_4FFD00(spl, x1, y1, wallDirection) == 0 {
				break
			}
		}
		x2 := centerX
		y2 := centerY
		for j := 0; j < sp.lvlLength[spl.Level]; j++ {
			x2 = stepMagicWallX_4FFEF0(aimDirection, centerX, x2, true)
			y2 = stepMagicWallY_4FFFB0(aimDirection, centerY, y2, true)
			wallDirection := magicWallDirectionAt_4FF9B0(aimDirection, centerX, centerY, x2, y2)
			if sp.placeMagicWallSegment_4FFD00(spl, x2, y2, wallDirection) == 0 {
				break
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
	wallTile := sp.s.Walls.GetWallAtGrid(image.Pt(x, y))
	if wallTile != nil {
		if sp.s.Walls.IsSysUse(wallTile) || sp.s.Walls.IsInvisible(wallTile) {
			return 0
		}
		if wallTile.WallFlags.HasAny(wall.FlagDoor | wall.FlagSecret | wall.FlagBreakable) {
			return 0
		}
		wallTile.Direction = legacy.WallMergeDirections(wallTile.Direction, dir)
		wallTile.Variation = 0
		sp.allocateMagicWall_4FFE80(spl, wallTile, 1, wallTile.TileIndex, wallTile.Direction, wallTile.Variation)
		return 0
	} else {
		wallTile = sp.s.Walls.CreateAtGrid(image.Pt(x, y))
		if wallTile == nil {
			return 0
		}
		wallTile.TileIndex = byte(sp.s.Walls.MagicWallSystemUseOnlyInd())
		wallTile.Direction = dir
		if int32(dir) == 0 || int32(dir) == 1 {
			wallTile.Variation = uint8(int8(int32(wallTile.GridX) % int32(int16(sp.s.Walls.DefByInd(int(wallTile.TileIndex)).VariationPeriod))))
		} else {
			wallTile.Variation = 0
		}
		wallTile.WallFlags |= wall.FlagBreakable
		wallTile.Health = sp.s.Walls.DefByInd(int(wallTile.TileIndex)).Health
		sp.allocateMagicWall_4FFE80(spl, wallTile, 0, 0, 0, 0)
		return 1
	}
}

// Update corresponds to the original duration spell callback at 00500070.
func (sp *spellWall) Update(spl *server.DurSpell) int {
	return 0
}

// Destroy corresponds to the original duration spell callback at 00500080.
func (sp *spellWall) Destroy(spl *server.DurSpell) {
	var next *server.MagicWall
	for it := sp.list; it != nil; it = next {
		next = it.Next
		if it.Spell == spl {
			sp.removeMagicWall_4FF870(it)
		}
	}
}
