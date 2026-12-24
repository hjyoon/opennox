package server

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/sound"
)

// OpenSecretWallOnContact_548100 applies the original unit contact check and
// plays the opening sound from the contacting unit's world.
func (s *Server) OpenSecretWallOnContact_548100(grid image.Point, unit *Object) {
	tile := s.Walls.GetWallAtGrid(grid)
	if tile == nil || !tile.WallFlags.Has(wall.FlagSecret) || !unit.ObjClass.HasAny(object.MaskUnits) {
		return
	}
	secret := tile.Secret()
	if secret == nil || secret.State != SecretWallClosed || secret.Flags&SecretWallFlagOpensOnTouch == 0 {
		return
	}
	secret.State = SecretWallOpening
	secret.SlideProgress = 0
	s.PlaySecretWallMotionSound(tile, true, secret.MotionSoundCenter_548170())
}

type SecretWallMotionRuntime51B5D8 struct {
	FPS                func() uint32
	PlayMotionSound    func(*Wall, bool, types.Pointf)
	QueueCollisionArea func(types.Rectf)
}

// UpdateSecretWallMotion_51B5D8 advances the walls in list order, plays timed
// return sounds, and queues nearby collisions. GAME.EXE PE32 offset 0x11B5D8.
func UpdateSecretWallMotion_51B5D8(first *SecretWall, runtime SecretWallMotionRuntime51B5D8) {
	const returnFlags = SecretWallFlagAutoReturn | SecretWallFlagDefaultOpen
	// 0051B74F uses the previous motion flag for unrecognized states.
	moving := false
	for wall := first; wall != nil; wall = wall.NextWall() {
		switch wall.State {
		case SecretWallClosed:
			moving = false
			if wall.Flags&returnFlags == returnFlags {
				wall.DwellFramesRemaining--
				if wall.DwellFramesRemaining == 0 {
					wall.State = SecretWallOpening
					runtime.PlayMotionSound(wall.Wall, true, wall.timedReturnSoundPosition_51B669())
				}
			}
		case SecretWallClosing:
			wall.SlideProgress--
			if wall.SlideProgress == 0 {
				dwellSeconds := wall.DwellSeconds
				wall.State = SecretWallClosed
				wall.DwellFramesRemaining = dwellSeconds * runtime.FPS()
			}
			moving = true
		case SecretWallOpen:
			moving = false
			if wall.Flags&returnFlags == SecretWallFlagAutoReturn {
				wall.DwellFramesRemaining--
				if wall.DwellFramesRemaining == 0 {
					wall.State = SecretWallClosing
					runtime.PlayMotionSound(wall.Wall, false, wall.timedReturnSoundPosition_51B669())
				}
			}
		case SecretWallOpening:
			wall.SlideProgress++
			if wall.SlideProgress == SecretWallFullyOpenProgress {
				dwellSeconds := wall.DwellSeconds
				wall.State = SecretWallOpen
				wall.DwellFramesRemaining = dwellSeconds * runtime.FPS()
			}
			moving = true
		}
		if moving {
			runtime.QueueCollisionArea(wall.collisionArea_51B753())
		}
	}
}

func secretWallGridCenter(grid int32) float64 {
	return float64(grid*common.GridStep) + 11.5 // Binary32 at GAME.EXE 0x582C5C.
}

// MotionSoundCenter_548170 is the sound position for contact and scripted
// motion. GAME.EXE adds the half-cell offset before the binary32 stores.
func (wall *SecretWall) MotionSoundCenter_548170() types.Pointf {
	return types.Ptf(experienceSpill32TowardZero(secretWallGridCenter(wall.GridX)),
		experienceSpill32TowardZero(secretWallGridCenter(wall.GridY)))
}

func (wall *SecretWall) timedReturnSoundPosition_51B669() types.Pointf {
	// GAME.EXE 0051B67F and 0051B6FD include 11 in the signed integer position.
	return types.Ptf(experienceSpill32TowardZero(float64(wall.GridX*common.GridStep+11)),
		experienceSpill32TowardZero(float64(wall.GridY*common.GridStep+11)))
}

func (wall *SecretWall) collisionArea_51B753() types.Rectf {
	const radius = 42.5 // Binary32 at GAME.EXE 0x583CE0.
	x := secretWallGridCenter(wall.GridX)
	// 0051B791 stores Y before both extent calculations. X stays in the FPU.
	y := float64(experienceSpill32TowardZero(secretWallGridCenter(wall.GridY)))
	return types.Rectf{
		Min: types.Ptf(experienceSpill32TowardZero(x-radius), experienceSpill32TowardZero(y-radius)),
		Max: types.Ptf(experienceSpill32TowardZero(x+radius), experienceSpill32TowardZero(y+radius)),
	}
}

// PlaySecretWallMotionSound looks up the opening or closing sound on the wall
// tile and emits it at the position supplied by the caller.
func (s *Server) PlaySecretWallMotionSound(tile *Wall, opening bool, position types.Pointf) {
	definition := s.Walls.DefinitionSlot_410D40(int(tile.TileIndex))
	var name string
	if opening {
		name = definition.OpenSound()
	} else {
		name = definition.CloseSound()
	}
	s.Audio.EventPos(sound.ByLegacyName_40AF50(name), position, 0, 0)
}
