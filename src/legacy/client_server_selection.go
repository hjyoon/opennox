package legacy

import (
	"encoding/binary"
	"image"
	"math"
	"net/netip"
	"strconv"
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var _ = [1]struct{}{}[100-unsafe.Offsetof(Nox_gui_server_ent_t{}.StatusVal)]
var _ = [1]struct{}{}[168-unsafe.Offsetof(Nox_gui_server_ent_t{}.NewGame)]
var _ = [1]struct{}{}[172-unsafe.Sizeof(Nox_gui_server_ent_t{})] // Includes Go alignment padding.

// Nox_gui_server_ent_t carries the packed 169-byte PE32 record copied by
// GAME.EXE 004A0030. The field comments retain its original byte offsets.
type Nox_gui_server_ent_t struct {
	LegacyNextLink           uint32   // 0, 0
	LegacyPreviousLink       uint32   // 1, 4
	SortKey                  int32    // 2, 8
	AddrBuf                  [16]byte // 3, 12
	LegacyRowPointer         int32    // 7, 28 (original 32-bit window pointer)
	WOLGameRecordPointerPE32 uint32   // PE32 +0x20. GAME.EXE 0043AE01 stores the record used for name lookup at 004A0509.
	ResultIndex              uint32   // 9, 36 (discovery result index before sorting)
	Field_10                 uint32   // 10, 40
	MapX                     int16    // 11, 44
	MapY                     int16    // 11, 46
	VersionVal               uint32   // 12, 48
	Field_13                 uint32   // 13, 52
	Field_14                 uint32   // 14, 56
	Field_15                 uint32   // 15, 60
	Field_16                 uint32   // 16, 64
	Field_17                 uint32   // 17, 68
	Field_18                 uint32   // 18, 72
	Field_19                 uint32   // 19, 76
	Field_20                 uint32   // 20, 80
	Field_21                 uint32   // 21, 84
	Field_22                 uint32   // 22, 88
	Field_23                 uint32   // 23, 92
	PingVal                  int32    // 24, 96
	StatusVal                byte     // 25, 100
	ExperienceLimits         byte     // PE32 +0x65. GAME.EXE 00437699 packs the two discovery experience limits.
	ResolutionAndFlags       byte     // 25, 102 (display mode in bits 0–6, max resolution limit in bit 7)
	PlayersVal               byte     // 25, 103
	MaxPlayersVal            byte     // 26, 104
	RestrictedPingMin        [2]byte  // 26, 105 (little-endian)
	RestrictedPingMax        [2]byte  // 26, 107 (little-endian)
	PortVal                  [2]byte  // 27, 109
	MapNameBuf               [9]byte  // 27, 111
	ServerNameBuf            [15]byte // 30, 120
	AllowedSpellMask         [20]byte // 33, 135
	AllowedWeaponMask        [4]byte  // 38, 155
	AllowedArmorMask         [4]byte  // 39, 159
	FlagsVal                 [2]byte  // 40, 163
	QuestLevelVal            [2]byte  // 41, 165
	TimeLimitMinutes         byte     // PE32 +0xA7. GAME.EXE 0043AACC copies the final two map rule bytes into the WOL advertisement.
	NewGame                  byte     // PE32 +0xA8. GAME.EXE 0043AACC copies the New Game selection after the time limit.
}

// NearWOLPoint checks a server's map position without narrowing its native
// pointer to the 32-bit address used by the original executable.
func (s *Nox_gui_server_ent_t) NearWOLPoint(p image.Point) bool {
	if s == nil {
		return false
	}
	point := [2]uint32{uint32(p.X), uint32(p.Y)}
	return withinNearbyServerRadius_4A2560(&point[0], s.MapX, s.MapY, memmap.Float64(0x581450, nearbyServerRadiusOffset_583A48))
}

func (s *Nox_gui_server_ent_t) Players() int {
	if s == nil {
		return 0
	}
	return int(s.PlayersVal)
}

func (s *Nox_gui_server_ent_t) MaxPlayers() int {
	if s == nil {
		return 0
	}
	return int(s.MaxPlayersVal)
}

func (s *Nox_gui_server_ent_t) Ping() int {
	if s == nil {
		return 0
	}
	return int(s.PingVal)
}

func (s *Nox_gui_server_ent_t) Version() uint32 {
	if s == nil {
		return 0
	}
	return s.VersionVal
}

func (s *Nox_gui_server_ent_t) SetVersion(v uint32) {
	s.VersionVal = v
}

func (s *Nox_gui_server_ent_t) Status() int {
	if s == nil {
		return 0
	}
	return int(s.StatusVal)
}

func (s *Nox_gui_server_ent_t) QuestLevel() int {
	if s == nil {
		return 0
	}
	return int(*(*uint16)(unsafe.Pointer(&s.QuestLevelVal)))
}

func (s *Nox_gui_server_ent_t) SetQuestLevel(v uint16) {
	*(*uint16)(unsafe.Pointer(&s.QuestLevelVal)) = v
}

func (s *Nox_gui_server_ent_t) Addr() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.AddrBuf[:])
}

func (s *Nox_gui_server_ent_t) SetAddr(v string) {
	alloc.StrCopyZero(s.AddrBuf[:], v)
}

func (s *Nox_gui_server_ent_t) Port() int {
	if s == nil {
		return 0
	}
	return int(*(*uint16)(unsafe.Pointer(&s.PortVal)))
}

func (s *Nox_gui_server_ent_t) SetPort(v uint16) {
	*(*uint16)(unsafe.Pointer(&s.PortVal)) = v // port
}

func (s *Nox_gui_server_ent_t) ServerName() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.ServerNameBuf[:])
}

func (s *Nox_gui_server_ent_t) SetServerName(v string) {
	alloc.StrCopy(s.ServerNameBuf[:], v)
}

func (s *Nox_gui_server_ent_t) MapName() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.MapNameBuf[:])
}

func (s *Nox_gui_server_ent_t) SetMapName(v string) {
	alloc.StrCopyZero(s.MapNameBuf[:], v)
}

func (s *Nox_gui_server_ent_t) Flags() noxflags.GameFlag {
	if s == nil {
		return 0
	}
	return noxflags.GameFlag(*(*uint16)(unsafe.Pointer(&s.FlagsVal))) // flags
}

func (s *Nox_gui_server_ent_t) SetFlags(v noxflags.GameFlag) {
	*(*uint16)(unsafe.Pointer(&s.FlagsVal)) = uint16(v) // flags
}

func withinNearbyServerRadius_4A2560(xy *uint32, x, y int16, radius float64) bool {
	p := unsafe.Slice(xy, 2)
	dx, dy := float64(int32(uint32(int32(x))-p[0])), float64(int32(uint32(int32(y))-p[1]))
	return math.Sqrt(dy*dy+dx*dx) <= radius
}

var (
	wolSelectedServer, _ = alloc.New(unsafe.Pointer(nil))
	wolRefreshDeadline   uint64
	wolConnectionError   uint32
)

func GetSelectedLobbyServer_69B3B4() unsafe.Pointer       { return *wolSelectedServer }
func SetSelectedLobbyServer_69B3B4(record unsafe.Pointer) { *wolSelectedServer = record }
func SetLobbyRefreshDeadline_69B570(deadline uint64)      { wolRefreshDeadline = deadline }
func Set_nox_client_connError_814552(v int)               { wolConnectionError = uint32(v) }

// The original join state word lives at 0x69B368.
func ClientJoinState_43AF80() int         { return int(int32(clientUIWords.network_state)) }
func SetClientJoinState_43AF90(state int) { clientUIWords.network_state = uint32(state) }

func Nox_xxx_getHostInfoPtr_431770() *server.PlayerInfo {
	return (*server.PlayerInfo)(memmap.PtrOff(0x5D4594, 807172))
}

func Nox_xxx_copyServerIPAndPort_431790(address string) {
	address, _, _ = strings.Cut(address, "\x00")
	slot := memmap.PtrT[[23]byte](0x5D4594, 806060)
	n := copy(slot[:], address)
	clear(slot[n:])
}

func selectedLegacyServer() *Nox_gui_server_ent_t {
	if legacyWords.lobbyServerInfoOpen_69B564 == 0 {
		return nil
	}
	return (*Nox_gui_server_ent_t)(GetSelectedLobbyServer_69B3B4())
}

func ClientGetServerPort() int {
	if legacyWords.lobbyServerInfoOpen_69B564 == 0 {
		return 0
	}
	return int(memmap.Int32(0x5D4594, 814604))
}

func int2ip(word uint32) netip.Addr {
	var bytes [4]byte
	binary.NativeEndian.PutUint32(bytes[:], word)
	return netip.AddrFrom4(bytes)
}

func Nox_client_getServerAddr_43B300() netip.Addr {
	if record := selectedLegacyServer(); record != nil {
		return parseLegacyIPv4(alloc.GoString(&record.AddrBuf[0]))
	}
	return netip.IPv4Unspecified()
}

// parseLegacyIPv4 accepts the historical one- to four-part inet_addr syntax.
// Earlier parts occupy one byte each. The remaining bits encode the last part.
func parseLegacyIPv4(text string) netip.Addr {
	if canonical, err := netip.ParseAddr(text); err == nil && canonical.Is4() {
		return canonical
	}
	invalid := netip.AddrFrom4([4]byte{255, 255, 255, 255})
	for i := range len(text) {
		if isLegacyTokenSpace(text[i]) {
			text = text[:i]
			break
		}
	}
	parts := strings.Split(text, ".")
	if len(parts) > 4 {
		return invalid
	}
	var word uint32
	for i, part := range parts {
		if part == "" || part[0] < '0' || part[0] > '9' {
			return invalid
		}
		radix := 10
		if len(part) > 1 && part[0] == '0' {
			radix = 8
			if part[1] == 'X' || part[1] == 'x' {
				radix = 16
				part = part[2:]
			}
		}
		remaining := 32 - 8*i
		number, err := strconv.ParseUint(part, radix, 32)
		if err != nil || i < len(parts)-1 && number > 0xff || number >= uint64(1)<<remaining {
			return invalid
		}
		if i < len(parts)-1 {
			remaining = 8
		}
		word |= uint32(number << (32 - 8*i - remaining))
	}
	var address [4]byte
	binary.BigEndian.PutUint32(address[:], word)
	return netip.AddrFrom4(address)
}
