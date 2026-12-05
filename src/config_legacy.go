package opennox

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/ifs"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	legacyConfigMaxPacketLossOffset_59AD80 = 0x59AD80 - 0x587000 // 004325F5 stores MaxPacketLossPct.
	legacyConfigVersionOffset_59AD84       = 0x59AD84 - 0x587000 // 0043192A passes the legacy Version slot to the parser.
	legacyConfigLastServerOffset_699240    = 0x699240 - 0x5D4594 // 00431FF2 writes the last server address.
	legacyConfigLastServerSize             = 22
)

var (
	legacyUnlockSurface          = false
	legacyGamma2Set              = false
	legacyGamma2                 = 1.0
	legacyGamma                  = 50
	videoHardwareProfiled_699174 = 0 // GAME.EXE 0044481E sets this PE32 zero-initialized flag.
)

func writeLegacyConfigOrLog(path string) {
	if err := writeLegacyConfig_433290(path); err != nil {
		configLog.Printf("%s", err)
	}
}

func readLegacyConfigFile(path string, bindingsOnly bool) error {
	c := noxClient
	configLog.Printf("reading legacy: %q", path)
	c.ctrl.Reset()
	f, err := ifs.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := parseLegacyConfig(f, bindingsOnly); err != nil {
		return err
	}
	return nil
}

func readLegacyConfig_4317B0(path string, bindingsOnly bool) error {
	c := noxClient
	if env.IsE2E() {
		c.ctrl.Reset()
		return parseLegacyConfig(strings.NewReader(e2eInputConf), bindingsOnly)
	}
	err := readLegacyConfigFile(path, bindingsOnly)
	if err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	// not found: read default and write config back
	orig := err
	err = readLegacyConfigFile("default.cfg", bindingsOnly)
	if os.IsNotExist(err) {
		return orig
	} else if err != nil {
		return err
	}
	writeLegacyConfig_433290("nox.cfg")
	return nil
}

func parseLegacyConfig(r io.Reader, bindingsOnly bool) error {
	file, err := cfg.Parse(r)
	if err != nil {
		return fmt.Errorf("config parsing failed: %w", err)
	}
	if !bindingsOnly {
		var sect cfg.Section
		if len(file.Sections) > 0 {
			sect = file.Sections[0]
		}
		if err := parseLegacyConfigSettings_431890(sect); err != nil {
			return err
		}
	}
	var sect cfg.Section
	if len(file.Sections) > 1 {
		sect = file.Sections[1]
	}
	if err := parseLegacyConfigHotkeys_4331E0(sect); err != nil {
		return err
	}
	return nil
}

func parseLegacyConfigSettings_431890(sect cfg.Section) error {
	configSetVolume(VolumeMax, VolumeFX)
	configSetVolume(VolumeMax, VolumeDialog)
	configSetVolume(VolumeMax, VolumeMusic)
	for _, kv := range sect {
		switch kv.Key {
		case "Version":
			version, err := strconv.ParseUint(kv.Value, 10, 32)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			*memmap.PtrUint32(0x587000, legacyConfigVersionOffset_59AD84) = uint32(version)
		case "VideoMode":
			resolutionFields := strings.SplitN(kv.Value, " ", 3)
			if len(resolutionFields) < 2 {
				return fmt.Errorf("cannot parse %s: %q", kv.Key, kv.Value)
			}
			width, err := strconv.Atoi(resolutionFields[0])
			if err != nil {
				return fmt.Errorf("cannot parse %s width: %w", kv.Key, err)
			}
			height, err := strconv.Atoi(resolutionFields[1])
			if err != nil {
				return fmt.Errorf("cannot parse %s height: %w", kv.Key, err)
			}
			// TODO: should set resolution in the new config if it's not set
			_, _ = width, height
		case "VideoSize":
			viewSize, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			nox_video_setCutSize(viewSize)
		case "Gamma":
			gammaSlider, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacyGamma = gammaSlider
		case "Gamma2":
			gammaGain, err := strconv.ParseFloat(kv.Value, 64)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacyGamma2Set = true
			legacyGamma2 = gammaGain
		case "FXVolume":
			if err := configParseVolume(kv.Value, VolumeFX); err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
		case "DialogVolume":
			if err := configParseVolume(kv.Value, VolumeDialog); err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
		case "MusicVolume":
			if err := configParseVolume(kv.Value, VolumeMusic); err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
		case "LastServer":
			alloc.StrCopy(memmap.PtrT[[legacyConfigLastServerSize]byte](0x5D4594, legacyConfigLastServerOffset_699240)[:], kv.Value)
		case "ServerName":
			name := kv.Value
			if memmap.Uint32(0x587000, legacyConfigVersionOffset_59AD84) == 0x10000 && name == "NoxWorld" {
				name = "User_Game"
			}
			name = strings.ReplaceAll(name, "_", " ")
			legacy.SetServerName_40A440(name)
		case "UnlockSurface":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacyUnlockSurface = v != 0
		case "SoftShadowEdge":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			if v != 0 {
				noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
			} else {
				noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
			}
		case "DrawFrontWalls":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			drawFrontWalls_59ABAC = v != 0
		case "TranslucentFrontWalls":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacy.Set_nox_client_translucentFrontWalls_805844(bool2int(v != 0))
		case "HighResFrontWalls":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacy.Set_nox_client_highResFrontWalls_80820(bool2int(v != 0))
		case "HighResFloors":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacy.Set_nox_client_highResFloors_154952(bool2int(v != 0))
		case "LockHighResFloors":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			lockHighResFloors_6F7A54 = v != 0
		case "TexturedFloors":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			texturedFloors_5ACD4C = v != 0
			selectFloorDrawFunctions_481420()
			if v != 0 {
				legacy.SetFloorTexturesRequired_6F7A58(0)
			}
			texturedFloorPreference_5ACD50 = texturedFloors_5ACD4C
		case "TranslucentConsole":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			guiCon.translucent = v != 0
		case "RenderGlow":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			noxClient.r.Part.RenderGlow = v != 0
		case "RenderGUI":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			renderGUIEnabled_59ABBC = v != 0
		case "FadeObjects":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacy.Set_nox_client_fadeObjects_80836(bool2int(v != 0))
		case "TrackData":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			setCampaignProgressFlags_578DE0(byte(v))
		case "RenderBubbles":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			legacy.Set_nox_client_renderBubbles_80844(bool2int(v != 0))
		case "SysopPassword":
			legacy.SetSysopPassword_40A610(kv.Value)
		case "ServerPassword":
			settings := getServerSettings()
			alloc.StrCopyZero16(settings.JoinPassword[:], kv.Value)
		case "Profiled":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			videoHardwareProfiled_699174 = v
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
			modeCount := len(configLimitModeOrder_59AD48)
			limitFields := strings.SplitN(kv.Value, ",", modeCount)
			if len(limitFields) != modeCount {
				return fmt.Errorf("invalid lessons value: %q", kv.Value)
			}
			for modeIndex, field := range limitFields {
				scoreLimit, err := strconv.Atoi(field)
				if err != nil {
					return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
				}
				legacy.SetGameModeScoreLimit_409FB0(uint16(configLimitModeOrder_59AD48[modeIndex]), uint16(scoreLimit))
			}
		case "TimeLimit":
			modeCount := len(configLimitModeOrder_59AD48)
			limitFields := strings.SplitN(kv.Value, ",", modeCount)
			if len(limitFields) != modeCount {
				return fmt.Errorf("invalid time limit value: %q", kv.Value)
			}
			for modeIndex, field := range limitFields {
				timeLimit, err := strconv.Atoi(field)
				if err != nil {
					return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
				}
				noxServer.SetGameModeTimeLimitMinutes_40A040(int(configLimitModeOrder_59AD48[modeIndex]), timeLimit)
			}
		case "PlayerSkeletons":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			settings := getServerSettings()
			*(*uint32)(unsafe.Pointer(&settings.PlayerSkeletons)) = uint32(bool2int(v > 0))
		case "BroadcastGestures":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			settings := getServerSettings()
			*(*uint32)(unsafe.Pointer(&settings.BroadcastGestures)) = uint32(bool2int(v > 0))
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
			*(*uint32)(unsafe.Pointer(&settings.LatencyCompensationMode)) = uint32(compensationMode)
			*(*uint32)(unsafe.Pointer(&settings.LatencyCompensationDelay)) = uint32(compensationDelay)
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
			*(*uint32)(unsafe.Pointer(&settings.AudioThreshold)) = uint32(v)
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
			*(*uint16)(unsafe.Pointer(&settings.RestrictedPingMin)) = uint16(minPing)
			*(*uint16)(unsafe.Pointer(&settings.RestrictedPingMax)) = uint16(maxPing)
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
		case "Fullscreen":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			g_fullscreen_cfg = v
			if noxClient.GetWindowMode() <= -4 {
				noxClient.UpdateFullScreen(g_fullscreen_cfg)
			}
			changeWindowedOrFullscreen()
		case "Stretched":
			v, err := strconv.Atoi(kv.Value)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			g_scaled_cfg = v
			noxClient.setStretchIfNotSet(v != 0)
		case "InputSensitivity":
			v, err := strconv.ParseFloat(kv.Value, 32)
			if err != nil {
				return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
			}
			noxClient.SetSensitivity(float32(v))
		default:
			for _, ci := range configMapCycleKeys {
				if ci.Name == kv.Key {
					v, err := strconv.Atoi(kv.Value)
					if err != nil {
						return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
					}
					legacy.SetMapCycleIndex_4D0DC0(ci.Flags, v)
					break
				}
			}
		}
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

type VolumeControl int

const (
	VolumeMax = 0x4000
)

const (
	VolumeFX     = VolumeControl(0)
	VolumeDialog = VolumeControl(1)
	VolumeMusic  = VolumeControl(2)
)

func configParseVolume(val string, ind VolumeControl) error {
	v, err := strconv.ParseUint(val, 10, 32)
	if err != nil {
		return err
	}
	if v < 0 {
		v = 0
	} else if v > VolumeMax {
		v = VolumeMax
	}
	configSetVolume(int(v), ind)
	return nil
}

func configSetVolume(val int, ind VolumeControl) {
	switch ind {
	case VolumeFX:
		*memmap.PtrInt32(0x587000, 155048) = int32(val)
	case VolumeDialog:
		*memmap.PtrInt32(0x587000, 155052) = int32(val)
	case VolumeMusic:
		*memmap.PtrInt32(0x587000, 155056) = int32(val)
	}
}

func configGetVolume(ind VolumeControl) int {
	switch ind {
	case VolumeFX:
		return int(memmap.Int32(0x587000, 155048))
	case VolumeDialog:
		return int(memmap.Int32(0x587000, 155052))
	case VolumeMusic:
		return int(memmap.Int32(0x587000, 155056))
	}
	return VolumeMax
}

func configGetVolumeGain(ind VolumeControl) float32 {
	return float32(configGetVolume(ind)) / float32(VolumeMax)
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

func parseLegacyConfigHotkeys_4331E0(sect cfg.Section) error {
	for _, kv := range sect {
		if parseConfigHotkeyBinding(kv.Key, kv.Value) == 0 {
			return fmt.Errorf("cannot parse binding %s: %q", kv.Key, kv.Value)
		}
	}
	return nil
}

func writeLegacyConfig_433290(path string) error {
	if env.IsE2E() {
		return nil
	}
	configLog.Printf("writing legacy: %q", path)
	cfile := &cfg.File{Sections: make([]cfg.Section, 2)}
	writeConfigLegacyMain(&cfile.Sections[0])
	writeConfigHotkeys(&cfile.Sections[1])
	f, err := ifs.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return cfile.WriteTo(f)
}

func writeConfigLegacyMain(sect *cfg.Section) {
	settings := getServerSettings()
	if _, ok := sect.Get("Version"); !ok {
		sect.Set("Version", "65540")
	}
	mode := noxClient.videoGetGameMode()
	sect.Set("VideoMode", fmt.Sprintf("%d %d 16", mode.X, mode.Y))
	sect.Set("Stretched", strconv.Itoa(g_scaled_cfg))
	sect.Set("Fullscreen", strconv.Itoa(g_fullscreen_cfg))
	sect.Set("VideoSize", strconv.Itoa(nox_video_getCutSize()))
	sect.Set("Gamma", strconv.Itoa(legacyGamma))
	if legacyGamma2Set {
		sect.Set("Gamma2", strconv.FormatFloat(legacyGamma2, 'g', -1, 32))
	}
	sect.Set("InputSensitivity", strconv.FormatFloat(float64(noxClient.GetSensitivity()), 'g', -1, 32))

	v := 0
	if legacy.EffectsAudioEnabled_453070() == 1 {
		v = int(*(*uint32)(unsafe.Add(unsafe.Pointer(legacy.EffectsVolumeTimers_5A601C()), 4)) >> 16)
	}
	sect.Set("FXVolume", strconv.Itoa(v))

	v = 0
	if legacy.DialogAudioEnabled_44D990() == 1 {
		v = int(*(*uint32)(unsafe.Add(unsafe.Pointer(legacy.DialogVolumeTimers_5A4FE4()), 4)) >> 16)
	}
	sect.Set("DialogVolume", strconv.Itoa(v))

	v = 0
	if legacy.MusicEnabled_43DC30() == 1 {
		v = int(*(*uint32)(unsafe.Add(unsafe.Pointer(legacy.MusicVolumeTimers_59DBEC()), 4)) >> 16)
	}
	sect.Set("MusicVolume", strconv.Itoa(v))

	sect.Set("LastServer", alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, legacyConfigLastServerOffset_699240))))
	sect.Set("ServerName", encodeLegacyConfigServerName_433890())
	sect.Set("UnlockSurface", strconv.Itoa(bool2int(legacyUnlockSurface)))
	sect.Set("SoftShadowEdge", strconv.Itoa(bool2int(noxflags.HasEngine(noxflags.EngineSoftShadowEdge))))
	sect.Set("DrawFrontWalls", strconv.Itoa(bool2int(drawFrontWalls_59ABAC)))
	sect.Set("TranslucentFrontWalls", strconv.Itoa(int(legacy.Get_nox_client_translucentFrontWalls_805844())))
	sect.Set("HighResFrontWalls", strconv.Itoa(int(legacy.Get_nox_client_highResFrontWalls_80820())))
	sect.Set("HighResFloors", strconv.Itoa(int(legacy.Get_nox_client_highResFloors_154952())))
	sect.Set("LockHighResFloors", strconv.Itoa(bool2int(lockHighResFloors_6F7A54)))
	sect.Set("TexturedFloors", strconv.Itoa(bool2int(texturedFloors_5ACD4C)))
	sect.Set("TranslucentConsole", strconv.Itoa(bool2int(guiCon.translucent)))
	sect.Set("RenderGlow", strconv.Itoa(bool2int(noxClient.r.Part.RenderGlow)))
	sect.Set("RenderGUI", strconv.Itoa(bool2int(renderGUIEnabled_59ABBC)))
	sect.Set("FadeObjects", strconv.Itoa(int(legacy.Get_nox_client_fadeObjects_80836())))
	sect.Set("RenderBubbles", strconv.Itoa(int(legacy.Get_nox_client_renderBubbles_80844())))
	sect.Set("TrackData", strconv.Itoa(int(getCampaignProgressFlags_578DF0())))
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
	sect.Set("PlayerSkeletons", strconv.Itoa(int(*(*uint32)(unsafe.Pointer(&settings.PlayerSkeletons)))))
	sect.Set("BroadcastGestures", strconv.Itoa(int(*(*uint32)(unsafe.Pointer(&settings.BroadcastGestures)))))
	sect.Set("LatencyCompensation", fmt.Sprintf("%d %d", *(*uint32)(unsafe.Pointer(&settings.LatencyCompensationMode)), *(*uint32)(unsafe.Pointer(&settings.LatencyCompensationDelay))))
	sect.Set("Closed", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerClosed))))
	sect.Set("Private", strconv.Itoa(bool2int(settings.AccessFlags.Has(server.ServerPrivate))))
	sect.Set("AudioThreshold", strconv.Itoa(int(*(*uint32)(unsafe.Pointer(&settings.AudioThreshold)))))
	sect.Set("MaxPlayers", strconv.Itoa(noxServer.getServerMaxPlayers()))
	sect.Set("RestrictedClasses", strconv.Itoa(int(settings.AccessFlags&server.ServerRestrictClasses)))
	sect.Set("RestrictedPing", fmt.Sprintf("%d %d", *(*uint16)(unsafe.Pointer(&settings.RestrictedPingMin)), *(*uint16)(unsafe.Pointer(&settings.RestrictedPingMax))))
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
