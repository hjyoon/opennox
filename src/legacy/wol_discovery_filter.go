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
	var rules server.Settings2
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
	return bool2int(WOLServerPassesFilter(record, true))
}

func WOLServerPassesFilter(record *Nox_gui_server_ent_t, rulesKnown bool) bool {
	switch *wolServerFilterMode(0) {
	case 1:
		status := server.ServerFlags(record.AccessFlags)
		return !status.Has(server.ServerClosed|server.ServerPrivate) && record.ProtocolVersion == legacyProtocolVersion
	case 2:
		filter := wolServerFilterRecord(0)
		ping := uint32(record.PingMilliseconds)
		if filter.checkLatency != 0 && ping > filter.maxLatency && ping != 9999 {
			return false
		}
		status := server.ServerFlags(record.AccessFlags)
		if filter.excludeClosed != 0 && status.Has(server.ServerClosed) ||
			filter.excludePrivate != 0 && status.Has(server.ServerPrivate) {
			return false
		}
		resolution := server.ServerFlags2(record.ResolutionAndFlags)
		if resolution.Has(server.ServerLimitMaxRes) && filter.resolutionFilterSelection > uint32(resolution.DisplayMode()) {
			return false
		}
		if filter.matchRules != 0 && (!rulesKnown || !wolServerMatchesRules(record)) {
			return false
		}
		return filter.matchVersion == 0 || record.ProtocolVersion == legacyProtocolVersion
	default:
		return true
	}
}
