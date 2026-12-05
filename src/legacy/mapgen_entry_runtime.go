package legacy

import (
	"os"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenInfoOffset       = 2408
	mapgenInfoSize         = 0x5b8
	mapgenObjectHeadOffset = 1550924
	mapgenMaxAttempts      = 100
)

func mapgenGenerateWithRetries(step func() int) bool {
	for range mapgenMaxAttempts {
		switch step() {
		case 0:
			return false
		case 1:
			return true
		}
	}
	return false
}

func mapgenFileAbsent(name string) bool {
	_, err := ifs.Stat(name)
	return os.IsNotExist(err)
}

func mapgenMoveScratchObjects(allowMissing bool) bool {
	root := datapath.Data()
	temporary := root + `\nc.obj`
	blend := root + `\blend.obj`
	if (!allowMissing || !mapgenFileAbsent(temporary)) && ifs.Remove(temporary) != nil {
		return false
	}
	if allowMissing && mapgenFileAbsent(blend) {
		return true
	}
	return ifs.Rename(blend, temporary) == nil
}

func mapgenResetHeader() []byte {
	info := memmap.Slice(0x973F18, mapgenInfoOffset)[:mapgenInfoSize]
	clear(info)
	return info
}

func startMapGeneration(step func() int) int {
	Nox_xxx_mapSwitchLevel_4D12E0(true)
	noxflags.SetGame(noxflags.GameMapGeneration)
	previous := memmap.PtrPtr(0x5D4594, mapgenObjectHeadOffset)
	*previous = unsafe.Pointer(GetServer().S().Objs.GetAndZeroObjects())
	info := mapgenResetHeader()
	if !mapgenGenerateWithRetries(step) || !mapgenMoveScratchObjects(true) {
		return 0
	}
	for obj := GetServer().S().Objs.First(); obj != nil; obj = obj.Next() {
		obj.ScriptIDVal = 0
	}
	Nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(&info[0]))
	name := alloc.GoString(mapgenNameSlot())
	directory := datapath.Data() + `\Maps\$` + name
	_ = ifs.Mkdir(directory)
	if !Nox_xxx_mapSaveMap_51E010(directory+`\$`+name+".map", 1) {
		return 0
	}
	Nox_xxx_mapSwitchLevel_4D12E0(true)
	GetServer().S().Objs.SetObjects((*server.Object)(*previous))
	*previous = nil
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	return 1
}

func startMapGenerationAlt(step func() int) int {
	noxflags.SetGame(noxflags.GameMapGeneration)
	info := mapgenResetHeader()
	if !mapgenGenerateWithRetries(step) || !mapgenMoveScratchObjects(false) {
		return 0
	}
	Nox_xxx_mapGenMakeInfo_4D5DB0(unsafe.Pointer(&info[0]))
	noxflags.UnsetGame(noxflags.GameMapGeneration)
	return 1
}

func mapgenNameSlot() *byte {
	return (*byte)(memmap.PtrOff(0x587000, mapgenAreaNameOffset_5B74E4))
}

func mapgenGenerationStep() int { return int(runMapgenStep(mapgenBuildRooms)) }

func Nox_xxx_mapGenStart_4D4320() int { return startMapGeneration(mapgenGenerationStep) }
