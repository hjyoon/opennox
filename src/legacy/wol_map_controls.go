package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_4375C0(enabled int) {
	count := Get_nox_wol_server_result_cnt_815088()
	for id := int32(10070); id <= int32(count+10069); id++ {
		legacyWindowChildByID(wolWindowStorage.root, id).SetEnabled(int32(enabled) != 0)
	}
}

func Sub_437860(x, y int) int {
	px, py := int32(x), int32(y)
	bounds := memmap.PtrT[[4][4]int16](0x587000, 87528)
	for index, rect := range bounds {
		if int32(rect[0]) < px && px < int32(rect[2]) && int32(rect[1]) < py && py < int32(rect[3]) {
			return index
		}
	}
	return 0
}

func Sub_4379C0() {
	if Get_dword_587000_87408() == 1 && wolWindowStorage.gameList != nil {
		wolWindowStorage.gameList.Func94(gui.AsWindowEvent(16399, 0, 0))
	}
}

func Sub_49FF20() { clearWOLMapGeometry() }

func clearWOLMapGeometry() *mapAngleRemap {
	if legacyWords.dword_5d4594_1305788 == 0 {
		return nil
	}
	result := resetMapPolygonStorage()
	legacyWords.dword_5d4594_1305788 = 0
	return result
}
