package legacy

/*
#include <stdint.h>
#include "compat.h"
#include "GAME2_2.h"
#include "client/audio/ail/compat_mss.h"
#include "client__io__win95__focus.h"
#include "cgo_const.h"

void sub_43E910(int a1);
void sub_43E8E0(int a1);
void sub_43EDB0(HSAMPLE a1);
int sub_43EE00(void* a1);
int sub_43F060(void* a1);
int sub_43F0E0(uint32_t* a1);
char* sub_413890();
int sub_486640(void* a1, int a2);


void sub_43DC00();
void sub_44D960();
void sub_453050(void);
int sub_451850(void* a2, void* a3);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// Keep the fixed-width mirror accessible to the native briefing fixture.
//
//export nox_dialog_audio_driver_word
func nox_dialog_audio_driver_word() *C.uint32_t {
	return (*C.uint32_t)(unsafe.Pointer(dialogAudioDriverMirror_69F408))
}

//export sub_43E8E0
func sub_43E8E0(_ C.int) { setAudioFocusPaused(true) }

//export sub_43E910
func sub_43E910(_ C.int) { setAudioFocusPaused(false) }

//export sub_43F050
func sub_43F050() C.int {
	return C.int(audioVoiceStatus_43F050(nil))
}

//export sub_43F0D0
func sub_43F0D0() C.int {
	return C.int(restartAudioVoice_43F0D0(nil))
}

//export sub_43F030
func sub_43F030(voice unsafe.Pointer) C.int {
	return C.int(resumeAudioVoice_43F030(voice))
}

//export AIL_set_stream_volume
func AIL_set_stream_volume(s C.HSTREAM, volume C.int32_t) {
	ail.Stream(unsafe.Pointer(s)).SetVolume(int(volume))
}

//export AIL_stream_position
func AIL_stream_position(s C.HSTREAM) C.int32_t {
	return C.int32_t(ail.Stream(unsafe.Pointer(s)).Position())
}

//export AIL_stream_status
func AIL_stream_status(s C.HSTREAM) C.int32_t {
	return C.int32_t(ail.Stream(unsafe.Pointer(s)).Status())
}

//export AIL_load_sample_buffer
func AIL_load_sample_buffer(sample C.HSAMPLE, bufferSlot C.uint32_t, buffer unsafe.Pointer, size C.uint32_t) {
	ail.Sample(unsafe.Pointer(sample)).LoadBuffer(uint32(bufferSlot), unsafe.Slice((*byte)(buffer), int(size)))
}

//export AIL_sample_buffer_ready
func AIL_sample_buffer_ready(s C.HSAMPLE) C.int32_t {
	return C.int32_t(ail.Sample(unsafe.Pointer(s)).BufferReady())
}

//export AIL_sample_user_data
func AIL_sample_user_data(s C.HSAMPLE) unsafe.Pointer {
	v := ail.Sample(unsafe.Pointer(s)).UserData()
	if v == nil {
		return nil
	}
	return unsafe.Pointer(v.(*AudioSample))
}

//export sub_43F010
func sub_43F010(voice unsafe.Pointer) C.int {
	return C.int(pauseAudioVoice_43F010(voice))
}

//export sub_43EA20
func sub_43EA20(audioContext unsafe.Pointer) C.int {
	return C.int(OpenAudioContextDriver_43EA20(audioContext))
}

//export sub_43E9F0
func sub_43E9F0() {
	ShutdownAILServices_43E9F0()
}

//export sub_43E940
func sub_43E940(device unsafe.Pointer) C.int {
	return C.int(InitializeAudioDevice_43E940(device))
}

//export sub_43EFD0
func sub_43EFD0(voice unsafe.Pointer) C.int {
	return C.int(EndAudioVoiceSample_43EFD0(voice))
}

//export sub_43EC10
func sub_43EC10() C.int {
	return C.int(CloseDigitalAudioDriver_43EC10())
}

//export sub_43F130
func sub_43F130() C.uintptr_t {
	return C.uintptr_t(DigitalAudioDriver_43F130())
}

//export sub_43ED00
func sub_43ED00(voice unsafe.Pointer) C.int {
	return C.int(StartAudioVoiceSample_43ED00(voice))
}

//export sub_43D6A0
func sub_43D6A0() {
	ResumeMusicStream_43D6A0()
}

//export sub_44D640
func sub_44D640() {
	CloseDialogStream_44D640()
}

//export sub_44D7E0
func sub_44D7E0(dialogVolume C.int) C.int {
	return C.int(StartDialogStream_44D7E0(int(dialogVolume)))
}

//export sub_44D660
func sub_44D660(soundPath *C.char) C.int {
	return C.int(bool2int(OpenDialogStream_44D660(GoString(soundPath))))
}

//export sub_43F060
func sub_43F060(voice unsafe.Pointer) C.int {
	return C.int(ApplyAudioVoiceMix_43F060(voice))
}

//export sub_43EC30
func sub_43EC30(voice unsafe.Pointer) C.int {
	return C.int(AllocateAudioVoiceSample_43EC30(voice))
}

//export sub_43ECB0
func sub_43ECB0(voice unsafe.Pointer) C.int {
	return C.int(FreeAudioVoiceSample_43ECB0(voice))
}

//export sub_486620
func sub_486620(group unsafe.Pointer) {
	(*timer.TimerGroup)(group).ClearUpdates_486620()
}

//export sub_486570
func sub_486570(destination, source unsafe.Pointer) {
	(*timer.TimerGroup)(destination).Mix_486570((*timer.TimerGroup)(source))
}

//export sub_486550
func sub_486550(group unsafe.Pointer) C.int {
	return C.int(bool2int((*timer.TimerGroup)(group).HasUpdates_486550()))
}

//export sub_486520
func sub_486520(group unsafe.Pointer) C.int {
	return C.int(bool2int((*timer.TimerGroup)(group).Advance_486520()))
}

//export sub_486320
func sub_486320(record unsafe.Pointer, target C.int) unsafe.Pointer {
	(*timer.Timer)(record).SetRawTarget_486320(uint32(target))
	return record
}

//export sub_486350
func sub_486350(record unsafe.Pointer, target C.int) C.int {
	return C.int((*timer.Timer)(record).SetInterpolatedTarget_486350(uint32(target)))
}

//export sub_4863B0
func sub_4863B0(record unsafe.Pointer) C.int {
	return C.int(bool2int((*timer.Timer)(record).Advance_4863B0()))
}

//export sub_4864A0
func sub_4864A0(group unsafe.Pointer) unsafe.Pointer {
	(*timer.TimerGroup)(group).Initialize_4864A0()
	return group
}

// GAME.EXE 0048639F stores the high word of the tick limit at PE32 +0x14.
//
//export sub_486380
func sub_486380(record unsafe.Pointer, maxTickDeltaLow uint32, maxTickDeltaHigh int32, interpolationRange uint32) C.int {
	(*timer.Timer)(record).SetInterpolationParams_486380(maxTickDeltaLow, maxTickDeltaHigh, interpolationRange)
	return C.int(maxTickDeltaHigh)
}

//export sub_4862E0
func sub_4862E0(record unsafe.Pointer, initialTarget int32) C.int {
	return C.int(bool2int((*timer.Timer)(record).Initialize_4862E0(initialTarget)))
}

//export sub_44D8F0
func sub_44D8F0() { Dialogs.ClearDialogRequest_44D8F0() }

//export sub_44D5C0
func sub_44D5C0(streamHandle C.int, dialogVolume C.int) {
	Dialogs.ApplyDialogVolume_44D5C0(ail.Stream(streamHandle), int(dialogVolume))
}

func init() {
	installAudioFocus(C.sub_43E910, C.sub_43E8E0)
}
