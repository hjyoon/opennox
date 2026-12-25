package opennox

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"os"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type originalMapHandoff struct {
	Name                string
	InitialFlags, Flags noxflags.GameFlag
	InitialMode, Mode   [2]int
	Ready               *bool
}

func TestConfirmMapOverwriteFollowsLiveAnnouncement_43E230(t *testing.T) {
	oldDataDir, oldFilename, oldFlags := datapath.Data(), legacy.CurrentMapFilename_409B30(), noxflags.GetGame()
	oldDialog, oldRenderGUI := activeModalDialog_69F0A4, renderGUIEnabled_59ABBC
	hudState := hudRestoreState_6E0160()
	hudHidden := memmap.PtrUint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174)
	oldHUDState, oldHUDHidden := *hudState, *hudHidden
	t.Cleanup(func() {
		datapath.SetData(oldDataDir)
		legacy.SetCurrentMapFilename_409D70(oldFilename)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		activeModalDialog_69F0A4, renderGUIEnabled_59ABBC = oldDialog, oldRenderGUI
		*hudState, *hudHidden = oldHUDState, oldHUDHidden
	})
	activeModalDialog_69F0A4 = nil
	*hudState = inGameHUDRestoreState{}
	*hudHidden = 1
	noxflags.UnsetGame(noxflags.GameMapDownloadPending)
	datapath.SetData(t.TempDir())

	const previousMap, announcedMap = "arena_a", "arena_b"
	expectedWritable := make(map[string]bool)
	for _, mapName := range []string{previousMap, announcedMap} {
		if err := os.MkdirAll(datapath.Maps(mapName), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, extension := range []string{".map", ".nxz"} {
			path := datapath.Maps(mapName, mapName+extension)
			if err := os.WriteFile(path, []byte("map cache"), 0o400); err != nil {
				t.Fatal(err)
			}
			expectedWritable[path] = mapName == announcedMap
		}
	}

	legacy.SetCurrentMapFilename_409D70(previousMap + ".map")
	c := &Client{}
	onConfirm := c.confirmMapOverwrite_43E230
	legacy.SetCurrentMapFilename_409D70(announcedMap + ".map")
	onConfirm()
	for path, want := range expectedWritable {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm()&0o200 != 0; got != want {
			t.Errorf("user write permission for %q = %t, want %t", path, got, want)
		}
	}
	if !noxflags.HasGame(noxflags.GameMapDownloadPending) || *hudHidden != 0 {
		t.Fatal("confirmation did not start the download and restore the HUD")
	}
}

func TestMapDownloadTerminalOutcome_4AB6C5(t *testing.T) {
	const pending = noxflags.GameMapChangePending | noxflags.GameMapDownloadPending
	data, err := os.ReadFile("testdata/client_map_handoff_original_43deb0.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Cases            []originalMapHandoff
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != 9 {
		t.Fatal("unexpected GAME.EXE reference")
	}
	cases := make(map[string]originalMapHandoff, len(original.Cases))
	for _, row := range original.Cases {
		cases[row.Name] = row
	}

	httpErr := errors.New("map service unavailable")
	for _, test := range []struct {
		name, reference string
		httpFailure     bool
		wantError       string
	}{
		{name: "native transfer canceled on first frame", reference: "first native transfer frame canceled", wantError: "map download failed"},
		{name: "native transfer canceled on later frame", reference: "next native transfer frame canceled", wantError: "map download failed"},
		{name: "HTTP transfer failed", reference: "next native transfer frame canceled", httpFailure: true, wantError: "map download failed: map service unavailable"},
		{name: "completed transfer with no announced map", reference: "downloaded map rejected by reader", wantError: "load downloaded map: empty remote map name"},
	} {
		t.Run(test.name, func(t *testing.T) {
			row, ok := cases[test.reference]
			if !ok {
				t.Fatal("missing GAME.EXE reference", test.reference)
			}
			fileLoadFailure := row.Ready == nil
			oldFlags, oldEngine, oldMap := noxflags.GetGame(), noxflags.GetEngine(), legacy.CurrentMapFilename_409B30()
			g := gui.NewHigh(nil)
			c := &Client{Client: &client.Client{GUI: g}}
			oldMode := c.configuredGameResolution()
			t.Cleanup(func() {
				g.DestroyAll()
				noxflags.ResetGame()
				noxflags.SetGame(oldFlags)
				noxflags.ResetEngine()
				noxflags.SetEngine(oldEngine)
				legacy.SetCurrentMapFilename_409D70(oldMap)
				c.setConfiguredGameResolution(oldMode)
			})
			noxflags.ResetGame()
			noxflags.SetGame(row.InitialFlags | pending)
			noxflags.SetEngine(noxflags.EngineNoRendering)
			c.setConfiguredGameResolution(image.Pt(row.InitialMode[0], row.InitialMode[1]))
			legacy.SetCurrentMapFilename_409D70("")
			dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			c.mapsend.progressDialog_748288 = dialog
			c.mapsend.setCanLoadDownloadedMap_4AB570(fileLoadFailure)
			var transferErr error
			if test.httpFailure {
				ctx, cancel := context.WithCancel(context.Background())
				t.Cleanup(cancel)
				done := make(chan error, 1)
				done <- httpErr
				c.mapsend.httpTransfer = &clientHTTPMapTransfer{cancel: cancel, done: done}
				c.mapsend.setDownloadInProgress_4AB560(true)
				c.mapsend.setCanLoadDownloadedMap_4AB570(true)
				finished, err := c.mapsend.pollHTTPMapDownload()
				if !finished || !errors.Is(err, httpErr) || ctx.Err() != context.Canceled {
					t.Fatalf("receive HTTP result: finished=%t, err=%v, context=%v", finished, err, ctx.Err())
				}
				transferErr = err
			}

			ready, err := c.finishClientMapDownload_4AB6C5(transferErr)
			if ready || err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("finish transfer: ready=%t, err=%v, want %q", ready, err, test.wantError)
			}
			if test.httpFailure && !errors.Is(err, httpErr) {
				t.Fatalf("HTTP cause lost from %v", err)
			}
			g.FreeDestroyed()
			if c.mapsend.progressDialog_748288 != nil || g.OwnsWindow(dialog) || c.mapsend.Downloading() || c.mapsend.httpTransfer != nil {
				t.Fatal("transfer still owns a dialog or an active transport")
			}
			wantFlags := row.Flags &^ pending
			if got := noxflags.GetGame(); got != wantFlags {
				t.Fatalf("game flags after the failed download = %#x, want %#x", got, wantFlags)
			}
			wantMode := image.Pt(row.Mode[0], row.Mode[1])
			if got := c.configuredGameResolution(); got != wantMode {
				t.Fatalf("video mode after the failed download = %v, want %v", got, wantMode)
			}
			if c.Objs.LoadError != fileLoadFailure {
				t.Fatalf("marked drawable load error = %t, want %t", c.Objs.LoadError, fileLoadFailure)
			}
		})
	}
}
