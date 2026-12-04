package server

import (
	"github.com/opennox/libs/object"
)

const (
	triggerContactPending   = 0x1 // GAME.EXE 0054FD6B records contact for the next update.
	triggerSingleUse        = 0x2 // GAME.EXE 0053B122 selects the spent state after deactivation.
	triggerHadContact       = 0x4 // GAME.EXE 0053B18A records the contact seen by this update.
	triggerStateInitialized = 0x8 // GAME.EXE 0053B194 marks the state initialized.
)

const (
	triggerStateIdle          = 0 // GAME.EXE 0053B084 initializes a toggle to idle.
	triggerStateActive        = 1 // GAME.EXE 0053B2C0 marks a trigger active.
	toggleStateWaitForRelease = 3 // GAME.EXE 0053B16D waits for contact to end.
	triggerStateSpent         = 5 // GAME.EXE 0054FCF8 prevents contact with a spent trigger.
)

// ToggleTriggerRawRuntime53B060 keeps native object/script identities while
// leaving the shared wire/template record at its original 60-byte size.
type ToggleTriggerRawRuntime53B060 struct {
	Frame, FPS     func() uint32
	MarkAnimFrame  func(*Object, uint32)
	AudioEvent     func(uint32, *Object)
	CollideTarget  func(*Object, *TriggerUpdateData) *Object
	ScriptCallback func(*ScriptCallback, *Object, *Object, ScriptEventType)
}

func ToggleUpdateRaw53B060(unit *Object, h ToggleTriggerRawRuntime53B060) uint8 {
	flags := unit.ObjFlags
	return toggleUpdateState53B060(unit, (*ToggleUpdateData)(unit.UpdateData), flags, h)
}

func toggleUpdateState53B060(unit *Object, update *ToggleUpdateData, flags object.Flags, h ToggleTriggerRawRuntime53B060) uint8 {
	if !flags.Has(object.FlagEnabled) {
		update.Flags &^= triggerContactPending | triggerStateInitialized
		return uint8(update.Flags)
	}
	if update.Flags&triggerStateInitialized == 0 {
		update.State = triggerStateIdle
		unit.StateFrame = h.Frame()
		h.MarkAnimFrame(unit, 0)
	}
	switch update.State {
	case triggerStateIdle:
		if h.Frame() > unit.StateFrame && update.Flags&triggerContactPending != 0 {
			h.AudioEvent(update.SoundActivate, unit)
			h.MarkAnimFrame(unit, 1)
			h.ScriptCallback(&update.ScriptActivate, h.CollideTarget(unit, update), unit, NoxEventToggleActivated)
			update.State = toggleStateWaitForRelease
			frame, fps := h.Frame(), h.FPS()
			unit.StateFrame = frame + fps
		}
	case triggerStateActive:
		if h.Frame() > unit.StateFrame && update.Flags&triggerContactPending != 0 {
			h.AudioEvent(update.SoundDeactivate, unit)
			h.MarkAnimFrame(unit, 0)
			h.ScriptCallback(&update.ScriptDeactivate, nil, unit, NoxEventToggleDeactivated)
			if update.Flags&triggerSingleUse != 0 {
				update.State = triggerStateSpent
			} else {
				update.State = triggerStateIdle
			}
			frame, fps := h.Frame(), h.FPS()
			unit.StateFrame = frame + fps
		}
	case toggleStateWaitForRelease:
		if h.Frame() > unit.StateFrame && update.Flags&triggerContactPending == 0 {
			update.State = triggerStateActive
		}
	}
	contactFlags := update.Flags
	if contactFlags&triggerContactPending != 0 {
		contactFlags |= triggerHadContact
	} else {
		contactFlags &^= triggerHadContact
	}
	update.Flags = contactFlags
	update.Flags = contactFlags&^triggerContactPending | triggerStateInitialized
	return uint8(contactFlags)
}

type TriggerUpdateRawRuntime53B1B0 struct {
	ToggleTriggerRawRuntime53B060
	ImmediateType func(*Object) bool
}

func TriggerUpdateRaw53B1B0(unit *Object, h TriggerUpdateRawRuntime53B1B0) uint8 {
	return triggerUpdateState53B1B0(unit, (*TriggerUpdateData)(unit.UpdateData), h)
}

func triggerUpdateState53B1B0(unit *Object, update *TriggerUpdateData, h TriggerUpdateRawRuntime53B1B0) uint8 {
	activationDelay := uint32(0)
	if !h.ImmediateType(unit) {
		activationDelay = h.FPS()
	}
	if !unit.ObjFlags.Has(object.FlagEnabled) {
		update.Flags &^= triggerContactPending | triggerStateInitialized
		return uint8(update.Flags)
	}
	if update.Flags&triggerStateInitialized == 0 {
		update.State = triggerStateIdle
		unit.StateFrame = h.Frame()
		h.MarkAnimFrame(unit, 0)
	}
	switch update.State {
	case triggerStateIdle:
		if update.Flags&triggerContactPending != 0 {
			h.AudioEvent(update.SoundActivate, unit)
			h.MarkAnimFrame(unit, 1)
			h.ScriptCallback(&update.ScriptActivate, h.CollideTarget(unit, update), unit, NoxEventTriggerActivated)
			update.State = triggerStateActive
			unit.StateFrame = h.Frame() + activationDelay
		}
	case triggerStateActive:
		if h.Frame() > unit.StateFrame && update.Flags&triggerContactPending == 0 {
			h.AudioEvent(update.SoundDeactivate, unit)
			h.MarkAnimFrame(unit, 0)
			h.ScriptCallback(&update.ScriptDeactivate, nil, unit, NoxEventTriggerDeactivated)
			if update.Flags&triggerSingleUse != 0 {
				update.State = triggerStateSpent
			} else {
				update.State = triggerStateIdle
			}
		}
	}
	contactFlags := update.Flags
	if contactFlags&triggerContactPending != 0 {
		contactFlags |= triggerHadContact
	} else {
		contactFlags &^= triggerHadContact
	}
	update.Flags = contactFlags
	contactFlags = contactFlags&^triggerContactPending | triggerStateInitialized
	update.Flags = contactFlags
	return uint8(contactFlags)
}

const (
	triggerTypeCacheIndex       = 0 // GAME.EXE 0053B1D5 stores Trigger at 00833EFC.
	pressurePlateTypeCacheIndex = 1 // GAME.EXE 0053B1E2 stores PressurePlate at 00833EF8.
)

// TriggerImmediateTypeRaw53B1B0 preserves the two original shared DWORD type
// caches. A zero Trigger cache refreshes both; comparison uses full indices.
type TriggerTypeCacheRuntime53B1B0 struct {
	Load   func(int) uint32
	Store  func(int, uint32)
	Lookup func(string) uint32
}

func TriggerImmediateTypeRaw53B1B0(unit *Object, h TriggerTypeCacheRuntime53B1B0) bool {
	if h.Load(triggerTypeCacheIndex) == 0 {
		trigger := h.Lookup("Trigger")
		h.Store(triggerTypeCacheIndex, trigger)
		plate := h.Lookup("PressurePlate")
		h.Store(pressurePlateTypeCacheIndex, plate)
	}
	index := uint32(unit.TypeInd)
	return index == h.Load(triggerTypeCacheIndex) || index == h.Load(pressurePlateTypeCacheIndex)
}
