package opennox

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/common"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// applyLegacyServerSetting_431890 handles server, lobby and map-cycle keys
// from the same original settings dispatcher at 00431890.
func applyLegacyServerSetting_431890(kv cfg.KeyValue) error {
	switch kv.Key {
	case "LastServer":
		alloc.StrCopy(memmap.PtrT[[legacyConfigLastServerSize]byte](0x5D4594, legacyConfigLastServerOffset_699240)[:], kv.Value)
	case "ServerName":
		name := kv.Value
		if memmap.Uint32(0x587000, legacyConfigVersionOffset_59AD84) == 0x10000 && name == "NoxWorld" {
			name = "User_Game"
		}
		name = strings.ReplaceAll(name, "_", " ")
		legacy.SetServerName_40A440(name)
	case "SysopPassword":
		legacy.SetSysopPassword_40A610(kv.Value)
	case "ServerPassword":
		settings := getServerSettings()
		alloc.StrCopyZero16(settings.JoinPassword[:], kv.Value)
	case "SanctuaryHelp":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.Set_nox_server_sanctuaryHelp_54276(bool2int(v != 0))
	case "MaxPacketLossPct":
		lossPercent, err := strconv.ParseUint(kv.Value, 10, 32)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		*memmap.PtrUint32(0x587000, legacyConfigMaxPacketLossOffset_59AD80) = uint32(lossPercent)
		noxServer.NetStr.MaxPacketLoss = int(float64(lossPercent) * 0.0099999998 * 10.0)
	case "SendMessageOfTheDay":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.Set_nox_server_sendMotd_108752(bool2int(v != 0))
	case "InternetUpdateRate":
		updateRate, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.SetServerUpdateRate_40A6D0(updateRate)
		if serverUpdateRate_40A6C0() <= 0 || serverUpdateRate_40A6C0() > 4 {
			legacy.SetServerUpdateRate_40A6D0(1)
		}
	case "ConnectionType":
		connectionType, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		found := false
		for _, knownType := range configConnTypes {
			if knownType.Val == connectionType {
				found = true
				break
			}
		}
		if found {
			if connectionType < 0 || connectionType > 4 {
				connectionType = 4
			}
			legacy.SetServerConnectionType_5D53A0(connectionType)
		}
	case "MapCycle":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.SetMapCycleEnabled_4D0D90(bool2int(v != 0))
	case "LANFilters":
		err := parseLegacyConfigServerFilter_432E50(kv.Value, 0)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
	case "INETFilters":
		err := parseLegacyConfigServerFilter_432E50(kv.Value, 1)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
	case "LessonLimit":
		return applyLegacyModeLimits_432D10(kv, "lessons", func(mode uint32, limit int) {
			legacy.SetGameModeScoreLimit_409FB0(uint16(mode), uint16(limit))
		})
	case "TimeLimit":
		return applyLegacyModeLimits_432D10(kv, "time limit", func(mode uint32, limit int) {
			noxServer.SetGameModeTimeLimitMinutes_40A040(int(mode), limit)
		})
	case "PlayerSkeletons":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.PlayerSkeletons[:], uint32(bool2int(v > 0)))
	case "BroadcastGestures":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.BroadcastGestures[:], uint32(bool2int(v > 0)))
	case "LatencyCompensation":
		latencyFields := strings.SplitN(kv.Value, " ", 2)
		if len(latencyFields) != 2 {
			return fmt.Errorf("invalid lattency compensation value: %q", kv.Value)
		}
		compensationMode, err := strconv.Atoi(latencyFields[0])
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		compensationDelay, err := strconv.Atoi(latencyFields[1])
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.LatencyCompensationMode[:], uint32(compensationMode))
		binary.LittleEndian.PutUint32(settings.LatencyCompensationDelay[:], uint32(compensationDelay))
	case "Closed":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		if v > 0 {
			settings.AccessFlags |= server.ServerClosed
		} else {
			settings.AccessFlags &^= server.ServerClosed
		}
	case "Private":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		if v > 0 {
			settings.AccessFlags |= server.ServerPrivate
		} else {
			settings.AccessFlags &^= server.ServerPrivate
		}
	case "AudioThreshold":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		if v < 0 {
			v = 0
		}
		if v > 100 {
			v = 100
		}
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.AudioThreshold[:], uint32(v))
	case "MaxPlayers":
		maxPlayers, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		if maxPlayers < 1 {
			maxPlayers = 1
		}
		if maxPlayers > common.MaxPlayers {
			maxPlayers = common.MaxPlayers
		}
		settings := getServerSettings()
		settings.MaxPlayerCount = byte(maxPlayers)
		legacy.SetServerPlayerLimit_409F80(maxPlayers)
	case "RestrictedClasses":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		settings.AccessFlags |= server.ServerFlags(v) & server.ServerRestrictClasses
	case "RestrictedPing":
		pingFields := strings.SplitN(kv.Value, " ", 2)
		if len(pingFields) != 2 {
			return fmt.Errorf("invalid ping limit value: %q", kv.Value)
		}
		minPing, err := strconv.Atoi(pingFields[0])
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		maxPing, err := strconv.Atoi(pingFields[1])
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		binary.LittleEndian.PutUint16(settings.RestrictedPingMin[:], uint16(minPing))
		binary.LittleEndian.PutUint16(settings.RestrictedPingMax[:], uint16(maxPing))
	case "LimitMaxRes":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		settings := getServerSettings()
		if v > 0 {
			settings.DisplayModeAndFlags |= server.ServerLimitMaxRes
		} else {
			settings.DisplayModeAndFlags &^= server.ServerLimitMaxRes
		}
	case "ItemRespawn":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		if v != 0 {
			legacy.EnableServerRuleFlags_409E70(legacy.ServerRuleItemRespawn)
		} else {
			legacy.DisableServerRuleFlags_409EC0(legacy.ServerRuleItemRespawn)
		}
	case "CamperAlarm":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		if v != 0 {
			legacy.EnableServerRuleFlags_409E70(legacy.ServerRuleCamperAlarm)
		} else {
			legacy.DisableServerRuleFlags_409EC0(legacy.ServerRuleCamperAlarm)
		}
	case "MinKickVotes":
		minimumVotes, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		*memmap.PtrUint32(0x587000, legacy.KickVoteMinimumOffset_5BF25C) = uint32(minimumVotes)
	case "ResetQuestMinVotes":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.SetQuestResetVoteMinimum_5BF264(v)
	case "KickQuestPlayerMinVotes":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.SetQuestKickVoteMinimum_5BF268(v)
	default:
		return applyLegacyMapCycleIndex_432C70(kv)
	}
	return nil
}

// GAME.EXE 00432C70 (PE32 0x032C70) applies the mode's parsed index at 00432C9B.
func applyLegacyMapCycleIndex_432C70(kv cfg.KeyValue) error {
	for _, mode := range configMapCycleKeys {
		if mode.Name != kv.Key {
			continue
		}
		index, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacy.SetMapCycleIndex_4D0DC0(mode.Flags, index)
		return nil
	}
	return nil
}

// GAME.EXE 00432D10 and 00432D80 (PE32 0x032D10 and 0x032D80) apply
// each supplied token in table order, leaving the remaining modes alone.
func applyLegacyModeLimits_432D10(kv cfg.KeyValue, limitName string, apply func(uint32, int)) error {
	// The first two strtok calls consume "=" and one whitespace-delimited
	// token. Then the comma tokenizer ignores any trailing delimiters.
	value := kv.Value
	if end := strings.IndexAny(value, " \r\t\n"); end >= 0 {
		value = value[:end]
	}
	value = strings.TrimRight(value, ",")
	if value == "" {
		return fmt.Errorf("invalid %s value: %q", limitName, kv.Value)
	}
	// Preserve the validated prefix on a bad field. Extra values stay in the
	// final field and fail conversion without indexing beyond the mode table.
	fields := strings.SplitN(value, ",", len(configLimitModeOrder_59AD48))
	for modeIndex, field := range fields {
		limit, err := strconv.Atoi(field)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		apply(configLimitModeOrder_59AD48[modeIndex], limit)
	}
	return nil
}

var configMapCycleKeys = []struct {
	Name  string
	Flags uint32
}{
	{Name: "DeathmatchMapCycleIndex", Flags: 0x100},
	{Name: "HighlanderMapCycleIndex", Flags: 0x400},
	{Name: "CaptureMapCycleIndex", Flags: 0x20},
	{Name: "FlagballMapCycleIndex", Flags: 0x40},
	{Name: "KingOfTheRealmMapCylceIndex", Flags: 0x10},
	{Name: "QuestMapCycleIndex", Flags: 0x1000},
}

// GAME.EXE 004337B0 and 00433820 format the limits in this PE32 table order.
var configLimitModeOrder_59AD48 = []uint32{
	0x100,
	0x400,
	0x20,
	0x40,
	0x10,
}

var configConnTypes = []struct {
	Name string
	Val  int
}{
	{Name: "Modem", Val: 0x4},
	{Name: "ISDN", Val: 0x3},
	{Name: "Cable", Val: 0x2},
	{Name: "Cable/T1", Val: 0x1},
	{Name: "Undefined", Val: 0x0},
}

func parseLegacyConfigServerFilter_432E50(value string, filterSetIndex int) error {
	fields := strings.SplitN(value, ",", 12)
	if len(fields) > 12 {
		return fmt.Errorf("invalid filter values: %q", value)
	}
	filterWords, freeFilterWords := alloc.Make([]int32{}, 12)
	defer freeFilterWords()
	for index, field := range fields {
		word, err := strconv.Atoi(field)
		if err != nil {
			return err
		}
		filterWords[index] = int32(word)
	}
	legacy.StoreServerBrowserFilter_489FF0(filterSetIndex, int(filterWords[0]), unsafe.Pointer(&filterWords[1]))
	return nil
}

func writeLegacyServerConfig(sect *cfg.Section, settings *server.Settings) {
	sect.Set("SysopPassword", legacy.SysopPassword_40A630())
	sect.Set("ServerPassword", alloc.GoString16S(settings.JoinPassword[:]))
	sect.Set("Profiled", strconv.Itoa(bool2int(videoHardwareProfiled_699174 != 0)))
	sect.Set("SanctuaryHelp", strconv.Itoa(int(legacy.Get_nox_server_sanctuaryHelp_54276())))
	sect.Set("MaxPacketLossPct", strconv.Itoa(int(memmap.Uint32(0x587000, legacyConfigMaxPacketLossOffset_59AD80))))
	sect.Set("SendMessageOfTheDay", strconv.Itoa(int(legacy.Get_nox_server_sendMotd_108752())))
	sect.Set("MapCycle", strconv.Itoa(legacy.MapCycleEnabled_4D0D70()))
	sect.Set("ConnectionType", strconv.Itoa(int(legacy.ServerConnectionType_5D53A0())))
	sect.Set("InternetUpdateRate", strconv.Itoa(serverUpdateRate_40A6C0()))
	sect.Set("LessonLimit", formatLegacyConfigScoreLimits_4337B0())
	sect.Set("TimeLimit", formatLegacyConfigTimeLimits_433820())
	sect.Set("PlayerSkeletons", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]))))
	sect.Set("BroadcastGestures", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.BroadcastGestures[:]))))
	sect.Set("LatencyCompensation", fmt.Sprintf("%d %d", binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:]), binary.LittleEndian.Uint32(settings.LatencyCompensationDelay[:])))
	sect.Set("Closed", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerClosed))))
	sect.Set("Private", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerPrivate))))
	sect.Set("AudioThreshold", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.AudioThreshold[:]))))
	sect.Set("MaxPlayers", strconv.Itoa(noxServer.getServerMaxPlayers()))
	sect.Set("RestrictedClasses", strconv.Itoa(int(settings.AccessFlags&server.ServerRestrictClasses)))
	sect.Set("RestrictedPing", fmt.Sprintf("%d %d", binary.LittleEndian.Uint16(settings.RestrictedPingMin[:]), binary.LittleEndian.Uint16(settings.RestrictedPingMax[:])))
	sect.Set("LimitMaxRes", strconv.Itoa(bool2int(settings.DisplayModeAndFlags.Has(server.ServerLimitMaxRes))))
	sect.Set("CamperAlarm", strconv.Itoa(bool2int(legacy.ServerRuleFlags_409E60()&legacy.ServerRuleCamperAlarm != 0)))
	sect.Set("ItemRespawn", strconv.Itoa(int(legacy.ServerSettingFlagEnabled_409F40(legacy.ServerRuleItemRespawn))))
	sect.Set("MinKickVotes", strconv.Itoa(int(memmap.Uint32(0x587000, legacy.KickVoteMinimumOffset_5BF25C))))
	sect.Set("ResetQuestMinVotes", strconv.Itoa(int(legacy.QuestResetVoteMinimum_5BF264())))
	sect.Set("KickQuestPlayerMinVotes", strconv.Itoa(int(legacy.QuestKickVoteMinimum_5BF268())))

	lanFilterMode, lanFilterValues := legacy.ServerBrowserFilter_48A020(0)
	sect.Set("LANFilters", fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",
		lanFilterMode, lanFilterValues[0], lanFilterValues[1], lanFilterValues[2], lanFilterValues[3], lanFilterValues[4], lanFilterValues[5], lanFilterValues[6], lanFilterValues[7], lanFilterValues[8], lanFilterValues[9], lanFilterValues[10],
	))
	internetFilterMode, internetFilterValues := legacy.ServerBrowserFilter_48A020(1)
	sect.Set("INETFilters", fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",
		internetFilterMode, internetFilterValues[0], internetFilterValues[1], internetFilterValues[2], internetFilterValues[3], internetFilterValues[4], internetFilterValues[5], internetFilterValues[6], internetFilterValues[7], internetFilterValues[8], internetFilterValues[9], internetFilterValues[10],
	))
	for _, ci := range configMapCycleKeys {
		sect.Set(ci.Name, strconv.Itoa(legacy.MapCycleIndex_4D0DE0(ci.Flags)))
	}
}

func formatLegacyConfigScoreLimits_4337B0() string {
	var limits []string
	for _, mode := range configLimitModeOrder_59AD48 {
		limits = append(limits, strconv.Itoa(legacy.GameModeScoreLimit_40A020(uint16(mode))))
	}
	return strings.Join(limits, ",")
}

func formatLegacyConfigTimeLimits_433820() string {
	var limits []string
	for _, mode := range configLimitModeOrder_59AD48 {
		limits = append(limits, strconv.Itoa(legacy.GameModeTimeLimitMinutes_40A180(noxflags.GameFlag(mode))))
	}
	return strings.Join(limits, ",")
}

func encodeLegacyConfigServerName_433890() string {
	return strings.ReplaceAll(noxServer.getServerName(), " ", "_")
}
