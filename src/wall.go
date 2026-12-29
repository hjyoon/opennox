package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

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
			list = append(list, s.wallForScript(wl))
		}
	}
	return script.NewWallGroup(id, list...)
}

var _ = [1]struct{}{}[unsafe.Sizeof(server.Wall{})-unsafe.Sizeof(Wall{})]

type Wall server.Wall

func (w *Wall) C() unsafe.Pointer {
	return unsafe.Pointer(w)
}

func (w *Wall) S() *server.Wall {
	return (*server.Wall)(w)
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

// Server returns the active server for an unbound native wall view.
func (w *Wall) Server() *Server {
	return noxServer
}

func (w *Wall) Def() *server.WallDef { return w.Server().wallForScript(w.S()).Def() }

// Enable closes or opens the wall in the active server.
func (w *Wall) Enable(close bool) { w.Server().wallForScript(w.S()).Enable(close) }

func (w *Wall) Toggle() bool { return w.Server().wallForScript(w.S()).Toggle() }

func (w *Wall) Destroy() { w.Server().wallForScript(w.S()).Destroy() }

// scriptWall pairs the native wall view with the world that issued the handle.
type scriptWall struct {
	*Wall
	world *Server
}

func (s *Server) wallForScript(tile *server.Wall) scriptWall {
	return scriptWall{Wall: (*Wall)(tile), world: s}
}

func (w scriptWall) Server() *Server { return w.world }

func (w scriptWall) Def() *server.WallDef {
	if w.Wall == nil {
		return nil
	}
	return w.world.Walls.DefinitionSlot_410D40(int(w.TileIndex))
}

// Enable closes or opens the wall.
func (w scriptWall) Enable(close bool) {
	if close {
		w.closeScriptedSecretWall_512070()
	} else {
		w.openScriptedSecretWall_511F80()
	}
}

func (w scriptWall) Toggle() bool {
	w.toggleScriptedSecretWall_512160()
	return w.IsEnabled()
}

// openScriptedSecretWall_511F80 starts motion toward the open state.
// GAME.EXE PE32 file offset 0x111F80.
func (w scriptWall) openScriptedSecretWall_511F80() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	secret := w.S().Secret()
	if secret == nil {
		return
	}
	if secret.State != server.SecretWallOpen && secret.State != server.SecretWallOpening {
		secret.State = server.SecretWallOpening
		if w.world.Walls.NoWallSounds {
			return
		}
		w.world.PlaySecretWallMotionSound(w.S(), true, secret.MotionSoundCenter_548170())
	}
}

// closeScriptedSecretWall_512070 starts motion toward the closed state.
// GAME.EXE PE32 file offset 0x112070.
func (w scriptWall) closeScriptedSecretWall_512070() {
	if !w.WallFlags.Has(wall.FlagSecret) {
		return
	}
	secret := w.S().Secret()
	if secret == nil {
		return
	}
	if secret.State != server.SecretWallClosed && secret.State != server.SecretWallClosing {
		secret.State = server.SecretWallClosing
		if w.world.Walls.NoWallSounds {
			return
		}
		w.world.PlaySecretWallMotionSound(w.S(), false, secret.MotionSoundCenter_548170())
	}
}

// toggleScriptedSecretWall_512160 reverses the requested direction of motion.
// GAME.EXE PE32 file offset 0x112160.
func (w scriptWall) toggleScriptedSecretWall_512160() {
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
func (w scriptWall) Destroy() {
	w.world.destroyBreakableWall_534DA0(w.GridPos())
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
	seedSecretWallRecipientState_4DF2A0(s.Walls.FirstSecret_410780(), recipient)
	if s == noxServer && legacy.HasActiveVote_5071C0() {
		s.SendVoteActive_507190(recipient, server.VoteIndicatorShown)
	}
	if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeQuest) {
		return
	}
	for door := s.Objs.First(); door != nil; door = door.Next() {
		if door.Class().Has(object.ClassDoor) && door.UpdateDataDoor().QuestUnlockSync != 0 {
			s.SendQuestDoorUnlock_4D6A20(recipient, door)
		}
	}
	if s.Doors.QuestSilverKeySharing_4D72C0() {
		status := byte(s.Doors.QuestSilverKeySharingWord_4D72C0())
		s.SendQuestSilverKeySharingStatus_4D7280(recipient, status)
	}
}
