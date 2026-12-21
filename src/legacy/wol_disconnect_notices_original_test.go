package legacy

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

type disconnectNoticeEvent struct {
	Kind        string
	Owner       bool
	Title, Text *string
	Word        int
	Pending     [2]uint32
	RNG         int
}

type originalDisconnectNotice struct {
	Name, Route, Catalog    string
	Browser, Connected      bool
	Pending, After          [2]uint32
	Seed, NextRNG, Consumed int
	Events                  []disconnectNoticeEvent
}

func TestWOLDisconnectNoticesAgainstGAMEEXE(t *testing.T) {
	const child = "OPENNOX_TEST_WOL_DISCONNECT_NOTICES"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWOLDisconnectNoticesAgainstGAMEEXE$", "-test.count=1", "-test.timeout=40s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated WOL disconnect notices: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	fixture, caseCount := "wol_disconnect_notices_original.json", 100
	if path := os.Getenv("OPENNOX_DISCONNECT_ORIGINAL_FIXTURE"); path != "" {
		fixturePath, err := filepath.Abs(path)
		if err != nil {
			t.Fatal(err)
		}
		testdata, err := filepath.Abs("testdata")
		if err != nil {
			t.Fatal(err)
		}
		fixture, err = filepath.Rel(testdata, fixturePath)
		if err != nil {
			t.Fatal(err)
		}
		caseCount = 32
	}
	catalogs, cases := loadOriginalScreenCatalogs[originalDisconnectNotice](t, fixture, caseCount)
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	GetServer = func() Server { return clientInformTestServer{core: world} }
	otherRNG := world.Rand.Other.Index()
	kick := &legacyAddressableWords.wolKickedNoticePending_69B58C
	timeout := &legacyAddressableWords.wolTimeoutNoticePending_69B590
	pending := func() [2]uint32 { return [2]uint32{*kick, *timeout} }

	for index, tc := range cases {
		if tc.Route == "beginQuit" || tc.Route == "quit" {
			continue
		}
		t.Run(tc.Catalog+"/"+tc.Name+"/"+strconv.Itoa(index), func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			*kick, *timeout = tc.Pending[0], tc.Pending[1]
			Nox_client_isConnected = func() bool { return tc.Connected }

			windows := gui.NewHigh(nil)
			t.Cleanup(windows.DestroyAll)
			t.Cleanup(func() { BindLobbyBrowser_69B518(nil, nil) })
			var browser, info *gui.Window
			if tc.Browser {
				// A hidden but still live browser also receives packet notices.
				browser = windows.NewWindowRaw(nil, gui.StatusHidden, 0, 0, 80, 60, nil)
				info = windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 30, 20, nil)
			}
			BindLobbyBrowser_69B518(browser, info)
			var got []disconnectNoticeEvent
			OpenModalDialogWithText_449A10 = func(owner *gui.Window, title, text *string, flags gui.DialogFlags, confirm, cancel func()) {
				if tc.Route == "connect" && windows.StackHead() == info {
					t.Error("connection details were still on the stack when opening the prompt")
				}
				if (owner != nil && owner != browser) || confirm != nil || cancel != nil {
					t.Error("unexpected owner or action callback")
				}
				got = append(got, disconnectNoticeEvent{
					Kind: "dialog", Owner: owner != nil, Title: title, Text: text, Word: int(flags),
					Pending: pending(), RNG: world.Rand.Logic.Index(),
				})
			}
			SetModalDialogFont_44A360 = func(size int) {
				got = append(got, disconnectNoticeEvent{Kind: "font", Word: size, Pending: pending(), RNG: world.Rand.Logic.Index()})
			}
			switch tc.Route {
			case "kick", "timeout":
				op := netmsg.MSG_KICK_NOTIFICATION
				if tc.Route == "timeout" {
					op = netmsg.MSG_TIMEOUT_NOTIFICATION
				}
				packet := []byte{byte(op), 0x9a}
				originalPacket := bytes.Clone(packet)
				size := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet)
				if size != tc.Consumed || !bytes.Equal(packet, originalPacket) {
					t.Errorf("consumed %d, want %d, packet %x", size, tc.Consumed, packet)
				}
			case "browser":
				ShowPendingWOLDisconnectNotice_43806B()
			case "connect":
				if info.StackPush() != 0 || windows.StackHead() != info {
					t.Fatal("cannot open connection details")
				}
				ShowWOLConnectingDialog_43B630()
			default:
				t.Fatalf("unknown route %q", tc.Route)
			}
			// The native browser also installs its poll and restores the modal.
			want := slices.DeleteFunc(slices.Clone(tc.Events), func(event disconnectNoticeEvent) bool {
				return event.Kind != "dialog" && event.Kind != "font"
			})
			if !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
				t.Errorf("dialog trace %+v, want %+v", got, want)
			}
			if pending() != tc.After || world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != otherRNG {
				t.Errorf("pending %v and logic RNG %d, want %v and %d with the other stream unchanged", pending(), world.Rand.Logic.Index(), tc.After, tc.NextRNG)
			}
		})
	}
}

func TestLobbyBrowserBindingSurvivesOldWindowCleanup(t *testing.T) {
	previousRoot, previousInfo := wolWindowStorage.root, wolWindowStorage.serverInfo
	t.Cleanup(func() { wolWindowStorage.root, wolWindowStorage.serverInfo = previousRoot, previousInfo })
	windows := gui.New(nil)
	t.Cleanup(windows.DestroyAll)
	old := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 30, nil)
	next := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 30, nil)
	info := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	BindLobbyBrowser_69B518(old, nil)
	old.Destroy()
	if LobbyBrowserWindow_69B518() != nil {
		t.Fatal("scheduled destruction left a live browser")
	}
	BindLobbyBrowser_69B518(next, info)
	windows.FreeDestroyed()
	if LobbyBrowserWindow_69B518() != next || LobbyServerInfoWindow_69B52C() != info {
		t.Fatal("old browser cleanup cleared the current browser")
	}
	next.Destroy()
	windows.FreeDestroyed()
	if LobbyBrowserWindow_69B518() != nil || LobbyServerInfoWindow_69B52C() != nil {
		t.Fatal("browser cleanup left the root or details published")
	}
}
