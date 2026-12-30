package server

import (
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	_ = [1]struct{}{}[72-unsafe.Sizeof(SavePlayerInfo{})]
	_ = [1]struct{}{}[20-unsafe.Offsetof(SavePlayerInfo{}.NameBuf)]
)

type SavePlayerInfo struct {
	SkinColor      types.RGB  // 12184 (+0)
	HairColor      types.RGB  // 12187 (+3)
	MustacheColor  types.RGB  // 12190 (+6)
	GoateeColor    types.RGB  // 12193 (+9)
	BeardColor     types.RGB  // 12196 (+12)
	PantsColor     byte       // 12199 (+15)
	Shirt1Color    byte       // 12200 (+16)
	Shirt2Color    byte       // 12201 (+17)
	Shoes1Color    byte       // 12202 (+18)
	Shoes2Color    byte       // 12203 (+19)
	NameBuf        [25]uint16 // PE32 +0x14. GAME.EXE 00491EAB compares the selected name at 0085E3A8.
	PlayerClassVal byte       // 12254 (+70)
	IsFemaleVal    byte       // 12255 (+71)
}

func (p *SavePlayerInfo) Colors() PlayerColors {
	return PlayerColors{
		Skin: p.SkinColor, Hair: p.HairColor, Mustache: p.MustacheColor,
		Goatee: p.GoateeColor, Beard: p.BeardColor,
		Pants: p.PantsColor, Shirt1: p.Shirt1Color, Shirt2: p.Shirt2Color,
		Shoes1: p.Shoes1Color, Shoes2: p.Shoes2Color,
	}
}

func (p *SavePlayerInfo) SetColors(colors PlayerColors) {
	p.SkinColor = colors.Skin
	p.HairColor = colors.Hair
	p.MustacheColor = colors.Mustache
	p.GoateeColor = colors.Goatee
	p.BeardColor = colors.Beard
	p.PantsColor = colors.Pants
	p.Shirt1Color = colors.Shirt1
	p.Shirt2Color = colors.Shirt2
	p.Shoes1Color = colors.Shoes1
	p.Shoes2Color = colors.Shoes2
}

func (p *SavePlayerInfo) Name() string {
	return alloc.GoString16S(p.NameBuf[:])
}

func (p *SavePlayerInfo) SetName(v string) {
	alloc.StrCopyZero16(p.NameBuf[:], v)
}

func (p *SavePlayerInfo) PlayerClass() player.Class {
	if p == nil {
		return 0
	}
	return player.Class(p.PlayerClassVal)
}

// SaveGameInfoPE32Size is the packed copy width at GAME.EXE 0041A0C3
// (PE32 0x01A0C3). Go rounds the memory size of SaveGameInfo up to 1280.
const SaveGameInfoPE32Size = 0x4FE

var (
	_ [SaveGameInfoPE32Size - int(unsafe.Offsetof(SaveGameInfo{}.Stage)) - 1]struct{}
	_ [int(unsafe.Offsetof(SaveGameInfo{}.Stage)) + 1 - SaveGameInfoPE32Size]struct{}
	_ = [1]struct{}{}[1280-unsafe.Sizeof(SaveGameInfo{})]
)

type SaveGameInfo struct {
	Flags       uint32         // 10980 (+0, GAME.EXE 0x419FD8/0x419FF0 store the save mode).
	PathBuf     [1024]byte     // 10984 (+4, GAME.EXE 0x419F7D passes the output path buffer).
	FileNameBuf [128]byte      // 12008 (+1028, PE32 +0x404, GAME.EXE 0x419FA5).
	MapNameBuf  [32]byte       // 12136 (+1156)
	Timestamp   SystemTime     // 12168 (+1188, PE32 +0x4A4, GAME.EXE 0x419FB6 writes and 0x4A4CB9 reads).
	Player      SavePlayerInfo // 12184 (+1204)
	PlayerLevel byte           // 12256 (+1276, PE32 +0x4FC, GAME.EXE 0x41C6B9).
	Stage       byte           // 12257 (+1277, PE32 +0x4FD, GAME.EXE 0x4A5B45).
}

// CopyPE32FieldsFrom transfers the original record fields without writing the
// two bytes of Go alignment padding after Stage.
// GAME.EXE 0041CEF1 and 0041CEFC transfer 319 DWORDs and one WORD.
func (s *SaveGameInfo) CopyPE32FieldsFrom(source *SaveGameInfo) {
	s.Flags = source.Flags
	s.PathBuf = source.PathBuf
	s.FileNameBuf = source.FileNameBuf
	s.MapNameBuf = source.MapNameBuf
	s.Timestamp = source.Timestamp
	s.Player = source.Player
	s.PlayerLevel = source.PlayerLevel
	s.Stage = source.Stage
}

func (s *SaveGameInfo) Path() string {
	return alloc.GoStringS(s.PathBuf[:])
}
