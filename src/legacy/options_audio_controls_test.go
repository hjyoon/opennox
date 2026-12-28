//go:build !server

package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
	"github.com/opennox/opennox/v1/server"
)

type optionsAudioTestClient struct {
	Client
	core *client.Client
}

func (c optionsAudioTestClient) Cli() *client.Client { return c.core }

func TestOptionsAudioEventsFollowOriginalCallbacks(t *testing.T) {
	type audioEvent struct {
		Screen, Channel, Event, Capture int
		Enabled, Next, Flags, Target    uint32
		Driver                          bool
		HasProc                         bool `json:"has_proc"`
		Value                           uint64
		Result                          int32
		Events                          []string
	}
	cases := []audioEvent{
		{Event: gui.EventSliderChanged, Value: 1234, Capture: 1, HasProc: true, Flags: 0xAB, Target: 1234 << 16},
		{Screen: 1, Event: gui.EventSliderCommitted, Value: 1234, Capture: 1, HasProc: true, Flags: 0xAB, Target: 1234 << 16, Events: []string{"check:361:21:28:2", "sound:768:100"}},
		{Screen: 1, Channel: 1, Event: gui.EventSliderChanged, Value: 1234, Flags: 0xAB, Target: 1234 << 16, Events: []string{"preview"}},
		{Channel: 2, Event: gui.EventControlActivated, Enabled: 2, Next: 2, Flags: 0xAB, Target: 0x2F010000, Result: 1, Events: []string{"sound:921:100"}},
		{Channel: 2, Event: gui.EventSliderCommitted, Value: 1234, Enabled: 1, Next: 1, Flags: 0xAA, Target: 0x27560000},
		{Event: gui.EventSliderChanged, Value: 1 << 32, Enabled: 1, Next: 1, HasProc: true, Flags: 0xAB, Events: []string{"check:361:21:28:2"}},
	}
	if path := os.Getenv("NOX_ORIGINAL_OPTIONS_AUDIO_EVENTS"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d original Options audio events", len(cases))
	}
	InitBlobData()
	counter := memmap.PtrUint32(0x5D4594, 1309744)
	oldCounter, oldDialogs := *counter, Dialogs
	oldAudio, oldDialogTimer := *clientAudioStorage, audioPointers.dialogVolumeTimers_5A4FE4
	oldMusicDriver, oldDialogDriver := musicAudioDriver, dialogAudioDriver_69F408
	oldFX, oldDialog := uint32(EffectsAudioEnabled_453070()), briefingStorage.dialogEnabled_5A4FE0
	oldClient, oldServer, oldSound := GetClient, GetServer, ClientPlaySoundSpecial
	oldShellChecks, oldGameChecks := optionsAudioChecks, inGameOptionsWindows.audioChecks
	t.Cleanup(func() {
		*counter, Dialogs = oldCounter, oldDialogs
		*clientAudioStorage, audioPointers.dialogVolumeTimers_5A4FE4 = oldAudio, oldDialogTimer
		setMusicAudioDriver(oldMusicDriver)
		setDialogAudioDriver_69F408(oldDialogDriver)
		setAudioEffectsEnabled(oldFX)
		briefingStorage.dialogEnabled_5A4FE0 = oldDialog
		GetClient, GetServer, ClientPlaySoundSpecial = oldClient, oldServer, oldSound
		optionsAudioChecks, inGameOptionsWindows.audioChecks = oldShellChecks, oldGameChecks
	})

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	sender := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 140, 20, nil)
	other := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 140, 20, nil)
	thumb := g.NewWindowRaw(sender, gui.StatusEnabled, 0, 0, 24, 20, nil)
	otherThumb := g.NewWindowRaw(other, gui.StatusEnabled, 0, 0, 24, 20, nil)
	checkbox := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 24, 20, nil)
	captures := []*gui.Window{nil, thumb, otherThumb}
	handlers := []func(int, *gui.Window, uintptr) int32{handleShellMenuOptions, dispatchInGameOptionsEvent_4ADF30}
	GetClient = func() Client { return optionsAudioTestClient{core: &client.Client{GUI: g}} }

	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	bridge := &optionsDialogLegacyServer4AA650{srv: world}
	GetServer = func() Server { return bridge }

	var volumes [3]timer.TimerGroup
	clientAudioStorage.effectsVolumeTimers_5A601C = unsafe.Pointer(&volumes[0])
	audioPointers.dialogVolumeTimers_5A4FE4 = unsafe.Pointer(&volumes[1])
	clientAudioStorage.musicVolumeTimers_59DBEC = unsafe.Pointer(&volumes[2])
	initDialog()

	for _, tc := range cases {
		*counter = 0
		Dialogs.ClearDialogRequest_44D8F0()
		enabled := [3]uint32{2, 2, 2}
		enabled[tc.Channel] = tc.Enabled
		setAudioEffectsEnabled(enabled[0])
		briefingStorage.dialogEnabled_5A4FE0 = enabled[1]
		clientAudioStorage.musicEnabled_59DBE4 = enabled[2]
		var driver ail.Driver
		if tc.Driver {
			driver = 1
		}
		setMusicAudioDriver(driver)
		setDialogAudioDriver_69F408(driver)

		var events []string
		ClientPlaySoundSpecial = func(id sound.ID, percent int) {
			events = append(events, fmt.Sprintf("sound:%d:%d", id, percent))
		}
		bridge.onS = func() { events = append(events, "preview") }
		checkID := 361 + uint(tc.Channel)
		checkbox.SetID(checkID)
		checkbox.SetInputProc(nil)
		if tc.HasProc {
			checkbox.SetInputProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				key, press := event.EventArgsC()
				events = append(events, fmt.Sprintf("check:%d:%d:%d:%d", w.ID(), event.EventCode(), key, press))
				return gui.RawEventResp(1)
			})
		}
		optionsAudioChecks[tc.Channel] = checkbox
		inGameOptionsWindows.audioChecks[tc.Channel] = checkbox
		sender.SetID(351 + uint(tc.Channel))
		if tc.Event == gui.EventControlActivated {
			sender.SetID(checkID)
		}
		g.LeftButtonWindow = captures[tc.Capture]
		volume := &volumes[tc.Channel].Timers[0]
		*volume = timer.Timer{Flags: 0xAA, Current: 0x2F011234, Target: 0x27560000}

		result := handlers[tc.Screen](tc.Event, sender, uintptr(tc.Value))
		next := [...]int{EffectsAudioEnabled_453070(), DialogAudioEnabled_44D990(), MusicEnabled_43DC30()}
		if result != tc.Result || uint32(next[tc.Channel]) != tc.Next || volume.Flags != tc.Flags ||
			volume.Target != tc.Target || !slices.Equal(events, tc.Events) {
			t.Fatalf("screen=%d event=%#x channel=%d enabled=%d value=%#x capture=%d: result=%d enabled=%d flags=%#x target=%#x events=%q; want %+v",
				tc.Screen, tc.Event, tc.Channel, tc.Enabled, tc.Value, tc.Capture,
				result, next[tc.Channel], volume.Flags, volume.Target, events, tc)
		}
	}
}
