package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var summonWindowOwner struct {
	root   *gui.Window
	grid   *gui.Window
	button *gui.Window
	popup  *gui.Window
}

var summonCageX, summonCageY int32
var summonCount uint32

var summonSelected *summonRecord

func asSummonRecord(pointer unsafe.Pointer) *summonRecord { return (*summonRecord)(pointer) }

func Nox_client_orderCreature(creature, command int) {
	orderSummon(asSummonRecord(alloc.PointerFromNativeWord(uintptr(creature))), int32(command))
}

func orderSummon(record *summonRecord, command int32) {
	packet := [4]byte{0x78, 0, 0, byte(command)}
	if record != nil {
		binary.LittleEndian.PutUint16(packet[1:3], uint16(record.net_code))
	} else if command == 1 {
		return
	}
	GetServer().S().NetList.AddToMsgListCli(31, 0, packet[:])
	hideSummonPopup()
	if command == 0 {
		Nox_xxx_clientPlaySoundSpecial_452D80(777, 100)
	} else {
		Nox_xxx_clientPlaySoundSpecial_452D80(898, 100)
	}
}

func hideSummonPopup() int32 {
	summonWindowOwner.popup.Destroy()
	summonWindowOwner.popup, summonSelected = nil, nil
	Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
	if button := summonWindowOwner.button; button != nil {
		button.DrawData().StateFlags &^= 2
	}
	return 1
}

func Nox_xxx_cliSummonCreat_4C2E50(code, thing int, silent bool) {
	addSummonCreature(int32(code), int32(thing), silent)
}

func Nox_xxx_cliSummonOnDieOrBanish_4C3140(code int, silent bool) {
	removeSummonCreature(int32(code), silent)
}

const (
	summonRecordsBase = 1321052
	summonRecordCount = 4
	summonGridBase    = 1321180
	summonGridSide    = 2
)

type summonRecord struct {
	net_code, thing_id, active uint32
	grid_x, grid_y             int32
	size                       byte
	_                          [3]byte
	slot, highlight            uint32
}

func summonRecordAt(index int) *summonRecord {
	if index < 0 || index >= summonRecordCount {
		return nil
	}
	return memmap.PtrT[summonRecord](0x5D4594, summonRecordsBase+uintptr(index)*unsafe.Sizeof(summonRecord{}))
}

func summonGridCell(x, y int32) **summonRecord {
	if x < 0 || x >= summonGridSide || y < 0 || y >= summonGridSide {
		return nil
	}
	slot := memmap.PtrPtr(0x5D4594, summonGridBase+4*uintptr(y+summonGridSide*x))
	return (**summonRecord)(unsafe.Pointer(slot))
}

func summonAtPosition(pos *ntype.Point32) *summonRecord {
	if pos == nil {
		return nil
	}
	if cell := summonGridCell(int32(pos.X), int32(pos.Y)); cell != nil {
		return *cell
	}
	return nil
}

func clearSummonGrid() *int32 {
	for x := int32(0); x < summonGridSide; x++ {
		for y := int32(0); y < summonGridSide; y++ {
			*summonGridCell(x, y) = nil
		}
	}
	return (*int32)(memmap.PtrOff(0x5D4594, summonGridBase+20))
}

func firstActiveSummon(start int) *summonRecord {
	for i := start; i < summonRecordCount; i++ {
		if record := summonRecordAt(i); record.active != 0 {
			return record
		}
	}
	return nil
}

func firstSummon() *summonRecord {
	return firstActiveSummon(0)
}

func nextSummon(record *summonRecord) *summonRecord {
	if record == nil {
		return nil
	}
	return firstActiveSummon(int(int32(record.slot) + 1))
}

func summonCarnivorousPlant() uint32 {
	if legacyWords.summonGridPlantType_716E8C == 0 {
		legacyWords.summonGridPlantType_716E8C = legacyUint32(GetServer().S().Types.IndByID("CarnivorousPlant"))
	}
	return uint32(legacyWords.summonGridPlantType_716E8C)
}

func summonMayMove(record *summonRecord) bool {
	plant := summonCarnivorousPlant()
	return record.thing_id != plant
}

func summonHasMobile() int32 {
	summonCarnivorousPlant()
	for record := firstSummon(); record != nil; record = nextSummon(record) {
		if summonMayMove(record) {
			return 1
		}
	}
	return 0
}

func addSummonCreature(code, thing int32, silent bool) {
	for record := firstSummon(); record != nil; record = nextSummon(record) {
		if record.net_code == uint32(code) && record.thing_id == uint32(thing) {
			return
		}
	}
	record := allocateSummon()
	if record == nil {
		return
	}
	record.net_code, record.thing_id = uint32(code), uint32(thing)
	record.size = byte(summonCreatureSize(thing))
	packSummonGrid()

	state := memmap.PtrUint8(0x5D4594, 1321200)
	if *state == 0 || *state == 3 {
		if !silent {
			Nox_xxx_clientPlaySoundSpecial_452D80(801, 100)
		}
		*state = 1
		summonWindowOwner.root.Show()
		summonWindowOwner.button.Show()
	}
	summonCount++
}

func summonCreatureSize(thing int32) int32 {
	class := GetClient().Cli().Things.TypeByInd(int(thing)).ObjSubClass
	if class&1 != 0 {
		return 1
	}
	if class&2 != 0 {
		return 2
	}
	return 4
}

func allocateSummon() *summonRecord {
	for i := 0; i < summonRecordCount; i++ {
		if record := summonRecordAt(i); record.active == 0 {
			*record = summonRecord{active: 1, slot: uint32(i)}
			return record
		}
	}
	return nil
}

func packSummonGrid() {
	clearSummonGrid()
	for _, size := range [...]byte{1, 2, 4} {
		for record := firstSummon(); record != nil; record = nextSummon(record) {
			if record.size == size {
				placeSummonInGrid(record)
			}
		}
	}
}

func placeSummonInGrid(record *summonRecord) int32 {
	size := int32(record.size)
	for slot := int32(0); slot < 4; slot += size {
		offset := 184456 + 8*uintptr(slot)
		x := *memmap.PtrInt32(0x587000, offset)
		y := *memmap.PtrInt32(0x587000, offset+4)
		record.grid_x, record.grid_y = int32(x), int32(y)
		if summonGridHasSpace(x, y, size) {
			return int32(setSummonGridRect(x, y, size, record))
		}
	}
	return int32(record.size)
}

func summonGridSpan(size int32) (width, height int32) {
	switch size {
	case 1, 2:
		return 1, size
	case 4:
		return 2, 2
	default:
		return size, size
	}
}

func setSummonGridRect(x, y, size int32, record *summonRecord) int32 {
	width, height := summonGridSpan(size)
	for row := y; row < y+height; row++ {
		for col := x; col < x+width; col++ {
			if cell := summonGridCell(col, row); cell != nil {
				*cell = record
			}
		}
	}
	return y + height
}

func summonGridHasSpace(x, y, size int32) bool {
	width, height := summonGridSpan(size)
	for row := y; row < y+height; row++ {
		for col := x; col < x+width; col++ {
			cell := summonGridCell(col, row)
			if cell == nil || *cell != nil {
				return false
			}
		}
	}
	return true
}

func removeSummonCreature(code int32, silent bool) {
	record := findSummon(code)
	if record == nil {
		return
	}
	if record == summonSelected {
		hideSummonPopup()
	}
	if sprite := GetClient().Cli().Objs.ByNetCodeDynamic(int(code)); sprite != nil {
		sprite.ObjFlags &^= 0x40000000
	}
	setSummonGridRect(int32(record.grid_x), int32(record.grid_y), int32(record.size), nil)
	deactivateSummon(record)
	packSummonGrid()
	summonCount--
	if summonCount == 0 {
		if !silent {
			Nox_xxx_clientPlaySoundSpecial_452D80(802, 100)
		}
		*memmap.PtrUint8(0x5D4594, 1321200) = 3
	}
}

func findSummon(code int32) *summonRecord {
	return summonRecordByNetCode(uint32(code))
}

func summonRecordByNetCode(code uint32) *summonRecord {
	for i := 0; i < summonRecordCount; i++ {
		record := summonRecordAt(i)
		if record.active != 0 && record.net_code == uint32(code) {
			return record
		}
	}
	return nil
}

func deactivateSummon(record *summonRecord) *summonRecord {
	record.active = 0
	return record
}

func hasActiveSummon() bool { return firstSummon() != nil }

// DrawableHasActiveSummon_4C3220 checks the drawable's network code against the active summon records.
func DrawableHasActiveSummon_4C3220(drawable *client.Drawable) int {
	return bool2int(summonRecordByNetCode(drawable.NetCode32) != nil)
}

// Deprecated: use DrawableHasActiveSummon_4C3220.
func Nox_xxx_sprite_4C3220(drawable *client.Drawable) int {
	return DrawableHasActiveSummon_4C3220(drawable)
}
