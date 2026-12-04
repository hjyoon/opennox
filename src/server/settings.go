package server

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type Settings3 struct {
	Words [5]uint32 // PE32 offset 0. Five DWORDs in the spell allowance mask.
}

const SettingsMapNameSize = 9

// Settings2 retains the map rule record used by GAME.EXE 0057AAA0 and 00554040.
type Settings2 struct {
	MapAndServerName  [24]byte  // PE32 offset 0. Map name followed by server name.
	AllowedSpellMask  Settings3 // PE32 offset 24.
	AllowedWeaponMask [4]byte   // PE32 offset 44.
	AllowedArmorMask  uint32    // PE32 offset 48.
	GameFlags         uint16    // PE32 offset 52.
	ScoreLimit        uint16    // PE32 offset 54.
	TimeLimitMinutes  uint8     // PE32 offset 56.
	NewGame           uint8     // PE32 offset 57. New Game selection in server options.
}

func (s *Settings2) MapName() string {
	return alloc.GoStringS(s.MapAndServerName[:SettingsMapNameSize])
}

func (s *Settings2) SetMapName(name string) {
	alloc.StrCopy(s.MapAndServerName[:SettingsMapNameSize], name)
}

type ServerFlags byte

func (f ServerFlags) Has(f2 ServerFlags) bool {
	return f&f2 != 0
}

const (
	ServerNoWarrior  = ServerFlags(0x1)
	ServerNoWizard   = ServerFlags(0x2)
	ServerNoConjurer = ServerFlags(0x4)
	ServerFlag3      = ServerFlags(0x8)
	ServerClosed     = ServerFlags(0x10)
	ServerPrivate    = ServerFlags(0x20)
	ServerFlag6      = ServerFlags(0x40)
	ServerFlag7      = ServerFlags(0x80)
)

const (
	ServerRestrictClasses = ServerNoWarrior | ServerNoWizard | ServerNoConjurer
)

type ServerFlags2 byte

func (f ServerFlags2) Has(f2 ServerFlags2) bool {
	return f&f2 != 0
}

const (
	Server2Flag0      = ServerFlags2(0x1)
	Server2Flag1      = ServerFlags2(0x2)
	Server2Flag2      = ServerFlags2(0x4)
	Server2Flag3      = ServerFlags2(0x8)
	Server2Flag4      = ServerFlags2(0x10)
	Server2Flag5      = ServerFlags2(0x20)
	Server2Flag6      = ServerFlags2(0x40)
	ServerLimitMaxRes = ServerFlags2(0x80)
)

// Settings retains the published PE32 server record at 0062F0D0 (GAME.EXE 00416640).
type Settings struct {
	Field0                   uint32       // 0, 0
	Field4                   uint32       // 1, 4
	Field8                   uint32       // 2, 8
	Field12                  uint32       // 3, 12
	Field16                  uint32       // 4, 16
	Field20                  uint32       // 5, 20
	Field24                  uint32       // 6, 24
	Field28                  uint32       // 7, 28
	Field32                  uint32       // 8, 32
	Field36                  uint32       // 9, 36
	WOLGameID                uint32       // PE32 +0x28. GAME.EXE 0041667E stores the WOL game ID reported as IDNO.
	PackedMapPosition        uint32       // PE32 offset 44. Signed 16-bit X and Y in low and high halves.
	Version48                uint32       // 12, 48
	PrivateTeamLimit         byte         // PE32 offset 52. Team creation limit at 0041887F.
	PrivateObserverLimit     byte         // PE32 offset 53. Observer capacity checked at 00553705.
	AllowObserverReplacement [4]byte      // PE32 offset 54. Replacement enabled when nonzero at 0055375F.
	PlayerSkeletons58        [4]byte      // 14, 58
	BroadcastGestures62      [4]byte      // 15, 62
	LatencyCompensationA66   [4]byte      // 16, 66
	LatencyCompensationB70   [4]byte      // 17, 70
	AudioThreshold           [4]byte      // 18, 74
	ServerPass78             [9]uint16    // 19, 78
	Field96                  uint32       // 24, 96
	AccessFlags              ServerFlags  // PE32 offset 100. Access and class restrictions checked at 0055379E.
	ExperienceLimits         byte         // PE32 +0x65. GAME.EXE 00454CB7 writes the low minimum nibble, and 00454D3E writes the high maximum nibble.
	Flags102                 ServerFlags2 // 25, 102
	CurPlayers103            byte         // 25, 103
	MaxPlayers104            byte         // 26, 104
	RestrictedPingMin        [2]byte      // PE32 offset 105. Little-endian discovery value.
	RestrictedPingMax        [2]byte      // PE32 offset 107. Little-endian discovery value.
	Port109                  [2]byte      // 27, 109
	settings2                [57]byte     // 27, 111; Settings2
}

func (d *Settings) Settings2() *Settings2 {
	return (*Settings2)(unsafe.Pointer(&d.settings2))
}
