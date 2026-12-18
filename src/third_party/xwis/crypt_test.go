package xwis

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	xwisListPrefix    = "128:"
	fixtureRulesStart = len(xwisListPrefix) + headerLength
	encodedInfoHdr    = "128::G1P3\x9a\x03\x01\x80\xfe\x83\x80\xd0\xe3\xff\xff\xff\xff\xfbĄ\xadٰ\xe4\u008d\xc3\u058c\x80\xa7\xef\xf0\x8d\xfa֭ۺ\xee\xd2\xd1ˇ\xa4Ѫ\xff\xff\xff\xff\xff\xff\xfb\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\x87¼\x80\x80\x80"
	decodedInfo       = "\x00\xff\x00\x00\x1d\xff\xff\xff\xff\x9eHheadache\x00NoxCommunity EU\xff\xff\xff\xff\xff\xef\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff\a!\x0f\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00"
)

func TestDecrypt(t *testing.T) {
	data := []byte(encodedInfoHdr[fixtureRulesStart:])
	require.NoError(t, decrypt(data))
	require.Equal(t, decodedInfo, string(data))
}

func TestEncrypt(t *testing.T) {
	data := []byte(decodedInfo)
	out := make([]byte, len(data))
	encryptTo(out, data)
	require.Equal(t, encodedInfoHdr[fixtureRulesStart:], string(out))
}

func TestDecodeEncode(t *testing.T) {
	g, version, err := decodeGameTopic(encodedInfoHdr)
	require.NoError(t, err)
	require.Equal(t, uint32(0x0001039a), *version)
	data, err := encodeAndEncrypt(g)
	require.NoError(t, err)
	require.Equal(t, encodedInfoHdr[len(xwisListPrefix):], string(data))
}

func TestDecodeGameInfoTruncated(t *testing.T) {
	for size := 0; size < len(encodedInfoHdr); size++ {
		info, version, err := decodeGameTopic(encodedInfoHdr[:size])
		require.ErrorIs(t, err, io.ErrUnexpectedEOF, "length %d", size)
		require.Nil(t, info, "length %d", size)
		require.Nil(t, version, "length %d", size)
	}
}

func TestDecodeGameInfoExhaustedBuffer(t *testing.T) {
	topic := "G1P0" + strings.Repeat("\x80", gameInfoSize+cryptTailLength+2)
	info, version, err := decodeGameTopic(topic)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Nil(t, info)
	require.Nil(t, version)
}

func TestDecodeClassicGameTopicChannelData(t *testing.T) {
	for _, tc := range []struct {
		metadata string
		version  uint32
	}{
		{},
		{"\x81", 0x81},
		{"\x9a\x03\x01", 0x0001039a},
		{"\x9a\x03\x0f\x11", 0x110f039a},
		{"\x9a\x03\x01\xff" + strings.Repeat("X", 36), 0xff01039a},
	} {
		topic := "g1P" + string(rune('0'+len(tc.metadata))) + tc.metadata + encodedInfoHdr[fixtureRulesStart:]
		info, version, err := decodeGameTopic(topic)
		require.NoError(t, err, "metadata size %d", len(tc.metadata))
		require.Equal(t, "NoxCommunity EU", info.Name)
		require.Equal(t, tc.version, *version)
	}
	for _, prefix := range []string{"G1P/", "G1PY", "z1P0"} {
		info, version, err := decodeGameTopic(prefix + encodedInfoHdr[fixtureRulesStart:])
		require.Error(t, err, "prefix %q", prefix)
		require.Nil(t, info)
		require.Nil(t, version)
	}
}
