package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func setQuestBriefingImage_450AD0(image unsafe.Pointer) unsafe.Pointer {
	if image == nil {
		image = loadBriefingImage("WarriorChapterBegin8")
	}
	*memmap.PtrPtr(0x5D4594, questBriefingImageOffset_69F960) = image
	return image
}

func setQuestBriefingText_450AF0(text unsafe.Pointer) unsafe.Pointer {
	*memmap.PtrPtr(0x5D4594, questBriefingTextOffset_69F964) = text
	return text
}

func questStageEndSoundSlot_69F974() *uint32 {
	return (*uint32)(unsafe.Pointer(&legacyAddressableWords.questStageEndSoundPending_69F974))
}

func questStartBriefingNativeHooks450A30() questStartBriefingHooks450A30[*byte, unsafe.Pointer, unsafe.Pointer] {
	return questStartBriefingHooks450A30[*byte, unsafe.Pointer, unsafe.Pointer]{
		storeState:     func(v uint32) { *questStageEndSoundSlot_69F974() = v },
		resetParticles: func() { ResetScreenParticles_431510() },
		hideBook:       func(v int32) int32 { return int32(Nox_xxx_bookHideMB_45ACA0(int(v))) },
		prepare:        CloseMOTDWindow_446780,
		offset:         func(p *byte, off uintptr) *byte { return (*byte)(unsafe.Add(unsafe.Pointer(p), off)) },
		loadImage: func(name *byte) unsafe.Pointer {
			return loadBriefingImage(alloc.GoString(name))
		},
		setImage: func(image unsafe.Pointer) { setQuestBriefingImage_450AD0(image) },
		// Preserve the original unbounded NUL scan, not a capped 32-byte field.
		stringLength: func(key *byte) uintptr { return uintptr(alloc.StrLen(key)) },
		loadText: func(key *byte, source string, _ int32) unsafe.Pointer {
			return unsafe.Pointer(loadOriginalLocalizedString_40F1D0(alloc.GoString(key), source))
		},
		// This is the address of an inline empty UTF-16 string, not a pointer slot.
		emptyText: func() unsafe.Pointer { return memmap.Ptr(0x5D4594 + 832548) },
		setText:   func(text unsafe.Pointer) { setQuestBriefingText_450AF0(text) },
		stage: func(packet *byte) uint16 {
			return binary.LittleEndian.Uint16(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(packet), 2)), 2))
		},
		setStage: func(stage uint32) { *memmap.PtrUint32(0x5D4594, questBriefingStageOffset_69F968) = stage },
		lock: func(screen, mode int32, flags int8) int32 {
			return lockClientBriefing_450160(screen, mode, byte(flags))
		},
	}
}

var questStartBriefingCall450A30 = func(packet *byte, show int32) int32 {
	return questStartBriefing450A30(packet, show, questStartBriefingNativeHooks450A30())
}

func questStageBriefingNativeHooks450980() questStageBriefingHooks450980[*byte, unsafe.Pointer, unsafe.Pointer] {
	h := questStageBriefingHooks450980[*byte, unsafe.Pointer, unsafe.Pointer]{
		questStartBriefingHooks450A30: questStartBriefingNativeHooks450A30(),
		flags: func(packet *byte) uint8 {
			return *(*byte)(unsafe.Add(unsafe.Pointer(packet), 4))
		},
	}
	// Inline empty UTF-16 data, not a pointer slot and not 450A30's +832548.
	h.emptyText = func() unsafe.Pointer { return memmap.Ptr(0x5D4594 + 832544) }
	return h
}

var questStageBriefingCall450980 = func(packet *byte, show int32) int32 {
	return questStageBriefing450980(packet, show, questStageBriefingNativeHooks450980())
}

func questWinNativeHooks450770() questWinHooks450770[*byte, *server.Player, *gui.Window, unsafe.Pointer, *uint16] {
	rows := questWinRows450770()
	return questWinHooks450770[*byte, *server.Player, *gui.Window, unsafe.Pointer, *uint16]{
		clearRows:  func() { *rows = [questwire.ScoreboardSlots]questWinRow450770{} },
		storeTotal: func(v uint32) { *memmap.PtrUint32(0x5D4594, questWinTotalSecretsOffset_69F8F8) = v },
		storeStage: func(v uint32) { *memmap.PtrUint32(0x5D4594, questWinStageOffset_69F490) = v },
		read16: func(p *byte, off uintptr) uint16 {
			return binary.LittleEndian.Uint16(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(p), off)), 2))
		},
		read32: func(p *byte, off uintptr) uint32 {
			return binary.LittleEndian.Uint32(unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(p), off)), 4))
		},
		lookup: func(id uint16) *server.Player {
			return lookupPlayerByNetCode417040(uint32(id))
		},
		storePlayer: func(i int, p *server.Player) { rows[i].Player = p },
		store16: func(i int, f questWinField450770, v uint16) {
			switch f {
			case questWinKills450770:
				rows[i].Kills = v
			case questWinGenerators450770:
				rows[i].Generators = v
			case questWinSecrets450770:
				rows[i].Secrets = v
			case questWinCoopSecrets450770:
				rows[i].CoopSecrets = v
			}
		},
		storeScore: func(i int, v uint32) { rows[i].Score = v },
		sort:       questWinSortRows450770,
		loadWidth:  func() int32 { return int32(*questWinStatLabelWidthSlot_69F970()) },
		storeWidth: func(v int32) { *questWinStatLabelWidthSlot_69F970() = uint32(v) },
		child: func(id int32) *gui.Window {
			return legacyWindowChildByID(briefingStorage.panel, id)
		},
		loadText: func(key, source string, _ int32) *uint16 {
			return loadOriginalLocalizedString_40F1D0(key, source)
		},
		font: func(w *gui.Window) unsafe.Pointer { return w.DrawData().FontC() },
		measure: func(font unsafe.Pointer, text *uint16) int32 {
			width, _ := briefingMeasure(font, text)
			return width
		},
		lock: func(screen, mode int32, flags int8) int32 {
			return lockClientBriefing_450160(screen, mode, byte(flags))
		},
	}
}

var questWinCall450770 = func(packet *byte) int32 {
	return questWinScreen450770(packet, questWinNativeHooks450770())
}
