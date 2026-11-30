package legacy

import "github.com/opennox/opennox/v1/common/memmap"

func Nox_xxx_packetGetMarshall_476F40() uint32 {
	return objectFieldDrawableCode578B00(Get_dword_5d4594_1096640())
}

func Nox_client_mapZoomIn_4724E0() {
	value := legacyAddressableWords.nox_xxx_minimap_587000_149232 - 10
	SetMinimapZoom(uint32(max(int32(value), 500)))
}

func Nox_client_mapZoomOut_472500() {
	value := legacyAddressableWords.nox_xxx_minimap_587000_149232 + 10
	SetMinimapZoom(uint32(min(int32(value), 4000)))
}

func Nox_xxx_cliSetMinimapZoom_472520(value int) {
	SetMinimapZoom(uint32(value))
}

func Sub_42EB90(value int) {
	*memmap.PtrInt32(0x5D4594, 754052) = int32(value)
}

func Sub_430AA0(mode int) {
	setPrimaryMouseMode(int32(mode))
}

func setPrimaryMouseMode(mode int32) int32 {
	switch mode {
	case 1:
		clientUIWords.mouse_primary, clientUIWords.audio_mask = 1, 9
		return 0
	case 2:
		clientUIWords.mouse_primary, clientUIWords.audio_mask = 2, 13
		return 0
	default:
		clientUIWords.mouse_primary, clientUIWords.audio_mask = 0, 5
		return mode - 2
	}
}

func Sub_430B50(left, top, right, bottom int) {
	setLegacyViewBounds(int32(left), int32(top), int32(right), int32(bottom))
}
