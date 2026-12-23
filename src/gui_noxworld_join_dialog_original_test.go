package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldJoinDialogMatchesOriginal449CA0(t *testing.T) {
	const child = "OPENNOX_TEST_NOX_WORLD_JOIN_DIALOG_ORACLE"
	if os.Getenv(child) == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNoxWorldJoinDialogMatchesOriginal449CA0$")
		cmd.Env = append(os.Environ(), child+"=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("join dialog comparison failed: %v\n%s", err, output)
		}
		return
	}
	type observation struct {
		Kind                          string
		Value, Detail, State, Pending int
	}
	var fixture struct {
		GameExeSHA256 string
		Now           uint64
		Cases         []struct {
			Name                                 string
			Control                              uint
			InitialState, InitialPending, Mode   int
			Phase                                gui.AnimState
			Flags, FinalFlags                    gui.DialogFlags
			Keep, NoFocus, Deferred, FinalDialog bool
			Response, FinalState, FinalPending   int
			ReplyDeadline, RefreshDeadline       uint64
			Events                               []observation
		}
	}
	data, err := os.ReadFile("testdata/nox_world_join_dialog_original_449ca0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 11 {
		t.Fatal("missing original Nox World dialog cases")
	}
	s := server.New(slog.Default(), nil, strman.New())
	t.Cleanup(s.Close)
	noxServer = &Server{Server: s}
	flags := memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4)
	keep := memmap.PtrUint32(0x5D4594, 0x69B580-0x5D4594)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			now := fixture.Now
			legacy.PlatformTicks = func() uint64 { return now }
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Server: s, Log: slog.Default()}}
			noxClient.GameAddStateCode(client.StateServerList)
			var events []observation
			record := func(kind string, value, detail int) {
				events = append(events, observation{kind, value, detail, legacy.ClientJoinState_43AF80(), legacy.LobbyJoinPending_69B558()})
			}
			status := gui.StatusEnabled
			if tc.NoFocus {
				status |= gui.StatusNoFocus
			}
			root := g.NewWindowRaw(nil, status, 0, 0, 640, 480, func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if focus, ok := ev.(gui.WindowFocus); ok && focus.Focused() {
					record("focus", 1, 0)
				}
				return noxWorldWindowProc(win, ev)
			})
			list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 300, 280, nil)
			anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
			t.Cleanup(anim.Free)
			anim.SetState(gui.AnimOutDone)
			gui.SetAnimGlobalState(tc.Phase)
			st := &noxWorldNativeState{root: root, list: list, anim: anim, selected: -1, refreshDeferred: tc.Deferred, nextRefresh: 333}
			noxWorldNative = st
			legacy.BindLobbyBrowser_69B518(root, nil)
			gui.MainBg = nil
			legacy.SetLobbyHostSelectionActive_69B55C(0)
			legacy.SetLobbyJoinPending_69B558(tc.InitialPending)
			legacy.SetClientJoinState_43AF90(tc.InitialState)
			legacy.SetLobbyConnectDeadline_69B500(111)
			*keep = uint32(bool2int(tc.Keep))

			dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 60, 34, handleModalDialogEvent_449CA0)
			activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = dialog, root
			modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = nil, nil
			modalDialogDismissFocus_69F0AC = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20,
				func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if focus, ok := ev.(gui.WindowFocus); ok && focus.Focused() {
						record("close", 0, 0)
					}
					return gui.RawEventResp(1)
				})
			*flags = uint32(tc.Flags)
			button := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 40, 20, nil)
			button.SetID(tc.Control)
			if rc := dialog.StackPush(); rc != 0 {
				t.Fatalf("cannot stack test dialog: %d", rc)
			}
			if tc.InitialState == legacy.LobbyJoinEnteringPassword && tc.Control == guiDialogOKID {
				entry := gui.NewEntryFieldRaw(g, dialog, gui.StatusEnabled, 0, 0, 40, 20, &gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 9})
				entry.SetID(guiDialogTextEntry1ID)
				gui.SetEntryFieldValue(entry, "abcd")
				entry.SetMessageProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					if ev.EventCode() == gui.EventEntryGetData {
						record("entry", 4, 0)
					}
					return gui.EntryFieldProcPre(win, ev)
				})
			}
			if tc.Mode == 1 {
				done := make(chan struct{})
				close(done)
				noxClient.westwoodJoin.request = &westwoodGameJoinRequest{done: done, cancel: func() { record("leave", 0, 0) }}
			}
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				switch id {
				case sound.SoundButtonPress:
					if tc.Flags.Has(gui.DialogCloseOnResponse) && g.StackHead() == nil {
						record("unstack", 0, 0)
					}
					record("sound", int(id), volume)
				case sound.SoundShellSlideIn:
					record("show", 0, 0)
				}
			}

			response := gui.EventRespInt(dialog.DispatchWindowMessage(&WindowControlActivated{Control: button}))
			if response != tc.Response || legacy.ClientJoinState_43AF80() != tc.FinalState || legacy.LobbyJoinPending_69B558() != tc.FinalPending ||
				(activeModalDialog_69F0A4 != nil) != tc.FinalDialog || gui.DialogFlags(*flags) != tc.FinalFlags {
				t.Errorf("dialog=%t flags=%d response=%d state=%d pending=%d, want %t, %d, %d, %d, %d",
					activeModalDialog_69F0A4 != nil, *flags, response, legacy.ClientJoinState_43AF80(), legacy.LobbyJoinPending_69B558(),
					tc.FinalDialog, tc.FinalFlags, tc.Response, tc.FinalState, tc.FinalPending)
			}
			// The portable socket stays open. The existing UDP join test checks the
			// password datagram and the XWIS test checks the channel release.
			want := slices.DeleteFunc(slices.Clone(tc.Events), func(event observation) bool {
				return event.Kind == "stop" || event.Kind == "update" || event.Kind == "send" || event.Kind == "flags"
			})
			if !slices.Equal(events, want) {
				t.Errorf("events=%+v, want %+v", events, want)
			}
			if st.nextRefresh != tc.RefreshDeadline {
				t.Errorf("next refresh=%d, want %d", st.nextRefresh, tc.RefreshDeadline)
			}
			if tc.Deferred && (st.autoRefreshDue(tc.RefreshDeadline) || !st.autoRefreshDue(tc.RefreshDeadline+1)) {
				t.Error("refresh did not respect the original strict deadline")
			}
			if tc.Control == guiDialogOKID && tc.InitialState == legacy.LobbyJoinEnteringPassword {
				if legacy.ClientJoinState_43AF80() != legacy.LobbyJoinWaitingForReply {
					return
				}
				now = tc.ReplyDeadline - 1
				legacy.UpdateServerBrowserConnection_438770()
				if legacy.ClientJoinState_43AF80() != legacy.LobbyJoinWaitingForReply {
					t.Fatal("password reply timed out before the deadline")
				}
				now++
				legacy.UpdateServerBrowserConnection_438770()
				if legacy.ClientJoinState_43AF80() != legacy.LobbyJoinShowError {
					t.Fatal("password reply did not time out at the deadline")
				}
			}
		})
	}
}
