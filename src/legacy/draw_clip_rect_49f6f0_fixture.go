package legacy

/*
#include "GAME2_3.h"
*/
import "C"
import (
	"github.com/opennox/opennox/v1/client/noxrender"
)

func drawClipRectCEntry49F6F0(data *noxrender.RenderData, x, y, w, h int32) int32 {
	saved := currentRenderData_973FA8
	SetCurrentRenderData_973FA8(data)
	defer func() { currentRenderData_973FA8 = saved }()
	return int32(C.nox_client_copyRect_49F6F0(C.int(x), C.int(y), C.int(w), C.int(h)))
}

func drawClipHorizontalCEntry49F780(left, right int32) int32 {
	return int32(C.sub_49F780(C.int(left), C.int(right)))
}

func useDrawClipTestData(data *noxrender.RenderData) func() {
	savedData, savedFlag := currentRenderData_973FA8, renderClipSnapshotActive_713228
	words := (*[11]uint32)(g2ServerMem(1305732))
	savedWords := *words
	SetCurrentRenderData_973FA8(data)
	renderClipSnapshotActive_713228 = 0
	return func() {
		currentRenderData_973FA8, renderClipSnapshotActive_713228 = savedData, savedFlag
		*words = savedWords
	}
}
