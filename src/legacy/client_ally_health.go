package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	clientAllyHealthOffset = 1200916
	clientAllyHealthCount  = 32
)

type clientAllyHealth struct {
	code      uint32
	alternate byte
	_         byte
	current   uint16
	maximum   uint16
	_         uint16
	active    uint32
}

var _ = [1]struct{}{}[unsafe.Sizeof(clientAllyHealth{})-16]

func clientAllyHealthRecords() *[clientAllyHealthCount]clientAllyHealth {
	return (*[clientAllyHealthCount]clientAllyHealth)(memmap.PtrOff(0x5D4594, clientAllyHealthOffset))
}

func clientAllyHealthFind(code uint32) *clientAllyHealth {
	tab := clientAllyHealthRecords()
	for i := range tab {
		if entry := &tab[i]; entry.active != 0 && entry.code == code {
			return entry
		}
	}
	return nil
}

func clientAllyHealthFree() *clientAllyHealth {
	tab := clientAllyHealthRecords()
	for i := range tab {
		if entry := &tab[i]; entry.active == 0 {
			return entry
		}
	}
	return nil
}

func resetClientAllyHealth() unsafe.Pointer {
	tab := clientAllyHealthRecords()
	for i := range tab {
		record := &tab[i]
		record.code, record.alternate, record.current, record.maximum, record.active = 0, 0, 0, 0, 0
	}
	return memmap.PtrOff(0x5D4594, clientAllyHealthOffset+unsafe.Sizeof(*tab)+unsafe.Offsetof(tab[0].current))
}

func Sub_4951C0() { resetClientAllyHealth() }

func Nox_xxx_unitSpriteCheckAlly_4951F0(code int) bool {
	return clientAllyHealthFind(uint32(code)) != nil
}

func LoadClientSparkTypes_494F00() int {
	names := [...]string{"Spark", "BlueSpark", "YellowSpark", "CyanSpark", "GreenSpark", "Puff"}
	things := GetClient().Cli().Things
	for index, name := range names {
		id := uint32(things.IndByID(name))
		if index == 1 {
			legacyWords.blueSparkType_6F981C = legacyUint32(id)
		} else {
			*memmap.PtrUint32(0x5D4594, 1200772+4*uintptr(index)) = id
		}
		if id == 0 {
			return 0
		}
	}
	for index, name := range names[:5] {
		id := uint32(things.IndByID(name))
		*memmap.PtrUint32(0x5D4594, 1200812+4*uintptr(index)) = id
		if id == 0 {
			return 0
		}
	}
	violet := things.IndByID("VioletSpark")
	legacyWords.violetSparkType_6F9830 = legacyUint32(violet)
	return bool2int(violet != 0)
}

func registerAllyHealth(code uint32, current, maximum uint16) int32 {
	for _, record := range clientAllyHealthRecords() {
		if record.active == 1 && record.code == code {
			return 1
		}
	}
	record := clientAllyHealthFree()
	if record == nil {
		return 0
	}
	record.code, record.alternate, record.active = code, 0, 1
	record.current, record.maximum = current, maximum
	return 1
}

func unregisterAllyHealth(code uint32) int32 {
	record := clientAllyHealthFind(code)
	if record == nil {
		return 0
	}
	record.active = 0
	return 1
}

func setAllyHealthColor(code uint32, alternate byte) int32 {
	record := clientAllyHealthFind(code)
	if record == nil {
		return 0
	}
	record.alternate = alternate
	return 1
}

func setAllyHealthMaximum(code uint32, current, maximum uint16) int32 {
	record := clientAllyHealthFind(code)
	if record == nil {
		return 0
	}
	record.current, record.maximum = current, maximum
	return 1
}

func setAllyHealthCurrent(code uint32, current uint16) int32 {
	record := clientAllyHealthFind(code)
	if record == nil {
		return 0
	}
	record.current = current
	return 1
}

func Sub_495060(code, current, maximum int) int {
	return int(registerAllyHealth(uint32(code), uint16(current), uint16(maximum)))
}

func Sub_4950C0(code int) int {
	return int(unregisterAllyHealth(uint32(code)))
}

func Sub_495180(code int) (current, maximum int, alternate, ok bool) {
	record := clientAllyHealthFind(uint32(code))
	if record == nil {
		return 0, 0, false, false
	}
	return int(record.current), int(record.maximum), record.alternate != 0, true
}
