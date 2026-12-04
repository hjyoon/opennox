package opennox

import (
	"encoding/binary"
	"fmt"
	"math"
	"sort"
	"strings"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var (
	nox_enable_audio         = 1
	dword_5d4594_805980      *audioStructXxx
	audioRuntimeReady_6F7B0C uint32
)

var (
	audioServiceTimer_59DEF8  ail.Timer = math.MaxUint32
	digitalAudioDriver_69BAC4 ail.Driver
	audioMaster               *timer.TimerGroup
)

// GAME.EXE 0043EA6B caches the AIL service preference at 0059DEFC.
const waveOutServicePreferenceOffset_59DEFC = 93948

func endAudioVoiceSample_43EFD0(voicePtr unsafe.Pointer) int {
	sample := (*legacy.AudioVoiceNative)(voicePtr).Sample
	sample.Handle.End()
	legacy.AudioSampleFinishNative(sample)
	return 0
}

func allocateAudioVoiceSample_43EC30(voicePtr unsafe.Pointer) int {
	handle := digitalAudioDriver_69BAC4.AllocateSample()
	sample, _ := alloc.New(legacy.AudioSample{})
	(*legacy.AudioVoiceNative)(voicePtr).Sample = sample
	sample.Driver = digitalAudioDriver_69BAC4
	sample.OwnerVoice = voicePtr
	sample.Handle = handle
	buffer0, _ := alloc.Make([]byte{}, 16384)
	buffer1, _ := alloc.Make([]byte{}, 16384)
	sample.Buffer0 = &buffer0[0]
	sample.Buffer1 = &buffer1[0]
	if handle == 0 {
		return -2147221504 // 0x80040000
	}
	handle.SetUserData(sample)
	return 0
}

func freeAudioVoiceSample_43ECB0(voicePtr unsafe.Pointer) int {
	voice := (*legacy.AudioVoiceNative)(voicePtr)
	sample := voice.Sample
	if sample.Handle != 0 {
		sample.Handle.Release()
	}
	if buffer := sample.Buffer0; buffer != nil {
		alloc.Free(buffer)
	}
	if buffer := sample.Buffer1; buffer != nil {
		alloc.Free(buffer)
	}
	alloc.Free(sample)
	voice.Sample = nil
	return 0
}

func initializeAudioDevice_43E940(devicePtr unsafe.Pointer) int {
	if startAudioServices() != 0 {
		return -2147221504 // 0x80040000
	}
	if devicePtr != nil {
		(*legacy.AudioDeviceNative)(devicePtr).Limit = 1
	}
	return 0
}

func startAudioServices() int {
	if audioServiceTimer_59DEF8 != math.MaxUint32 {
		return 0
	}
	ail.Startup()
	audioServiceTimer_59DEF8 = ail.RegisterTimer(func(_ uint32) {
		// GAME.EXE 0043E9D0 services the contexts and then updates the music mixer.
		serviceAudioRuntime_486EF0()
		// Native FX bypass the old event/voice service. Apply its live FX
		// group to those voices too, without touching legacy/movie samples.
		nativeAudioFX.mu.Lock()
		if len(nativeAudioFX.voices) != 0 {
			fx := (*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C())
			fx.Update()
			nativeAudioFX.serviceAmbientLoopsLocked()
			enabled := legacy.EffectsAudioEnabled_453070() != 0
			for _, voice := range nativeAudioFX.voices {
				eventVolume, ok := voice.UserData().(uint32)
				if !ok || voice.Status() != 4 {
					continue
				}
				if !enabled {
					// Discard queued hardware buffers as well as the AIL state.
					// Re-enabling admits future events, not these old sounds.
					voice.Init()
					continue
				}
				mixedVolume := uint64(eventVolume) * uint64(fx.Timers[0].Current>>16) / VolumeMax
				volume := int(127 * mixedVolume >> 14)
				if volume > 127 {
					volume = 127
				}
				voice.SetVolume(volume)
			}
		}
		nativeAudioFX.mu.Unlock()
		legacy.MusicModule.UpdateMusicVolume_43D2D0()
		(*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C()).ClearUpdated()
	})
	if audioServiceTimer_59DEF8 == math.MaxUint32 {
		return -2147221504 // 0x80040000
	}
	audioServiceTimer_59DEF8.SetFrequency(30)
	audioServiceTimer_59DEF8.Start()
	legacy.RegisterFocusCallback_42EBB0(1, legacy.AudioFocusResumeCallback_43E910(), 0, "Audio")
	legacy.RegisterFocusCallback_42EBB0(2, legacy.AudioFocusPauseCallback_43E8E0(), 0, "Audio")
	return 0
}

func shutdownAILServices_43E9F0() {
	if audioServiceTimer_59DEF8 != math.MaxUint32 {
		audioServiceTimer_59DEF8.Stop()
		audioServiceTimer_59DEF8.Release()
		audioServiceTimer_59DEF8 = math.MaxUint32
	}
	ail.Shutdown()
}

func serviceAudioDuringBlockingWork_43F140(intervalMillis int) {
	serviceDigitalAudio_43F1A0()
}

func serviceDigitalAudio_43F1A0() {
	if digitalAudioDriver_69BAC4 != 0 {
		ail.Serve()
	}
}

func openAudioContextDriver_43EA20(contextPtr unsafe.Pointer) int {
	ctx := (*legacy.AudioContextNative)(contextPtr)
	waveFormat := buildPCMWaveFormat_43EA90(unsafe.Pointer(&ctx.PlaybackFormat[0]))
	digitalAudioDriver_69BAC4 = openWaveOutDriver_43EAD0(waveFormat)
	if digitalAudioDriver_69BAC4 == 0 {
		return -2147221504 // 0x80040000
	}
	*memmap.PtrInt32(0x587000, waveOutServicePreferenceOffset_59DEFC) = 0
	ctx.Limit = 24
	return 0
}

type pcmWaveFormat struct {
	formatTag        uint16 // PE32 offset 0x00. The builder writes PCM (1).
	channels         uint16 // PE32 offset 0x02.
	samplesPerSecond uint32 // PE32 offset 0x04.
	bytesPerSecond   uint32 // PE32 offset 0x08.
	blockAlign       uint16 // PE32 offset 0x0C.
	bitsPerSample    uint16 // PE32 offset 0x0E.
}

func buildPCMWaveFormat_43EA90(playbackFormat unsafe.Pointer) *pcmWaveFormat {
	return &pcmWaveFormat{
		formatTag:        1,
		channels:         *(*uint16)(unsafe.Add(playbackFormat, 12)),
		samplesPerSecond: *(*uint32)(unsafe.Add(playbackFormat, 8)),
		bytesPerSecond:   *(*uint32)(unsafe.Add(playbackFormat, 20)),
		blockAlign:       *(*uint16)(unsafe.Add(playbackFormat, 16)) * *(*uint16)(unsafe.Add(playbackFormat, 12)),
		bitsPerSample:    8 * *(*uint16)(unsafe.Add(playbackFormat, 16)),
	}
}

func openWaveOutDriver_43EAD0(waveFormat *pcmWaveFormat) ail.Driver {
	if dr := ail.WaveOutOpen(); dr != 0 {
		return dr
	}
	_ = ail.LastError()
	return 0
}

func closeDigitalAudioDriver_43EC10() int {
	if digitalAudioDriver_69BAC4 != 0 {
		digitalAudioDriver_69BAC4.Close()
		digitalAudioDriver_69BAC4 = 0
	}
	return 0
}

func digitalAudioDriver_43F130() ail.Driver {
	return digitalAudioDriver_69BAC4
}

func startAudioVoiceSample_43ED00(voicePtr unsafe.Pointer) int {
	voice := (*legacy.AudioVoiceNative)(voicePtr)
	sample := voice.Sample
	handle := sample.Handle
	handle.Init()
	sample.Format = unsafe.Pointer(voice.Buffer.Format)
	if sample.Format == nil {
		sample.Format = unsafe.Pointer(&voice.Context.PlaybackFormat[0])
	}
	formatFlags := int32(legacy.AILSampleFormatFlags_43F0E0(sample.Format))
	handle.SetType(formatFlags, 0)
	if *(*uint32)(unsafe.Add(sample.Format, 4)) == 2 {
		handle.SetADPCMBlockSize(*(*uint32)(unsafe.Add(sample.Format, 24)))
	}
	applyAudioVoiceMix_43F060(voicePtr)
	sample.EndNotified = 0
	sample.SourceExhausted = 0
	handle.RegisterEOBCallback(func() {
		owner := handle.UserData().(*legacy.AudioSample)
		legacy.FillAudioSampleBuffers_43EE00(owner)
	})
	handle.RegisterEOSCallback(func() {
		legacy.NotifyAudioSampleEnd_43EDB0(handle)
	})
	legacy.FillAudioSampleBuffers_43EE00(sample)
	return 0
}

func applyAudioVoiceMix_43F060(voicePtr unsafe.Pointer) int {
	voice := (*legacy.AudioVoiceNative)(voicePtr)
	sample := voice.Sample
	handle := sample.Handle
	handle.SetVolume(int((127 * (voice.Mixed.Timers[0].Current >> 16)) >> 14))
	handle.SetPan(int((127 * (voice.Mixed.Timers[2].Current >> 16)) >> 14))
	format := sample.Format
	playbackRate := legacy.ScaleAudioSampleRate_486640(unsafe.Pointer(&voice.Mixed), int(*(*uint32)(unsafe.Add(format, 8))))
	handle.SetPlaybackRate(playbackRate)
	return 0
}

func nox_xxx_parseSoundSetBin_424170(path string) error {
	if legacy.Nox_xxx_parseSoundSetBin_424170(path) == 0 {
		return fmt.Errorf("failed to load sounds")
	}
	return nil
}

func nox_audio_initall(initializeDevice int) int {
	if nox_enable_audio == 0 {
		return 1
	}
	if initializeDevice != 0 {
		if initializeNativeAudioPlayback_4311F0() == 0 {
			return 0
		}
		legacy.SetMasterVolumeTimers_59ACE8(unsafe.Pointer(audioMaster))
		if err := nativeAudioFX.init(digitalAudioDriver_69BAC4, "audio"); err != nil {
			audioEffectsLog.Printf("cannot initialize effects: %v", err)
			shutdownNativeAudio()
			return 0
		}
	}
	(*timer.TimerGroup)(memmap.PtrOff(0x5D4594, 805884)).Init()
	(*timer.TimerGroup)(legacy.MusicVolumeTimers_59DBEC()).Init()
	(*timer.TimerGroup)(legacy.DialogVolumeTimers_5A4FE4()).Init()
	(*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C()).Init()
	legacy.Dialogs.InitDialogAudio_44D810()
	legacy.MusicModule.InitPlayback_43D8E0()
	musicVolume := configGetVolume(VolumeMusic)
	if musicVolume == 0 {
		legacy.DisableMusic_43DC00()
	}
	(*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).SetRaw(uint32(musicVolume))
	dialogVolume := configGetVolume(VolumeDialog)
	if dialogVolume == 0 {
		legacy.DisableDialogAudio_44D960()
	}
	(*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).SetRaw(uint32(dialogVolume))
	effectsVolume := configGetVolume(VolumeFX)
	if effectsVolume == 0 {
		legacy.DisableEffectsAudio_453050()
	}
	(*timer.Timer)(legacy.EffectsVolumeTimers_5A601C()).SetRaw(uint32(effectsVolume))
	return 1
}

func initializeNativeAudioPlayback_4311F0() int {
	if startAudioServices() != 0 {
		return 0
	}
	digitalAudioDriver_69BAC4 = ail.WaveOutOpen()
	if digitalAudioDriver_69BAC4 == 0 {
		shutdownAILServices_43E9F0()
		return 0
	}
	audioMaster, _ = alloc.New(timer.TimerGroup{})
	audioMaster.Init()
	legacy.SetPlaybackAudioContext_6991F4(nil)
	return 1
}

func shutdownNativeAudio() {
	legacy.Game2AudioShutdownNative()
	nativeAudioFX.close()
	legacy.SetMasterVolumeTimers_59ACE8(nil)
	if audioMaster != nil {
		alloc.Free(audioMaster)
		audioMaster = nil
	}
	closeDigitalAudioDriver_43EC10()
	shutdownAILServices_43E9F0()
}

func initializeAudioRuntime_486F30() int {
	legacy.AudioInitNative()
	audioRuntimeReady_6F7B0C = 1
	return 0
}

func serviceAudioRuntime_486EF0() {
	if audioRuntimeReady_6F7B0C != 0 {
		legacy.AudioServeNative()
	}
}

const audioStructXxxNativeSize = 288 + 8*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[audioStructXxxNativeSize-unsafe.Sizeof(audioStructXxx{})]

type audioStructXxx struct {
	arr0       *audioStructYyy
	size4      uint
	path2_8    [260]byte
	bagfile268 *legacy.FILE // 67, 268
	field272   *legacy.FILE // 68, 272
	field276   uint32       // 69, 276
	field280   *legacy.FILE // selected native bag/override handle (PE32 +280)
	field284   uint32       // 71, 284
}

func (p *audioStructXxx) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *audioStructXxx) Free() {
	if p == nil {
		return
	}
	if p.bagfile268 != nil {
		legacy.Nox_fs_close(p.bagfile268)
		p.bagfile268 = nil
	}
	if p.field272 != nil {
		legacy.Nox_fs_close(p.field272)
		p.field272 = nil
	}
	if p.arr0 != nil {
		alloc.Free(p.arr0)
		p.arr0 = nil
	}
	alloc.Free(p)
}

var _ = [1]struct{}{}[36-unsafe.Sizeof(audioStructYyy{})]

type audioStructYyy struct {
	field0  [32]byte
	field32 uint32
}

func (p *audioStructYyy) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func sub_4866F0(path1 string, path2 string) *audioStructXxx {
	idxPath := path1
	if i := strings.LastIndexByte(idxPath, '.'); i >= 0 {
		idxPath = idxPath[:i]
	}
	idxPath += ".idx"
	fi, err := ifs.Open(idxPath)
	if err != nil {
		return nil
	}
	bf1 := binfile.NewFile(fi)
	cf1 := legacy.NewFileHandle(bf1)
	defer legacy.Nox_fs_close(cf1)

	bagPath := path1
	if i := strings.LastIndexByte(bagPath, '.'); i >= 0 {
		bagPath = bagPath[:i]
	}
	bagPath += ".bag"
	fb, err := ifs.Open(bagPath)
	if err != nil {
		return nil
	}

	p, _ := alloc.New(audioStructXxx{})
	p.bagfile268 = legacy.NewFileHandle(binfile.NewFile(fb))
	if p.bagfile268 == nil {
		p.Free()
		return nil
	}
	var hdr [12]byte
	if _, err := bf1.Read(hdr[:12]); err != nil {
		p.Free()
		return nil
	}
	_ = binary.LittleEndian.Uint32(hdr[0:])
	vers := binary.LittleEndian.Uint32(hdr[4:])
	p.size4 = uint(binary.LittleEndian.Uint32(hdr[8:]))
	var arr []audioStructYyy
	if p.size4 > 0 {
		arr, _ = alloc.Make([]audioStructYyy{}, p.size4)
		p.arr0 = &arr[0]
		var buf [36]byte
		if vers != 1 {
			for i := uint(0); i < p.size4; i++ {
				if _, err := bf1.Read(buf[:36]); err != nil {
					p.Free()
					return nil
				}
				copy(arr[i].field0[:], buf[:32])
				arr[i].field32 = binary.LittleEndian.Uint32(buf[32:])
			}
		} else {
			for i := uint(0); i < p.size4; i++ {
				if _, err := bf1.Read(buf[:32]); err != nil {
					p.Free()
					return nil
				}
				copy(arr[i].field0[:], buf[:32])
				arr[i].field32 = 0
			}
		}
	}
	sort.Slice(arr, func(i, j int) bool {
		s1, s2 := alloc.GoStringS(arr[i].field0[:]), alloc.GoStringS(arr[j].field0[:])
		s1, s2 = strings.ToLower(s1), strings.ToLower(s2)
		return s1 < s2
	})
	p.field276 = 0
	if path2 != "" {
		alloc.StrCopyZero(p.path2_8[:], path2)
		if i := alloc.StrLenS(p.path2_8[:]); p.path2_8[i] == '\\' {
			p.path2_8[i] = 0
		}
		var find legacy.WIN32_FIND_DATAA

		if h := legacy.FindFirstFileA(&p.path2_8[0], &find); int(h) != -1 {
			if find.FileAttributes&0x10 != 0 {
				p.field276 = 1
			} else {
				for legacy.FindNextFileA(h, &find) != 0 {
					if find.FileAttributes&0x10 != 0 {
						p.field276 = 1
						break
					}
				}
			}
			legacy.FindClose(h)
		}
		// TODO: strlen()-1 ?
		if i := alloc.StrLenS(p.path2_8[:]); p.path2_8[i] != '\\' {
			p.path2_8[i] = '\\'
			p.path2_8[i+1] = 0
		}
	}
	return p
}
