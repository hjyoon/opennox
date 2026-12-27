//go:build !server

package opennox

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
)

const optionsConfigChild = "NOX_TEST_OPTIONS_CONFIG_PHASE"

// Configuration/API tests, not queued GUI input. Every save, reload and reset
// phase is a fresh process with real client/server owners and a headless seat.
// E2E's deterministic bindings/write suppression cannot mask disk failures.
// Mandatory fixtures use generated configs in t.TempDir. The separate opt-in
// stock Reset test reads default.cfg and stages a private copy; it never writes
// stock or personal files. Reset's configuration layer and the C close/apply
// entry are checked separately from existing queued-input tests of GUI buttons.
func TestOptionsConfigDiskRoundTrip(t *testing.T) {
	for variant := 0; variant < 8; variant++ { // Every combination of audio mute flags.
		t.Run(strconv.Itoa(variant), func(t *testing.T) {
			dir := t.TempDir()
			for _, phase := range []string{"save", "load", "reset"} {
				runOptionsConfigChild(t, dir, phase, variant)
			}
		})
	}
}

func TestOptionsConfigFallbackAndGuards(t *testing.T) {
	for _, phase := range []string{"fallback", "missing", "malformed", "ordered-settings", "readonly", "e2e"} {
		t.Run(phase, func(t *testing.T) {
			runOptionsConfigChild(t, t.TempDir(), phase, 0)
		})
	}
}

func TestOptionsConfigLegacyModeLimits(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-mode-limits", 0)
}

func TestOptionsConfigLegacyRendering(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-rendering", 0)
}

func TestOptionsConfigLegacyLobby(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-lobby", 0)
}

func TestOptionsConfigLegacyServerScalars(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-server-scalars", 0)
}

func TestOptionsConfigLegacyServerNames(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-server-names", 0)
}

func TestOptionsConfigLegacyPasswords(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-passwords", 0)
}

func TestOptionsConfigLegacyHotkeys(t *testing.T) {
	runOptionsConfigChild(t, t.TempDir(), "legacy-hotkeys", 0)
}

func TestOptionsConfigStockDefaultReset(t *testing.T) {
	if os.Getenv("NOX_TEST_OPTIONS_STOCK_DEFAULT") == "" {
		t.Skip("opt-in read-only stock default.cfg; no original assets are bundled")
	}
	runOptionsConfigChild(t, t.TempDir(), "stock-reset", 0)
}

func runOptionsConfigChild(t *testing.T, dir, phase string, variant int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestOptionsConfigChild$", "-test.count=1", "-test.v")
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "NOX_TEST_OPTIONS_CONFIG_") || strings.HasPrefix(key, "NOX_E2E") || key == "NOX_DATA" {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, optionsConfigChild+"="+phase, "NOX_TEST_OPTIONS_CONFIG_VARIANT="+strconv.Itoa(variant))
	if phase == "e2e" || phase == "video-apply-e2e" || phase == "ingame-e2e" {
		cmd.Env = append(cmd.Env, "NOX_E2E=isolated-config-write-guard")
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s subprocess failed: %v\n%s", phase, err, out)
	}
	if phase == "stock-reset" {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.Contains(line, "read-only stock input Reset restored") {
				t.Log(strings.TrimSpace(line)) // Counts only, never stock config text.
			}
		}
	}
}

func TestOptionsConfigChild(t *testing.T) {
	phase := os.Getenv(optionsConfigChild)
	if phase == "" {
		t.Skip("only run as an isolated options configuration subprocess")
	}
	variant, err := strconv.Atoi(os.Getenv("NOX_TEST_OPTIONS_CONFIG_VARIANT"))
	if err != nil {
		t.Fatal(err)
	}
	if env.IsE2E() != (phase == "e2e" || phase == "video-apply-e2e" || phase == "ingame-e2e") {
		t.Fatal("configuration phase used the wrong E2E mode")
	}
	legacy.InitBlobData()
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	noxServer = &Server{Server: s}
	c, err := NewClient(nil, nil, noxServer)
	if err != nil {
		t.Fatal(err)
	}
	noxClient = c
	t.Cleanup(c.Client.Close)
	t.Cleanup(c.GUI.DestroyAll)
	sc := headless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = sc.Close() })
	c.Seat = sc
	c.Win, err = render.New(sc)
	if err != nil {
		t.Fatal(err)
	}
	c.Inp = input.New(c.Log, sc, false, 0)
	keyBinding = keybind.New(s.Strings())
	c.setConfiguredGameResolution(image.Pt(640, 480))
	if phase == "ordered-settings" {
		testLegacyConfigSettingOrder(t)
		return
	}
	if phase == "legacy-mode-limits" {
		testLegacyConfigModeLimits(t)
		return
	}
	if phase == "legacy-rendering" {
		testLegacyConfigRendering(t, c)
		return
	}
	if phase == "legacy-lobby" {
		testLegacyConfigLobby(t)
		return
	}
	if phase == "legacy-server-scalars" {
		testLegacyConfigServerScalars(t)
		return
	}
	if phase == "legacy-server-names" {
		testLegacyConfigServerNames(t)
		return
	}
	if phase == "legacy-passwords" {
		testLegacyConfigPasswords(t)
		return
	}
	if phase == "legacy-hotkeys" {
		testLegacyConfigHotkeys(t, c)
		return
	}
	if strings.HasPrefix(phase, "language-") {
		testOptionsLanguageConfig(t, c, phase)
		return
	}
	if strings.HasPrefix(phase, "english-font-") {
		testOptionsEnglishFontConfig(t, c, phase)
		return
	}
	if strings.HasPrefix(phase, "video-apply") {
		testOptionsVideoApply(t, c, sc, phase)
		return
	}
	if strings.HasPrefix(phase, "ingame-") {
		testOptionsInGameClose(t, c, sc, phase, variant)
		return
	}
	var animation *gui.Anim
	if phase == "save" || phase == "e2e" {
		root := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
		root.SetID(300)
		animation = gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 40), image.Pt(0, -40))
		animation.StateID = 300
		animation.SlideOutStartCallback = legacy.OptionsStartOut4AA6B0()
		animation.SetState(gui.AnimInDone)
		gui.SetAnimGlobalState(gui.AnimInDone)
		legacy.OptionsStoreRoot4AA6B0(root)
		legacy.OptionsStoreAnimation4AA6B0(animation)
		t.Cleanup(animation.Free)
		t.Cleanup(func() {
			legacy.OptionsStoreRoot4AA6B0(nil)
			legacy.OptionsStoreAnimation4AA6B0(nil)
		})
		guiOptionsRes = image.Pt(800, 600)
	}

	seedWindowMode := variant % 3
	windowMode := []int{-3, -1, -2}[seedWindowMode]
	seed := fmt.Sprintf("Version = 65540\nGamma = 37\nVideoSize = 83\nInputSensitivity = 1.75\nFullscreen = %d\nStretched = %d\nFXVolume = 4096\nDialogVolume = 8192\nMusicVolume = 16384\n", seedWindowMode, variant&1)
	seed += "ConnectionType = 2\nInternetUpdateRate = 4\n"
	for _, key := range []string{"SoftShadowEdge", "TranslucentConsole", "RenderGlow", "FadeObjects", "DrawFrontWalls", "TranslucentFrontWalls", "HighResFrontWalls", "HighResFloors", "LockHighResFloors", "TexturedFloors", "RenderGUI", "RenderBubbles"} {
		seed += fmt.Sprintf("%s = %d\n", key, variant&1)
	}
	seed += "---\nMousePickup = Right\nF9 = Jump\nF12 = ToggleInventory\nF10 + F11 = ToggleMap + MapZoomIn\n"
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string, skip bool) {
		t.Helper()
		if err := readLegacyConfig_4317B0(path, skip); err != nil {
			t.Fatal(err)
		}
	}
	bindings := func() cfg.Section {
		var sect cfg.Section
		writeLegacyConfigBindings_42CDF0(&sect)
		return sect
	}
	checkKey := func(sect cfg.Section, key, want string) {
		t.Helper()
		if got, ok := sect.Get(key); !ok || got != want {
			t.Fatalf("%s = %q (present=%t), want %q", key, got, ok, want)
		}
	}
	if phase == "stock-reset" {
		path := os.Getenv("NOX_TEST_OPTIONS_STOCK_DEFAULT")
		if !filepath.IsAbs(path) {
			t.Fatal("stock default.cfg path must be absolute")
		}
		data, err := os.ReadFile(path) // Read-only; writes use the subprocess cwd.
		if err != nil {
			t.Fatal(err)
		}
		file, err := cfg.Parse(bytes.NewReader(data))
		if err != nil || len(file.Sections) != 2 {
			t.Fatalf("cannot parse the two stock default.cfg sections: %v", err)
		}
		write("default.cfg", string(data))
		read("default.cfg", false)
		if parseConfigHotkeyBinding("F9", "Jump") != 1 {
			t.Fatal("cannot seed a pending binding")
		}
		legacyGamma = 91
		setConfiguredVolume_486670(17, VolumeFX)
		read("default.cfg", true)
		got := bindings()
		var want cfg.Section
		for _, kv := range file.Sections[1] {
			if kv.Key == "" {
				continue // Config comments are not bindings.
			}
			if kv.Key == "MousePickup" {
				want.Set(kv.Key, kv.Value)
				continue
			}
			var keys, events []string
			for _, name := range strings.Split(kv.Key, "+") {
				key := keybind.KeyByName(strings.TrimSpace(name))
				if key == 0 {
					t.Fatalf("unknown stock key %q", name)
				}
				keys = append(keys, key.String())
			}
			for _, name := range strings.Split(kv.Value, "+") {
				event := keyBinding.EventByName(strings.TrimSpace(name))
				if event == nil || event.Event == 0 {
					t.Fatalf("unknown stock event %q", name)
				}
				events = append(events, event.Name)
			}
			want.Set(strings.Join(keys, " + "), strings.Join(events, " + "))
		}
		if len(got) != len(want) {
			t.Fatalf("stock reset produced %d bindings, want %d", len(got), len(want))
		}
		for _, kv := range want {
			checkKey(got, kv.Key, kv.Value)
		}
		if legacyGamma != 91 || configuredVolume_4866A0(VolumeFX) != 17 {
			t.Fatal("stock input Reset parsed the general section")
		}
		if _, err := os.Stat("nox.cfg"); !os.IsNotExist(err) {
			t.Fatal("stock Reset wrote nox.cfg")
		}
		if source, err := os.ReadFile(path); err != nil || !bytes.Equal(source, data) {
			t.Fatal("stock default.cfg changed")
		}
		t.Logf("read-only stock input Reset restored %d bindings", len(got))
		return
	}
	if phase == "missing" || phase == "malformed" || phase == "fallback" {
		if phase != "missing" {
			write("default.cfg", seed)
		}
		if phase == "malformed" {
			write("nox.cfg", "Gamma =\n---\nF9 = Jump\n")
		}
		err := readLegacyConfig_4317B0("nox.cfg", false)
		if phase == "fallback" {
			if err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat("nox.cfg"); err != nil {
				t.Fatalf("default fallback did not create nox.cfg: %v", err)
			}
			checkKey(bindings(), "F9", "Jump")
			if legacyGamma != 37 {
				t.Fatal("fallback did not read the actual default.cfg")
			}
		} else if phase == "missing" {
			if !os.IsNotExist(err) {
				t.Fatalf("missing config error = %v", err)
			}
		} else {
			if err == nil || !strings.Contains(err.Error(), "Gamma") {
				t.Fatalf("malformed config did not fail: %v", err)
			}
			got, err := os.ReadFile("nox.cfg")
			if err != nil || string(got) != "Gamma =\n---\nF9 = Jump\n" {
				t.Fatal("malformed existing config was overwritten by fallback")
			}
		}
		return
	}
	if phase == "readonly" {
		write("opennox.yml", "private yaml sentinel\n")
		configPath = filepath.Join(mustOptionsWorkdir(t), "opennox.yml")
		configReadOnly = true
		if err := writeConfig(); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile("opennox.yml"); err != nil || string(got) != "private yaml sentinel\n" {
			t.Fatal("read-only YAML guard changed the file")
		}
		return
	}
	if phase == "e2e" {
		write("nox.cfg", "private legacy sentinel\n")
		write("opennox.yml", "private yaml sentinel\n")
		if got := animation.StartSlideOut(); got != 1 {
			t.Fatalf("C options close returned %d", got)
		}
		if sc.ScreenSize() != image.Pt(640, 480) || c.configuredGameResolution() != image.Pt(640, 480) {
			t.Fatal("E2E options close applied the pending resolution")
		}
		if animation.State() != gui.AnimOut || gui.AnimGlobalState() != gui.AnimOut {
			t.Fatal("E2E options close did not start the animation")
		}
		configPath = filepath.Join(mustOptionsWorkdir(t), "opennox.yml")
		configReadOnly = false
		if err := writeConfig(); err != nil {
			t.Fatal(err)
		}
		for _, file := range []struct{ name, want string }{{"nox.cfg", "private legacy sentinel\n"}, {"opennox.yml", "private yaml sentinel\n"}} {
			got, err := os.ReadFile(file.name)
			if err != nil || string(got) != file.want {
				t.Fatalf("E2E write guard changed %s", file.name)
			}
		}
		return
	}

	live := [3]int{4850, 8126, 12345}
	if variant&1 != 0 {
		live = [3]int{7, 1001, 16000}
	}
	wantVolume := live
	for i := range wantVolume {
		if variant&(1<<i) != 0 {
			wantVolume[i] = 0
		}
	}
	if phase == "save" {
		write("seed.cfg", seed)
		read("seed.cfg", false)
		// The live renderer mode is intentionally different from its save
		// checkpoint. Only the real close/apply path should synchronize it.
		c.UpdateFullScreen(windowMode)
		if legacyConfigWindowMode != seedWindowMode {
			t.Fatal("live window mode changed the save checkpoint too early")
		}
		for i, ptr := range []unsafe.Pointer{legacy.EffectsVolumeTimers_5A601C(), legacy.DialogVolumeTimers_5A4FE4(), legacy.MusicVolumeTimers_59DBEC()} {
			tmr := (*timer.Timer)(ptr)
			tmr.SetRaw(uint32(live[i]))
			tmr.Current = uint32(1+i) << 16 // Keep a genuinely pending raw update.
		}
		if variant&1 != 0 {
			legacy.DisableEffectsAudio_453050()
		}
		if variant&2 != 0 {
			legacy.DisableDialogAudio_44D960()
		}
		if variant&4 != 0 {
			legacy.DisableMusic_43DC00()
		}
		write("opennox.yml", "video:\n  stretch: false\n  filtering: true\noptions_test_unrelated: preserved\n")
		if err := readConfig("opennox.yml"); err != nil {
			t.Fatal(err)
		}
		c.Win.SetStretched(viper.GetBool(configVideoStretch))
		c.Win.SetFiltering(viper.GetBool(configVideoFiltering))
		c.SetStretch(true)
		c.ToggleFiltering()
		setGammaSliderOpts(73)
		viper.Set(configVideoWidth, 800)
		viper.Set(configVideoHeight, 600)
		writeConfigLater()
		maybeWriteConfig()
		// The existing writer deliberately saves Current (+4), not Target
		// (+8). Record this boundary before advancing the production timers;
		// an unserviced fixture is not evidence of a broken save operation.
		if err := writeLegacyConfig_433290("pending.cfg"); err != nil {
			t.Fatal(err)
		}
		pendingData, err := os.ReadFile("pending.cfg")
		if err != nil {
			t.Fatal(err)
		}
		pending, err := cfg.Parse(bytes.NewReader(pendingData))
		if err != nil || len(pending.Sections) != 2 {
			t.Fatalf("pending config sections: %v, %v", pending, err)
		}
		checkKey(pending.Sections[0], "Fullscreen", strconv.Itoa(seedWindowMode))
		for i, ptr := range []unsafe.Pointer{legacy.EffectsVolumeTimers_5A601C(), legacy.DialogVolumeTimers_5A4FE4(), legacy.MusicVolumeTimers_59DBEC()} {
			want := i + 1
			if variant&(1<<i) != 0 {
				want = 0
			}
			checkKey(pending.Sections[0], []string{"FXVolume", "DialogVolume", "MusicVolume"}[i], strconv.Itoa(want))
			(*timer.TimerGroup)(ptr).Update()
		}
		// Unlike E2E, this isolated API fixture invokes the production C
		// animation callback with resolution changes and disk writes enabled.
		menuWindow := image.Pt(900, 700)
		sc.ResizeScreen(menuWindow)
		if c.configuredGameResolution() != image.Pt(640, 480) {
			t.Fatal("game resolution changed before options close/apply")
		}
		if got := animation.StartSlideOut(); got != 1 {
			t.Fatalf("C options close returned %d", got)
		}
		if sc.ScreenSize() != menuWindow || c.configuredGameResolution() != guiOptionsRes || c.GetWindowMode() != windowMode || legacyConfigWindowMode != windowMode {
			t.Fatal("options close did not save the game resolution while retaining the menu window")
		}
		if animation.State() != gui.AnimOut || gui.AnimGlobalState() != gui.AnimOut {
			t.Fatal("options close did not start the animation")
		}
		if configuredVolume_4866A0(VolumeFX) != 4096 || configuredVolume_4866A0(VolumeDialog) != 8192 || configuredVolume_4866A0(VolumeMusic) != VolumeMax {
			t.Fatal("saving changed the startup volume scalars")
		}
	}
	data, err := os.ReadFile("nox.cfg")
	if err != nil {
		t.Fatal(err)
	}
	file, err := cfg.Parse(bytes.NewReader(data))
	if err != nil || len(file.Sections) != 2 {
		t.Fatalf("saved config sections: %v, %v", file, err)
	}
	for i, key := range []string{"FXVolume", "DialogVolume", "MusicVolume"} {
		checkKey(file.Sections[0], key, strconv.Itoa(wantVolume[i]))
	}
	checkKey(file.Sections[0], "VideoMode", "800 600 16")
	checkKey(file.Sections[0], "Fullscreen", strconv.Itoa(windowMode))
	checkKey(file.Sections[0], "Stretched", strconv.Itoa(variant&1))
	checkKey(file.Sections[0], "ConnectionType", "2")
	checkKey(file.Sections[0], "InternetUpdateRate", "4")
	checkKey(file.Sections[1], "MousePickup", "Right")
	checkKey(file.Sections[1], "F10 + F11", "ToggleMap + MapZoomIn")
	if phase == "save" {
		return
	}
	if err := readConfig("opennox.yml"); err != nil {
		t.Fatal(err)
	}
	read("nox.cfg", false)
	if legacy.ServerConnectionType_5D53A0() != 2 || legacy.ServerUpdateRate_40A6C0() != 4 {
		t.Fatal("connection type and data send rate did not round trip")
	}
	// The real startup uses the YAML size/filtering/stretch after legacy read.
	c.Win.SetStretched(viper.GetBool(configVideoStretch))
	c.Win.SetFiltering(viper.GetBool(configVideoFiltering))
	videoUpdateGameMode(image.Pt(viper.GetInt(configVideoWidth), viper.GetInt(configVideoHeight)))
	if !c.GetStretch() || c.GetFiltering() || c.configuredGameResolution() != image.Pt(800, 600) || sc.ScreenSize() != image.Pt(640, 480) || viper.GetString("options_test_unrelated") != "preserved" || configDirty {
		t.Fatal("fresh process did not restore YAML settings/size or modified unrelated data")
	}
	if getGammaSlider() != 73 || getGamma() != gammaMin+(gammaMax-gammaMin)*0.73 || legacyGamma != 37 || viewportCutPercent_4766D0() != 83 || c.GetSensitivity() != 1.75 || c.GetWindowMode() != windowMode {
		t.Fatalf("legacy/YAML options did not load: gamma=%v legacy=%d cut=%d sensitivity=%v fullscreen=%d", getGamma(), legacyGamma, viewportCutPercent_4766D0(), c.GetSensitivity(), c.GetWindowMode())
	}
	for i, want := range wantVolume {
		if got := configuredVolume_4866A0(VolumeControl(i)); got != want {
			t.Fatalf("fresh volume %d = %d, want %d", i, got, want)
		}
	}
	for _, id := range []uint{2012, 2014, 2015, 2016, 2020, 2021, 2022, 2031, 2032, 2033, 2040, 2041} {
		if optionsAuditVideoValue(id) != (variant&1 != 0) {
			t.Fatalf("fresh video option %d did not round trip", id)
		}
	}
	checkKey(bindings(), "F9", "Jump")
	checkKey(bindings(), "F12", "ToggleInventory")
	if phase == "reset" {
		// A deliberately invalid general section proves skip=true does not
		// reset audio/video or silently use E2E's substituted bindings.
		write("default.cfg", "Gamma = must-not-parse\nFXVolume = must-not-parse\n---\nMousePickup = Left\nF10 = Jump\nF11 = ToggleInventory\n")
		read("default.cfg", true)
		reset := bindings()
		checkKey(reset, "MousePickup", "Left")
		checkKey(reset, "F10", "Jump")
		checkKey(reset, "F11", "ToggleInventory")
		if _, ok := reset.Get("F9"); ok {
			t.Fatal("Reset retained a previous binding")
		}
		if legacyGamma != 37 || configuredVolume_4866A0(VolumeFX) != wantVolume[0] || c.GetSensitivity() != 1.75 || !c.GetStretch() || configDirty {
			t.Fatal("input Reset changed unrelated options")
		}
		for i, want := range wantVolume {
			if configuredVolume_4866A0(VolumeControl(i)) != want {
				t.Fatalf("input Reset changed volume %d", i)
			}
		}
		for _, id := range []uint{2012, 2014, 2015, 2016, 2020, 2021, 2022, 2031, 2032, 2033, 2040, 2041} {
			if optionsAuditVideoValue(id) != (variant&1 != 0) {
				t.Fatalf("input Reset changed video option %d", id)
			}
		}
		if got, err := os.ReadFile("nox.cfg"); err != nil || !bytes.Equal(got, data) {
			t.Fatal("Reset wrote pending bindings over the saved config")
		}
		read("nox.cfg", true) // Cancel/reload restores the prior disk bindings.
		checkKey(bindings(), "F9", "Jump")
		checkKey(bindings(), "F12", "ToggleInventory")
	}
}

func testLegacyConfigSettingOrder(t *testing.T) {
	t.Helper()
	const settingsFile = `Version = 65536
Gamma = 31
ServerName = NoxWorld
Version = 65540
Gamma = 37
LatencyCompensation = 3 258
RestrictedPing = 258 1027
`
	if err := parseLegacyConfig(strings.NewReader(settingsFile), false); err != nil {
		t.Fatal(err)
	}
	if name := noxServer.getServerName(); name != "User Game" || legacyGamma != 37 {
		t.Fatalf("settings applied out of file order: server name=%q gamma=%d", name, legacyGamma)
	}
	settings := getServerSettings()
	if settings.LatencyCompensationDelay != [4]byte{2, 1} ||
		settings.RestrictedPingMin != [2]byte{2, 1} || settings.RestrictedPingMax != [2]byte{3, 4} {
		t.Fatalf("settings record contains unexpected bytes: delay=%x ping=%x/%x",
			settings.LatencyCompensationDelay, settings.RestrictedPingMin, settings.RestrictedPingMax)
	}
	var saved cfg.Section
	writeLegacyConfigSettings_4332E0(&saved)
	if delay, _ := saved.Get("LatencyCompensation"); delay != "3 258" {
		t.Fatalf("saved LatencyCompensation = %q", delay)
	}
	if ping, _ := saved.Get("RestrictedPing"); ping != "258 1027" {
		t.Fatalf("saved RestrictedPing = %q", ping)
	}
	const audioSettings = "FXVolume = -1\nDialogVolume = +8192suffix\nMusicVolume = 16385\nGamma = 43\n"
	if err := parseLegacyConfig(strings.NewReader(audioSettings), false); err != nil {
		t.Fatal(err)
	}
	if actual := [3]int{configuredVolume_4866A0(VolumeFX), configuredVolume_4866A0(VolumeDialog), configuredVolume_4866A0(VolumeMusic)}; actual != [3]int{0, 8192, VolumeMax} || legacyGamma != 43 {
		t.Fatalf("legacy audio settings = %v, following Gamma = %d", actual, legacyGamma)
	}
	const audioBoundaries = "FXVolume = muted\nDialogVolume = 2147483648\nMusicVolume = 4294967299\n"
	if err := parseLegacyConfig(strings.NewReader(audioBoundaries), false); err != nil {
		t.Fatal(err)
	}
	if actual := [3]int{configuredVolume_4866A0(VolumeFX), configuredVolume_4866A0(VolumeDialog), configuredVolume_4866A0(VolumeMusic)}; actual != [3]int{0, 0, 3} {
		t.Fatalf("legacy audio settings with boundary values = %v", actual)
	}
	const missingVolume = "Gamma = 42\nFXVolume =\nGamma = 45\n"
	if err := parseLegacyConfig(strings.NewReader(missingVolume), false); err == nil || legacyGamma != 42 {
		t.Fatalf("parse did not stop at the missing audio value: error=%v gamma=%d", err, legacyGamma)
	}
	const malformed = "Gamma = 41\nLANFilters = 1,0\nGamma = 45\n"
	if err := parseLegacyConfig(strings.NewReader(malformed), false); err == nil || legacyGamma != 41 {
		t.Fatalf("parse did not stop at the invalid server entry: error=%v gamma=%d", err, legacyGamma)
	}
	for _, tc := range []struct {
		entry string
		flags byte
	}{
		{"TrackData = 4294967303flags\n", 7},
		{"", 7},
		{"TrackData =\n", 0},
		{"TrackData = -1flag\n", 255},
	} {
		if err := parseLegacyConfig(strings.NewReader(tc.entry+"Gamma = 46\n"), false); err != nil {
			t.Fatal(err)
		}
		if flags := getCampaignProgressFlags_578DF0(); flags != tc.flags || legacyGamma != 46 {
			t.Errorf("after %q, campaign flags = %d, want %d, and Gamma = %d, want 46", tc.entry, flags, tc.flags, legacyGamma)
		}
		var savedCampaign cfg.Section
		writeLegacyConfigSettings_4332E0(&savedCampaign)
		if got, _ := savedCampaign.Get("TrackData"); got != strconv.Itoa(int(tc.flags)) {
			t.Errorf("after %q, saved TrackData = %q, want %d", tc.entry, got, tc.flags)
		}
	}
}

func testLegacyConfigModeLimits(t *testing.T) {
	t.Helper()
	const seed = "LessonLimit = 15,20,25,30,35\nTimeLimit = 10,11,12,13,14\n"
	if err := parseLegacyConfig(strings.NewReader(seed), false); err != nil {
		t.Fatal(err)
	}
	// The stock INI handlers stop the list at the first space or tab.
	const spaced = "LessonLimit = 45, 50\nTimeLimit = 17,\t257\n"
	if err := parseLegacyConfig(strings.NewReader(spaced), false); err != nil {
		t.Fatal(err)
	}
	if got := formatLegacyConfigScoreLimits_4337B0(); got != "45,20,25,30,35" {
		t.Fatalf("scores before the first space = %q", got)
	}
	if got := formatLegacyConfigTimeLimits_433820(); got != "17,11,12,13,14" {
		t.Fatalf("time limits before the first tab = %q", got)
	}
	const update = `MapCycle = -1
DeathmatchMapCycleIndex = 1
HighlanderMapCycleIndex = 2
CaptureMapCycleIndex = 3
FlagballMapCycleIndex = 4
KingOfTheRealmMapCylceIndex = 5
QuestMapCycleIndex = 6
LessonLimit = 45,50
TimeLimit = 17,257
`
	start := platformTicks()
	if err := parseLegacyConfig(strings.NewReader(update), false); err != nil {
		t.Fatal(err)
	}
	finish := platformTicks()
	deadline := noxServer.MatchTimer.DeadlineMillis()
	if deadline < start+60_000 || deadline > finish+60_000 {
		t.Fatalf("time limit deadline delta = %d ms, want 1 minute", deadline-start)
	}
	var saved cfg.Section
	writeLegacyConfigSettings_4332E0(&saved)
	for key, want := range map[string]string{
		"LessonLimit": "45,50,25,30,35", "TimeLimit": "17,1,12,13,14", "MapCycle": "1",
		"DeathmatchMapCycleIndex": "1", "HighlanderMapCycleIndex": "2", "CaptureMapCycleIndex": "3",
		"FlagballMapCycleIndex": "4", "KingOfTheRealmMapCylceIndex": "5", "QuestMapCycleIndex": "6",
	} {
		if got, _ := saved.Get(key); got != want {
			t.Errorf("saved %s = %q, want %q", key, got, want)
		}
	}
	const nativeValues = `LessonLimit = ,55,,bad,+17suffix,4294967297win,-2,
TimeLimit = ,55,,bad,+17suffix,4294967297win,-2,
MapCycle = none
DeathmatchMapCycleIndex = 4294967295map
HighlanderMapCycleIndex = none
CaptureMapCycleIndex =
FlagballMapCycleIndex = -2147483649map
KingOfTheRealmMapCylceIndex = +12map
QuestMapCycleIndex = 4294967298map
LessonLimit = ,,,
TimeLimit =
MapCycle =
Gamma = 8
`
	if err := parseLegacyConfig(strings.NewReader(nativeValues), false); err != nil {
		t.Fatal(err)
	}
	saved = nil
	writeLegacyConfigSettings_4332E0(&saved)
	for key, want := range map[string]string{
		"LessonLimit": "55,0,17,1,999", "TimeLimit": "55,0,17,1,254", "MapCycle": "0", "Gamma": "8",
		"DeathmatchMapCycleIndex": "-1", "HighlanderMapCycleIndex": "0", "CaptureMapCycleIndex": "3",
		"FlagballMapCycleIndex": "2147483647", "KingOfTheRealmMapCylceIndex": "12", "QuestMapCycleIndex": "2",
	} {
		if got, _ := saved.Get(key); got != want {
			t.Errorf("saved %s = %q, want %q", key, got, want)
		}
	}
	if err := parseLegacyConfig(strings.NewReader("LessonLimit = 60,61,62,63,64,65\nGamma = 9\n"), false); err == nil || legacyGamma != 8 {
		t.Errorf("mode table overflow did not stop the reader: error=%v gamma=%d", err, legacyGamma)
	}
	if got := formatLegacyConfigScoreLimits_4337B0(); got != "60,61,62,63,64" {
		t.Errorf("scores after a sixth value = %q, want the first five values", got)
	}
}

func testLegacyConfigRendering(t *testing.T, c *Client) {
	t.Helper()
	read := func(settings string) {
		t.Helper()
		if err := parseLegacyConfig(strings.NewReader(settings), false); err != nil {
			t.Fatal(err)
		}
	}
	checkSaved := func(key, want string) {
		t.Helper()
		var settings cfg.Section
		writeLegacyConfigSettings_4332E0(&settings)
		if got, ok := settings.Get(key); !ok || got != want {
			t.Errorf("saved %s = %q (present=%t), want %q", key, got, ok, want)
		}
	}

	// These settings go through GAME.EXE 00431890 and its PE32 atoi.
	checkSaved("Gamma", "1")
	read("Version = 4295032832suffix\nVideoMode = 640\t 480px 16\nVideoSize = 4294967366px\nGamma = +7step\n")
	if got := memmap.Uint32(0x587000, legacyConfigVersionOffset_59AD84); got != 65536 {
		t.Errorf("legacy Version = %d, want 65536", got)
	}
	if got := viewportCutPercent_4766D0(); got != 70 {
		t.Errorf("legacy VideoSize = %d, want 70", got)
	}
	checkSaved("Gamma", "7")
	if got := c.configuredGameResolution(); got != image.Pt(640, 480) {
		t.Errorf("active resolution = %v, want YAML resolution 640x480", got)
	}
	read("Gamma = off\nVideoSize = 92\n")
	checkSaved("Gamma", "0")
	if got := viewportCutPercent_4766D0(); got != 92 {
		t.Errorf("VideoSize after Gamma = off: got %d, want 92", got)
	}

	for _, key := range []string{
		"UnlockSurface", "SoftShadowEdge", "DrawFrontWalls", "TranslucentFrontWalls",
		"HighResFrontWalls", "HighResFloors", "LockHighResFloors", "TexturedFloors",
		"TranslucentConsole", "RenderGlow", "RenderGUI", "FadeObjects", "RenderBubbles", "Profiled",
	} {
		read(key + " = 4294967297on\n" + key + " =\n")
		checkSaved(key, "1")
		read(key + " = 4294967296off\n")
		checkSaved(key, "0")
	}

	for _, value := range []string{"0", "1"} {
		legacy.SetFloorTexturesRequired_6F7A58(1)
		read("TexturedFloors = " + value + "\n")
		got := [2]bool{texturedFloors_5ACD4C, texturedFloorPreference_5ACD50}
		want := [2]bool{value == "1", value == "1"}
		if got != want || legacy.FloorTexturesRequired_6F7A58() != 0 {
			t.Errorf("TexturedFloors = %s: renderer/preference = %v, required = %d",
				value, got, legacy.FloorTexturesRequired_6F7A58())
		}
	}
	legacy.SetFloorTexturesRequired_6F7A58(1)
	read("TexturedFloors =\nFlatShadedFloors = 1\n")
	checkSaved("TexturedFloors", "1")
	if got := legacy.FloorTexturesRequired_6F7A58(); got != 1 {
		t.Errorf("TexturedFloors with no value changed the map flag to %d", got)
	}
	// GAME.EXE 0043345F saves the active renderer during a map override.
	texturedFloorPreference_5ACD50 = false
	checkSaved("TexturedFloors", "1")
}

func testLegacyConfigLobby(t *testing.T) {
	t.Helper()
	parse := func(settings string) error {
		return parseLegacyConfig(strings.NewReader(settings), false)
	}
	read := func(settings string) {
		t.Helper()
		if err := parse(settings); err != nil {
			t.Fatal(err)
		}
	}
	checkSaved := func(key, want string) {
		t.Helper()
		var settings cfg.Section
		writeLegacyConfigSettings_4332E0(&settings)
		if got, ok := settings.Get(key); !ok || got != want {
			t.Errorf("saved %s = %q (present=%t), want %q", key, got, ok, want)
		}
	}

	const filtered = "2,1,1,0,128,240,1,0,1,0,1,1"
	for _, key := range []string{"LANFilters", "INETFilters"} {
		read(key + " = 2,,4294967297on,10,2,128bits,240ms,1yes,2,10,+1,1,1prefix,0\n")
		checkSaved(key, filtered)
		read(key + " =\n")
		checkSaved(key, filtered)
		if err := parse(key + " = 0,0,0,0,0,250,0,0,0,0\n"); err == nil {
			t.Errorf("incomplete %s record was accepted", key)
		}
		checkSaved(key, filtered)
		read(key + " = -1,-2,1,1,-3,-4,1,1,1,1,1,1\n")
		checkSaved(key, "-1,-2,1,1,-3,-4,1,1,1,1,1,1")
		read(key + " = 2,1,0,2,0,200,0,0,0,0,0\n")
		checkSaved(key, "2,1,0,0,0,200,0,0,0,0,0,0")
	}
	read("LANFilters = 2,1,0,0,0,250,0,0,0,0,0\n")
	checkSaved("INETFilters", "2,1,0,0,0,200,0,0,0,0,0,0")
	room := discover.Server{Game: lobby.Game{Access: lobby.AccessPassword}, Ping: 200 * time.Millisecond}
	if !noxWorldServerPassesFilter(room, true) {
		t.Error("a private room at the Internet ping limit should pass")
	}
	room.Ping += time.Millisecond
	if noxWorldServerPassesFilter(room, true) || !noxWorldServerPassesFilter(room, false) {
		t.Error("a room above the Internet ping limit should still pass the LAN filter")
	}

	read("LatencyCompensation = -1flag\t 4294967298ms 99\nRestrictedPing = 65537ms  -2ms 99\n")
	checkSaved("LatencyCompensation", "-1 2")
	checkSaved("RestrictedPing", "1 65534")
	read("LatencyCompensation =\nRestrictedPing =\n")
	checkSaved("LatencyCompensation", "-1 2")
	checkSaved("RestrictedPing", "1 65534")
	read("LatencyCompensation = -3flag\nRestrictedPing = 7ms\n")
	checkSaved("LatencyCompensation", "-3 2")
	checkSaved("RestrictedPing", "7 65534")

	read("ConnectionType = 4294967297suffix\nInternetUpdateRate = 3frames\n")
	checkSaved("ConnectionType", "1")
	checkSaved("InternetUpdateRate", "3")
	read("ConnectionType = 2\nInternetUpdateRate = 4\n")
	read("ConnectionType =\nInternetUpdateRate =\nConnectionType = 5\n")
	checkSaved("ConnectionType", "2")
	checkSaved("InternetUpdateRate", "4")
	read("InternetUpdateRate = -1\n")
	checkSaved("InternetUpdateRate", "1")

	for _, tc := range []struct {
		value string
		saved string
		count int
	}{
		{"10", "10", 0},
		{"250", "250", 24},
		{"255", "255", 25},
		{"2147483647suffix", "2147483647", 214748359},
		{"2147483648", "-2147483648", -214748360},
		{"", "-2147483648", -214748360},
		{"4294967295", "-1", 0},
	} {
		read("MaxPacketLossPct = " + tc.value + "\n")
		checkSaved("MaxPacketLossPct", tc.saved)
		if got := noxServer.NetStr.MaxPacketLoss; got != tc.count {
			t.Errorf("MaxPacketLossPct %q gave internal threshold %d, want %d", tc.value, got, tc.count)
		}
	}
}

func testLegacyConfigServerScalars(t *testing.T) {
	t.Helper()
	read := func(settings string) {
		t.Helper()
		if err := parseLegacyConfig(strings.NewReader(settings), false); err != nil {
			t.Fatal(err)
		}
	}
	checkSaved := func(expected map[string]string) {
		t.Helper()
		var saved cfg.Section
		writeLegacyConfigSettings_4332E0(&saved)
		for key, want := range expected {
			if got, ok := saved.Get(key); !ok || got != want {
				t.Errorf("saved %s = %q (present=%t), want %q", key, got, ok, want)
			}
		}
	}

	const upperBounds = `SanctuaryHelp = -1yes
SendMessageOfTheDay = off
PlayerSkeletons = -1yes
BroadcastGestures = 4294967297yes
Closed = -1yes
Private = 1yes
RestrictedClasses = 7warriors
LimitMaxRes = -1yes
ItemRespawn = off
CamperAlarm = -1yes
MinKickVotes = 4294967295votes
ResetQuestMinVotes = 2147483648votes
KickQuestPlayerMinVotes = 4294967299votes
AudioThreshold = 101pct
MaxPlayers = 268players
Gamma = 8
`
	read(upperBounds)
	expected := map[string]string{
		"SanctuaryHelp": "1", "SendMessageOfTheDay": "0", "PlayerSkeletons": "0", "BroadcastGestures": "1",
		"Closed": "0", "Private": "1", "RestrictedClasses": "7", "LimitMaxRes": "0", "ItemRespawn": "0", "CamperAlarm": "1",
		"MinKickVotes": "-1", "ResetQuestMinVotes": "-2147483648", "KickQuestPlayerMinVotes": "3",
		"AudioThreshold": "100", "MaxPlayers": "12", "Gamma": "8",
	}
	checkSaved(expected)
	settings := getServerSettings()
	if settings.MaxPlayerCount != 12 {
		t.Errorf("server advertises %d player slots, want 12", settings.MaxPlayerCount)
	}
	var blankSettings strings.Builder
	for key := range expected {
		if key != "Gamma" {
			blankSettings.WriteString(key + " =\n")
		}
	}
	blankSettings.WriteString("Gamma = 9\n")
	read(blankSettings.String())
	expected["Gamma"] = "9"
	checkSaved(expected)

	read("MaxPlayers = -1\nAudioThreshold = 2147483648\nRestrictedClasses = 0\n")
	checkSaved(map[string]string{"MaxPlayers": "32", "AudioThreshold": "0", "RestrictedClasses": "7"})
	read("MaxPlayers = 256players\n")
	checkSaved(map[string]string{"MaxPlayers": "1"})
}

func testLegacyConfigServerNames(t *testing.T) {
	t.Helper()
	read := func(settings string) {
		t.Helper()
		if err := parseLegacyConfig(strings.NewReader(settings), false); err != nil {
			t.Fatal(err)
		}
	}
	checkSaved := func(key, want string) {
		t.Helper()
		var saved cfg.Section
		writeLegacyConfigSettings_4332E0(&saved)
		if got, ok := saved.Get(key); !ok || got != want {
			t.Errorf("saved %s = %q (present=%t), want %q", key, got, ok, want)
		}
	}
	lastServer := memmap.PtrT[[legacyConfigLastServerSize]byte](0x5D4594, legacyConfigLastServerOffset_699240)
	for _, tc := range []struct{ input, address string }{
		{"127.0.0.1 extra", "127.0.0.1"},
		{"255.255.255.255:65535", "255.255.255.255:65535"},
		{"", ""},
	} {
		var initial [legacyConfigLastServerSize]byte
		copy(initial[:], "old\x00"+strings.Repeat("?", len(initial)-4))
		*lastServer = initial
		read("LastServer = " + tc.input + "\n")
		var want [legacyConfigLastServerSize]byte
		if tc.address == "" {
			want = initial
			want[0] = 0
		} else {
			copy(want[:], tc.address)
		}
		if *lastServer != want {
			t.Fatalf("LastServer %q stored %v, want %v", tc.input, *lastServer, want)
		}
		checkSaved("LastServer", tc.address)
	}
	fullAddress := strings.Repeat("x", legacyConfigLastServerSize)
	read("LastServer = " + fullAddress + "\n")
	checkSaved("LastServer", fullAddress)

	for _, tc := range []struct {
		version       int
		initial, name string
		want          string
		dirty         int
	}{
		{65536, "old", "nOxWoRlD", "User Game", 1},
		{65540, "old", "nOxWoRlD", "nOxWoRlD", 1},
		{65540, "old", "Arena room", "Arena", 1},
		{65540, "old", "Arena_room", "Arena room", 1},
		{65540, "old", "OLD", "old", 0},
		{65540, "", "", "", 1},
		{65540, "old", "12345_67890_abc12345", "12345 67890 abc", 1},
	} {
		legacy.SetServerName_40A440(tc.initial)
		legacy.ClearServerSettingsDirty_40A690()
		read(fmt.Sprintf("Version = %d\nServerName = %s\n", tc.version, tc.name))
		if name, dirty := noxServer.getServerName(), legacy.ServerSettingsDirty_40A680(); name != tc.want || dirty != tc.dirty {
			t.Errorf("ServerName %q stored %q with dirty=%d, want %q and dirty=%d", tc.name, name, dirty, tc.want, tc.dirty)
		}
		checkSaved("ServerName", strings.ReplaceAll(tc.want, " ", "_"))
	}
}

func testLegacyConfigPasswords(t *testing.T) {
	t.Helper()
	read := func(settings string) {
		t.Helper()
		if err := parseLegacyConfig(strings.NewReader(settings), false); err != nil {
			t.Fatal(err)
		}
	}
	check := func(sysop, join string) {
		t.Helper()
		if legacy.SysopPassword_40A630() != sysop || alloc.GoString16S(getServerSettings().JoinPassword[:]) != join {
			t.Fatal("configuration did not preserve the expected password values")
		}
	}
	read("SysopPassword = initial\nServerPassword = abcdefgh\n")
	read("SysopPassword =  a b \r\nServerPassword =  c d \r\n")
	check(" a b ", " c d ")
	if got := getServerSettings().JoinPassword; got != ([9]uint16{' ', 'c', ' ', 'd', ' '}) {
		t.Fatal("server password record did not clear the unused UTF-16 units")
	}
	if err := writeLegacyConfig_433290("passwords.cfg"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("passwords.cfg")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("SysopPassword =  a b \n")) || !bytes.Contains(data, []byte("ServerPassword =  c d \n")) {
		t.Fatal("the config writer changed password whitespace")
	}
	legacy.SetSysopPassword_40A610("")
	clear(getServerSettings().JoinPassword[:])
	if err := readLegacyConfigFile("passwords.cfg", false); err != nil {
		t.Fatal(err)
	}
	check(" a b ", " c d ")

	read("SysopPassword =\nServerPassword =\nGamma = 8\n")
	check(" a b ", " c d ")
	if legacyGamma != 8 {
		t.Fatal("empty password fields interrupted the remaining configuration read")
	}
	read("SysopPassword = one\ttwo\nServerPassword = \t\tleft\n")
	check("one", "left")
	read("SysopPassword = caf\xe9\nServerPassword = caf\xe9\n")
	check("café", "café")
	read("SysopPassword = 한글 x \nServerPassword = 한 글 \n")
	check("한글 x ", "한 글 ")
	read("ServerPassword = abcdefghi\n")
	check("한글 x ", "abcdefgh")

	for _, tc := range []struct{ key, value string }{
		{"SysopPassword", strings.Repeat("x", 10)},
		{"SysopPassword", strings.Repeat("🐺", 5)},
		{"SysopPassword", "a\x00b"},
		{"ServerPassword", "a\x00b"},
	} {
		err := parseLegacyConfig(strings.NewReader(tc.key+" = "+tc.value+"\n"), false)
		if err == nil || !strings.Contains(err.Error(), tc.key) || strings.Contains(err.Error(), tc.value) {
			t.Fatalf("invalid %s did not return a password-free error", tc.key)
		}
		check("한글 x ", "abcdefgh")
	}
}

func testLegacyConfigHotkeys(t *testing.T, c *Client) {
	t.Helper()
	const config = `---
MousePickup = RIGHT extra
F9 F10 = Jump ToggleMap
F9 = Jump
F9 = ToggleMap
F12 =
---
`
	checkBindings := func() {
		t.Helper()
		if button := legacy.PickupMouseButton_430AF0(); button != 1 {
			t.Errorf("MousePickup = %d, want right button", button)
		}
		bindings := c.ctrl.listBindings()
		want := []struct {
			keys   []keybind.Key
			events []keybind.Event
		}{
			{[]keybind.Key{keybind.KeyF9, keybind.KeyF10}, []keybind.Event{keybind.EventJump, keybind.EventToggleMap}},
			{[]keybind.Key{keybind.KeyF9}, []keybind.Event{keybind.EventJump}},
			{[]keybind.Key{keybind.KeyF9}, []keybind.Event{keybind.EventToggleMap}},
			{[]keybind.Key{keybind.KeyF12}, nil},
		}
		if len(bindings) != len(want) {
			t.Fatalf("loaded %d bindings, want %d", len(bindings), len(want))
		}
		for i, binding := range bindings {
			if !slices.Equal(binding.keys, want[i].keys) || !slices.Equal(binding.events, want[i].events) {
				t.Errorf("binding %d = %v and %v, want %v and %v", i, binding.keys, binding.events, want[i].keys, want[i].events)
			}
		}
	}
	c.ctrl.mouseInputMode_68AEDC = 2
	if err := parseLegacyConfig(strings.NewReader(config), false); err != nil {
		t.Fatal(err)
	}
	if c.ctrl.mouseInputMode_68AEDC != 0 {
		t.Error("binding reads did not reset the mouse input mode")
	}
	checkBindings()
	if err := writeLegacyConfig_433290("bindings.cfg"); err != nil {
		t.Fatal(err)
	}
	if err := readLegacyConfigFile("bindings.cfg", false); err != nil {
		t.Fatal(err)
	}
	checkBindings()

	for _, line := range []string{
		"F9 + UnknownKey = Jump", "F9 = Jump + UnknownEvent", "f9 = Jump", "F9 = jump",
		"F9 = Jump # trailing text", strings.Repeat("F9 + ", 8) + "F9 = Jump",
		"F9 = " + strings.Repeat("Jump + ", 8) + "Jump",
	} {
		before := c.ctrl.bindings
		if err := parseLegacyConfig(strings.NewReader("---\n"+line+"\nF12 = Jump\n---\n"), false); err == nil || c.ctrl.bindings != before {
			t.Errorf("invalid binding %q was accepted or changed the existing bindings", line)
		}
	}
	if result := parseConfigHotkeysLine_42CF50("F10+F11=Jump+ToggleMap"); result != 1 ||
		!slices.Equal(c.ctrl.bindings.keys, []keybind.Key{keybind.KeyF10, keybind.KeyF11}) ||
		!slices.Equal(c.ctrl.bindings.events, []keybind.Event{keybind.EventJump, keybind.EventToggleMap}) {
		t.Fatal("compact OpenNox binding syntax changed")
	}
	if result := parseConfigHotkeyBinding(strings.Repeat("F9 + ", 7)+"F9", strings.Repeat("Jump + ", 7)+"Jump"); result != 1 ||
		len(c.ctrl.bindings.keys) != 8 || len(c.ctrl.bindings.events) != 8 {
		t.Fatal("a binding with eight keys and actions should load")
	}
}

func mustOptionsWorkdir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return dir
}
