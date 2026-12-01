package xwis

import (
	"io"
	"testing"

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
		Access:     AccessOpen,
		Disallow:   0,
		Unk1:       unk1Value,
		LimitRes:   false,
		Resolution: Res640x480,
		Players:    0,
		MaxPlayers: 29,
		MinPing:    -1,
		MaxPing:    -1,
		Port:       defaultGamePort,
		Map:        "headache",
		Name:       "NoxCommunity EU",
		Unk3:       unk3Data,
		Flags:      defaultFlags,
		MapType:    MapTypeArena,
		FragLimit:  15,
		TimeLimit:  0,
		Unknown:    make([]byte, unkLength),
	}, g)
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
