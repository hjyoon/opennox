package legacy

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/server"
)

func wolServerMatchesRules(record *Nox_gui_server_ent_t) bool {
	var rules server.Settings2
	copy(rules.Field0[:], record.MapNameBuf[:])
	readMapRuleDefaults(&rules, nil, nil, ruleSourceMap|ruleSourceInternet, uint16(record.Flags()))
	for i, value := range rules.Field24.Vals {
		if value != binary.LittleEndian.Uint32(record.Field_33_3[i*4:]) {
			return false
		}
	}
	return rules.Field44 == record.Field_38_3 && rules.Field48 == binary.LittleEndian.Uint32(record.Field_39_3[:])
}

func Nox_xxx_checkSomeFlagsOnJoin_4899C0(record *Nox_gui_server_ent_t) int {
	switch *wolServerFilterMode(0) {
	case 1:
		status := server.ServerFlags(record.StatusVal)
		return bool2int(!status.Has(server.ServerClosed|server.ServerPrivate) && record.VersionVal == legacyProtocolVersion)
	case 2:
		filter := wolServerFilterRecord(0)
		ping := uint32(record.PingVal)
		if filter.checkLatency != 0 && ping > filter.maxLatency && ping != 9999 {
			return 0
		}
		status := server.ServerFlags(record.StatusVal)
		if filter.excludeClosed != 0 && status.Has(server.ServerClosed) ||
			filter.excludePrivate != 0 && status.Has(server.ServerPrivate) {
			return 0
		}
		if stage := record.Field_25_2; int8(stage) < 0 && filter.questLevel > uint32(stage&0x7f) {
			return 0
		}
		if filter.matchRules != 0 && !wolServerMatchesRules(record) {
			return 0
		}
		return bool2int(filter.matchVersion == 0 || record.VersionVal == legacyProtocolVersion)
	default:
		return 1
	}
}
