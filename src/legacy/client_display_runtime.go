package legacy

import (
	"cmp"
	"encoding/binary"
	"image"
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func sortPaletteColors(colors [][4]byte) {
	// Pack the original index into the low byte and sort by the unsigned
	// little-endian word, matching the order used by the display palette.
	slices.SortFunc(colors, func(a, b [4]byte) int {
		return cmp.Compare(binary.LittleEndian.Uint32(a[:]), binary.LittleEndian.Uint32(b[:]))
	})
}

func Get_nox_color_black_2650656() uint32 {
	return uint32(clientRenderColors.black)
}

func Get_nox_color_white_2523948() uint32 {
	return uint32(clientRenderColors.white)
}

func Get_nox_color_violet_2598268() uint32 {
	return uint32(clientRenderColors.violet)
}

func Get_nox_color_red_2589776() uint32 {
	return uint32(clientRenderColors.red)
}

func Get_nox_color_green_2614268() uint32 {
	return uint32(clientRenderColors.green)
}

func Get_nox_color_cyan_2649820() uint32 {
	return uint32(clientRenderColors.cyan)
}

func Get_nox_color_blue_2650684() uint32 {
	return uint32(clientRenderColors.blue)
}

func Get_nox_color_orange_2614256() uint32 {
	return uint32(clientRenderColors.orange)
}

func Get_nox_color_yellow_2589772() uint32 {
	return uint32(clientRenderColors.yellow)
}

func Get_nox_color_black_2650656_ptr() *uint32 {
	return &clientRenderColors.black
}

func Get_nox_color_white_2523948_ptr() *uint32 {
	return &clientRenderColors.white
}

func Get_nox_color_violet_2598268_ptr() *uint32 {
	return &clientRenderColors.violet
}

func Get_nox_color_red_2589776_ptr() *uint32 {
	return &clientRenderColors.red
}

func Get_nox_color_green_2614268_ptr() *uint32 {
	return &clientRenderColors.green
}

func Get_nox_color_cyan_2649820_ptr() *uint32 {
	return &clientRenderColors.cyan
}

func Get_nox_color_blue_2650684_ptr() *uint32 {
	return &clientRenderColors.blue
}

func Get_nox_color_orange_2614256_ptr() *uint32 {
	return &clientRenderColors.orange
}

func Get_nox_color_yellow_2589772_ptr() *uint32 {
	return &clientRenderColors.yellow
}

func Set_nox_color_black_2650656(v uint32) {
	clientRenderColors.black = v
}

func Set_nox_color_white_2523948(v uint32) {
	clientRenderColors.white = v
}

func Set_nox_color_violet_2598268(v uint32) {
	clientRenderColors.violet = v
}

func Set_nox_color_red_2589776(v uint32) {
	clientRenderColors.red = v
}

func Set_nox_color_green_2614268(v uint32) {
	clientRenderColors.green = v
}

func Set_nox_color_cyan_2649820(v uint32) {
	clientRenderColors.cyan = v
}

func Set_nox_color_blue_2650684(v uint32) {
	clientRenderColors.blue = v
}

func Set_nox_color_orange_2614256(v uint32) {
	clientRenderColors.orange = v
}

func Set_nox_color_yellow_2589772(v uint32) {
	clientRenderColors.yellow = v
}

func QuickbarInitialized_460D40() bool {
	return quickbarControlStorage.left != nil
}

func Get_dword_5d4594_831260() int {
	return int(briefingStorage.active)
}

func Get_dword_5d4594_831220() int {
	return int(briefingStorage.mode)
}

func Set_dword_5d4594_831260(v int) {
	briefingStorage.active = uint32(v)
}

func Nox_xxx_playerGet_470A90() int {
	return int(clientTubeState.barsVisible)
}

func Set_nox_win_width(v int) {
	clientDisplayStorageNative.width = int32(v)
}

func Set_nox_win_height(v int) {
	clientDisplayStorageNative.height = int32(v)
}

func resizeClientOverlayViewport(offset uintptr, size image.Point) {
	viewport := memmap.PtrT[[10]uint32](0x5D4594, offset)
	viewport[2], viewport[3] = uint32(size.X), uint32(size.Y)
	viewport[8], viewport[9] = uint32(size.X), uint32(size.Y)
}

func SetFloorBufferCellColumns_973CB0(v int) {
	clientDisplayStorageNative.floorBufferCellColumns_973CB0 = uint32(v)
}

func SetFloorBufferPixelWidth_973CA4(v int) {
	clientDisplayStorageNative.floorBufferPixelWidth_973CA4 = uint32(v)
}

func SetFloorBufferCellRows_973CB4(v int) {
	clientDisplayStorageNative.floorBufferCellRows_973CB4 = uint32(v)
}

func SetFloorBufferPixelHeight_973CAC(v int) {
	clientDisplayStorageNative.floorBufferPixelHeight_973CAC = uint32(v)
}

func SetFloorBufferByteStride_973CA8(v int) {
	clientDisplayStorageNative.floorBufferByteStride_973CA8 = uint32(v)
}

const (
	RenderPaletteOffset_974E40        = 3880   // GAME.EXE 00434804 loads the expanded RGB entries.
	sortedRenderPaletteOffset_69A018  = 809604 // GAME.EXE 00435094 stores the sorted RGB entries.
	sortedRenderPaletteIndices_699B04 = 808304 // GAME.EXE 004350B1 stores each original index.
)

func RebuildSortedRenderPalette_435040() {
	source := memmap.PtrT[[256][4]byte](0x973F18, RenderPaletteOffset_974E40)
	var sorted [256][4]byte
	for i, color := range source {
		sorted[i] = [4]byte{byte(i), color[0], color[1], color[2]}
	}
	sortPaletteColors(sorted[:])
	palette := memmap.PtrT[[256][4]byte](0x5D4594, sortedRenderPaletteOffset_69A018)
	order := memmap.PtrT[[256]byte](0x5D4594, sortedRenderPaletteIndices_699B04)
	for i, color := range sorted {
		palette[i] = [4]byte{color[1], color[2], color[3], 0}
		order[i] = color[0]
	}
}

func ExpandRenderPaletteRGB_435120(expandedRGB, packedRGB unsafe.Pointer) {
	out, in := (*[256][4]byte)(expandedRGB), (*[256][3]byte)(packedRGB)
	for i := range out {
		out[i][0] = in[i][0]
		out[i][1] = in[i][1]
		out[i][2], out[i][3] = in[i][2], 4
	}
}

func PackRenderPaletteRGB_435150(packedRGB, expandedRGB unsafe.Pointer) {
	out, in := (*[256][3]byte)(packedRGB), (*[256][4]byte)(expandedRGB)
	for i := range out {
		out[i][0] = in[i][0]
		out[i][1] = in[i][1]
		out[i][2] = in[i][2]
	}
}
