package legacy

/*
#include <stdint.h>
#include "damage_predicates_raw_4e1400.h"
typedef int (*damage_raw_attack_old_4e1400)(int,uint32_t*);
typedef int32_t (*damage_raw_attack_native_4e1400)(nox_object_t*,nox_object_t*);
typedef int (*damage_raw_friendly_old_4e1400)(int);
typedef int32_t (*damage_raw_friendly_native_4e1400)(nox_object_t*);
typedef struct {uintptr_t function,args[2];int32_t entry,argc,phase,result;} damage_raw_trace_4e1400;
static int damage_raw_trace_enabled_4e1400,damage_raw_trace_count_4e1400;
static damage_raw_trace_4e1400 damage_raw_trace_data_4e1400[2];
static void damage_raw_trace_begin_4e1400(void){damage_raw_trace_count_4e1400=0;damage_raw_trace_enabled_4e1400=1;}
static void damage_raw_trace_end_4e1400(void){
 damage_raw_trace_enabled_4e1400=0;damage_raw_trace_count_4e1400=0;
 for(int i=0;i<2;i++)damage_raw_trace_data_4e1400[i]=(damage_raw_trace_4e1400){0};
}
static void damage_raw_trace_append_4e1400(int entry,uintptr_t fn,void* source,void* weapon,int phase,int32_t result){
 if(!damage_raw_trace_enabled_4e1400)return;
 int i=damage_raw_trace_count_4e1400++;if(i>=2)return;
 damage_raw_trace_data_4e1400[i]=(damage_raw_trace_4e1400){fn,
  {(uintptr_t)(entry?weapon:source),entry?0:(uintptr_t)weapon},entry,entry?1:2,phase,result};
}
static int32_t damage_raw_attack_call_old_4e1400(damage_raw_attack_old_4e1400 fn,void* source,void* weapon){return fn((int)(uintptr_t)source,(uint32_t*)weapon);}
static int32_t damage_raw_attack_call_native_4e1400(damage_raw_attack_native_4e1400 fn,void* source,void* weapon){return fn(source,weapon);}
static int32_t damage_raw_friendly_call_old_4e1400(damage_raw_friendly_old_4e1400 fn,void* weapon){return fn((int)(uintptr_t)weapon);}
static int32_t damage_raw_friendly_call_native_4e1400(damage_raw_friendly_native_4e1400 fn,void* weapon){return fn(weapon);}
static uintptr_t damage_raw_root_4e1400(int entry){return entry?(uintptr_t)&sub_4E1470:(uintptr_t)&sub_4E1400;}
// Go passes void* without casting an unaligned/partial base to a whole
// pointer-bearing C object. Typed actual root calls remain inside C.
static int32_t damage_raw_public_4e1400(int entry,void* source,void* weapon){
 uintptr_t fn=damage_raw_root_4e1400(entry);int32_t result;
 damage_raw_trace_append_4e1400(entry,fn,source,weapon,0,0);
 if(!entry)result=_Generic(&sub_4E1400,damage_raw_attack_old_4e1400:damage_raw_attack_call_old_4e1400,damage_raw_attack_native_4e1400:damage_raw_attack_call_native_4e1400)(&sub_4E1400,source,weapon);
 else result=_Generic(&sub_4E1470,damage_raw_friendly_old_4e1400:damage_raw_friendly_call_old_4e1400,damage_raw_friendly_native_4e1400:damage_raw_friendly_call_native_4e1400)(&sub_4E1470,weapon);
 damage_raw_trace_append_4e1400(entry,fn,source,weapon,1,result);return result;
}
static int32_t damage_raw_attack_stub_4e1400(nox_object_t* source,nox_object_t* weapon){(void)source;(void)weapon;return -INT32_C(2023406815);}
static int32_t damage_raw_friendly_stub_4e1400(nox_object_t* weapon){(void)weapon;return -INT32_C(19088743);}
static uintptr_t damage_raw_stub_pointer_4e1400(int entry){return entry?(uintptr_t)&damage_raw_friendly_stub_4e1400:(uintptr_t)&damage_raw_attack_stub_4e1400;}
static int32_t damage_raw_transport_4e1400(int entry,void* source,void* weapon){
 uintptr_t fn=damage_raw_stub_pointer_4e1400(entry);int32_t result;
 damage_raw_trace_append_4e1400(entry,fn,source,weapon,0,0);
 if(!entry){damage_raw_attack_native_4e1400 call=damage_raw_attack_stub_4e1400;result=call(source,weapon);}
 else{damage_raw_friendly_native_4e1400 call=damage_raw_friendly_stub_4e1400;result=call(weapon);}
 damage_raw_trace_append_4e1400(entry,fn,source,weapon,1,result);return result;
}
static int damage_raw_trace_size_4e1400(void){return damage_raw_trace_count_4e1400;}
static damage_raw_trace_4e1400 damage_raw_trace_get_4e1400(int i){return damage_raw_trace_data_4e1400[i];}
static int32_t damage_raw_return_4e1400(int32_t value){return value;}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

type damagePredicateRawTrace4E1400 struct {
	Function           uintptr
	Args               [2]uintptr
	Entry, Argc, Phase int
	Result             int32
}

func damagePredicateRawTracing4E1400(enabled bool) {
	if enabled {
		C.damage_raw_trace_begin_4e1400()
	} else {
		C.damage_raw_trace_end_4e1400()
	}
}

func damagePredicateRawTraces4E1400() (out []damagePredicateRawTrace4E1400) {
	n := int(C.damage_raw_trace_size_4e1400())
	if n < 0 || n > 2 {
		panic("raw damage C trace overflow")
	}
	for i := 0; i < n; i++ {
		r := C.damage_raw_trace_get_4e1400(C.int(i))
		out = append(out, damagePredicateRawTrace4E1400{uintptr(r.function), [2]uintptr{uintptr(r.args[0]), uintptr(r.args[1])}, int(r.entry), int(r.argc), int(r.phase), int32(r.result)})
	}
	return
}

func damagePredicateRawRootPointer4E1400(entry int) uintptr {
	return uintptr(C.damage_raw_root_4e1400(C.int(entry)))
}

func damagePredicateRawStubPointer4E1400(entry int) uintptr {
	return uintptr(C.damage_raw_stub_pointer_4e1400(C.int(entry)))
}

func damagePredicateRawTransport4E1400(entry int, source, weapon unsafe.Pointer) int32 {
	return int32(C.damage_raw_transport_4e1400(C.int(entry), source, weapon))
}

func damagePredicateRawReturn4E1400(value int32) int32 {
	return int32(C.damage_raw_return_4e1400(C.int32_t(value)))
}

var damagePredicateRawObserveRoot4E1400 func(complete bool, entry int, args [2]unsafe.Pointer, result int32)

func damagePredicateRawArgs4E1400(entry int, source, weapon unsafe.Pointer) [2]unsafe.Pointer {
	if entry == 0 {
		return [2]unsafe.Pointer{source, weapon}
	}
	if entry == 1 {
		return [2]unsafe.Pointer{weapon, nil}
	}
	panic("undeclared raw damage entry")
}

func damagePredicateRawInvoke4E1400(public bool, entry int, source, weapon unsafe.Pointer) (result int32) {
	args := damagePredicateRawArgs4E1400(entry, source, weapon)
	if damagePredicateRawObserveRoot4E1400 != nil {
		damagePredicateRawObserveRoot4E1400(false, entry, args, 0)
	}
	if public {
		result = int32(C.damage_raw_public_4e1400(C.int(entry), source, weapon))
	} else if entry == 0 {
		result = damagePredicateRawAttackEngine4E1400(source, weapon)
	} else {
		result = damagePredicateRawFriendlyEngine4E1470(weapon)
	}
	if damagePredicateRawObserveRoot4E1400 != nil {
		damagePredicateRawObserveRoot4E1400(true, entry, args, result)
	}
	runtime.KeepAlive(source)
	runtime.KeepAlive(weapon)
	return
}
