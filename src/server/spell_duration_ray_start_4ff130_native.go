package server

type durationRayStartNativeDeps4FF130 struct {
	unitCode      func(*Object) uint32
	sendPacket    func(int32, [7]byte, *Object, int32) int32
	unmarkMinimap func(*Object, uint32)
}

func durationRayStartNative4FF130(
	record *DurSpell,
	deps durationRayStartNativeDeps4FF130,
) {
	DurationRayStart4FF130(record, DurationRayStartHooks4FF130[*DurSpell, *Object]{
		LoadSpell: func(record *DurSpell) uint32 {
			return record.Spell
		},
		LoadLevelLow: func(record *DurSpell) byte {
			return byte(record.Level)
		},
		LoadCaster: func(record *DurSpell) *Object {
			return record.Caster
		},
		LoadDirectionLow: func(object *Object) byte {
			return byte(object.FacingDirection)
		},
		LoadTarget: func(record *DurSpell) *Object {
			return record.Target
		},
		LoadCurrentRayHead: func(record *DurSpell) *DurSpell {
			return record.CurrentRayHead
		},
		LoadNext: func(record *DurSpell) *DurSpell {
			return record.Next
		},
		UnitCode:      deps.unitCode,
		SendPacket:    deps.sendPacket,
		UnmarkMinimap: deps.unmarkMinimap,
	})
}

func durationRayStartServerDeps4FF130(s *Server) durationRayStartNativeDeps4FF130 {
	return durationRayStartNativeDeps4FF130{
		unitCode: func(object *Object) uint32 {
			return uint32(s.GetUnitNetCode(object))
		},
		sendPacket: func(recipient int32, packet [7]byte, related *Object, remove int32) int32 {
			return int32(s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], related, int(remove)))
		},
		unmarkMinimap: s.Players.UnmarkMinimapReasonsForAll_417470,
	}
}

// DurationRayStart4FF130 binds GAME.EXE 004FF130 to native-width duration and
// object pointers. Its retained C export receives the duration record as a
// void pointer; decoded callers whose own storage is still dword-sized remain
// separate ABI restoration targets.
//
//go:noinline
func (s *Server) DurationRayStart4FF130(record *DurSpell) {
	durationRayStartNative4FF130(record, durationRayStartServerDeps4FF130(s))
}

// NetStartDurationRaySpell preserves the historical Go-facing name while
// routing every caller through the restored 004FF130 implementation.
func (s *Server) NetStartDurationRaySpell(record *DurSpell) {
	s.DurationRayStart4FF130(record)
}
