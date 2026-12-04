package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

// TriggerUpdateData is GAME.EXE's fixed-width 60-byte TriggerUpdate record.
// CollideTargetPE32 is the original transient object pointer slot.
// ObjectExt.triggerCollideTarget holds the live pointer on native-width builds.
type TriggerUpdateData struct {
	Flags             uint32         // PE32 +0x00. 0054FD6D stores the contact flag.
	CollideTargetPE32 uint32         // PE32 +0x04. 0054FD68 stores the accepted collider.
	State             uint8          // PE32 +0x08. 0053B084 initializes the state.
	SavedStateByte    uint8          // PE32 +0x09. 004F515A serializes this byte after State.
	_                 [2]byte        // PE32 +0x0A.
	ScriptCollide     ScriptCallback // PE32 +0x0C. 0054FD53 passes the contact filter callback.
	ScriptActivate    ScriptCallback // PE32 +0x14. 0053B160 passes the activation callback.
	ScriptDeactivate  ScriptCallback // PE32 +0x1C. 0053B112 passes the deactivation callback.
	SoundActivate     uint32         // PE32 +0x24. 0053B146 loads the activation sound ID.
	SoundDeactivate   uint32         // PE32 +0x28. 0053B0FB loads the deactivation sound ID.
	ClassInclude      uint32         // PE32 +0x2C. 0054FD1C loads the allowed class mask.
	ClassExclude      uint32         // PE32 +0x30. 0054FD28 loads the rejected class mask.
	TeamInclude       uint8          // PE32 +0x34. 0054FD34 loads the allowed team ID.
	TeamExclude       uint8          // PE32 +0x35. 0054FD40 loads the rejected team ID.
	Colors            [6]uint8       // PE32 +0x36. 0054CA60 initializes the six color bytes.
}

// ToggleUpdateData has the same fixed-width record as TriggerUpdateData.
// GAME.EXE uses a different state machine and event pair for ToggleUpdate.
type ToggleUpdateData = TriggerUpdateData

var (
	_ = [1]struct{}{}[60-unsafe.Sizeof(TriggerUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(TriggerUpdateData{}.Flags)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(TriggerUpdateData{}.CollideTargetPE32)]
	_ = [1]struct{}{}[8-unsafe.Offsetof(TriggerUpdateData{}.State)]
	_ = [1]struct{}{}[9-unsafe.Offsetof(TriggerUpdateData{}.SavedStateByte)]
	_ = [1]struct{}{}[12-unsafe.Offsetof(TriggerUpdateData{}.ScriptCollide)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(TriggerUpdateData{}.ScriptActivate)]
	_ = [1]struct{}{}[28-unsafe.Offsetof(TriggerUpdateData{}.ScriptDeactivate)]
	_ = [1]struct{}{}[36-unsafe.Offsetof(TriggerUpdateData{}.SoundActivate)]
	_ = [1]struct{}{}[40-unsafe.Offsetof(TriggerUpdateData{}.SoundDeactivate)]
	_ = [1]struct{}{}[44-unsafe.Offsetof(TriggerUpdateData{}.ClassInclude)]
	_ = [1]struct{}{}[48-unsafe.Offsetof(TriggerUpdateData{}.ClassExclude)]
	_ = [1]struct{}{}[52-unsafe.Offsetof(TriggerUpdateData{}.TeamInclude)]
	_ = [1]struct{}{}[53-unsafe.Offsetof(TriggerUpdateData{}.TeamExclude)]
	_ = [1]struct{}{}[54-unsafe.Offsetof(TriggerUpdateData{}.Colors)]
)

func (t *ObjectType) UpdateDataTrigger() *TriggerUpdateData {
	if !t.Class().Has(object.ClassTrigger) {
		panic(t.Class().String())
	}
	return (*TriggerUpdateData)(t.UpdateData)
}

func (obj *Object) UpdateDataToggle() *ToggleUpdateData {
	return updateDataAs[ToggleUpdateData](obj)
}

func (obj *Object) TriggerCollideTarget() *Object {
	if obj == nil {
		return nil
	}
	return obj.GetExt().triggerCollideTarget
}

func (obj *Object) SetTriggerCollideTarget(target *Object) {
	if obj == nil {
		return
	}
	obj.SetExt().triggerCollideTarget = target
}
