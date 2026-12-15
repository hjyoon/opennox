package opennox

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/ifs"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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
	setConfiguredVolume_486670(VolumeMax, VolumeFX)
	setConfiguredVolume_486670(VolumeMax, VolumeDialog)
	setConfiguredVolume_486670(VolumeMax, VolumeMusic)
	for _, kv := range sect {
		if err := applyLegacyClientSetting_431890(kv); err != nil {
			return err
		}
	}
	return nil
}

// applyLegacyClientSetting_431890 handles local preferences in the order
// read by the GAME.EXE settings dispatcher at 00431890 (PE32 offset 0x031890).
// Server settings use the same iteration, including repeated keys.
func applyLegacyClientSetting_431890(kv cfg.KeyValue) error {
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
		// runArgs applies the gameplay resolution configured in opennox.yml.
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
		return applyLegacyAudioVolume_432CB0(kv, VolumeFX)
	case "DialogVolume":
		return applyLegacyAudioVolume_432CB0(kv, VolumeDialog)
	case "MusicVolume":
		return applyLegacyAudioVolume_432CB0(kv, VolumeMusic)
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
		legacy.SetFadeObjects_59ABC4(bool2int(v != 0))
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
	case "Profiled":
		v, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		videoHardwareProfiled_699174 = v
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
		return applyLegacyServerSetting_431890(kv)
	}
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
	writeLegacyDisplayConfig(sect)
	writeLegacyAudioConfig(sect)
	sect.Set("LastServer", alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, legacyConfigLastServerOffset_699240))))
	sect.Set("ServerName", encodeLegacyConfigServerName_433890())
	writeLegacyRenderingConfig(sect)
	sect.Set("TrackData", strconv.Itoa(int(getCampaignProgressFlags_578DF0())))
	writeLegacyServerConfig(sect, settings)
}

func writeLegacyDisplayConfig(sect *cfg.Section) {
	mode := noxClient.configuredGameResolution()
	sect.Set("VideoMode", fmt.Sprintf("%d %d 16", mode.X, mode.Y))
	sect.Set("Stretched", strconv.Itoa(g_scaled_cfg))
	sect.Set("Fullscreen", strconv.Itoa(g_fullscreen_cfg))
	sect.Set("VideoSize", strconv.Itoa(nox_video_getCutSize()))
	sect.Set("Gamma", strconv.Itoa(legacyGamma))
	if legacyGamma2Set {
		sect.Set("Gamma2", strconv.FormatFloat(legacyGamma2, 'g', -1, 32))
	}
	sect.Set("InputSensitivity", strconv.FormatFloat(float64(noxClient.GetSensitivity()), 'g', -1, 32))
}

func writeLegacyRenderingConfig(sect *cfg.Section) {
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
	sect.Set("FadeObjects", strconv.Itoa(int(legacy.FadeObjects_59ABC4())))
	sect.Set("RenderBubbles", strconv.Itoa(int(legacy.Get_nox_client_renderBubbles_80844())))
}
