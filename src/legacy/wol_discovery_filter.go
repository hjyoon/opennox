package legacy

import (
	"encoding/binary"
	"strings"

	"github.com/opennox/opennox/v1/server"
)

func wolServerMatchesRules(record *Nox_gui_server_ent_t) bool {
	name := record.MapName()
	if name == "." || name == ".." || strings.ContainsAny(name, `/\:`) {
		return false
	}
	var rules server.GameSettingsRecord
	copy(rules.MapAndServerName[:], record.MapNameText[:])
	loadMapRuleDefaults_57A1E0(&rules, nil, nil, MapRulesFromMap|MapRulesFromInternet, uint16(record.Flags()))
	for i, value := range rules.AllowedSpellMask.Words {
		if value != binary.LittleEndian.Uint32(record.AllowedSpellMask[i*4:]) {
			return false
		}
	}
	return rules.AllowedWeaponMask == record.AllowedWeaponMask && rules.AllowedArmorMask == binary.LittleEndian.Uint32(record.AllowedArmorMask[:])
}

func EvaluateLobbyFilter_4899C0(record *Nox_gui_server_ent_t) int {
	return bool2int(WOLServerPassesFilter(ConnectionMode_43AF70() == 1, record, true))
}

func WOLServerPassesFilter(internet bool, record *Nox_gui_server_ent_t, rulesKnown bool) bool {
	filterSetIndex := int32(bool2int(internet))
	switch *wolServerFilterMode(filterSetIndex) {
	case 1:
		status := server.ServerFlags(record.AccessFlags)
		return !status.Has(server.ServerClosed|server.ServerPrivate) && record.ProtocolVersion == legacyProtocolVersion
	case 2:
		filter := wolServerFilterRecord(filterSetIndex)
		ping := uint32(record.PingMilliseconds)
		if filter.CheckLatency != 0 && ping > filter.MaxLatency && ping != 9999 {
			return false
		}
		status := server.ServerFlags(record.AccessFlags)
		if filter.ExcludeClosed != 0 && status.Has(server.ServerClosed) ||
			filter.ExcludePrivate != 0 && status.Has(server.ServerPrivate) {
			return false
		}
		resolution := server.ServerFlags2(record.ResolutionAndFlags)
		// GAME.EXE 00489A5A compares the raw DWORD selection as a signed value.
		if resolution.Has(server.ServerLimitMaxRes) && int32(filter.ResolutionFilterSelection) > int32(resolution.DisplayMode()) {
			return false
		}
		if filter.MatchRules != 0 && (!rulesKnown || !wolServerMatchesRules(record)) {
			return false
		}
		return filter.MatchVersion == 0 || record.ProtocolVersion == legacyProtocolVersion
	default:
		return true
	}
}
