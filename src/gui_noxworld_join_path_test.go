package opennox

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldPlayerSelectionReturnsToRetainedBrowser(t *testing.T) {
	oldClient, oldServer := noxClient, noxServer
	oldRoot, oldBrowser, oldBG := winNoxWorld, noxWorldNative, gui.MainBg
	oldState, oldSpeed := gui.AnimGlobalState(), gui.AnimSpeed
	oldGate, oldDial := legacy.Get_dword_5d4594_815044(), legacy.ClientJoinState_43AF80()
	oldCreate := legacy.Get_nox_game_createOrJoin_815048()
	oldQuest := memmap.Uint32(0x5D4594, 1556160)
	oldQuestConnection := int(memmap.Int32(0x5D4594, 1556164))
	t.Cleanup(func() {
		noxClient, noxServer = oldClient, oldServer
		winNoxWorld, noxWorldNative, gui.MainBg = oldRoot, oldBrowser, oldBG
		gui.AnimSpeed = oldSpeed
		gui.SetAnimGlobalState(oldState)
		legacy.Set_dword_5d4594_815044(oldGate)
		legacy.Set_nox_game_createOrJoin_815048(oldCreate)
		legacy.SetClientJoinState_43AF90(oldDial)
		*memmap.PtrUint32(0x5D4594, 1556160) = oldQuest
		legacy.Sub_4D6F80(oldQuestConnection)
	})
	s := server.New(slog.Default(), nil, strman.New())
	t.Cleanup(s.Close)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	noxServer = &Server{Server: s}
	noxClient = &Client{Client: &client.Client{Log: slog.Default(), Server: s, GUI: g}}
	noxClient.GameAddStateCode(client.StateServerList)
	gui.MainBg = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	gui.AnimSpeed = 1
	loading := g.NewWindowRaw(gui.MainBg, gui.StatusEnabled, 280, 220, 80, 40, nil)
	loading.SetID(99)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	info := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155, nil)
	st := &noxWorldNativeState{
		root: root, info: info,
		rows: []noxWorldServerRow{{name: "Remote Game"}}, generation: 1,
	}
	winNoxWorld, noxWorldNative = root, st
	st.startSlideIn()
	for range 24 {
		gui.AnimTick()
	}

	for _, action := range []string{"join Back", "connection Cancel", "host Back"} {
		t.Run(action, func(t *testing.T) {
			info.Show()
			st.suspendForPlayerSelection()
			if action == "host Back" {
				legacy.Set_nox_game_createOrJoin_815048(1)
			} else {
				startNoxWorldJoin()
			}
			noxClient.GameAddStateCode(client.StateClassSelect)
			picker := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 460, nil)
			pickerAnim := gui.NewAnim(picker, image.Point{}, image.Pt(0, -460), image.Pt(0, 20), image.Pt(0, -40))
			pickerAnim.StateID = client.StateClassSelect
			defer picker.Destroy()
			defer pickerAnim.Free()

			for frame := 1; frame <= 12; frame++ {
				gui.AnimTick()
				if got, want := root.Offs(), image.Pt(0, -40*frame); got != want {
					t.Fatalf("exit frame %d at %v, want %v", frame, got, want)
				}
			}
			if !root.Flags.IsHidden() || !info.Flags.IsHidden() || gui.AnimGlobalState() != gui.AnimIn {
				t.Fatal("browser must hide after its slide while the picker continues its entrance")
			}
			noxClient.GamePopState()
			// The real picker frees its animation before returning to the browser.
			pickerAnim.SetState(gui.AnimOutDone)
			loading.Show()
			if action == "connection Cancel" {
				legacy.SetClientJoinState_43AF90(3)
				noxWorldJoinDialogCancel()
			} else if noxGameShowGameSelNative() == 0 {
				t.Fatal("picker did not reopen the server list")
			}
			if winNoxWorld != root || root.Flags.IsHidden() || legacy.ClientJoinState_43AF80() != 0 || legacy.Get_dword_5d4594_815044() != 0 {
				t.Fatal("return must show the retained browser and reset the attempt")
			}
			if legacy.Get_nox_game_createOrJoin_815048() != 0 {
				t.Fatal("browser reentered in host mode after Back")
			}
			if !loading.Flags.IsHidden() {
				t.Fatal("return left the connection loading label visible")
			}
			for frame := 1; frame <= 24; frame++ {
				gui.AnimTick()
				if got, want := root.Offs(), image.Pt(0, -480+20*frame); got != want {
					t.Fatalf("return frame %d at %v, want %v", frame, got, want)
				}
			}
			if st.anim.State() != gui.AnimInDone || st.generation != 1 || len(st.rows) != 1 || st.rows[0].name != "Remote Game" {
				t.Fatal("return did not preserve the prior server list")
			}
		})
	}
}
