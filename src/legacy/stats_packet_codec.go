package legacy

import (
	"encoding/binary"
	"time"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func compressWestwoodStatsRLE_42A970(input []byte) []byte {
	var frequency [256]int
	for _, value := range input {
		frequency[value]++
	}
	var marker byte
	for i, count := range frequency {
		if count == 0 {
			marker = byte(i)
			break
		}
		if count < frequency[marker] {
			marker = byte(i)
		}
	}

	output := make([]byte, 1, len(input)+1)
	output[0] = marker
	for start := 0; start < len(input); {
		value := input[start]
		end := start + 1
		for end < len(input) && input[end] == value {
			end++
		}
		// The original counts each complete run in a single wrapping byte.
		run := byte(end - start)
		if run > 3 {
			output = append(output, marker, run, value)
		} else {
			for range run {
				if value == marker {
					output = append(output, marker)
				}
				output = append(output, value)
			}
		}
		start = end
	}
	return output
}

func statsRandomIndexCells() (writeIndex, subtractIndex *uint32) {
	return &legacyAddressableWords.statsRandomWriteIndex_6896A4, &legacyAddressableWords.statsRandomSubtractIndex_6896A8
}

func statsNextRandom_42AAA0(seed *int32) float64 {
	const modulus int32 = 1000000000
	const initConstant int32 = 161803398
	const statsRandomTableOffset_68959C = 741384
	const statsRandomInitializedOffset_6896AC = 741656
	table := memmap.PtrT[[56]int32](0x5D4594, statsRandomTableOffset_68959C)
	initialized := memmap.PtrUint32(0x5D4594, statsRandomInitializedOffset_6896AC)
	writeIndex, subtractIndex := statsRandomIndexCells()

	if *seed < 0 || *initialized == 0 {
		*initialized = 1
		start := *seed
		if start < 0 {
			start = -start
		}
		last := (initConstant - start) % modulus
		table[55] = last
		next := int32(1)
		for i := 1; i < 55; i++ {
			index := (21 * i) % 55
			table[index] = next
			next, last = last-next, next
			if next < 0 {
				next += modulus
			}
		}
		for range 4 {
			for i := 1; i <= 55; i++ {
				diff := table[i] - table[1+(i+30)%55]
				if diff < 0 {
					diff += modulus
				}
				table[i] = diff
			}
		}
		*writeIndex, *subtractIndex, *seed = 0, 31, 1
	}
	*writeIndex++
	*subtractIndex++
	if *writeIndex == 56 {
		*writeIndex = 1
	}
	if *subtractIndex == 56 {
		*subtractIndex = 1
	}
	next := table[*writeIndex] - table[*subtractIndex]
	if next < 0 {
		next += modulus
	}
	table[*writeIndex] = next
	return mulFloat64TowardZero(float64(next), memmap.Float64(0x581450, 8368))
}

func statsPacketSeed(unix int64) int32 {
	seed := int32(unix)
	if seed > 0 {
		seed = -seed
	}
	return seed
}

func encodeWestwoodStatsBlock_42AC50(input []byte, currentTime func() int64) []byte {
	if len(input) < 15 {
		return nil
	}
	seed := statsPacketSeed(currentTime())
	key := uint32(seed)
	mask := make([]byte, len(input))
	random := statsNextRandom_42AAA0(&seed)
	for i := range mask {
		value := x87TruncQwordLow(random * 255)
		if value < 0 {
			value = -value
		}
		mask[i] = byte(value)
		random = statsNextRandom_42AAA0(&seed)
	}

	selectorSeed := statsPacketSeed(currentTime())
	factor := 241
	if len(input) < 241 {
		factor = len(input) - 14
	}
	selector := byte(x87TruncQword(statsNextRandom_42AAA0(&selectorSeed)*float64(factor)) + 10)
	output := make([]byte, len(input)+5)
	position := 0
	for i, value := range input {
		if position == 5 {
			output[position] = selector
			position++
		}
		if position == int(selector) {
			binary.BigEndian.PutUint32(output[position:], key)
			position += 4
		}
		output[position] = value ^ mask[i]
		position++
	}
	return output
}

func statsPacketUnixTime() int64 { return time.Now().Unix() }

func buildWestwoodStatsEnvelope_42A8B0(data []byte) []byte {
	encoded := encodeWestwoodStatsBlock_42AC50(compressWestwoodStatsRLE_42A970(data), statsPacketUnixTime)
	if encoded == nil {
		return nil
	}

	fieldLength := int(uint16(len(encoded)))
	paddedLength := (fieldLength + 3) &^ 3
	packetLength := 12 + paddedLength
	packet := make([]byte, packetLength)
	binary.BigEndian.PutUint16(packet, uint16(packetLength))
	tag := memmap.PtrT[[4]byte](0x587000, 71480)
	copy(packet[4:8], tag[:alloc.StrLenS(tag[:])])
	binary.BigEndian.PutUint16(packet[8:], 20)
	binary.BigEndian.PutUint16(packet[10:], uint16(fieldLength))
	copy(packet[12:], encoded[:fieldLength])
	return packet
}
