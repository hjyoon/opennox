package opennox

import (
	"image"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func selectMapgenWallDefinition_526CA0(wallName string) int {
	s := noxServer
	wallName = strings.ToUpper(wallName)
	found := false
	wdefs := s.Walls.Defs()
	for i := range wdefs {
		definitionName := strings.ToUpper(wdefs[i].Name())
		if definitionName == wallName {
			*memmap.PtrUint32(0x973F18, 35948) = uint32(i)
			found = true
		}
	}
	if wallName == "NONE" {
		*memmap.PtrUint32(0x973F18, 35948) = math.MaxUint8
		return 1
	}
	if found {
		return 1
	}
	*memmap.PtrUint32(0x973F18, 35948) = 0
	return 0
}

func asWallS(p *server.Wall) *Wall {
	return (*Wall)(unsafe.Pointer(p))
}

func (s *Server) getWallGroupByID(id string) *script.WallGroup {
	g := s.MapGroups.GroupByID(id, server.MapGroupWalls)
	if g == nil {
		return nil
	}
	// may contain map name, so we load it again
	id = g.ID()
	var list []script.Wall
	for it := g.First(); it != nil; it = it.Next() {
		if wl := s.Walls.GetWallAtGrid(image.Point{
			X: it.IndexOrWallX(),
			Y: it.WallGridY(),
		}); wl != nil {
			list = append(list, asWallS(wl))
		}
	}
	return script.NewWallGroup(id, list...)
}

func nox_xxx_wallSecretGetFirstWall_410780() *server.SecretWall {
	return (*server.SecretWall)(legacy.SecretWallListHead_611C3C())
}

func nox_xxx_wallSecretNext_410790(p *server.SecretWall) *server.SecretWall {
	return p.NextWall()
}

var _ = [1]struct{}{}[unsafe.Sizeof(server.Wall{})-unsafe.Sizeof(Wall{})]

type Wall server.Wall

func (w *Wall) C() unsafe.Pointer {
	return unsafe.Pointer(w)
}

func (w *Wall) S() *server.Wall {
	if w == nil {
		return nil
	}
	return (*server.Wall)(unsafe.Pointer(w))
}

func (w *Wall) String() string {
	return w.S().String()
}

func (w *Wall) WallScriptID() int {
	return w.S().WallScriptID()
}

func (w *Wall) ScriptID() int {
	return w.S().ScriptID()
}

func (w *Wall) GridPos() image.Point {
	return w.S().GridPos()
}

func (w *Wall) Pos() types.Pointf {
	return w.S().Pos()
}

// IsEnabled checks if the wall is closed.
func (w *Wall) IsEnabled() bool {
	return w.S().IsEnabled()
}

func (w *Wall) Flags() wall.Flags {
	return w.S().Flags()
}

func (w *Wall) Server() *Server {
	return noxServer // TODO
}

func (w *Wall) Def() *server.WallDef {
	if w == nil {
		return nil
	}
	return w.Server().Walls.DefByInd(int(w.TileIndex))
}

// Enable or disable (close or open) the wall.
func (w *Wall) Enable(close bool) {
	if close {
		w.close()
	} else {
		w.open()
	}
}

func (w *Wall) Toggle() bool {
	w.toggle()
	return w.IsEnabled()
}

// open starts the scripted opening at GAME.EXE 00511F80, PE32 offset 0x111F80.
func (w *Wall) open() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	secret := w.S().Secret()
	if secret == nil {
		return
	}
	if secret.State != server.SecretWallOpen && secret.State != server.SecretWallOpening {
		secret.State = server.SecretWallOpening
		s := w.Server()
		if s.Walls.NoWallSounds {
			return
		}
		s.PlaySecretWallMotionSound(w.S(), true, secret.MotionSoundCenter_548170())
	}
}

// close starts the scripted closing at GAME.EXE 00512070, PE32 offset 0x112070.
func (w *Wall) close() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	secret := w.S().Secret()
	if secret == nil {
		return
	}
	if secret.State != server.SecretWallClosed && secret.State != server.SecretWallClosing {
		secret.State = server.SecretWallClosing
		s := w.Server()
		if s.Walls.NoWallSounds {
			return
		}
		s.PlaySecretWallMotionSound(w.S(), false, secret.MotionSoundCenter_548170())
	}
}

// toggle reverses the scripted wall motion at GAME.EXE 00512160, PE32 offset 0x112160.
func (w *Wall) toggle() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	if w.IsEnabled() {
		w.open()
	} else {
		w.close()
	}
}

// Destroy (break) the wall.
func (w *Wall) Destroy() {
	w.Server().destroyBreakableWall_534DA0(w.GridPos())
}

func (s *Server) DamageWallsInArea_534FC0(gridBounds image.Rectangle, origin types.Pointf, radius float32, damage int, damageType object.DamageType, source *server.Object) bool {
	var (
		cos, sin  float32
		wallCells [32]image.Point
	)
	attackDirection := 0
	directionalAttack := false
	if source != nil {
		if source.Class().HasAny(object.MaskUnits) {
			attackDirection = int(source.FacingDirection)
			directionalAttack = true
		} else {
			if !source.Class().HasAny(0x1001000) {
				goto scanWallCells
			}
			holder := source.InvHolder
			if holder == nil {
				goto scanWallCells
			}
			attackDirection = int(holder.FacingDirection)
			directionalAttack = true
		}
		cos, sin = server.SinCosDir(byte(attackDirection))
	}
scanWallCells:
	gridYIndex := gridBounds.Min.Y
	gridY := int32(gridYIndex)
	radiusSquared := radius * radius
	wallCount := 0
	selectedCount := 0
	for gridYIndex <= gridBounds.Max.Y {
		gridXIndex := gridBounds.Min.X
		gridX := int32(gridXIndex)
		if gridBounds.Min.X <= gridBounds.Max.X {
			remainingCells := wallCells[wallCount:]
			for gridXIndex <= gridBounds.Max.X {
				if s.Walls.GetWallAtGrid(image.Pt(gridXIndex, gridYIndex)) != nil {
					damageCenter := func() types.Pointf {
						if directionalAttack {
							return source.WorldPosition
						}
						return origin
					}()
					gridX64 := float64(gridX)
					gridX32 := float32(gridX64)
					offsetX := float32(gridX64*23.0 + 11.5 - float64(damageCenter.X))
					gridY64 := float64(gridY)
					gridY32 := float32(gridY64)
					offsetY64 := gridY64*23.0 + 11.5 - float64(damageCenter.Y)
					offsetY := float32(offsetY64)
					distanceSquared64 := offsetY64*float64(offsetY) + float64(offsetX*offsetX)
					distanceSquared := float32(distanceSquared64)
					if distanceSquared64 < float64(radiusSquared) {
						if !directionalAttack || float64(distanceSquared) <= 0.0 || (func() bool {
							roundedDistance := math.Sqrt(float64(distanceSquared)) + 0.5
							normalizedX := float32(float64(offsetX) / roundedDistance)
							return float64(offsetY)/roundedDistance*float64(sin)+float64(normalizedX*cos) > 0.5
						}()) {
							var wallCenter types.Pointf
							wallCenter.X = float32(float64(gridX32)*23.0 + 11.5)
							wallCenter.Y = float32(float64(gridY32)*23.0 + 11.5)
							var blockingCell image.Point
							if (s.MapTraceRayAt(origin, wallCenter, nil, &blockingCell, server.MapTraceIncludeDoors) || blockingCell.X == gridXIndex && blockingCell.Y == gridYIndex) && selectedCount < 32 {
								remainingCells[0].X = gridXIndex
								remainingCells[0].Y = gridYIndex
								selectedCount++
								remainingCells = remainingCells[1:]
							}
						}
					}
				}
				gridXIndex++
				gridX = int32(gridXIndex)
			}
			wallCount = selectedCount
			source = source
			gridBounds = gridBounds
		}
		gridYIndex++
		gridY = int32(gridYIndex)
	}
	if wallCount <= 0 {
		return wallCount > 0
	}
	selectedCells := wallCells[:]
	for {
		s.DamageWallAt_534BC0(selectedCells[0].X, selectedCells[0].Y, damage, damageType, source)
		selectedCells = selectedCells[1:]
		wallCount--
		if wallCount == 0 {
			break
		}
		source = source
	}
	wallCount = selectedCount
	return wallCount > 0
}
func (s *Server) DamageWallAt_534BC0(gridX, gridY int, damage int, damageType object.DamageType, source *server.Object) int {
	wallTile := s.Walls.GetWallAtGrid(image.Pt(gridX, gridY))
	if wallTile == nil {
		return 0
	}
	if wallTile.WallFlags.Has(wall.FlagBroken) {
		return 0
	}
	if !wallTile.WallFlags.Has(wall.FlagBreakable) {
		s.PlaySolidWallHit_532FE0(s.Walls.DefByInd(int(wallTile.TileIndex)).Material, source)
		return 0
	}
	var (
		ownerPlayer     *server.Object
		effectiveDamage int
	)
	if !noxflags.HasGame(4096) || source == nil || s.Walls.IsSysUse(wallTile) || (func() *server.Object {
		ownerPlayer = source.FindOwnerChainPlayer()
		return ownerPlayer
	}()) == nil || (func() bool {
		effectiveDamage = 99999999
		return (int32(*(*uint8)(unsafe.Add(unsafe.Pointer(ownerPlayer), 8))) & 4) == 0
	}()) {
		effectiveDamage = damage
	}
	if int(wallTile.Health)-effectiveDamage <= 0 {
		return s.destroyBreakableWall_534DA0(image.Pt(gridX, gridY))
	}
	remainingHealth := uint8(int8(int(wallTile.Health) - effectiveDamage))
	definitionIndex := int(wallTile.TileIndex)
	wallTile.Health = remainingHealth
	var wallCenter types.Pointf
	wallCenter.X = float32(float64(gridX)*23.0 + 11.5)
	wallCenter.Y = float32(float64(gridY)*23.0 + 11.5)
	if brickCount := int(s.Walls.DefByInd(definitionIndex).BrickCount); brickCount != 0 {
		brickIndex := s.Rand.Logic.IntClamp(0, brickCount-1)
		brickTypeName := s.Walls.DefByInd(int(wallTile.TileIndex)).BrickObject(brickIndex)
		brick := s.NewObjectByTypeID(brickTypeName)
		if brick != nil {
			s.CreateObjectAt(brick, nil, wallCenter)
			force := float64(s.Rand.Logic.FloatClamp(10.0, 20.0))
			asObjectS(brick).applyForce(wallCenter, force)
		}
	}
	s.PlayBreakableWallHit_533010(s.Walls.DefByInd(int(wallTile.TileIndex)).Material, source)
	return 0
}
func (s *Server) SendWallAndDoorState_4DF1E0(recipient int) {
	for it := s.Walls.FirstBreakable(); it != nil; it = it.Next() {
		wl := it.Wall
		if wl.WallFlags.Has(wall.FlagBroken) {
			s.SendDestroyedWall_4DF0A0(wl, recipient)
		}
	}
	markSecretWallStateForPlayer_4DF2A0(int8(recipient))
	if legacy.HasActiveVote_5071C0() {
		s.SendVoteActive_507190(recipient, server.VoteIndicatorShown)
	}
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	for it := s.Objs.First(); it != nil; it = it.Next() {
		if it.Class().Has(object.ClassDoor) && *(*byte)(unsafe.Add(it.UpdateData, 48)) != 0 {
			s.SendQuestDoorUnlock_4D6A20(recipient, it)
		}
	}
	if s.Doors.QuestSilverKeySharing_4D72C0() {
		keySharing := s.Doors.QuestSilverKeySharing_4D72C0()
		s.SendQuestSilverKeySharing_4D7280(recipient, keySharing)
	}
}
func markSecretWallStateForPlayer_4DF2A0(recipient int8) {
	recipientBit := int32(1) << recipient
	for it := nox_xxx_wallSecretGetFirstWall_410780(); it != nil; it = nox_xxx_wallSecretNext_410790(it) {
		if it.Flags&8 != 0 {
			it.OpenStateRecipientMask |= uint32(recipientBit)
		} else {
			it.OpenStateRecipientMask &^= uint32(recipientBit)
		}
	}
}
func (s *Server) destroyBreakableWall_534DA0(gridPosition image.Point) int {
	wl := s.Walls.GetWallAtGrid(gridPosition)
	if wl == nil {
		return 0
	}
	if !wl.WallFlags.Has(wall.FlagBreakable) || wl.WallFlags.Has(wall.FlagBroken) {
		return 0
	}
	wl.Health = 0
	var pos types.Pointf
	pos.X = float32(float64(gridPosition.X)*23.0 + 11.5)
	pos.Y = float32(float64(gridPosition.Y)*23.0 + 11.5)
	breakSoundName := s.Walls.DefByInd(int(wl.TileIndex)).BreakSound()
	breakSound := sound.ByName(breakSoundName)
	s.Audio.EventPos(breakSound, pos, 0, 0)
	s.SendPointFX_522FF0(netmsg.MSG_FX_SMOKE_BLAST, pos)
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		if bricks := s.Walls.DefByInd(int(wl.TileIndex)).BrickCount; bricks != 0 {
			brick := byte(s.Rand.Logic.IntClamp(0, int(bricks)-1))
			cnt := s.Rand.Logic.IntClamp(3, 6)
			for i := 0; i < cnt; i++ {
				typID := s.Walls.DefByInd(int(wl.TileIndex)).BrickObject(int(brick))
				if b := s.NewObjectByTypeID(typID); b != nil {
					y := float32(s.Rand.Logic.FloatClamp(-2.0, 2.0) + float64(pos.Y))
					x := float32(s.Rand.Logic.FloatClamp(-2.0, 2.0) + float64(pos.X))
					s.CreateObjectAt(b, nil, types.Pointf{X: x, Y: y})
					force := float64(s.Rand.Logic.FloatClamp(4.0, 10.0))
					asObjectS(b).applyForce(pos, force)
				}
				brick++
				if brick >= bricks {
					brick = 0
				}
			}
		}
	}
	if s.Walls.IsSysUse(wl) {
		s.spells.walls.removeMagicWallAt_4FF840(wl)
	} else {
		s.Walls.BreakByID(wl.ReplicationID)
		s.SendDestroyedWall_4DF0A0(wl, 32)
	}
	return 1
}
