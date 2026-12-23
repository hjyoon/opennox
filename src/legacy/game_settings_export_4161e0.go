package legacy

/*
#include <stdint.h>
*/
import "C"
import "unsafe"

//export sub_4161E0
func sub_4161E0() C.int { return C.int(refreshGameSettings_4161E0()) }

//export sub_4164F0
func sub_4164F0() { clearGameSettingsDirty_4164F0() }

//export sub_416580
func sub_416580() C.int { return C.int(activeGameSettingsIndex_416580()) }

//export sub_4165B0
func sub_4165B0() *C.char { return (*C.char)(activeGameSettingsRecord_4165B0()) }

//export sub_4165D0
func sub_4165D0(index C.int) *C.char { return (*C.char)(selectGameSettingsRecord_4165D0(int32(index))) }

//export sub_4165F0
func sub_4165F0(from, to C.int) C.int {
	return C.int(copyGameSettingsRecord_4165F0(int32(from), int32(to)))
}

//export sub_416630
func sub_416630() *C.char { return (*C.char)(serverAccessFlagsAddress_416630()) }

//export sub_416640
func sub_416640() unsafe.Pointer { return serverSettingsAddress_416640() }

//export sub_416650
func sub_416650() C.int { return C.int(wolGameListingUpdatePending_416650()) }

//export sub_416690
func sub_416690() { PublishUpdatedWOLRules_416690() }

//export sub_4169C0
func sub_4169C0() C.int { return C.int(int32(ClientGameSettingsAcquired_4169C0())) }

//export nox_xxx_cliSetSettingsAcquired_4169D0
func nox_xxx_cliSetSettingsAcquired_4169D0(value C.int) C.int {
	return C.int(int32(SetClientGameSettingsAcquired_4169D0(uint32(value))))
}

//export sub_4169F0
func sub_4169F0() *C.char { return (*C.char)(clearServerClosed_4169F0()) }
