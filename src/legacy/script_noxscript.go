package legacy

/*
#include "server__script__script.h"
#include "server__script__internal.h"
#include "GAME4_1.h"
int nox_xxx_gameIsSwitchToSolo_4DB240();
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

//export nox_script_activatorResolveObjs_51B0C0
func nox_script_activatorResolveObjs_51B0C0() {
	GetServer().NoxScriptC().ActResolveObjs()
}

//export nox_xxx_netGetUnitCodeServ_578AC0
func nox_xxx_netGetUnitCodeServ_578AC0(cobj *nox_object_t) C.uint {
	return C.uint(GetServer().S().GetUnitNetCode(asObjectS(cobj)))
}

//export nox_server_scriptValToObjectPtr_511B60
func nox_server_scriptValToObjectPtr_511B60(scriptHandle int32) *nox_object_t {
	return asObjectC(GetServer().NoxScriptC().ScriptToObject(int(scriptHandle)))
}

//export nox_script_push
func nox_script_push(v_cgo int32) {
	v := int(v_cgo)
	GetServer().NoxScriptC().PushI32(int32(v))
}

//export nox_script_pop
func nox_script_pop() int32 {
	return int32(int(GetServer().NoxScriptC().PopI32()))
}

//export nox_script_pushf
func nox_script_pushf(v C.float) {
	GetServer().NoxScriptC().PushF32(float32(v))
}

//export nox_script_popf
func nox_script_popf() C.float {
	return C.float(GetServer().NoxScriptC().PopF32())
}

//export nox_script_indexByEvent
func nox_script_indexByEvent(cname *C.char) int32 {
	return int32(GetServer().S().NoxScriptVM.ScriptIndexByName(GoString(cname)))
}

// This compatibility symbol looks up a slot in the narrow table at 0097BB40.
// GAME.EXE 00512E40 registers new strings in that same table.
//
//export nox_script_getString_512E40
func nox_script_getString_512E40(slot int32) *C.char {
	value, ok := GetServer().S().NoxScriptVM.LookupString(uint32(slot))
	if !ok {
		return nil
	}
	return internCStr(value)
}

//export nox_script_readWriteZzz_541670
func nox_script_readWriteZzz_541670(previousPath, currentPath, destinationPath *C.char) int32 {
	return int32(MergeMapScriptFiles_541670((*byte)(unsafe.Pointer(previousPath)), (*byte)(unsafe.Pointer(currentPath)), (*byte)(unsafe.Pointer(destinationPath))))
}

//export nox_xxx_scriptCallByEventBlock_502490
func nox_xxx_scriptCallByEventBlock_502490(callback unsafe.Pointer, caller, trigger unsafe.Pointer, eventCode int32) unsafe.Pointer {
	return GetServer().NoxScriptC().ScriptCallback((*server.ScriptCallback)(callback), AsObjectP(caller), AsObjectP(trigger), server.ScriptEventType(eventCode))
}

//export nox_script_callByIndex_507310
func nox_script_callByIndex_507310(scriptIndex int32, caller unsafe.Pointer, trigger unsafe.Pointer) {
	functionIndex := int(scriptIndex)
	if err := GetServer().S().NoxScriptVM.CallByIndex(functionIndex, AsObjectP(caller), AsObjectP(trigger)); err != nil {
		scriptLog.Println(err)
	}
}

//export nox_script_callbackName
func nox_script_callbackName(h_cgo int32) *C.char {
	h := int(h_cgo)
	s := GetServer().S().NoxScriptVM.ScriptNameByIndex(h)
	return internCStr(s)
}

//export nox_script_objCallbackName_508CB0
func nox_script_objCallbackName_508CB0(obj *nox_object_t, event_cgo int32) *C.char {
	event := int(event_cgo)
	s, ok := GetServer().S().NoxScriptVM.ObjectScriptCallbackName_508CB0(asObjectS(obj), event)
	if !ok {
		return nil
	}
	return internCStr(s)
}
