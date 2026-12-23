package opennox

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/dialog"
	"github.com/opennox/opennox/v1/server"
)

func TestNPCDialogLocalizedRoute479D30(t *testing.T) {
	data, err := os.ReadFile("testdata/localized_dialog_routes_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256          string
		EmptyVoiceRecordsDistinct bool
		Catalogs                  map[string][]byte
		NPC                       []struct {
			Catalog, Key, Request string
			Seed, NextRNG         int
			Flags                 byte
			Rows, Buttons         []string
			Voice                 *string
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.NPC) != 18 {
		t.Fatal("expected 18 captured GAME.EXE dialog opens")
	}
	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	catalogFile := filepath.Join(t.TempDir(), "dialog.csf")
	for name, payload := range original.Catalogs {
		if err := os.WriteFile(catalogFile, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = strman.New()
		if err := catalogs[name].ReadCSF(catalogFile); err != nil {
			t.Fatal(err)
		}
	}

	render, g := newNPCDialogTestGUI(t)
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldClient, oldHUD, oldAudio := noxClient, renderGUIEnabled_59ABBC, legacy.Dialogs
	oldWindow, oldImage := legacy.Nox_new_window_from_file, legacy.Nox_xxx_gLoadImg
	oldPlayer := legacy.LocalClientPlayer_853BB0()
	file := memmap.PtrPtr(0x5D4594, legacy.NPCDialogVoiceFileOffset_6E4A44)
	npcSound := memmap.PtrUint32(0x5D4594, npcDialogSoundIDOffset_6E6A5C)
	savedHUD := memmap.PtrUint32(0x587000, npcDialogSavedHUDOffset_5AC75C)
	oldConnected, oldFile, oldSound, oldSavedHUD := legacy.ClientConnectionWord_43C700(), *file, *npcSound, *savedHUD
	t.Cleanup(func() {
		noxClient, renderGUIEnabled_59ABBC, legacy.Dialogs = oldClient, oldHUD, oldAudio
		legacy.Nox_new_window_from_file, legacy.Nox_xxx_gLoadImg = oldWindow, oldImage
		legacy.SetLocalClientPlayer_853BB0(oldPlayer)
		legacy.SwapClientConnectionWord_69B828(oldConnected)
		*file, *npcSound, *savedHUD = oldFile, oldSound, oldSavedHUD
	})
	noxClient = &Client{Client: &client.Client{Server: world, GUI: g}, r: &NoxRender{NoxRender: render}}
	legacy.SetLocalClientPlayer_853BB0(nil)
	legacy.SwapClientConnectionWord_69B828(1)
	enabled := uint32(1)
	legacy.Dialogs = dialog.NewDialog("dialog", &enabled, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil)
	legacy.Nox_xxx_gLoadImg = func(string) *noxrender.Image { return nil }
	legacy.Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
		if name != "Dialog.wnd" {
			t.Fatalf("opened %q", name)
		}
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 172, proc)
		for id := uint(3901); id <= 3910; id++ {
			win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 220, 80, nil)
			win.SetID(id)
			if id == gui.NPCDialogTextListID {
				win.WidgetData = (&gui.ScrollListBoxData{Capacity: 14}).CWidgetData()
			}
			if id == 3904 {
				g.NewWindowRaw(win, gui.StatusEnabled, 0, 0, 16, 16, nil)
			}
		}
		return root
	}
	if legacy.CreateNPCDialogWindow_4799A0() != 1 {
		t.Fatal("creating NPC dialog")
	}
	t.Cleanup(legacy.DestroyNPCDialogWindow_479D10)

	var rows, buttons []string
	root := legacy.NPCDialogWindow_6E6A58()
	root.ChildByID(gui.NPCDialogTextListID).SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if row, ok := event.(*WindowListAddText); ok {
			rows = append(rows, alloc.GoString16(row.cstr))
		}
		return nil
	})
	root.ChildByID(gui.NPCDialogDoneButtonID).SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if label, ok := event.(*gui.StaticTextSetText); ok {
			buttons = append(buttons, label.Str)
		}
		return nil
	})
	other := world.Rand.Other.Index()
	emptyVoices := make(map[string]*byte)
	for _, tc := range original.NPC {
		t.Run(fmt.Sprintf("%s/%q/%d/%d", tc.Catalog, tc.Key, tc.Seed, tc.Flags), func(t *testing.T) {
			rows, buttons = nil, nil
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			legacy.Dialogs.QueueDialogFile_44D900("PreviousVoice", 81)
			renderGUIEnabled_59ABBC = true
			packet := [135]byte{byte(netmsg.MSG_DIALOG), 3}
			copy(packet[2:34], tc.Key)
			copy(packet[102:134], "TestPortrait")
			binary.LittleEndian.PutUint32(packet[98:102], 55)
			packet[134] = tc.Flags
			if got := receiveClientDialogPacket_48EA70(packet[:]); got != len(packet) {
				t.Fatalf("dialog packet consumed %d of %d bytes", got, len(packet))
			}
			defer receiveClientDialogPacket_48EA70([]byte{byte(netmsg.MSG_DIALOG), 4})
			voice := (*byte)(*file)
			var expectedVoice string
			if tc.Voice != nil {
				expectedVoice = *tc.Voice
			}
			if got := alloc.GoString(voice); (voice == nil) != (tc.Voice == nil) || got != expectedVoice {
				t.Errorf("body voice = %q (present %t), want %q (present %t)", got, voice != nil, expectedVoice, tc.Voice != nil)
			}
			if tc.Voice != nil && *tc.Voice == "" {
				emptyVoices[tc.Key] = voice
			}
			if !slices.Equal(rows, tc.Rows) || !slices.Equal(buttons, tc.Buttons) {
				t.Errorf("rows and buttons = %q, %q, want %q, %q", rows, buttons, tc.Rows, tc.Buttons)
			}
			if request := legacy.Dialogs.RequestedFile(); request != tc.Request {
				t.Errorf("queued voice = %q, want %q", request, tc.Request)
			}
			if index := world.Rand.Logic.Index(); index != tc.NextRNG || world.Rand.Other.Index() != other {
				t.Errorf("RNG after dialog = %d, want %d with the other stream unchanged", index, tc.NextRNG)
			}
		})
	}
	if first, second := emptyVoices["Routes:EmptyVoice"], emptyVoices["Routes:EmptyVoiceOther"]; (first != second) != original.EmptyVoiceRecordsDistinct {
		t.Errorf("empty filename reference distinctness = %t, want %t", first != second, original.EmptyVoiceRecordsDistinct)
	}
}
