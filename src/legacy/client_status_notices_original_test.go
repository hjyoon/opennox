package legacy

import (
	"bytes"
	"os"
	"os/exec"
	"slices"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type statusNoticeHUDSlot struct {
	Index, Expires uint32
	Text           string
}

type statusNoticeDialog struct {
	Title, Text string
	Flags       gui.DialogFlags
}

type originalClientStatusNotice struct {
	Name, Catalog                        string
	Packet                               []byte
	Seed, NextRNG, Clocks                int
	Frame, StartSlot, EndSlot            uint32
	Flags                                noxflags.GameFlag
	PlayState                            *int
	Connected                            *bool
	OptionsOpen                          bool
	PendingRules, PendingName, Acquired  uint32
	AfterRules, AfterName, AfterAcquired uint32
	Timer                                uint32
	Deadline                             uint64
	PriorMask                            byte
	Live, Options, Snapshot              []byte
	Console                              []resultNoticeConsoleLine
	HUD                                  []statusNoticeHUDSlot
	Audio                                [][3]int
	Dialog                               []statusNoticeDialog
	SpellTitles                          []int
}

func TestClientStatusNoticesAgainstGAMEEXE(t *testing.T) {
	const child = "OPENNOX_TEST_CLIENT_STATUS_NOTICES"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientStatusNoticesAgainstGAMEEXE$", "-test.count=1", "-test.timeout=40s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated client status notices: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	catalogs, cases := loadOriginalScreenCatalogs[originalClientStatusNotice](t, "client_status_notices_original.json", 110)
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	rosterGUI := gui.NewHigh(nil)
	t.Cleanup(rosterGUI.DestroyAll)
	GetClient = func() Client {
		return clientMeterWindowTestClient{front: &client.Client{GUI: rosterGUI, Server: world}}
	}
	GetServer = func() Server { return clientInformTestServer{core: world} }

	optionsWindow := rosterGUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 1, 1, nil)
	rosterGUI.NewWindowRaw(optionsWindow, gui.StatusEnabled, 0, 0, 1, 1, nil).SetID(10122)
	team := world.Teams.Create(7)
	team.SetNameAndMode_418800("Harbor", 0)
	player := world.Players.ResetInd(3)
	player.NetCodeVal = 0xf1234567
	player.SetName("Rin 바다")
	SetLocalClientPlayer_853BB0(player)
	Set_nox_server_sanctuaryHelp_54276(0)
	gameFPSHook = func() uint32 { return 30 }
	otherRNG := world.Rand.Other.Index()
	live := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	options := clientSettingsRecordBytes(server.GameSettingsOptionsRecordIndex)
	snapshot := memmap.Slice(0x5D4594, clientPreviousGameSettingsOffset_6F97D8)[:server.SettingsRecordSizePE32]
	deadlineLow := memmap.PtrUint32(0x5D4594, MatchTimerDeadlineMillisOffset_5D5320)
	deadlineHigh := memmap.PtrUint32(0x5D4594, matchTimerDeadlineMillisHighOffset_5D5324)

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.RefreshLocalizedText()
			world.Rand.Logic.Reset(tc.Seed)
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			// The original admits settings and informs in different connection states.
			Nox_client_isConnected = func() bool { return tc.Connected == nil || *tc.Connected }
			GameGetPlayState = func() int {
				if tc.PlayState != nil {
					return *tc.PlayState
				}
				return 3
			}
			frame := tc.Frame
			if frame == 0 {
				frame = 37
			}
			gameFrameHook = func() uint32 { return frame }

			legacyWords.clientGameSettingsChanged_6F9814 = legacyUint32(tc.PendingRules)
			legacyWords.clientNameChangeNoticePending_6F9854 = legacyUint32(tc.PendingName)
			settingsAcquiredNative4169D0(int32(tc.Acquired))
			serverWindows.options = nil
			if tc.OptionsOpen {
				serverWindows.options = optionsWindow
			}
			clear(live)
			clear(options)
			copy(live, "start.mapOld Room")
			copy(options, "rules.mapOther Room")
			copy(snapshot, live)
			snapshot[server.SettingsSpellMaskOffset] = tc.PriorMask
			*deadlineLow, *deadlineHigh = 0x23456789, 1
			*memmap.PtrUint32(0x587000, MatchTimerEnabledOffset_588234) = 0

			clientItemStorageNative.newestCenterMessageSlot_69DF1C = tc.StartSlot
			for index := uint32(0); index < centerMessageSlotCount; index++ {
				*centerMessageSlotAt_69D790(centerMessageMemory, index) = centerMessageSlot{}
			}
			printer := new(resultNoticeTestPrinter)
			cn := console.New(printer)
			GetConsole = func() *console.Console { return cn }
			var audio [][3]int
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				audio = append(audio, [3]int{int(id), volume, len(printer.lines)})
			}
			var dialog []statusNoticeDialog
			OpenModalDialog_449A10 = func(owner *gui.Window, title, text string, flags gui.DialogFlags, confirm, cancel func()) {
				if owner != nil || confirm != nil || cancel != nil {
					t.Error("unexpected owner or action callback for class notice")
				}
				dialog = append(dialog, statusNoticeDialog{Title: title, Text: text, Flags: flags})
			}
			var spellTitles []int
			Nox_xxx_spellTitle_424930 = func(id int) (string, bool) {
				spellTitles = append(spellTitles, id)
				return "Spark", true
			}
			clocks := 0
			PlatformTicks = func() uint64 {
				clocks++
				return 0x10000076d
			}

			packet := bytes.Clone(tc.Packet)
			op := netmsg.Op(packet[0])
			if size := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet); size != len(tc.Packet) || !bytes.Equal(packet, tc.Packet) {
				t.Errorf("consumed %d/%d with packet %x", size, len(tc.Packet), packet)
			}
			if !slices.Equal(printer.lines, tc.Console) || !slices.Equal(audio, tc.Audio) || !slices.Equal(dialog, tc.Dialog) {
				t.Errorf("console %v, sound %v, dialog %v; want %v, %v, %v", printer.lines, audio, dialog, tc.Console, tc.Audio, tc.Dialog)
			}
			for _, want := range tc.HUD {
				slot := centerMessageSlotAt_69D790(centerMessageMemory, want.Index)
				if got := alloc.GoString16S(slot.text[:]); got != want.Text || slot.expirationFrame != want.Expires {
					t.Errorf("HUD slot %d = %q/%d, want %q/%d", want.Index, got, slot.expirationFrame, want.Text, want.Expires)
				}
			}
			if got := clientItemStorageNative.newestCenterMessageSlot_69DF1C; got != tc.EndSlot {
				t.Errorf("HUD cursor = %d, want %d", got, tc.EndSlot)
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != otherRNG {
				t.Errorf("logic RNG = %d, want %d with the other stream unchanged", world.Rand.Logic.Index(), tc.NextRNG)
			}
			if !slices.Equal(spellTitles, tc.SpellTitles) || clocks != tc.Clocks {
				t.Errorf("title lookups %v, ticks calls %d; want %v, %d", spellTitles, clocks, tc.SpellTitles, tc.Clocks)
			}
			if op == netmsg.MSG_INFORM {
				return
			}
			if !bytes.Equal(live, tc.Live) || !bytes.Equal(options, tc.Options) || !bytes.Equal(snapshot, tc.Snapshot) {
				t.Errorf("rules record %x/%x/%x; want %x/%x/%x", live, options, snapshot, tc.Live, tc.Options, tc.Snapshot)
			}
			rules, name := uint32(legacyWords.clientGameSettingsChanged_6F9814), uint32(legacyWords.clientNameChangeNoticePending_6F9854)
			if acquired := uint32(clientGameSettingsAcquired_4169C0()); rules != tc.AfterRules || name != tc.AfterName || acquired != tc.AfterAcquired {
				t.Errorf("rules change %d, name change %d, acquired %d; want %d, %d, %d", rules, name, acquired, tc.AfterRules, tc.AfterName, tc.AfterAcquired)
			}
			if deadline, enabled := uint64(*deadlineHigh)<<32|uint64(*deadlineLow), uint32(matchTimerEnabledNative_40A220()); deadline != tc.Deadline || enabled != tc.Timer {
				t.Errorf("timer enabled %d, deadline %#x; want %d, %#x", enabled, deadline, tc.Timer, tc.Deadline)
			}
		})
	}
}
