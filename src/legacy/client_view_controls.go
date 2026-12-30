package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const deferredEscapeRequestOffset_68C718 = 754052 // GAME.EXE 0042EB94 stores the pending Escape action.

func copyPreviousCameraCenter_435690(dst *[2]int32) *[2]int32 {
	if dst == nil {
		return nil
	}
	var center [2]int32
	if GetClient != nil {
		if front := GetClient(); front != nil {
			center = front.Cli().PreviousCameraCenter_69A6F8()
		}
	}
	*dst = center
	return dst
}

func HighlightedDrawableNetCode_476F40() uint32 {
	return objectFieldDrawableCode578B00(CursorHighlight_6E0154())
}

func Nox_client_mapZoomIn_4724E0() {
	zoom := readMinimapZoom_472530() - 10
	SetMinimapZoom(uint32(max(zoom, 500)))
}

func Nox_client_mapZoomOut_472500() {
	zoom := readMinimapZoom_472530() + 10
	SetMinimapZoom(uint32(min(zoom, 4000)))
}

func Nox_xxx_cliSetMinimapZoom_472520(zoom int) {
	SetMinimapZoom(uint32(zoom))
}

func SetDeferredEscapeRequest_42EB90(value int) {
	*memmap.PtrInt32(0x5D4594, deferredEscapeRequestOffset_68C718) = int32(value)
}

func SetPickupMouseButton_430AA0(mode int) {
	setPickupMouseButton_430AA0(int32(mode))
}

func setPickupMouseButton_430AA0(mode int32) int32 {
	switch mode {
	case 1:
		clientUIWords.pickupMouseButton_699150, clientUIWords.pickupMouseDownCode_59AB84 = 1, 9
		return 0
	case 2:
		clientUIWords.pickupMouseButton_699150, clientUIWords.pickupMouseDownCode_59AB84 = 2, 13
		return 0
	default:
		clientUIWords.pickupMouseButton_699150, clientUIWords.pickupMouseDownCode_59AB84 = 0, 5
		return mode - 2
	}
}

func SetViewportClipBounds_430B50(left, top, right, bottom int) {
	setViewportClipBounds_430B50(int32(left), int32(top), int32(right), int32(bottom))
}
