package server

import (
	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/log"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

var (
	gamedataLog = log.New("gamedata")
)

type serverBalance struct {
	file *balance.File
}

func (s *serverBalance) Free() {
	s.file = nil
}

func (s *serverBalance) Read() error {
	s.file = nil
	var err error
	s.file, err = balance.ReadBalance(datapath.Data(balance.GamedataFile))
	if err != nil {
		gamedataLog.Println("error parsing gamedata:", err)
	}
	return err
}

func (s *serverBalance) Tag() balance.Tag {
	return balanceTag_419BAF(noxflags.GetGame())
}

func balanceTag_419BAF(flags noxflags.GameFlag) balance.Tag {
	// Original 419BAF-419BD1 selects SOLO for either Coop or flag 22.
	if flags.Has(noxflags.GameModeCoop | noxflags.GameMapEditor) {
		return balance.TagSolo
	}
	return balance.TagArena
}

func (s *serverBalance) Float(key string) float64 {
	return s.FloatForGameFlags(key, noxflags.GetGame())
}

// FloatForGameFlags reads the value using the game's own balance mode.
func (s *serverBalance) FloatForGameFlags(key string, flags noxflags.GameFlag) float64 {
	return s.file.FloatDef(balanceTag_419BAF(flags), key, 0)
}

// Float32 returns a balance value as stored by the original gameplay FSTP.
func (s *serverBalance) Float32(key string) float32 {
	return legacycrt.Float32TowardZero(s.Float(key))
}

// Int32 converts the stored balance value through GAME.EXE 00419A70.
func (s *serverBalance) Int32(key string) int32 {
	return X87TruncateSignedDWORD419A70(s.Float32(key))
}

// EliminationCountdownSeconds preserves the binary32 spill followed by the
// signed DWORD conversion in the original elimination countdown.
func EliminationCountdownSeconds(value float64) int {
	return int(X87TruncateSignedDWORD419A70(experienceSpill32TowardZero(value)))
}

func (s *serverBalance) FloatInd(key string, i int) float64 {
	if i < 0 {
		return 0
	}
	tag := s.Tag()
	arr := s.file.Array(tag, key)
	if i >= len(arr) {
		return 0
	}
	return arr[i]
}

// Float32Ind returns a stored binary32 element as read by GAME.EXE 00419D70.
func (s *serverBalance) Float32Ind(key string, i int) float32 {
	return legacycrt.Float32TowardZero(s.FloatInd(key, i))
}
