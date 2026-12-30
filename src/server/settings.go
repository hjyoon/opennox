package server

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type SpellAllowanceMask struct {
	Words [5]uint32 // PE32 offset 0. Five DWORDs in the spell allowance mask.
}

// Deprecated: Use SpellAllowanceMask.
type Settings3 = SpellAllowanceMask

// Allows uses the original bit order of GAME.EXE 00454000.
func (m *SpellAllowanceMask) Allows(id spell.ID) bool {
	word := uint(id) / 32
	return word < uint(len(m.Words)) && SpellAllowanceWordHas_454000(m.Words[word], uint32(id))
}

// SetAllowed returns the bit operand used by GAME.EXE 00453FA0.
func (m *SpellAllowanceMask) SetAllowed(id spell.ID, allowed bool) uint32 {
	word := uint(id) / 32
	if word >= uint(len(m.Words)) {
		return 0
	}
	return SetSpellAllowanceWordBit_453FA0(&m.Words[word], uint32(id), allowed)
}

func SpellAllowanceWordHas_454000(word uint32, index uint32) bool {
	return word&(uint32(1)<<(index&31)) != 0
}

func SetSpellAllowanceWordBit_453FA0(word *uint32, index uint32, allowed bool) uint32 {
	bit := uint32(1) << (index & 31)
	if allowed {
		*word |= bit
		return bit
	}
	*word &^= bit
	return ^bit
}

func (m *SpellAllowanceMask) LittleEndianBytes() [20]byte {
	var out [20]byte
	for index, word := range m.Words {
		binary.LittleEndian.PutUint32(out[4*index:], word)
	}
	return out
}

// WeaponAllowanceMask is the four-byte PE32 weapon field used in map rules and server options.
type WeaponAllowanceMask [4]byte

func WeaponAllowanceMaskFromWord(word uint32) WeaponAllowanceMask {
	var mask WeaponAllowanceMask
	binary.LittleEndian.PutUint32(mask[:], word)
	return mask
}

// weaponAllowanceByte uses the highest occupied byte of a positive equipment
// mask, as in GAME.EXE 00453660 and 0057A827.
func weaponAllowanceByte(equipBit uint32) (index int, operand byte) {
	if int32(equipBit) <= 0 {
		return 0, 0
	}
	index = (bits.Len32(equipBit) - 1) / 8
	return index, byte(equipBit >> (8 * index))
}

func (m WeaponAllowanceMask) Allows(equipBit uint32) bool {
	index, operand := weaponAllowanceByte(equipBit)
	return m[index]&operand != 0
}

// SetAllowed returns the byte operand applied by GAME.EXE 00453620.
func (m *WeaponAllowanceMask) SetAllowed(equipBit uint32, allowed bool) byte {
	index, operand := weaponAllowanceByte(equipBit)
	if operand == 0 {
		return 0
	}
	return UpdateWeaponAllowanceByte_453620(&m[index], operand, allowed)
}

func UpdateWeaponAllowanceByte_453620(value *byte, operand byte, allowed bool) byte {
	if allowed {
		*value |= operand
		return operand
	}
	*value &^= operand
	return ^operand
}

const (
	SettingsMapNameSize      = 9
	SettingsServerNameSize   = 15
	ServerNameBufferSizePE32 = SettingsServerNameSize + 1

	SettingsSpellMaskOffset  = 0x18
	SettingsWeaponMaskOffset = 0x2C
	SettingsArmorMaskOffset  = 0x30
	SettingsModeFlagsOffset  = 0x34
	SettingsScoreLimitOffset = 0x36
	SettingsTimeLimitOffset  = 0x38
	SettingsNewGameOffset    = 0x39
	// GAME.EXE 00416590 (PE32 file offset 0x16590) uses a 58-byte record stride.
	SettingsRecordSizePE32 = 0x3A

	// GAME.EXE 0048F5CD (PE32 file offset 0x8F5CD) copies the options record to the live record.
	GameSettingsLiveRecordIndex    = 0
	GameSettingsOptionsRecordIndex = 1

	// GAME.EXE 004166BD and 0043AAC5 copy the map rules after the published header.
	PublishedServerRulesOffsetPE32 = 0x6F
	PublishedServerRecordSizePE32  = PublishedServerRulesOffsetPE32 + SettingsRecordSizePE32
)

const publishedSettingsOffset_62F0D0 = 0x62F0D0 - 0x62F048

// ClientGameSettingsState belongs to the world receiving the host's rules.
type ClientGameSettingsState struct {
	ProtocolVersion_5D532C   uint32
	Acquired_62F18C          uint32
	Changed_6F9814           uint32
	NameNoticePending_6F9854 uint32
	PreviousRules_6F97D8     [SettingsRecordSizePE32]byte // 0048F528 copies the packed record.
}

// ServerOptionsPublicationState belongs to the world advertising its edit record.
type ServerOptionsPublicationState struct {
	Pending_6D3DA4  int32
	Previous_751FE2 [SettingsRecordSizePE32]byte // GAME.EXE 004DF042 compares the packed record.
}

// ServerRuleWords holds the gameplay rules, mode limits and pending general settings change.
type ServerRuleWords struct {
	Flags_5D5330            uint32
	Dirty_5D5360            int32
	ScoreLimit_5D5334       [6]uint16
	TimeLimitMinutes_5D5340 [6]uint8
	AutoRespawn_5D5394      int32
}

// The original table has two packed records before the published record.
// Their 58-byte stride is independent of Go's alignment for GameSettingsRecord.
type worldGameSettings62F048 struct {
	records   [2 * SettingsRecordSizePE32]byte
	_         [publishedSettingsOffset_62F0D0 - 2*SettingsRecordSizePE32]byte
	published Settings
	selected  int32
	dirty     uint32

	serverName  [ServerNameBufferSizePE32]byte // GAME.EXE 005D4AC0.
	playerLimit int32                          // GAME.EXE 005D531C.
	rules       ServerRuleWords
}

var (
	_ = [1]struct{}{}[publishedSettingsOffset_62F0D0-unsafe.Offsetof(worldGameSettings62F048{}.published)]
	_ = [1]struct{}{}[0x62F17C-0x62F048-unsafe.Offsetof(worldGameSettings62F048{}.selected)]
	_ = [1]struct{}{}[0x62F180-0x62F048-unsafe.Offsetof(worldGameSettings62F048{}.dirty)]
)

// PackedGameSettings_62F048 exposes the PE32 records through the end of the
// published record. The two control words and Go alignment bytes are separate.
func (s *Server) PackedGameSettings_62F048() []byte {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	size := publishedSettingsOffset_62F0D0 + PublishedServerRecordSizePE32
	return unsafe.Slice((*byte)(unsafe.Pointer(s.gameSettings_62F048)), size)
}

// PublishedSettings_62F0D0 is the host's PE32 settings record for this world.
func (s *Server) PublishedSettings_62F0D0() *Settings {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.published
}

func (s *Server) GameSettingsIndexWord_62F17C() *int32 {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.selected
}

func (s *Server) GameSettingsDirtyWord_62F180() *uint32 {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.dirty
}

func (s *Server) ServerNameBuffer_5D4AC0() *[ServerNameBufferSizePE32]byte {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.serverName
}

func (s *Server) ServerPlayerLimitWord_5D531C() *int32 {
	if s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.playerLimit
}

// ServerRuleWords returns the rule settings stored with this server.
func (s *Server) ServerRuleWords() *ServerRuleWords {
	if s == nil || s.gameSettings_62F048 == nil {
		return nil
	}
	return &s.gameSettings_62F048.rules
}

// GameSettingsRecord is the 58-byte map and server options record indexed by GAME.EXE 00416590.
// The alias preserves the Go type identity of the existing settings API.
type GameSettingsRecord = Settings2

// Settings2 is the original Go name for GameSettingsRecord.
//
// Deprecated: Use GameSettingsRecord.
type Settings2 struct {
	MapAndServerName  [24]byte            // PE32 offset 0. Map name followed by server name.
	AllowedSpellMask  SpellAllowanceMask  // PE32 +0x18. 0057A21D locates the five spell-allowance words.
	AllowedWeaponMask WeaponAllowanceMask // PE32 +0x2C. 0057A220 locates the weapon allowance bits.
	AllowedArmorMask  uint32              // PE32 +0x30. 0057A242 initializes the armor allowance bits.
	GameFlags         uint16              // PE32 +0x34. GAME.EXE 0048F36C records the game mode flags.
	ScoreLimit        uint16              // PE32 +0x36. GAME.EXE 0048F357 records the score limit.
	TimeLimitMinutes  uint8               // PE32 +0x38. GAME.EXE 0048F35E records the time limit.
	NewGame           uint8               // PE32 +0x39. New Game selection in server options.
}

var (
	_ = [1]struct{}{}[SettingsSpellMaskOffset-unsafe.Offsetof(GameSettingsRecord{}.AllowedSpellMask)]
	_ = [1]struct{}{}[SettingsWeaponMaskOffset-unsafe.Offsetof(GameSettingsRecord{}.AllowedWeaponMask)]
	_ = [1]struct{}{}[SettingsArmorMaskOffset-unsafe.Offsetof(GameSettingsRecord{}.AllowedArmorMask)]
	_ = [1]struct{}{}[SettingsModeFlagsOffset-unsafe.Offsetof(GameSettingsRecord{}.GameFlags)]
	_ = [1]struct{}{}[SettingsScoreLimitOffset-unsafe.Offsetof(GameSettingsRecord{}.ScoreLimit)]
	_ = [1]struct{}{}[SettingsTimeLimitOffset-unsafe.Offsetof(GameSettingsRecord{}.TimeLimitMinutes)]
	_ = [1]struct{}{}[SettingsNewGameOffset-unsafe.Offsetof(GameSettingsRecord{}.NewGame)]
	_ = [1]struct{}{}[SettingsRecordSizePE32-unsafe.Offsetof(GameSettingsRecord{}.NewGame)-unsafe.Sizeof(GameSettingsRecord{}.NewGame)]
)

func (s *GameSettingsRecord) MapName() string {
	return alloc.GoStringS(s.MapAndServerName[:SettingsMapNameSize])
}

func (s *GameSettingsRecord) SetMapName(name string) {
	alloc.StrCopy(s.MapAndServerName[:SettingsMapNameSize], name)
}

// PE32Bytes returns the 58-byte options record copied by GAME.EXE 004DD9B0.
func (s *GameSettingsRecord) PE32Bytes() [SettingsRecordSizePE32]byte {
	var record [SettingsRecordSizePE32]byte
	copy(record[:SettingsSpellMaskOffset], s.MapAndServerName[:])
	spells := s.AllowedSpellMask.LittleEndianBytes()
	copy(record[SettingsSpellMaskOffset:SettingsWeaponMaskOffset], spells[:])
	copy(record[SettingsWeaponMaskOffset:SettingsArmorMaskOffset], s.AllowedWeaponMask[:])
	binary.LittleEndian.PutUint32(record[SettingsArmorMaskOffset:], s.AllowedArmorMask)
	binary.LittleEndian.PutUint16(record[SettingsModeFlagsOffset:], s.GameFlags)
	binary.LittleEndian.PutUint16(record[SettingsScoreLimitOffset:], s.ScoreLimit)
	record[SettingsTimeLimitOffset] = s.TimeLimitMinutes
	record[SettingsNewGameOffset] = s.NewGame
	return record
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

func (f ServerFlags2) DisplayMode() byte {
	return byte(f & ServerDisplayModeMask)
}

const (
	// GAME.EXE 0043B3F0 (PE32 file offset 0x3B3F0) extracts the display mode ID.
	ServerDisplayModeMask = ServerFlags2(0x7f)
	// GAME.EXE 0043B3E7 (PE32 file offset 0x3B3E7) tests the resolution limit bit.
	ServerLimitMaxRes = ServerFlags2(0x80)
)

// These compatibility constants refer to individual bits of the packed display mode.
const (
	Server2Flag0 = ServerFlags2(0x1)
	Server2Flag1 = ServerFlags2(0x2)
	Server2Flag2 = ServerFlags2(0x4)
	Server2Flag3 = ServerFlags2(0x8)
	Server2Flag4 = ServerFlags2(0x10)
	Server2Flag5 = ServerFlags2(0x20)
	Server2Flag6 = ServerFlags2(0x40)
)

// NoPingLimit is the unsigned WORD sentinel used by GAME.EXE 0055226D.
const NoPingLimit uint16 = 0xffff

// Settings retains the published PE32 server record at 0062F0D0 (GAME.EXE 00416640).
type Settings struct {
	// The published record shares the browser header's layout. 00416519 clears
	// these slots, and the WOL rules advertisement at 004166F1 starts at +0x64.
	ReservedBrowserNextLink      uint32 // PE32 +0x00.
	ReservedBrowserPreviousLink  uint32 // PE32 +0x04.
	ReservedBrowserSortKey       uint32 // PE32 +0x08.
	ReservedBrowserIPv4TextWord0 uint32 // PE32 +0x0C.
	ReservedBrowserIPv4TextWord1 uint32 // PE32 +0x10.
	ReservedBrowserIPv4TextWord2 uint32 // PE32 +0x14.
	ReservedBrowserIPv4TextWord3 uint32 // PE32 +0x18.
	ReservedBrowserRowPointer    uint32 // PE32 +0x1C.
	ReservedBrowserWOLRecord     uint32 // PE32 +0x20.
	ReservedBrowserResultIndex   uint32 // PE32 +0x24.

	WOLGameID                uint32                       // PE32 +0x28. GAME.EXE 0041667E stores the WOL game ID reported as IDNO.
	PackedMapPosition        uint32                       // PE32 offset 44. Signed 16-bit X and Y in low and high halves.
	ProtocolVersion          uint32                       // PE32 +0x30. GAME.EXE 0043AB8D sets it for advertisement.
	PrivateTeamLimit         byte                         // PE32 offset 52. Team creation limit at 0041887F.
	PrivateObserverLimit     byte                         // PE32 offset 53. Observer capacity checked at 00553705.
	AllowObserverReplacement [4]byte                      // PE32 offset 54. Replacement enabled when nonzero at 0055375F.
	PlayerSkeletons          [4]byte                      // PE32 +0x3A. Respawn reads it at 004F7FC6.
	BroadcastGestures        [4]byte                      // PE32 +0x3E. Spell casting reads it at 004FCE4C.
	LatencyCompensationMode  [4]byte                      // PE32 +0x42. Selects the delay source at 0042E635.
	LatencyCompensationDelay [4]byte                      // PE32 +0x46. User-provided delay read at 0042E64E.
	AudioThreshold           [4]byte                      // PE32 +0x4A. GAME.EXE 0043B695 reads it for audio.
	JoinPassword             [9]uint16                    // PE32 +0x4E. Zero-terminated UTF-16 password read at 0055354E.
	ReservedBrowserPing      uint32                       // PE32 +0x60. Browser ping slot cleared by 00416519.
	AccessFlags              ServerFlags                  // PE32 +0x64. GAME.EXE 00454F6B and 0045504E toggle closed and private access.
	ExperienceLimits         byte                         // PE32 +0x65. GAME.EXE 00454CB7 writes the low minimum nibble, and 00454D3E writes the high maximum nibble.
	DisplayModeAndFlags      ServerFlags2                 // PE32 +0x66. Display mode in bits 0–6 and resolution limit in bit 7.
	CurrentPlayerCount       byte                         // PE32 +0x67. WOL advertisement writes it at 0043AB67.
	MaxPlayerCount           byte                         // PE32 +0x68. WOL advertisement writes it at 0043AB5F.
	RestrictedPingMin        [2]byte                      // PE32 +0x69. Little-endian minimum written by 004553A4.
	RestrictedPingMax        [2]byte                      // PE32 +0x6B. Little-endian maximum written by 004553B2.
	ListenPort               [2]byte                      // PE32 +0x6D. Little-endian port written at 0043ABAF.
	mapRules                 [SettingsRecordSizePE32]byte // PE32 +0x6F. The 0043AACA copy ends with NewGame at +0xA8.
}

var (
	_ = [1]struct{}{}[0x42-unsafe.Offsetof(Settings{}.LatencyCompensationMode)]
	_ = [1]struct{}{}[0x46-unsafe.Offsetof(Settings{}.LatencyCompensationDelay)]
	_ = [1]struct{}{}[0x4e-unsafe.Offsetof(Settings{}.JoinPassword)]
	_ = [1]struct{}{}[0x64-unsafe.Offsetof(Settings{}.AccessFlags)]
	_ = [1]struct{}{}[0x66-unsafe.Offsetof(Settings{}.DisplayModeAndFlags)]
	_ = [1]struct{}{}[0x68-unsafe.Offsetof(Settings{}.MaxPlayerCount)]
	_ = [1]struct{}{}[0x69-unsafe.Offsetof(Settings{}.RestrictedPingMin)]
	_ = [1]struct{}{}[0x6b-unsafe.Offsetof(Settings{}.RestrictedPingMax)]
	_ = [1]struct{}{}[PublishedServerRulesOffsetPE32-unsafe.Offsetof(Settings{}.mapRules)]
	_ = [1]struct{}{}[172-unsafe.Sizeof(Settings{})] // Three bytes of Go alignment padding follow the PE32 record.
)

// PublishedMapRules_62F13F addresses the 58-byte rules inside the host record.
func (d *Settings) PublishedMapRules_62F13F() *[SettingsRecordSizePE32]byte {
	return &d.mapRules
}

// ResetPublishedDefaults_416519 initializes the 169-byte PE32 record and
// leaves the bytes beyond it alone. GAME.EXE PE32 file offset 0x016519.
func (d *Settings) ResetPublishedDefaults_416519() {
	clear((*[PublishedServerRecordSizePE32]byte)(unsafe.Pointer(d))[:])
	binary.LittleEndian.PutUint16(d.RestrictedPingMin[:], NoPingLimit)
	binary.LittleEndian.PutUint16(d.RestrictedPingMax[:], NoPingLimit)
	d.ExperienceLimits = 0xff
	d.PrivateTeamLimit = 32
	d.PrivateObserverLimit = 32
	binary.LittleEndian.PutUint32(d.BroadcastGestures[:], 1)
	binary.LittleEndian.PutUint32(d.AudioThreshold[:], 20)
}

// LatencyCompensationMode selects the source of the host's input delay.
type LatencyCompensationMode uint32

const (
	LatencyCompensationOff LatencyCompensationMode = iota
	LatencyCompensationMinimum
	LatencyCompensationAverage
	LatencyCompensationFixed
)

func (d *Settings) LatencyMode() LatencyCompensationMode {
	return LatencyCompensationMode(binary.LittleEndian.Uint32(d.LatencyCompensationMode[:]))
}

func (d *Settings) SetLatencyMode(mode LatencyCompensationMode) {
	binary.LittleEndian.PutUint32(d.LatencyCompensationMode[:], uint32(mode))
}

func (d *Settings) LatencyDelay() uint32 {
	return binary.LittleEndian.Uint32(d.LatencyCompensationDelay[:])
}

func (d *Settings) SetLatencyDelay(delay uint32) {
	binary.LittleEndian.PutUint32(d.LatencyCompensationDelay[:], delay)
}

// GameSettingsRecord returns the live rules view in a published 169-byte record.
func (d *Settings) GameSettingsRecord() *GameSettingsRecord {
	return (*GameSettingsRecord)(unsafe.Pointer(&d.mapRules))
}

// Settings2 returns the published game settings record.
//
// Deprecated: Use GameSettingsRecord.
func (d *Settings) Settings2() *Settings2 {
	return d.GameSettingsRecord()
}

func (d *Settings) PingLimits() (min, max uint16) {
	return binary.LittleEndian.Uint16(d.RestrictedPingMin[:]), binary.LittleEndian.Uint16(d.RestrictedPingMax[:])
}

func (d *Settings) HasPingLimits() bool {
	min, max := d.PingLimits()
	return min != NoPingLimit || max != NoPingLimit
}
