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
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	legacyConfigMaxPacketLossOffset_59AD80 = 0x59AD80 - 0x587000 // 004325F5 stores MaxPacketLossPct.
	legacyConfigVersionOffset_59AD84       = 0x59AD84 - 0x587000 // 0043192A passes the legacy Version slot to the parser.
)

var (
	legacyUnlockSurface          = false
	legacyGamma2Set              = false
	legacyGamma2                 = 1.0
	legacyGamma                  = 1     // GAME.EXE 0059ABD4 stores the legacy level. The OpenNox slider uses video.gamma.
	videoHardwareProfiled_699174 = false // GAME.EXE 0044481E sets this PE32 flag after profiling.
	legacyConfigWindowMode       int     // OpenNox window mode recorded when saving Options.
	legacyConfigStretch          int     // OpenNox disk value used when video.stretch is unavailable in YAML.
)

var legacyConfigFormat = cfg.Format{
	PreserveValueWhitespace: []string{"LastServer", "ServerName", "SysopPassword", "ServerPassword"},
}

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
	file, err := legacyConfigFormat.Parse(r)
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
		version, err := readRequiredLegacyConfigInt(kv)
		if err != nil {
			return err
		}
		*memmap.PtrUint32(0x587000, legacyConfigVersionOffset_59AD84) = uint32(version)
	case "VideoMode":
		// runArgs applies the gameplay resolution configured in opennox.yml.
		if len(strings.Fields(kv.Value)) < 2 {
			return fmt.Errorf("cannot parse %s: %q", kv.Key, kv.Value)
		}
	case "VideoSize":
		viewSize, err := readRequiredLegacyConfigInt(kv)
		if err != nil {
			return err
		}
		setViewportCutPercent_4766A0(int(viewSize))
	case "Gamma":
		level, err := readRequiredLegacyConfigInt(kv)
		if err != nil {
			return err
		}
		legacyGamma = int(level)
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
	case "TrackData":
		// GAME.EXE 00433190 initializes the progress byte to zero even when
		// the line has no value. A present token contributes its low byte.
		token, _ := nextLegacyConfigToken(kv.Value)
		progress, _, _ := legacycrt.ScanDecimalInt32(token)
		setCampaignProgressFlags_578DE0(byte(progress))
	case "Fullscreen":
		mode, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		if noxClient.Client != nil && noxClient.Win != nil {
			noxClient.Win.RestoreInitialWindowMode(mode)
		}
		syncLegacyConfigWindowMode()
	case "Stretched":
		stretch, err := strconv.Atoi(kv.Value)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		legacyConfigStretch = stretch
		noxClient.setStretchIfNotSet(stretch != 0)
	case "InputSensitivity":
		v, err := strconv.ParseFloat(kv.Value, 32)
		if err != nil {
			return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
		}
		noxClient.SetSensitivity(float32(v))
	default:
		if set := legacyRenderingSettingSetters[kv.Key]; set != nil {
			if kv.Value != "" {
				value, _, _ := legacycrt.ScanDecimalInt32(kv.Value)
				set(value != 0)
			}
			return nil
		}
		return applyLegacyServerSetting_431890(kv)
	}
	return nil
}

// The stock Version, VideoSize and Gamma readers call PE32 atoi at 004023C2.
func readRequiredLegacyConfigInt(kv cfg.KeyValue) (int32, error) {
	if kv.Value == "" {
		return 0, fmt.Errorf("cannot parse %s: missing value", kv.Key)
	}
	value, _, _ := legacycrt.ScanDecimalInt32(kv.Value)
	return value, nil
}

func nextLegacyConfigToken(text string) (token, rest string) {
	const delimiters = " \r\t\n"
	text, _, _ = strings.Cut(text, "\x00")
	text = strings.TrimLeft(text, delimiters)
	if end := strings.IndexAny(text, delimiters); end >= 0 {
		return text[:end], text[end:]
	}
	return text, ""
}

// The original rendering handlers normalize a present value to a boolean
// and keep the existing option when the line has no value.
var legacyRenderingSettingSetters = map[string]func(bool){
	"UnlockSurface": func(enabled bool) { legacyUnlockSurface = enabled },
	"SoftShadowEdge": func(enabled bool) {
		if enabled {
			noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
		} else {
			noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
		}
	},
	"DrawFrontWalls":        func(enabled bool) { drawFrontWalls_59ABAC = enabled },
	"TranslucentFrontWalls": func(enabled bool) { legacy.Set_nox_client_translucentFrontWalls_805844(bool2int(enabled)) },
	"HighResFrontWalls":     func(enabled bool) { legacy.Set_nox_client_highResFrontWalls_80820(bool2int(enabled)) },
	"HighResFloors":         func(enabled bool) { legacy.Set_nox_client_highResFloors_154952(bool2int(enabled)) },
	"LockHighResFloors":     func(enabled bool) { lockHighResFloors_6F7A54 = enabled },
	"TexturedFloors":        setFloorTexturePreference_4CB722,
	"TranslucentConsole":    func(enabled bool) { guiCon.translucent = enabled },
	"RenderGlow":            func(enabled bool) { noxClient.r.Part.RenderGlow = enabled },
	"RenderGUI":             func(enabled bool) { renderGUIEnabled_59ABBC = enabled },
	"FadeObjects":           func(enabled bool) { legacy.SetFadeObjects_59ABC4(bool2int(enabled)) },
	"RenderBubbles":         func(enabled bool) { legacy.Set_nox_client_renderBubbles_80844(bool2int(enabled)) },
	"Profiled":              func(enabled bool) { videoHardwareProfiled_699174 = enabled },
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
	writeLegacyConfigSettings_4332E0(&cfile.Sections[0])
	writeLegacyConfigBindings_42CDF0(&cfile.Sections[1])
	f, err := ifs.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return legacyConfigFormat.Write(f, cfile)
}

func writeLegacyConfigSettings_4332E0(sect *cfg.Section) {
	settings := getServerSettings()
	if _, ok := sect.Get("Version"); !ok {
		sect.Set("Version", "65540")
	}
	writeLegacyDisplayConfig(sect)
	writeLegacyAudioConfig(sect)
	sect.Set("LastServer", alloc.GoStringS(legacyConfigLastServer_699240()[:]))
	sect.Set("ServerName", encodeLegacyConfigServerName_433890())
	writeLegacyRenderingConfig(sect)
	sect.Set("TrackData", strconv.Itoa(int(getCampaignProgressFlags_578DF0())))
	writeLegacyServerConfig(sect, settings)
}

func syncLegacyConfigWindowMode() {
	legacyConfigWindowMode = noxClient.GetWindowMode()
}

func writeLegacyDisplayConfig(sect *cfg.Section) {
	mode := noxClient.configuredGameResolution()
	sect.Set("VideoMode", fmt.Sprintf("%d %d 16", mode.X, mode.Y))
	sect.Set("Stretched", strconv.Itoa(legacyConfigStretch))
	sect.Set("Fullscreen", strconv.Itoa(legacyConfigWindowMode))
	sect.Set("VideoSize", strconv.Itoa(viewportCutPercent_4766D0()))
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
