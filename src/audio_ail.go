package opennox

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var (
	nox_enable_audio         = 1
	legacySoundBank_6991F0   *audioBank // GAME.EXE 004310E5 stores the bank at 006991F0.
	audioRuntimeReady_6F7B0C uint32
)

var (
	audioServiceTimer_59DEF8  = ail.InvalidTimer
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
	sample, _ := alloc.New(legacy.AudioSample{})
	(*legacy.AudioVoiceNative)(voicePtr).Sample = sample
	sample.Driver = digitalAudioDriver_69BAC4
	sample.OwnerVoice = voicePtr
	buffer0, _ := alloc.Make([]byte{}, sound.SampleCopyBufferSize_43EE5A)
	sample.Buffer0 = &buffer0[0]
	buffer1, _ := alloc.Make([]byte{}, sound.SampleCopyBufferSize_43EE5A)
	sample.Buffer1 = &buffer1[0]
	// GAME.EXE 0043EC7E requests the handle after attaching both buffers.
	// A failed request still leaves the record for freeAudioVoiceSample_43ECB0.
	sample.Handle = sample.Driver.AllocateSample()
	if sample.Handle == 0 {
		return -2147221504 // 0x80040000
	}
	sample.Handle.SetUserData(sample)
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
		(*legacy.AudioDeviceNative)(devicePtr).ContextLimit = 1
	}
	return 0
}

func startAudioServices() int {
	if audioServiceTimer_59DEF8 != ail.InvalidTimer {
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
			enabled := legacy.EffectsAudioEnabled_453070() != 0
			for _, voice := range nativeAudioFX.voices {
				eventVolume, ok := voice.UserDataWord(0)
				if !ok || voice.Status() == ail.SampleStatusDone {
					continue
				}
				if !enabled {
					// Re-enabling admits future events after the effects stop.
					voice.Init()
					continue
				}
				nativeAudioFX.setAudioVoiceGainLocked(voice, eventVolume, fx.Timers[0].Current>>16)
			}
			if !enabled {
				nativeAudioFX.driver.FlushMixedOutput()
			}
		}
		nativeAudioFX.mu.Unlock()
		legacy.MusicModule.UpdateMusicVolume_43D2D0()
		(*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C()).ClearUpdated()
	})
	if audioServiceTimer_59DEF8 == ail.InvalidTimer {
		return -2147221504 // 0x80040000
	}
	audioServiceTimer_59DEF8.SetFrequency(30)
	audioServiceTimer_59DEF8.Start()
	legacy.RegisterFocusCallback_42EBB0(1, legacy.AudioFocusResumeCallback_43E910(), 0, "Audio")
	legacy.RegisterFocusCallback_42EBB0(2, legacy.AudioFocusPauseCallback_43E8E0(), 0, "Audio")
	return 0
}

func shutdownAILServices_43E9F0() {
	if audioServiceTimer_59DEF8 != ail.InvalidTimer {
		audioServiceTimer_59DEF8.Stop()
		audioServiceTimer_59DEF8.Release()
		audioServiceTimer_59DEF8 = ail.InvalidTimer
	}
	ail.Shutdown()
}

func serviceAudioDuringBlockingWork_43F140(intervalMillis int) {
	if driver := digitalAudioDriver_69BAC4; driver != 0 {
		driver.SetBlockingWorkMixLead(intervalMillis)
		ail.Serve()
	}
}

func serviceDigitalAudio_43F1A0() {
	serviceAudioDuringBlockingWork_43F140(0)
}

func openAudioContextDriver_43EA20(contextPtr unsafe.Pointer) int {
	ctx := (*legacy.AudioContextNative)(contextPtr)
	waveFormat := buildPCMWaveFormat_43EA90(unsafe.Pointer(&ctx.PlaybackFormat[0]))
	digitalAudioDriver_69BAC4 = openWaveOutDriver_43EAD0(waveFormat)
	if digitalAudioDriver_69BAC4 == 0 {
		return -2147221504 // 0x80040000
	}
	*memmap.PtrInt32(0x587000, waveOutServicePreferenceOffset_59DEFC) = ail.DefaultMixLead
	ctx.VoiceLimit = 24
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
	format := (*[6]uint32)(playbackFormat)
	channels := uint16(format[legacy.AudioFormatChannelsWord])
	bytesPerSample := uint16(format[legacy.AudioFormatBytesPerSampleWord])
	return &pcmWaveFormat{
		formatTag:        1,
		channels:         channels,
		samplesPerSecond: format[legacy.AudioFormatSampleRateWord],
		bytesPerSecond:   format[legacy.AudioFormatBytesPerSecondWord],
		blockAlign:       channels * bytesPerSample,
		bitsPerSample:    8 * bytesPerSample,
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
	if *(*uint32)(unsafe.Add(sample.Format, 4*legacy.AudioFormatEncodingWord)) == legacy.AudioEncodingADPCM {
		handle.SetADPCMBlockSize(*(*uint32)(unsafe.Add(sample.Format, 4*legacy.AudioFormatADPCMBlockSizeWord)))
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
	sampleRate := *(*uint32)(unsafe.Add(format, 4*legacy.AudioFormatSampleRateWord))
	playbackRate := legacy.ScaleAudioSampleRate_486640(unsafe.Pointer(&voice.Mixed), int(sampleRate))
	handle.SetPlaybackRate(playbackRate)
	return 0
}

// GAME.EXE VA 0x424170, PE32 file offset 0x024170.
func loadSoundSet_424170(path string) error {
	if legacy.Nox_xxx_parseSoundSetBin_424170(path) == 0 {
		return fmt.Errorf("failed to load sounds")
	}
	return nil
}

// GAME.EXE 004310EB initializes the default master timer at 00699190.
const initialMasterVolumeTimersOffset_699190 = 0x699190 - 0x5D4594

func nox_audio_initall(initializeDevice int) int {
	if nox_enable_audio == 0 {
		return 1
	}
	// GAME.EXE 004310C4 continues at the timer and module setup when there is
	// no audio device. The playback modules use the absent driver to stay silent.
	if initializeDevice != 0 && initializeNativeAudioPlayback_4311F0() != 0 {
		legacy.SetMasterVolumeTimers_59ACE8(unsafe.Pointer(audioMaster))
		if err := nativeAudioFX.init(digitalAudioDriver_69BAC4, "audio"); err != nil {
			audioEffectsLog.Printf("cannot initialize effects: %v", err)
			shutdownNativeAudio()
			return 0
		}
	}
	memmap.PtrT[timer.TimerGroup](0x5D4594, initialMasterVolumeTimersOffset_699190).Init()
	(*timer.TimerGroup)(legacy.MusicVolumeTimers_59DBEC()).Init()
	(*timer.TimerGroup)(legacy.DialogVolumeTimers_5A4FE4()).Init()
	(*timer.TimerGroup)(legacy.EffectsVolumeTimers_5A601C()).Init()
	legacy.Dialogs.InitDialogAudio_44D810()
	legacy.MusicModule.InitPlayback_43D8E0()
	musicVolume := configuredVolume_4866A0(VolumeMusic)
	if musicVolume == 0 {
		legacy.DisableMusic_43DC00()
	}
	(*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).SetRaw(uint32(musicVolume))
	dialogVolume := configuredVolume_4866A0(VolumeDialog)
	if dialogVolume == 0 {
		legacy.DisableDialogAudio_44D960()
	}
	(*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).SetRaw(uint32(dialogVolume))
	effectsVolume := configuredVolume_4866A0(VolumeFX)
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
	*memmap.PtrInt32(0x587000, waveOutServicePreferenceOffset_59DEFC) = ail.DefaultMixLead
	audioMaster, _ = alloc.New(timer.TimerGroup{})
	audioMaster.Init()
	legacy.SetPlaybackAudioContext_6991F4(nil)
	return 1
}

func shutdownNativeAudio() {
	legacy.ReleaseAudioEventService_451970()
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

const audioBankNativeSize = 288 + 8*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[audioBankNativeSize-unsafe.Sizeof(audioBank{})]

// GAME.EXE 004866F0 allocates a 0x120-byte bank on PE32.
type audioBank struct {
	indexEntries      *audioBankIndexEntry // PE32 +0x00, sorted case-insensitively by name.
	entryCount        uint                 // PE32 +0x04.
	overrideDirectory [260]byte            // PE32 +0x08.
	bagFile           *legacy.FILE         // PE32 +0x10C, packed sample data.
	overrideFile      *legacy.FILE         // PE32 +0x110, optional loose WAV.
	useWaveOverrides  uint32               // PE32 +0x114, set after the directory check.
	selectedFile      *legacy.FILE         // PE32 +0x118, current bag or WAV handle.
	remainingBytes    uint32               // PE32 +0x11C, unread payload bytes in the selected entry.
}

func (bank *audioBank) C() unsafe.Pointer {
	return unsafe.Pointer(bank)
}

// Free closes the bank and releases its index as at GAME.EXE 004869C0.
func (bank *audioBank) Free() {
	if bank == nil {
		return
	}
	if bank.bagFile != nil {
		legacy.Nox_fs_close(bank.bagFile)
		bank.bagFile = nil
	}
	if bank.overrideFile != nil {
		legacy.Nox_fs_close(bank.overrideFile)
		bank.overrideFile = nil
	}
	if bank.indexEntries != nil {
		alloc.Free(bank.indexEntries)
		bank.indexEntries = nil
	}
	alloc.Free(bank)
}

type audioBankIndexEntry = sound.BankIndexEntry

func openAudioBank_4866F0(bankPath string, overridePath string) *audioBank {
	indexPath := bankPath
	if i := strings.LastIndexByte(indexPath, '.'); i >= 0 {
		indexPath = indexPath[:i]
	}
	indexPath += ".idx"
	indexReader, err := ifs.Open(indexPath)
	if err != nil {
		return nil
	}
	indexFile := binfile.NewFile(indexReader)
	indexHandle := legacy.NewFileHandle(indexFile)
	defer legacy.Nox_fs_close(indexHandle)

	bagPath := bankPath
	if i := strings.LastIndexByte(bagPath, '.'); i >= 0 {
		bagPath = bagPath[:i]
	}
	bagPath += ".bag"
	bagReader, err := ifs.Open(bagPath)
	if err != nil {
		return nil
	}

	bank, _ := alloc.New(audioBank{})
	bank.bagFile = legacy.NewFileHandle(binfile.NewFile(bagReader))
	if bank.bagFile == nil {
		bank.Free()
		return nil
	}
	var indexHeader [sound.BankIndexHeaderSize]byte
	if _, err := indexFile.Read(indexHeader[:]); err != nil {
		bank.Free()
		return nil
	}
	indexVersion := binary.LittleEndian.Uint32(indexHeader[sound.BankIndexVersionOffset:])
	bank.entryCount = uint(binary.LittleEndian.Uint32(indexHeader[sound.BankIndexCountOffset:]))
	var entries []audioBankIndexEntry
	if bank.entryCount > 0 {
		entries, _ = alloc.Make([]audioBankIndexEntry{}, bank.entryCount)
		bank.indexEntries = &entries[0]
		var entryBuffer [sound.BankIndexEntrySize2]byte
		encodedEntry := entryBuffer[:]
		if indexVersion == sound.BankIndexVersion1 {
			encodedEntry = encodedEntry[:sound.BankIndexEntrySize1]
		}
		for i := range entries {
			if _, err := indexFile.Read(encodedEntry); err != nil {
				bank.Free()
				return nil
			}
			entries[i] = sound.DecodeBankIndexEntry(encodedEntry)
		}
	}
	sort.Slice(entries, func(i, j int) bool {
		return audioBankIndexNameKey_407B00(&entries[i]) < audioBankIndexNameKey_407B00(&entries[j])
	})
	bank.useWaveOverrides = 0
	if overridePath != "" {
		alloc.StrCopyZero(bank.overrideDirectory[:], overridePath)
		if i := alloc.StrLenS(bank.overrideDirectory[:]); bank.overrideDirectory[i] == '\\' {
			bank.overrideDirectory[i] = 0
		}
		var directoryEntry legacy.WIN32_FIND_DATAA

		if findHandle := legacy.FindFirstFileA(&bank.overrideDirectory[0], &directoryEntry); int(findHandle) != -1 {
			if directoryEntry.FileAttributes&0x10 != 0 {
				bank.useWaveOverrides = 1
			} else {
				for legacy.FindNextFileA(findHandle, &directoryEntry) != 0 {
					if directoryEntry.FileAttributes&0x10 != 0 {
						bank.useWaveOverrides = 1
						break
					}
				}
			}
			legacy.FindClose(findHandle)
		}
		// TODO: strlen()-1 ?
		if i := alloc.StrLenS(bank.overrideDirectory[:]); bank.overrideDirectory[i] != '\\' {
			bank.overrideDirectory[i] = '\\'
			bank.overrideDirectory[i+1] = 0
		}
	}
	return bank
}
