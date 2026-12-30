package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var summonWindowOwner struct {
	root   *gui.Window // PE32 address 00716DDC, installed at 004C1DC3.
	grid   *gui.Window // PE32 address 00716DE0, installed at 004C1DEA.
	button *gui.Window // PE32 address 00716DE4, installed at 004C1F16.
	popup  *gui.Window // PE32 address 00716DE8, installed at 004C266C.
}

var (
	summonCageX_716DB0       int32
	summonCageY_716DB4       int32
	activeSummonCount_716E80 uint32
	selectedSummon_716E88    *summonRecord
)

const (
	summonBanishCommand = iota
	summonObserveCommand
	summonIdleCommand
	summonGuardCommand
	summonEscortCommand
	summonHuntCommand
)

const summonUISoundVolume = 100

func asSummonRecord(pointer unsafe.Pointer) *summonRecord { return (*summonRecord)(pointer) }

func Nox_client_orderCreature(recordPointerWord, command int) {
	sendSummonOrder_4C2A84(asSummonRecord(alloc.PointerFromNativeWord(uintptr(recordPointerWord))), int32(command))
}

// sendSummonOrder_4C2A84 follows the command packet builder in GAME.EXE
// at PE32 file offset 0x0C2A84. A zero network code addresses the roster.
func sendSummonOrder_4C2A84(record *summonRecord, command int32) {
	packet := [server.NetworkTryCreatureCommandPacketSize51BAD0]byte{0: byte(netmsg.MSG_TRY_CREATURE_COMMAND), 3: byte(command)}
	if record != nil {
		binary.LittleEndian.PutUint16(packet[1:3], uint16(record.netCode))
	} else if command == summonObserveCommand {
		return
	}
	GetServer().S().NetList.AddToMsgListCli(server.HostPlayerIndex, netlist.Kind0, packet[:])
	hideSummonPopup_4C2470()
	if command == summonBanishCommand {
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundBigGong, summonUISoundVolume)
	} else {
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundSummonClick, summonUISoundVolume)
	}
}

func hideSummonPopup_4C2470() int32 {
	summonWindowOwner.popup.Destroy()
	summonWindowOwner.popup, selectedSummon_716E88 = nil, nil
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSelect, summonUISoundVolume)
	if button := summonWindowOwner.button; button != nil {
		button.DrawData().StateFlags &^= summonOrderButtonHighlightBit
	}
	return 1
}

func Nox_xxx_cliSummonCreat_4C2E50(netCode, creatureTypeIndex int, silent bool) {
	addSummonCreature_4C2E50(int32(netCode), int32(creatureTypeIndex), silent)
}

func Nox_xxx_cliSummonOnDieOrBanish_4C3140(netCode int, silent bool) {
	removeSummonCreature_4C3140(int32(netCode), silent)
}

const (
	summonRecordsOffset_716DF0    = 0x716DF0 - 0x5D4594
	summonRecordStride_4C2F2D     = 0x20
	summonRecordCount             = 4
	summonGridOffset_716E70       = 0x716E70 - 0x5D4594
	summonGridSlotStride_4C308D   = 4
	summonGridSide                = 2
	summonPlacementOffset_5B4088  = 0x5B4088 - 0x587000
	summonCagePhaseOffset_716E84  = 0x716E84 - 0x5D4594
	summonOrderButtonHighlightBit = 2 // GAME.EXE 004C2501 sets this draw-data flag.
	summonFootprintSmall          = 1 // One grid cell.
	summonFootprintMedium         = 2 // One column, two rows.
	summonFootprintLarge          = 4 // Two columns, two rows.
)

const (
	summonCageHidden = iota
	summonCageOpening
	summonCageShown
	summonCageClosing
)

type summonRecord struct {
	netCode              uint32 // PE32 +0x00. Stored at 004C2E86 and matched at 004C31E3.
	creatureTypeIndex    uint32 // PE32 +0x04. Stored at 004C2E88.
	activeMarker         uint32 // PE32 +0x08. Set at 004C2F54 and cleared at 004C3214.
	gridColumn           int32  // PE32 +0x0C. Candidate column stored at 004C2FE8.
	gridRow              int32  // PE32 +0x10. Candidate row stored at 004C2FF3.
	footprint            byte   // PE32 +0x14. Cell count written at 004C2E93.
	_                    [3]byte
	recordIndex          uint32 // PE32 +0x18. Stored at 004C2F61; next scan starts one record later.
	pendingCellHighlight uint32 // PE32 +0x1C. Read at 004C2188 and cleared at 004C21A7.
}

var (
	_ = [1]struct{}{}[unsafe.Sizeof(summonRecord{})-summonRecordStride_4C2F2D]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.creatureTypeIndex)-0x04]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.activeMarker)-0x08]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.gridColumn)-0x0C]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.gridRow)-0x10]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.footprint)-0x14]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.recordIndex)-0x18]
	_ = [1]struct{}{}[unsafe.Offsetof(summonRecord{}.pendingCellHighlight)-0x1C]
)

func summonRecordAt(index int) *summonRecord {
	if index < 0 || index >= summonRecordCount {
		return nil
	}
	return memmap.PtrT[summonRecord](0x5D4594, summonRecordsOffset_716DF0+uintptr(index)*summonRecordStride_4C2F2D)
}

// summonGridCell uses the column-major PE32 table read by 004C2410. PtrPtr
// keeps each original 4-byte slot address while holding a native-width pointer.
func summonGridCell(column, row int32) **summonRecord {
	if column < 0 || column >= summonGridSide || row < 0 || row >= summonGridSide {
		return nil
	}
	slotIndex := row + summonGridSide*column
	slot := memmap.PtrPtr(0x5D4594, summonGridOffset_716E70+summonGridSlotStride_4C308D*uintptr(slotIndex))
	return (**summonRecord)(unsafe.Pointer(slot))
}

func summonAtGridPoint_4C2410(gridPoint *ntype.Point32) *summonRecord {
	if gridPoint == nil {
		return nil
	}
	if cell := summonGridCell(gridPoint.X, gridPoint.Y); cell != nil {
		return *cell
	}
	return nil
}

func clearSummonGrid_4C2BF0() *int32 {
	for column := int32(0); column < summonGridSide; column++ {
		for row := int32(0); row < summonGridSide; row++ {
			*summonGridCell(column, row) = nil
		}
	}
	// GAME.EXE 004C2C13 returns the cursor after its final cell write.
	return memmap.PtrInt32(0x5D4594, summonCagePhaseOffset_716E84)
}

func firstActiveSummon(startIndex int) *summonRecord {
	for recordIndex := startIndex; recordIndex < summonRecordCount; recordIndex++ {
		if record := summonRecordAt(recordIndex); record.activeMarker != 0 {
			return record
		}
	}
	return nil
}

func firstActiveSummon_4C2D60() *summonRecord {
	return firstActiveSummon(0)
}

func nextActiveSummon_4C2D90(record *summonRecord) *summonRecord {
	if record == nil {
		return nil
	}
	return firstActiveSummon(int(int32(record.recordIndex) + 1))
}

func summonCarnivorousPlant() uint32 {
	if legacyWords.summonImmobilePlantType_716E8C == 0 {
		legacyWords.summonImmobilePlantType_716E8C = legacyUint32(GetServer().S().Types.IndByID("CarnivorousPlant"))
	}
	return uint32(legacyWords.summonImmobilePlantType_716E8C)
}

func summonCanTakeMoveOrder_4C2DD0(record *summonRecord) bool {
	plant := summonCarnivorousPlant()
	return record.creatureTypeIndex != plant
}

func hasMobileSummon_4C2E00() int32 {
	summonCarnivorousPlant()
	for record := firstActiveSummon_4C2D60(); record != nil; record = nextActiveSummon_4C2D90(record) {
		if summonCanTakeMoveOrder_4C2DD0(record) {
			return 1
		}
	}
	return 0
}

// addSummonCreature_4C2E50 follows the registration and cage-opening path at
// GAME.EXE PE32 file offset 0x0C2E50.
func addSummonCreature_4C2E50(netCode, creatureTypeIndex int32, silent bool) {
	for record := firstActiveSummon_4C2D60(); record != nil; record = nextActiveSummon_4C2D90(record) {
		if record.netCode == uint32(netCode) && record.creatureTypeIndex == uint32(creatureTypeIndex) {
			return
		}
	}
	record := allocateSummonRecord_4C2F20()
	if record == nil {
		return
	}
	record.netCode, record.creatureTypeIndex = uint32(netCode), uint32(creatureTypeIndex)
	record.footprint = byte(summonCreatureFootprint_4C2EF0(creatureTypeIndex))
	packSummonGrid_4C2F70()

	phase := memmap.PtrUint8(0x5D4594, summonCagePhaseOffset_716E84)
	if *phase == summonCageHidden || *phase == summonCageClosing {
		if !silent {
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundCreatureCageAppears, summonUISoundVolume)
		}
		*phase = summonCageOpening
		summonWindowOwner.root.Show()
		summonWindowOwner.button.Show()
	}
	activeSummonCount_716E80++
}

func summonCreatureFootprint_4C2EF0(creatureTypeIndex int32) int32 {
	subclass := object.MonsterClass(GetClient().Cli().Things.TypeByInd(int(creatureTypeIndex)).ObjSubClass)
	if subclass.Has(object.MonsterSmall) {
		return summonFootprintSmall
	}
	if subclass.Has(object.MonsterMedium) {
		return summonFootprintMedium
	}
	return summonFootprintLarge
}

func allocateSummonRecord_4C2F20() *summonRecord {
	for recordIndex := 0; recordIndex < summonRecordCount; recordIndex++ {
		if record := summonRecordAt(recordIndex); record.activeMarker == 0 {
			*record = summonRecord{activeMarker: 1, recordIndex: uint32(recordIndex)}
			return record
		}
	}
	return nil
}

// packSummonGrid_4C2F70 walks the three footprint classes from small to large.
// GAME.EXE at PE32 file offset 0x0C2F70 scans records in slot order within each class.
func packSummonGrid_4C2F70() {
	clearSummonGrid_4C2BF0()
	for _, footprint := range [...]byte{summonFootprintSmall, summonFootprintMedium, summonFootprintLarge} {
		for record := firstActiveSummon_4C2D60(); record != nil; record = nextActiveSummon_4C2D90(record) {
			if record.footprint == footprint {
				placeSummonInGrid_4C2FD0(record)
			}
		}
	}
}

func placeSummonInGrid_4C2FD0(record *summonRecord) int32 {
	footprint := int32(record.footprint)
	placements := memmap.PtrT[[summonGridSide * summonGridSide]ntype.Point32](0x587000, summonPlacementOffset_5B4088)
	for candidateIndex := int32(0); candidateIndex < int32(len(placements)); candidateIndex += footprint {
		candidate := placements[candidateIndex]
		record.gridColumn, record.gridRow = candidate.X, candidate.Y
		if summonGridFootprintIsFree_4C30C0(candidate.X, candidate.Y, footprint) {
			return writeSummonGridFootprint_4C3030(candidate.X, candidate.Y, footprint, record)
		}
	}
	return int32(record.footprint)
}

func summonGridSpan(footprint int32) (columns, rows int32) {
	switch footprint {
	case summonFootprintSmall, summonFootprintMedium:
		return 1, footprint
	case summonFootprintLarge:
		return 2, 2
	default:
		return footprint, footprint
	}
}

func writeSummonGridFootprint_4C3030(gridColumn, gridRow, footprint int32, record *summonRecord) int32 {
	columns, rows := summonGridSpan(footprint)
	for row := gridRow; row < gridRow+rows; row++ {
		for column := gridColumn; column < gridColumn+columns; column++ {
			if cell := summonGridCell(column, row); cell != nil {
				*cell = record
			}
		}
	}
	return gridRow + rows
}

func summonGridFootprintIsFree_4C30C0(gridColumn, gridRow, footprint int32) bool {
	columns, rows := summonGridSpan(footprint)
	for row := gridRow; row < gridRow+rows; row++ {
		for column := gridColumn; column < gridColumn+columns; column++ {
			cell := summonGridCell(column, row)
			if cell == nil || *cell != nil {
				return false
			}
		}
	}
	return true
}

func removeSummonCreature_4C3140(netCode int32, silent bool) {
	record := findActiveSummon_4C31D0(netCode)
	if record == nil {
		return
	}
	if record == selectedSummon_716E88 {
		hideSummonPopup_4C2470()
	}
	if drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(netCode)); drawable != nil {
		drawable.ObjFlags &^= object.FlagSelected
	}
	writeSummonGridFootprint_4C3030(record.gridColumn, record.gridRow, int32(record.footprint), nil)
	deactivateSummon_4C3210(record)
	packSummonGrid_4C2F70()
	activeSummonCount_716E80--
	if activeSummonCount_716E80 == 0 {
		if !silent {
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundCreatureCageHides, summonUISoundVolume)
		}
		*memmap.PtrUint8(0x5D4594, summonCagePhaseOffset_716E84) = summonCageClosing
	}
}

func findActiveSummon_4C31D0(netCode int32) *summonRecord {
	return summonRecordByNetCode(uint32(netCode))
}

func summonRecordByNetCode(netCode uint32) *summonRecord {
	for recordIndex := 0; recordIndex < summonRecordCount; recordIndex++ {
		record := summonRecordAt(recordIndex)
		if record.activeMarker != 0 && record.netCode == netCode {
			return record
		}
	}
	return nil
}

func deactivateSummon_4C3210(record *summonRecord) *summonRecord {
	record.activeMarker = 0
	return record
}

func hasActiveSummon_4C3260() bool { return firstActiveSummon_4C2D60() != nil }

// DrawableHasActiveSummon_4C3220 checks the drawable's network code against the active summon records.
func DrawableHasActiveSummon_4C3220(drawable *client.Drawable) int {
	return bool2int(summonRecordByNetCode(drawable.NetCode32) != nil)
}

// Deprecated: use DrawableHasActiveSummon_4C3220.
func Nox_xxx_sprite_4C3220(drawable *client.Drawable) int {
	return DrawableHasActiveSummon_4C3220(drawable)
}
