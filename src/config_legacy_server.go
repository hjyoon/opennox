package opennox

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/common"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	legacyConfigLastServerOffset_699240 = 0x699240 - 0x5D4594 // 00431FF2 writes the last server address.
	legacyConfigLastServerSize          = 22                  // 00431FEF supplies the copy width.
)

func legacyConfigLastServer_699240() *[legacyConfigLastServerSize]byte {
	return memmap.PtrT[[legacyConfigLastServerSize]byte](0x5D4594, legacyConfigLastServerOffset_699240)
}

// applyLegacyServerSetting_431890 handles server, lobby and map-cycle keys
// from the same original settings dispatcher at 00431890.
func applyLegacyServerSetting_431890(kv cfg.KeyValue) error {
	switch kv.Key {
	case "LastServer":
		address, _ := nextLegacyConfigToken(kv.Value)
		stored := legacyConfigLastServer_699240()
		if address == "" {
			stored[0] = 0
		} else {
			copied := copy(stored[:], address)
			clear(stored[copied:])
		}
	case "ServerName":
		name, _ := nextLegacyConfigToken(kv.Value)
		if name == "" {
			legacy.ClearServerName_40A440()
			return nil
		}
		if memmap.Uint32(0x587000, legacyConfigVersionOffset_59AD84) == 0x10000 && legacycrt.ASCIINameKey_407B00(name) == "noxworld" {
			name = "User_Game"
		}
		name = strings.ReplaceAll(name, "_", " ")
		legacy.SetServerName_40A440(name)
	case "SysopPassword", "ServerPassword":
		return applyLegacyConfigPassword(kv)
	case "LANFilters", "INETFilters":
		filterSetIndex := int32(bool2int(kv.Key == "INETFilters"))
		if err := parseLegacyConfigServerFilter_432E50(kv.Value, filterSetIndex); err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
	case "LessonLimit":
		return applyLegacyModeLimits_432D10(kv, func(mode noxflags.GameFlag, limit int32) {
			legacy.SetGameModeScoreLimit_409FB0(uint16(mode), uint16(limit))
		})
	case "TimeLimit":
		return applyLegacyModeLimits_432D10(kv, func(mode noxflags.GameFlag, limit int32) {
			noxServer.SetGameModeTimeLimitMinutes_40A040(int(mode), int(limit))
		})
	case "LatencyCompensation", "RestrictedPing":
		first, rest := nextLegacyConfigToken(kv.Value)
		if first == "" {
			return nil
		}
		second, _ := nextLegacyConfigToken(rest)
		value1, _, _ := legacycrt.ScanDecimalInt32(first)
		value2, _, _ := legacycrt.ScanDecimalInt32(second)
		settings := getServerSettings()
		// Each original handler applies its first value before looking for a
		// second. An omitted second value leaves that field untouched.
		if kv.Key == "LatencyCompensation" {
			binary.LittleEndian.PutUint32(settings.LatencyCompensationMode[:], uint32(value1))
			if second != "" {
				binary.LittleEndian.PutUint32(settings.LatencyCompensationDelay[:], uint32(value2))
			}
		} else {
			binary.LittleEndian.PutUint16(settings.RestrictedPingMin[:], uint16(value1))
			if second != "" {
				binary.LittleEndian.PutUint16(settings.RestrictedPingMax[:], uint16(value2))
			}
		}
	default:
		token, _ := nextLegacyConfigToken(kv.Value)
		if token != "" {
			value, _, _ := legacycrt.ScanDecimalInt32(token)
			applyLegacyServerScalar(kv.Key, value)
		}
	}
	return nil
}

// GAME.EXE 004324D0 and 00432520 accept the remainder of the password line up to a tab or newline.
func applyLegacyConfigPassword(kv cfg.KeyValue) error {
	const delimiters = "\r\t\n"
	password := strings.TrimLeft(kv.Value, delimiters)
	if end := strings.IndexAny(password, delimiters); end >= 0 {
		password = password[:end]
	}
	if password == "" {
		return nil
	}
	if strings.ContainsRune(password, 0) {
		return fmt.Errorf("cannot parse %s: password contains a NUL character", kv.Key)
	}
	if !utf8.ValidString(password) {
		// The original C locale widens each byte in an 8-bit config. A
		// valid UTF-8 value is the format written by OpenNox.
		var decoded strings.Builder
		decoded.Grow(len(password))
		for i := range len(password) {
			decoded.WriteRune(rune(password[i]))
		}
		password = decoded.String()
	}
	if kv.Key == "SysopPassword" {
		if !legacy.SetSysopPassword_40A610(password) {
			return fmt.Errorf("cannot parse %s: password must fit in 9 UTF-16 units", kv.Key)
		}
		return nil
	}
	stored := &getServerSettings().JoinPassword
	length := alloc.StrCopyZero16(stored[:], password)
	clear(stored[length+1:])
	return nil
}

// The scalar handlers read a single signed PE32 integer. Each option then
// applies its own boolean condition, storage width, or range.
func applyLegacyServerScalar(key string, value int32) {
	switch key {
	case "SanctuaryHelp":
		legacy.Set_nox_server_sanctuaryHelp_54276(bool2int(value != 0))
	case "MaxPacketLossPct":
		*memmap.PtrInt32(0x587000, legacyConfigMaxPacketLossOffset_59AD80) = value
		// GAME.EXE 004325D0 multiplies by the binary32 constants 0.01 and 10
		// before truncating toward zero.
		fraction := legacycrt.Mul53TowardZero(float64(value), float64(float32(0.01)))
		noxServer.NetStr.MaxPacketLoss = int(legacycrt.Mul53TowardZero(fraction, 10))
	case "SendMessageOfTheDay":
		legacy.Set_nox_server_sendMotd_108752(bool2int(value != 0))
	case "InternetUpdateRate":
		legacy.SetServerUpdateRate_40A6D0(int(value))
		// Persist the fourth setting offered by OpenNox's connection dialog.
		if serverUpdateRate_40A6C0() <= 0 || serverUpdateRate_40A6C0() > 4 {
			legacy.SetServerUpdateRate_40A6D0(1)
		}
	case "ConnectionType":
		// GAME.EXE's 0059AD60 table accepts 0, 1, 3 and 4. OpenNox
		// also persists the separate Cable choice in its connection dialog.
		if value >= 0 && value <= 4 {
			legacy.SetServerConnectionType_5D53A0(int(value))
		}
	case "MapCycle":
		legacy.SetMapCycleEnabled_4D0D90(bool2int(value != 0))
	case "PlayerSkeletons":
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.PlayerSkeletons[:], uint32(bool2int(value > 0)))
	case "BroadcastGestures":
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.BroadcastGestures[:], uint32(bool2int(value > 0)))
	case "Closed", "Private":
		flag := server.ServerClosed
		if key == "Private" {
			flag = server.ServerPrivate
		}
		settings := getServerSettings()
		if value > 0 {
			settings.AccessFlags |= flag
		} else {
			settings.AccessFlags &^= flag
		}
	case "AudioThreshold":
		settings := getServerSettings()
		binary.LittleEndian.PutUint32(settings.AudioThreshold[:], uint32(max(0, min(100, value))))
	case "MaxPlayers":
		// GAME.EXE 004330F3 compares AL with the maximum, then 00433100
		// compares it with one. Clamp the stored byte and publish its value.
		maxPlayers := max(1, min(common.MaxPlayers, int(byte(value))))
		settings := getServerSettings()
		settings.MaxPlayerCount = byte(maxPlayers)
		legacy.SetServerPlayerLimit_409F80(maxPlayers)
	case "RestrictedClasses":
		settings := getServerSettings()
		settings.AccessFlags |= server.ServerFlags(value) & server.ServerRestrictClasses
	case "LimitMaxRes":
		settings := getServerSettings()
		if value > 0 {
			settings.DisplayModeAndFlags |= server.ServerLimitMaxRes
		} else {
			settings.DisplayModeAndFlags &^= server.ServerLimitMaxRes
		}
	case "ItemRespawn", "CamperAlarm":
		rule := legacy.ServerRuleItemRespawn
		if key == "CamperAlarm" {
			rule = legacy.ServerRuleCamperAlarm
		}
		if value != 0 {
			legacy.EnableServerRuleFlags_409E70(rule)
		} else {
			legacy.DisableServerRuleFlags_409EC0(rule)
		}
	case "MinKickVotes":
		*memmap.PtrInt32(0x587000, legacy.KickVoteMinimumOffset_5BF25C) = value
	case "ResetQuestMinVotes":
		legacy.SetQuestResetVoteMinimum_5BF264(int(value))
	case "KickQuestPlayerMinVotes":
		legacy.SetQuestKickVoteMinimum_5BF268(int(value))
	default:
		applyLegacyMapCycleIndex_432C70(key, value)
	}
}

// GAME.EXE 00432C70 (PE32 0x032C70) applies the mode's parsed index at 00432C9B.
func applyLegacyMapCycleIndex_432C70(key string, index int32) {
	for _, mode := range configMapCycleKeys {
		if mode.Name == key {
			legacy.SetMapCycleIndex_4D0DC0(uint32(mode.Flags), int(index))
			return
		}
	}
}

// GAME.EXE 00432D10 and 00432D80 (PE32 0x032D10 and 0x032D80) apply
// each supplied token in table order, leaving the remaining modes alone.
func applyLegacyModeLimits_432D10(kv cfg.KeyValue, apply func(noxflags.GameFlag, int32)) error {
	// The original uses the first whitespace-delimited token, then reads
	// its comma-delimited fields, skipping empty fields at either stage.
	token, _ := nextLegacyConfigToken(kv.Value)
	fields := strings.FieldsFunc(token, func(r rune) bool { return r == ',' })
	for modeIndex, field := range fields {
		if modeIndex == len(configLimitModeOrder_59AD48) {
			return fmt.Errorf("cannot parse %s: more than %d mode values", kv.Key, len(configLimitModeOrder_59AD48))
		}
		limit, _, _ := legacycrt.ScanDecimalInt32(field)
		apply(configLimitModeOrder_59AD48[modeIndex], limit)
	}
	return nil
}

var configMapCycleKeys = [...]struct {
	Name  string
	Flags noxflags.GameFlag
}{
	{Name: "DeathmatchMapCycleIndex", Flags: noxflags.GameModeArena},
	{Name: "HighlanderMapCycleIndex", Flags: noxflags.GameModeElimination},
	{Name: "CaptureMapCycleIndex", Flags: noxflags.GameModeCTF},
	{Name: "FlagballMapCycleIndex", Flags: noxflags.GameModeFlagBall},
	{Name: "KingOfTheRealmMapCylceIndex", Flags: noxflags.GameModeKOTR},
	{Name: "QuestMapCycleIndex", Flags: noxflags.GameModeQuest},
}

// GAME.EXE 004337B0 and 00433820 format the limits in this PE32 table order.
var configLimitModeOrder_59AD48 = [...]noxflags.GameFlag{
	noxflags.GameModeArena,
	noxflags.GameModeElimination,
	noxflags.GameModeCTF,
	noxflags.GameModeFlagBall,
	noxflags.GameModeKOTR,
}

func parseLegacyConfigServerFilter_432E50(value string, filterSetIndex int32) error {
	token, _ := nextLegacyConfigToken(value)
	if token == "" {
		return nil
	}
	// The original comma tokenizer skips empty fields. The version flag is
	// absent from the stock default.cfg; all preceding fields are required.
	fields := strings.FieldsFunc(token, func(r rune) bool { return r == ',' })
	if len(fields) < 11 {
		return fmt.Errorf("incomplete filter record: %q", token)
	}
	word := func(index int) uint32 {
		value, _, _ := legacycrt.ScanDecimalInt32(fields[index])
		return uint32(value)
	}
	flag := func(index int) uint32 {
		return uint32(bool2int(fields[index][0] == '1'))
	}
	filter := legacy.WOLServerFilter{
		CheckLatency:              word(1),
		ExcludeClosed:             flag(2),
		ExcludePrivate:            flag(3),
		ResolutionFilterSelection: word(4),
		MaxLatency:                word(5),
		MatchRules:                flag(6),
		Reserved:                  [4]uint32{flag(7), flag(8), flag(9), flag(10)},
	}
	if len(fields) > 11 {
		filter.MatchVersion = flag(11)
	}
	legacy.StoreServerBrowserFilter_489FF0(filterSetIndex, int32(word(0)), filter)
	return nil
}

func writeLegacyServerConfig(sect *cfg.Section, settings *server.Settings) {
	sect.Set("SysopPassword", legacy.SysopPassword_40A630())
	sect.Set("ServerPassword", alloc.GoString16S(settings.JoinPassword[:]))
	sect.Set("Profiled", strconv.Itoa(bool2int(videoHardwareProfiled_699174)))
	sect.Set("SanctuaryHelp", strconv.Itoa(int(legacy.Get_nox_server_sanctuaryHelp_54276())))
	sect.Set("MaxPacketLossPct", strconv.Itoa(int(memmap.Int32(0x587000, legacyConfigMaxPacketLossOffset_59AD80))))
	sect.Set("SendMessageOfTheDay", strconv.Itoa(int(legacy.Get_nox_server_sendMotd_108752())))
	sect.Set("MapCycle", strconv.Itoa(legacy.MapCycleEnabled_4D0D70()))
	sect.Set("ConnectionType", strconv.Itoa(int(legacy.ServerConnectionType_5D53A0())))
	sect.Set("InternetUpdateRate", strconv.Itoa(serverUpdateRate_40A6C0()))
	sect.Set("LessonLimit", formatLegacyConfigScoreLimits_4337B0())
	sect.Set("TimeLimit", formatLegacyConfigTimeLimits_433820())
	sect.Set("PlayerSkeletons", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.PlayerSkeletons[:]))))
	sect.Set("BroadcastGestures", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.BroadcastGestures[:]))))
	sect.Set("LatencyCompensation", fmt.Sprintf("%d %d",
		int32(binary.LittleEndian.Uint32(settings.LatencyCompensationMode[:])),
		int32(binary.LittleEndian.Uint32(settings.LatencyCompensationDelay[:])),
	))
	sect.Set("Closed", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerClosed))))
	sect.Set("Private", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerPrivate))))
	sect.Set("AudioThreshold", strconv.Itoa(int(binary.LittleEndian.Uint32(settings.AudioThreshold[:]))))
	sect.Set("MaxPlayers", strconv.Itoa(noxServer.getServerMaxPlayers()))
	sect.Set("RestrictedClasses", strconv.Itoa(int(settings.AccessFlags&server.ServerRestrictClasses)))
	sect.Set("RestrictedPing", fmt.Sprintf("%d %d", binary.LittleEndian.Uint16(settings.RestrictedPingMin[:]), binary.LittleEndian.Uint16(settings.RestrictedPingMax[:])))
	sect.Set("LimitMaxRes", strconv.Itoa(bool2int(settings.DisplayModeAndFlags.Has(server.ServerLimitMaxRes))))
	sect.Set("CamperAlarm", strconv.Itoa(bool2int(legacy.ServerRuleFlags_409E60()&legacy.ServerRuleCamperAlarm != 0)))
	sect.Set("ItemRespawn", strconv.Itoa(int(legacy.ServerSettingFlagEnabled_409F40(legacy.ServerRuleItemRespawn))))
	sect.Set("MinKickVotes", strconv.Itoa(int(memmap.Int32(0x587000, legacy.KickVoteMinimumOffset_5BF25C))))
	sect.Set("ResetQuestMinVotes", strconv.Itoa(int(int32(legacy.QuestResetVoteMinimum_5BF264()))))
	sect.Set("KickQuestPlayerMinVotes", strconv.Itoa(int(int32(legacy.QuestKickVoteMinimum_5BF268()))))

	for filterSetIndex, key := range [...]string{"LANFilters", "INETFilters"} {
		mode, filter := legacy.ServerBrowserFilter_48A020(int32(filterSetIndex))
		sect.Set(key, fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d",
			mode, int32(filter.CheckLatency), int32(filter.ExcludeClosed), int32(filter.ExcludePrivate),
			int32(filter.ResolutionFilterSelection), int32(filter.MaxLatency), int32(filter.MatchRules),
			int32(filter.Reserved[0]), int32(filter.Reserved[1]), int32(filter.Reserved[2]), int32(filter.Reserved[3]),
			int32(filter.MatchVersion),
		))
	}
	for _, ci := range configMapCycleKeys {
		sect.Set(ci.Name, strconv.Itoa(legacy.MapCycleIndex_4D0DE0(uint32(ci.Flags))))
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
		limits = append(limits, strconv.Itoa(legacy.GameModeTimeLimitMinutes_40A180(mode)))
	}
	return strings.Join(limits, ",")
}

func encodeLegacyConfigServerName_433890() string {
	return strings.ReplaceAll(noxServer.getServerName(), " ", "_")
}
