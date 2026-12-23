package opennox

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerSelectionHostMatchesOriginal4A50D0(t *testing.T) {
	const child = "OPENNOX_TEST_FINISH_PLAYER_SELECTION"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestPlayerSelectionHostMatchesOriginal4A50D0$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("finish player selection: %v\n%s", err, output)
		}
		return
	}

	type snapshot struct {
		Picker, Name           string
		Online, Host, Callback bool
		Mode, Audio            int
		FinalCutoff            int
		Events                 []string
	}
	var original struct {
		GameExeSHA256 string
		Cases         []snapshot
	}
	raw, err := os.ReadFile("testdata/player_selection_finish_original_4a50d0.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &original))
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)
	require.Len(t, original.Cases, 18)
	useXWIS = false
	checkHost := func(t *testing.T, want snapshot, goWestwoodBrowser bool) {
		t.Helper()
		core := server.NewHigh(nil, nil, strman.New())
		t.Cleanup(core.Close)
		noxServer = &Server{Server: core}
		noxServer.ai.soundFadeCutoffPercent = 67
		g := gui.NewHigh(nil)
		noxClient = &Client{Client: &client.Client{Server: core, GUI: g}}
		browser := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
		legacy.BindLobbyBrowser_69B518(browser, nil)
		noxWorldNative = &noxWorldNativeState{root: browser, online: goWestwoodBrowser}
		optionsBackWindow_713830 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 120, 30, nil)
		activeModalDialog_69F0A4 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 240, 120, nil)
		t.Cleanup(func() {
			activeModalDialog_69F0A4 = nil
			modalDialogDismissFocus_69F0AC = nil
			noxWorldNative = nil
			g.DestroyAll()
		})
		var dismissed, dialogClosedBeforeHosting bool
		modalDialogDismissFocus_69F0AC = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10,
			func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if ev == gui.WindowFocusGained {
					dismissed = true
					dialogClosedBeforeHosting = !noxflags.HasGame(noxflags.GameHost)
					return gui.RawEventResp(1)
				}
				return nil
			})
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameClient)
		if want.Online {
			noxflags.SetGame(noxflags.GameOnline)
		}
		connectionMode := want.Mode
		if goWestwoodBrowser {
			connectionMode = 0
		}
		legacy.SetConnectionMode_43AF50(connectionMode)
		legacy.SetLobbyHostSelectionActive_69B55C(1)
		binary.LittleEndian.PutUint32(getServerSettings().AudioThreshold[:], uint32(want.Audio))

		if want.Picker == "new" {
			legacy.FinishPlayerSelection_4A5104()
		} else {
			finishPlayerSelection_4A5104()
		}

		hosted := slices.Contains(want.Events, "switch Chat map")
		require.Equal(t, hosted, noxflags.HasGame(noxflags.GameHost))
		require.Equal(t, hosted, noxflags.HasGame(noxflags.GameLobbySession))
		require.Equal(t, slices.Contains(want.Events, "destroy shell"), optionsBackWindow_713830 == nil)
		if hosted {
			require.Nil(t, legacy.LobbyBrowserWindow_69B518())
			require.True(t, dismissed)
			require.Equal(t, slices.Contains(want.Events, "dismiss dialog"), dialogClosedBeforeHosting)
		}
		require.Equal(t, want.FinalCutoff, noxServer.ai.soundFadeCutoffPercent)
		require.Equal(t, uint32(connectionMode), legacy.ConnectionMode_43AF70())
	}
	for _, tc := range original.Cases {
		if !tc.Host || tc.Callback {
			continue
		}
		t.Run(tc.Picker+"/"+tc.Name, func(t *testing.T) { checkHost(t, tc, false) })
		if tc.Name == "Westwood host" {
			t.Run(tc.Picker+"/Go Westwood browser", func(t *testing.T) { checkHost(t, tc, true) })
		}
	}
}
