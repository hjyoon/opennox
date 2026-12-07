package opennox

import (
	"image"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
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

// firstSecretWall_410780 reads the original list head (PE32 offset 0x00F780).
func firstSecretWall_410780() *server.SecretWall {
	return (*server.SecretWall)(legacy.SecretWallListHead_611C3C())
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
		w.closeScriptedSecretWall_512070()
	} else {
		w.openScriptedSecretWall_511F80()
	}
}

func (w *Wall) Toggle() bool {
	w.toggleScriptedSecretWall_512160()
	return w.IsEnabled()
}

// openScriptedSecretWall_511F80 starts motion toward the open state.
// GAME.EXE PE32 file offset 0x111F80.
func (w *Wall) openScriptedSecretWall_511F80() {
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

// closeScriptedSecretWall_512070 starts motion toward the closed state.
// GAME.EXE PE32 file offset 0x112070.
func (w *Wall) closeScriptedSecretWall_512070() {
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

// toggleScriptedSecretWall_512160 reverses the requested direction of motion.
// GAME.EXE PE32 file offset 0x112160.
func (w *Wall) toggleScriptedSecretWall_512160() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	if w.IsEnabled() {
		w.openScriptedSecretWall_511F80()
	} else {
		w.closeScriptedSecretWall_512070()
	}
}

// Destroy forwards the wall's live grid bytes (PE32 +0x05 and +0x06) to
// the break service, as at GAME.EXE 005122C0, PE32 file offset 0x1122C0.
func (w *Wall) Destroy() {
	w.Server().destroyBreakableWall_534DA0(w.GridPos())
}

// SendWallAndDoorState_4DF1E0 initializes map state when the client is ready.
// GAME.EXE PE32 offset 0x0DF1E0.
func (s *Server) SendWallAndDoorState_4DF1E0(recipient int) {
	for it := s.Walls.FirstBreakable(); it != nil; it = it.Next() {
		wl := it.Wall
		if wl.WallFlags.Has(wall.FlagBroken) {
			s.SendDestroyedWall_4DF0A0(wl, recipient)
		}
	}
	seedSecretWallRecipientState_4DF2A0(firstSecretWall_410780(), recipient)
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
