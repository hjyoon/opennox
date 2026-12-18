package xwis

import (
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestClassString(t *testing.T) {
	require.Equal(t, "<none>", Class(0).String())
	require.Equal(t, "WIZ", ClassWizard.String())
	require.Equal(t, "WIZ | CON | Class(0x20)", (ClassWizard | ClassConjurer | 32).String())
}

func TestGameInfoDecode(t *testing.T) {
	var g GameInfo
	err := g.UnmarshalBinary([]byte(decodedInfo))
	require.NoError(t, err)
	require.Equal(t, GameInfo{
		Access:       AccessOpen,
		Disallow:     0,
		Unk1:         unk1Value,
		LimitRes:     false,
		Resolution:   Res640x480,
		Players:      0,
		MaxPlayers:   29,
		MinPing:      -1,
		MaxPing:      -1,
		Port:         defaultGamePort,
		Map:          "headache",
		Name:         "NoxCommunity EU",
		Unk3:         unk3Data,
		Flags:        defaultFlags,
		MapType:      MapTypeArena,
		FragLimit:    15,
		TimeLimit:    0,
		Unknown:      make([]byte, unkLength),
		roomRulesSet: true,
	}, g)
}

func TestExplicitWOLRoomRulesKeepZeroFields(t *testing.T) {
	info := GameInfo{MaxPlayers: 32, Resolution: Res640x480, TimeLimit: 20 * time.Minute, NewGameRequest: 1}
	info.SetRoomRules(0, [28]byte{})
	info.setDefaults()
	data, err := info.MarshalBinary()
	require.NoError(t, err)
	require.Len(t, data, gameInfoSize+unkLength)
	require.Equal(t, []byte{0, 0, 0, 0, 32, 0, 0, 0, 0, 0, 0}, data[:11])
	require.Equal(t, make([]byte, 28), data[35:63])
	require.Equal(t, []byte{20, 1}, data[67:69])
	var decoded GameInfo
	require.NoError(t, decoded.UnmarshalBinary(data))
	require.Equal(t, info, decoded)
}

func TestGameInfoNondefaultPortRoundTrip(t *testing.T) {
	g := GameInfo{Port: 18601}
	g.setDefaults()
	data, err := g.MarshalBinary()
	require.NoError(t, err)
	require.Equal(t, []byte{0xa9, 0x48}, data[9:11])
	var decoded GameInfo
	require.NoError(t, decoded.UnmarshalBinary(data))
	require.Equal(t, g.Port, decoded.Port)
}

func TestGameInfoUnmarshalTruncated(t *testing.T) {
	var g GameInfo
	for size := 0; size < gameInfoSize; size++ {
		err := g.UnmarshalBinary([]byte(decodedInfo[:size]))
		require.ErrorIs(t, err, io.ErrUnexpectedEOF, "length %d", size)
	}
	require.NoError(t, g.UnmarshalBinary([]byte(decodedInfo[:gameInfoSize])))
}
