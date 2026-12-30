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

const (
	clientServerEndpointOffset_699240 = 0x699240 - 0x5D4594
	clientHostProfileOffset_699698    = 0x699698 - 0x5D4594
	LobbySelectedPortOffset_69B3A0    = 0x69B3A0 - 0x5D4594
)

// GAME.EXE 00438770 dispatches on the join state stored at 0069B368.
const (
	LobbyJoinBrowsing             = 0
	LobbyJoinResultShown          = 1
	LobbyJoinShowError            = 2
	LobbyJoinWaitingForReply      = 3
	LobbyJoinShowConnectionTest   = 4
	LobbyJoinShowPasswordPrompt   = 5
	LobbyJoinEnteringPassword     = 6
	LobbyJoinShowConnected        = 7
	LobbyJoinScheduleRetry        = 8
	LobbyJoinWaitingToRetry       = 9
	LobbyJoinUpdatePasswordButton = 10
)

var _ = [1]struct{}{}[100-unsafe.Offsetof(Nox_gui_server_ent_t{}.AccessFlags)]
var _ = [1]struct{}{}[0x66-unsafe.Offsetof(Nox_gui_server_ent_t{}.ResolutionAndFlags)]
var _ = [1]struct{}{}[168-unsafe.Offsetof(Nox_gui_server_ent_t{}.NewGame)]
var _ = [1]struct{}{}[172-unsafe.Sizeof(Nox_gui_server_ent_t{})] // Includes Go alignment padding.

// Nox_gui_server_ent_t carries the packed 169-byte PE32 record copied by
// GAME.EXE 004A0030. The field comments retain its original byte offsets.
type Nox_gui_server_ent_t struct {
	LegacyNextLink           uint32   // 0, 0
	LegacyPreviousLink       uint32   // 1, 4
	SortKey                  int32    // 2, 8
	IPv4AddressText          [16]byte // PE32 +0x0C. GAME.EXE 0043B311 passes it to inet_addr.
	LegacyRowPointer         int32    // 7, 28 (original 32-bit window pointer)
	WOLGameRecordPointerPE32 uint32   // PE32 +0x20. GAME.EXE 0043AE01 stores the record used for name lookup at 004A0509.
	ResultIndex              uint32   // 9, 36 (discovery result index before sorting)
	ReservedHostedGameID     uint32   // PE32 +0x28. The hosted record uses this slot for the WOL game ID.
	MapX                     int16    // 11, 44
	MapY                     int16    // 11, 46
	ProtocolVersion          uint32   // PE32 +0x30. Discovery protocol version.

	// The LAN and WOL constructors at 0043767C and 0043AD5D leave the
	// private host settings slots clear. 004A004D copies them with the row.
	ReservedHostOptionsWord34 uint32 // PE32 +0x34.
	ReservedHostOptionsWord38 uint32 // PE32 +0x38.
	ReservedHostOptionsWord3C uint32 // PE32 +0x3C.
	ReservedHostOptionsWord40 uint32 // PE32 +0x40.
	ReservedHostOptionsWord44 uint32 // PE32 +0x44.
	ReservedHostOptionsWord48 uint32 // PE32 +0x48.
	ReservedHostOptionsWord4C uint32 // PE32 +0x4C.
	ReservedHostOptionsWord50 uint32 // PE32 +0x50.
	ReservedHostOptionsWord54 uint32 // PE32 +0x54.
	ReservedHostOptionsWord58 uint32 // PE32 +0x58.
	ReservedHostOptionsWord5C uint32 // PE32 +0x5C.

	PingMilliseconds   int32    // PE32 +0x60. GAME.EXE 00489A01 checks it against the filter.
	AccessFlags        byte     // PE32 +0x64. Server access and allowed-class flags.
	ExperienceLimits   byte     // PE32 +0x65. GAME.EXE 00437699 packs the two discovery experience limits.
	ResolutionAndFlags byte     // PE32 +0x66. GAME.EXE 00489A47 reads the display mode and limit bit.
	CurrentPlayerCount byte     // PE32 +0x67.
	MaxPlayerCount     byte     // PE32 +0x68.
	RestrictedPingMin  [2]byte  // 26, 105 (little-endian)
	RestrictedPingMax  [2]byte  // 26, 107 (little-endian)
	PortBytes          [2]byte  // PE32 +0x6D. Little-endian host port.
	MapNameText        [9]byte  // PE32 +0x6F. Map name.
	ServerNameText     [15]byte // PE32 +0x78. Displayed server name.
	AllowedSpellMask   [20]byte // 33, 135
	AllowedWeaponMask  [4]byte  // 38, 155
	AllowedArmorMask   [4]byte  // 39, 159
	GameFlagBytes      [2]byte  // PE32 +0xA3. Little-endian game flags.
	QuestStageBytes    [2]byte  // PE32 +0xA5. Little-endian Quest stage.
	TimeLimitMinutes   byte     // PE32 +0xA7. GAME.EXE 0043AACC copies the final two map rule bytes into the WOL advertisement.
	NewGame            byte     // PE32 +0xA8. GAME.EXE 0043AACC copies the New Game selection after the time limit.
}

// NearWOLPoint checks a server's map position without narrowing its native
// pointer to the 32-bit address used by the original executable.
func (s *Nox_gui_server_ent_t) NearWOLPoint(p image.Point) bool {
	if s == nil {
		return false
	}
	return withinNearbyServerRadius_4A2560(uint32(p.X), uint32(p.Y), s.MapX, s.MapY, memmap.Float64(0x581450, nearbyServerRadiusOffset_583A48))
}

func (s *Nox_gui_server_ent_t) Players() int {
	if s == nil {
		return 0
	}
	return int(s.CurrentPlayerCount)
}

func (s *Nox_gui_server_ent_t) MaxPlayers() int {
	if s == nil {
		return 0
	}
	return int(s.MaxPlayerCount)
}

func (s *Nox_gui_server_ent_t) Ping() int {
	if s == nil {
		return 0
	}
	return int(s.PingMilliseconds)
}

func (s *Nox_gui_server_ent_t) Version() uint32 {
	if s == nil {
		return 0
	}
	return s.ProtocolVersion
}

func (s *Nox_gui_server_ent_t) SetVersion(v uint32) {
	s.ProtocolVersion = v
}

func (s *Nox_gui_server_ent_t) Status() int {
	if s == nil {
		return 0
	}
	return int(s.AccessFlags)
}

func (s *Nox_gui_server_ent_t) QuestLevel() int {
	if s == nil {
		return 0
	}
	return int(binary.LittleEndian.Uint16(s.QuestStageBytes[:]))
}

func (s *Nox_gui_server_ent_t) SetQuestLevel(v uint16) {
	binary.LittleEndian.PutUint16(s.QuestStageBytes[:], v)
}

func (s *Nox_gui_server_ent_t) Addr() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.IPv4AddressText[:])
}

func (s *Nox_gui_server_ent_t) SetAddr(v string) {
	alloc.StrCopyZero(s.IPv4AddressText[:], v)
}

func (s *Nox_gui_server_ent_t) Port() int {
	if s == nil {
		return 0
	}
	return int(binary.LittleEndian.Uint16(s.PortBytes[:]))
}

func (s *Nox_gui_server_ent_t) SetPort(v uint16) {
	binary.LittleEndian.PutUint16(s.PortBytes[:], v)
}

func (s *Nox_gui_server_ent_t) ServerName() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.ServerNameText[:])
}

func (s *Nox_gui_server_ent_t) SetServerName(v string) {
	alloc.StrCopy(s.ServerNameText[:], v)
}

func (s *Nox_gui_server_ent_t) MapName() string {
	if s == nil {
		return ""
	}
	return alloc.GoStringS(s.MapNameText[:])
}

func (s *Nox_gui_server_ent_t) SetMapName(v string) {
	alloc.StrCopyZero(s.MapNameText[:], v)
}

func (s *Nox_gui_server_ent_t) Flags() noxflags.GameFlag {
	if s == nil {
		return 0
	}
	return noxflags.GameFlag(binary.LittleEndian.Uint16(s.GameFlagBytes[:]))
}

func (s *Nox_gui_server_ent_t) SetFlags(v noxflags.GameFlag) {
	binary.LittleEndian.PutUint16(s.GameFlagBytes[:], uint16(v))
}

func withinNearbyServerRadius_4A2560(cursorX, cursorY uint32, mapX, mapY int16, radius float64) bool {
	dx := float64(int32(uint32(int32(mapX)) - cursorX))
	dy := float64(int32(uint32(int32(mapY)) - cursorY))
	// GAME.EXE 004A25A1 tests x87 C0 or C3, accepting unordered radii.
	return !(math.Sqrt(dy*dy+dx*dx) > radius)
}

var (
	// GAME.EXE 0043933E stores the selected row at 0069B3B4.
	selectedLobbyServer_69B3B4  *Nox_gui_server_ent_t
	lobbyRefreshDeadline_69B570 uint64 // GAME.EXE 004389F1 and 004389FB compare both clock words.
	lobbyJoinError_69B36C       uint32
)

func GetSelectedLobbyServer_69B3B4() *Nox_gui_server_ent_t       { return selectedLobbyServer_69B3B4 }
func SetSelectedLobbyServer_69B3B4(record *Nox_gui_server_ent_t) { selectedLobbyServer_69B3B4 = record }
func SetLobbyRefreshDeadline_69B570(deadline uint64)             { lobbyRefreshDeadline_69B570 = deadline }
func SetLobbyJoinError_69B36C(code int)                          { lobbyJoinError_69B36C = uint32(code) }

// The original join state word lives at 0x69B368.
func ClientJoinState_43AF80() int         { return int(int32(clientUIWords.lobbyJoinState_69B368)) }
func SetClientJoinState_43AF90(state int) { clientUIWords.lobbyJoinState_69B368 = uint32(state) }

// ClientHostProfile_431770 returns the packed profile at GAME.EXE 00699698.
// The pointer accessor is at PE32 file offset 0x031770.
func ClientHostProfile_431770() *server.PlayerInfo {
	return (*server.PlayerInfo)(memmap.PtrOff(0x5D4594, clientHostProfileOffset_699698))
}

func StoreClientServerEndpoint_431790(address string) {
	address, _, _ = strings.Cut(address, "\x00")
	slot := memmap.PtrT[[23]byte](0x5D4594, clientServerEndpointOffset_699240)
	n := copy(slot[:], address)
	clear(slot[n:])
}

func selectedLegacyServer() *Nox_gui_server_ent_t {
	if legacyWords.lobbyServerInfoOpen_69B564 == 0 {
		return nil
	}
	return GetSelectedLobbyServer_69B3B4()
}

func SelectedLobbyPort_43B320() int {
	if legacyWords.lobbyServerInfoOpen_69B564 == 0 {
		return 0
	}
	return int(memmap.Int32(0x5D4594, LobbySelectedPortOffset_69B3A0))
}

func SelectedLobbyServerMode_43B340() noxflags.GameFlag {
	if record := selectedLegacyServer(); record != nil {
		return record.Flags()
	}
	return 0
}

func int2ip(word uint32) netip.Addr {
	var bytes [4]byte
	binary.NativeEndian.PutUint32(bytes[:], word)
	return netip.AddrFrom4(bytes)
}

func SelectedLobbyIPv4_43B300() netip.Addr {
	if record := selectedLegacyServer(); record != nil {
		return parseLegacyIPv4(alloc.GoString(&record.IPv4AddressText[0]))
	}
	return netip.IPv4Unspecified()
}

// parseLegacyIPv4 accepts the historical one- to four-part inet_addr syntax.
// Earlier parts occupy one byte each. The remaining bits encode the last part.
func parseLegacyIPv4(text string) netip.Addr {
	text, _, _ = strings.Cut(text, "\x00")
	// Winsock inet_addr treats the single ASCII space as INADDR_ANY.
	if text == " " {
		return netip.IPv4Unspecified()
	}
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
