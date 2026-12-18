package xwis

import (
	"encoding/binary"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	headerLength = 8
	// Packing uses the last nine bytes of the game info buffer for expansion.
	cryptTailLength = 9
)

func encryptTo(out, data []byte) []byte {
	ind := 0
	cnt := 0
	loc := 0
	loc2 := 0
	acc := 0
	for i := 0; i < len(data)-cryptTailLength; i++ {
		for j := 0; j <= 7; j++ {
			if loc == 8 {
				ind++
				loc = 0
			}
			if loc2 == 7 {
				acc ^= 1 << 7
				out[cnt] = byte(acc)
				cnt++
				acc = 0
				loc2 = 0
			}
			var v6 byte
			if ind < len(data) {
				v6 = data[ind]
			}
			v5 := 1 << loc
			v4 := int(v6) & v5
			v3 := v4 >> loc
			acc ^= (v3 << loc2) & 0xFF
			loc++
			loc2++
		}
	}
	return out
}

func decrypt(data []byte) error {
	ind := 0
	cnt := 0
	loc := 0
	for i := 0; i < len(data)-cryptTailLength; i++ {
		var acc byte
		for j := 0; j <= 7; j++ {
			if cnt == 7 {
				cnt = 0
				loc++
			}
			if loc == 8 {
				if ind == len(data) {
					return io.ErrUnexpectedEOF
				}
				data[ind] = 0
				ind++
				loc = 0
			}
			v6 := byte(0)
			if ind < len(data) {
				v6 = data[ind]
			}
			v5 := 1 << loc
			v4 := int(v6) & v5
			v3 := v4 >> loc
			acc ^= byte((v3 << j) & 0xFF)
			loc++
			cnt++
		}
		data[i] = acc
	}
	return nil
}

func decodeGameTopic(topic string) (*GameInfo, *uint32, error) {
	topic = strings.TrimLeft(topic, ":")
	// XWIS prefixes the classic topic with a decimal value and a colon.
	if len(topic) != 0 && '0' <= topic[0] && topic[0] <= '9' {
		prefix, rest, ok := strings.Cut(topic, ":")
		if !ok {
			return nil, nil, io.ErrUnexpectedEOF
		}
		if _, err := strconv.ParseUint(prefix, 10, 32); err != nil {
			return nil, nil, fmt.Errorf("invalid XWIS game topic prefix: %w", err)
		}
		topic = strings.TrimLeft(rest, ":")
	}
	if len(topic) < 4 {
		return nil, nil, io.ErrUnexpectedEOF
	}
	// WOLAPI.dll 2100C858 consumes the g/G marker, the two player
	// counts, then a byte holding the channel-data length plus '0'.
	if topic[0] != 'g' && topic[0] != 'G' {
		return nil, nil, fmt.Errorf("invalid Westwood game topic marker %q", topic[0])
	}
	metadataSize := int(topic[3]) - '0'
	if metadataSize < 0 || metadataSize > 40 {
		return nil, nil, fmt.Errorf("invalid Westwood game topic metadata length %d", metadataSize)
	}
	rulesStart := 4 + metadataSize
	if len(topic) < rulesStart+gameInfoSize+cryptTailLength {
		return nil, nil, io.ErrUnexpectedEOF
	}
	var versionBytes [4]byte
	copy(versionBytes[:], topic[4:rulesStart])
	version := binary.LittleEndian.Uint32(versionBytes[:])
	data := []byte(topic[rulesStart:])
	if err := decrypt(data); err != nil {
		return nil, nil, err
	}

	var g GameInfo
	if err := g.UnmarshalBinary(data); err != nil {
		return nil, nil, err
	}
	return &g, &version, nil
}

var header = []byte{':', 'G', '1', 'P', '3', 0x9a, 0x03, 0x01}

func encodeAndEncrypt(g *GameInfo) ([]byte, error) {
	gdata, err := g.MarshalBinary()
	if err != nil {
		return nil, err
	}
	data := make([]byte, headerLength+len(gdata))
	copy(data, header)
	encryptTo(data[headerLength:], gdata)
	return data, nil
}
