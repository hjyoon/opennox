package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenProgressIntervalOffset_5C53E4        = 254948  // GAME.EXE 0x523630 loads the elapsed tick threshold.
	mapgenProgressSequenceOffset_833AA8        = 2487572 // GAME.EXE 0x523654 stores the next progress packet sequence.
	mapgenCompassArrowImagesOffset_7140E0      = 1309516 // GAME.EXE 0x4A9CC3 initializes the 32 arrow image handles.
	mapgenCompassBackgroundImagesOffset_714160 = 1309644 // GAME.EXE 0x4A9C91 initializes the four background image handles.
	mapgenProgressLabelOffset_714170           = 1309660 // GAME.EXE 0x4A9DEB stores the localized label pointer.
	mapgenProgressLastSequenceOffset_714178    = 1309668 // GAME.EXE 0x4A9D22 records the last displayed sequence.
	mapgenCompassFrameOffset_71417C            = 1309672 // GAME.EXE 0x4A9E68 advances the compass animation frame.
)

func setViewportClipBounds_430B50(left, top, right, bottom int32) {
	legacyWords.viewportClipLeft_975D38, legacyWords.viewportClipTop_975D34 = legacyUint32(left), legacyUint32(top)
	legacyWords.viewportClipRight_975D20, legacyWords.viewportClipBottom_975D44 = legacyUint32(right), legacyUint32(bottom)
}

func pollLegacyInputEvents() int32 {
	// The legacy input polling entry returns zero. Input goes through the Go event loop.
	return 0
}

type mapgenProgressServices struct {
	ticks     func() uint64
	poll      func() int32
	threshold func() int32
	sequence  func() *uint32
	display   func([3]byte)
}

func mapgenUpdateProgress(code byte, currentTicks, lastUpdateTicks *uint32, services mapgenProgressServices) {
	*currentTicks = uint32(services.ticks())
	if int32(*lastUpdateTicks) > int32(*currentTicks) {
		*lastUpdateTicks = 0
	}
	services.poll()
	if int32(*currentTicks-*lastUpdateTicks) <= services.threshold() {
		return
	}
	sequence := services.sequence()
	packet := [3]byte{code}
	binary.LittleEndian.PutUint16(packet[1:], uint16(*sequence))
	*sequence += 1
	services.display(packet)
	*lastUpdateTicks = *currentTicks
}

func setMapgenProgress(code byte) {
	if noxflags.HasEngine(noxflags.EngineNoRendering) || noxflags.HasGame(noxflags.GameMapEditor) {
		return
	}
	mapgenUpdateProgress(code, (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenProgressCurrentTicks_833AA0)),
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenProgressLastUpdateTicks_833AA4)), mapgenProgressServices{
			ticks:     PlatformTicks,
			poll:      pollLegacyInputEvents,
			threshold: func() int32 { return memmap.Int32(0x587000, mapgenProgressIntervalOffset_5C53E4) },
			sequence:  func() *uint32 { return memmap.PtrUint32(0x5D4594, mapgenProgressSequenceOffset_833AA8) },
			display:   func(packet [3]byte) { drawMapgenProgress(packet[:]) },
		})
}

var mapgenProgressLabels = [...]string{"Generating", "Assembling", "Populating"}

// drawMapgenProgress redraws the compass and its localized caption once per
// sequence. GAME.EXE PE32 file offset 0x0A9D00.
func drawMapgenProgress(packet []byte) int16 {
	sequence := binary.LittleEndian.Uint16(packet[1:])
	last := memmap.PtrUint32(0x5D4594, mapgenProgressLastSequenceOffset_714178)
	if uint32(sequence) == *last {
		return int16(sequence)
	}
	*last = uint32(sequence)

	Nox_xxx_clientPlaySoundSpecial_452D80(897, 50)
	setViewportClipBounds_430B50(0, 0, int32(clientDisplayStorageNative.width)-1, int32(clientDisplayStorageNative.height)-1)
	Nox_client_clearScreen_440900()
	x := int32(clientDisplayStorageNative.width)/2 - 160
	y := int32(clientDisplayStorageNative.height)/2 - 120
	at := image.Pt(int(x), int(y))
	render := GetClient().R2()
	frame := memmap.PtrUint32(0x5D4594, mapgenCompassFrameOffset_71417C)
	background := memmap.Uint32(0x5D4594, mapgenCompassBackgroundImagesOffset_714160+4*uintptr(*frame%4))
	render.DrawImageAt(render.GetBag().ImageByLegacyKey(background), at)
	arrow := memmap.Uint32(0x5D4594, uintptr(mapgenCompassArrowImagesOffset_7140E0+4*(*frame)))
	render.DrawImageAt(render.GetBag().ImageByLegacyKey(arrow), at)

	label := memmap.PtrPtr(0x5D4594, mapgenProgressLabelOffset_714170)
	if index := int(packet[0]) - 0x9B; index >= 0 && index < len(mapgenProgressLabels) {
		*label = unsafe.Pointer(loadLocalizedString(mapgenProgressLabels[index], `C:\NoxPost\src\client\Gui\guigen.c`))
	}
	size, _ := measureWrappedTextNative_43F840(render, nil, (*uint16)(*label), 0, noxrender.TextPlain)
	centerX := (int32(clientDisplayStorageNative.width) - int32(size.X)) / 2
	fontHeight := int32(render.FontHeight(nil))
	centerY := int32(clientDisplayStorageNative.height)/2 - (2*fontHeight + 70)
	render.Data().SetTextColorPacked(clientRenderColors.white)
	render.Data().SetColorPacked(memmap.Uint32(0x852978, defaultDarkGrayColorOffset_85297C))
	drawStringNative_43F6E0(render, nil, (*uint16)(*label), image.Pt(int(centerX), int(centerY)), noxrender.TextHighlight)
	*frame += 1
	if *frame >= 32 {
		*frame = 0
	}
	Nox_video_callCopyBackBuffer_4AD170()
	return int16(sequence)
}
