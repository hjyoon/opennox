package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func Nox_server_gameSettingsUpdated_40A670() { headSettingsDirty409470(1) }

func Nox_server_gameUnsetMapLoad_40A690() { headSettingsDirty409470(0) }

func Nox_server_gameDoSwitchMap_40A680() int { return int(headSettingsDirtyGet409470()) }

func ResetInternetGameFlag_43AF50() { SetInternetGameFlag_85B7B0(0) }

func Nox_xxx_gameSetMapPath_409D70(path string) {
	headSettingsSetPath409470(unsafe.Pointer(alloc.InternCString(path)))
}

func Nox_xxx_mapGetMapName_409B40() string {
	return alloc.GoString((*byte)(headSettingsMap409470()))
}

func Nox_xxx_gameSetServername_40A440(name string) {
	headSettingsSetName409470(unsafe.Pointer(alloc.InternCString(name)))
}

func Nox_xxx_serverOptionsGetServername_40A4C0() string {
	return alloc.GoString((*byte)(headSettingsName409470()))
}

func Nox_xxx_sysopSetPass_40A610(password string) {
	headSettingsSetPass409470(unsafe.Pointer(alloc.InternCString16(password)))
}

func Nox_xxx_sysopGetPass_40A630() string {
	return alloc.GoString16((*uint16)(headSettingsPass409470()))
}

func Nox_xxx_set3512_40A340(value int) { headSettingsSet3512409470(int32(value)) }

func Nox_xxx_servSetPlrLimit_409F80(value int) { headSettingsSetLimit409470(int32(value)) }

func Nox_xxx_servGetPlrLimit_409FA0() int { return int(headSettingsGetLimit409470()) }

func Nox_xxx_ruleSetNoRespawn_40A5E0(value int) { headSettingsSetRespawn409470(int32(value)) }

func Nox_server_doPlayersAutoRespawn_40A5F0() int { return int(headSettingsRespawn409470()) }

func ServerRuleFlags_409E60() uint32 { return uint32(serverRuleFlags_409E60()) }

func SetServerUpdateRate_40A6D0(value int) { setServerUpdateRate_40A6D0(int32(value)) }

func DisableServerRuleFlags_409EC0(value int) { disableServerRuleFlags_409EC0(int32(value)) }
