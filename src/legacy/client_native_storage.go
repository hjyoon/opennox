package legacy

/*
#include "client_native_storage.h"
*/
import "C"

import (
	"unsafe"
)

var clientDisplayStorage = (*C.nox_client_display_state_t)(unsafe.Pointer(clientDisplayStorageNative))

var (
	_ [C.sizeof_nox_client_display_state_t - unsafe.Sizeof(clientDisplayState{})]struct{}
	_ [unsafe.Sizeof(clientDisplayState{}) - C.sizeof_nox_client_display_state_t]struct{}
	_ [unsafe.Offsetof(C.nox_client_display_state_t{}.edge_images) - unsafe.Offsetof(clientDisplayState{}.floorEdgeImageTables_862400)]struct{}
	_ [unsafe.Offsetof(clientDisplayState{}.floorEdgeImageTables_862400) - unsafe.Offsetof(C.nox_client_display_state_t{}.edge_images)]struct{}
)

//export nox_client_display_storage
func nox_client_display_storage() *C.nox_client_display_state_t { return clientDisplayStorage }

//export nox_client_audio_storage
func nox_client_audio_storage() *C.nox_client_audio_state_t {
	return (*C.nox_client_audio_state_t)(unsafe.Pointer(clientAudioStorage))
}

var (
	_ [C.sizeof_nox_client_audio_state_t - unsafe.Sizeof(clientAudioState{})]struct{}
	_ [unsafe.Sizeof(clientAudioState{}) - C.sizeof_nox_client_audio_state_t]struct{}
	_ [unsafe.Offsetof(C.nox_client_audio_state_t{}.music_state) - unsafe.Offsetof(clientAudioState{}.musicPlaybackPhase_69BA70)]struct{}
	_ [unsafe.Offsetof(clientAudioState{}.musicPlaybackPhase_69BA70) - unsafe.Offsetof(C.nox_client_audio_state_t{}.music_state)]struct{}
)

var clientItemStorage = (*C.nox_client_item_state_t)(unsafe.Pointer(clientItemStorageNative))

var (
	_ [C.sizeof_nox_client_item_state_t - unsafe.Sizeof(clientItemState{})]struct{}
	_ [unsafe.Sizeof(clientItemState{}) - C.sizeof_nox_client_item_state_t]struct{}
	_ [unsafe.Offsetof(C.nox_client_item_state_t{}.center_message_index) - unsafe.Offsetof(clientItemState{}.newestCenterMessageSlot_69DF1C)]struct{}
	_ [unsafe.Offsetof(clientItemState{}.newestCenterMessageSlot_69DF1C) - unsafe.Offsetof(C.nox_client_item_state_t{}.center_message_index)]struct{}
)

//export nox_client_item_storage
func nox_client_item_storage() *C.nox_client_item_state_t { return clientItemStorage }
