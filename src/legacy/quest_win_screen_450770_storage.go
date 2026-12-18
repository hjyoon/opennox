package legacy

import (
	"cmp"
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type questWinRow450770 struct {
	Player      *server.Player
	Kills       uint16
	Generators  uint16
	Secrets     uint16
	CoopSecrets uint16
	Score       uint32
}

type questWinRowBytes450770 [unsafe.Sizeof(questWinRow450770{})]byte

// The score comparator takes native row pointers, and sorting swaps whole rows.
var questWinStats450770, _ = alloc.New([questwire.ScoreboardSlots]questWinRow450770{})

func questWinRows450770() *[questwire.ScoreboardSlots]questWinRow450770 {
	return questWinStats450770
}

func questWinSortRows450770(count int) {
	// The original swaps whole records, including any native trailing padding.
	rows := (*[questwire.ScoreboardSlots]questWinRowBytes450770)(unsafe.Pointer(questWinRows450770()))
	legacycrt.Sort_56624F(rows[:count], questWinCompareRows450960)
}

func questWinCompareRows450960(a, b *questWinRowBytes450770) int {
	const score = unsafe.Offsetof(questWinRow450770{}.Score)
	return cmp.Compare(binary.LittleEndian.Uint32(b[score:]), binary.LittleEndian.Uint32(a[score:]))
}

func questWinStatLabelWidthSlot_69F970() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.questWinStatLabelWidth_69F970))
}
