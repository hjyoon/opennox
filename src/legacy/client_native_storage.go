package legacy

/*
#include "client_native_storage.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var clientDisplayStorage, _ = alloc.New(C.nox_client_display_state_t{})

//export nox_client_display_storage
func nox_client_display_storage() *C.nox_client_display_state_t { return clientDisplayStorage }

//export nox_client_audio_storage
func nox_client_audio_storage() *C.nox_client_audio_state_t {
	return (*C.nox_client_audio_state_t)(unsafe.Pointer(clientAudioStorage))
}

var (
	_ [C.sizeof_nox_client_audio_state_t - unsafe.Sizeof(clientAudioState{})]struct{}
	_ [unsafe.Sizeof(clientAudioState{}) - C.sizeof_nox_client_audio_state_t]struct{}
	_ [unsafe.Offsetof(C.nox_client_audio_state_t{}.music_state) - unsafe.Offsetof(clientAudioState{}.music_state)]struct{}
	_ [unsafe.Offsetof(clientAudioState{}.music_state) - unsafe.Offsetof(C.nox_client_audio_state_t{}.music_state)]struct{}
)

var clientItemStorage = (*C.nox_client_item_state_t)(unsafe.Pointer(clientItemStorageNative))

var (
	_ [C.sizeof_nox_client_item_state_t - unsafe.Sizeof(clientItemState{})]struct{}
	_ [unsafe.Sizeof(clientItemState{}) - C.sizeof_nox_client_item_state_t]struct{}
	_ [unsafe.Offsetof(C.nox_client_item_state_t{}.center_message_index) - unsafe.Offsetof(clientItemState{}.centerMessageIndex)]struct{}
	_ [unsafe.Offsetof(clientItemState{}.centerMessageIndex) - unsafe.Offsetof(C.nox_client_item_state_t{}.center_message_index)]struct{}
)

//export nox_client_item_storage
func nox_client_item_storage() *C.nox_client_item_state_t { return clientItemStorage }
