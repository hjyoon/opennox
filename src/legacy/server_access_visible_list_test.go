package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClosedGameDeleteFollowsVisibleAccessList(t *testing.T) {
	useServerOptionEditTestStrings(t, strman.New())
	previousWindow, previousQuest := *serverAccessWindows, SoloQuestSelectionWord_4D6F30
	previousClient, previousSound := GetClient, ClientPlaySoundSpecial
	t.Cleanup(func() {
		*serverAccessWindows, SoloQuestSelectionWord_4D6F30 = previousWindow, previousQuest
		GetClient, ClientPlaySoundSpecial = previousClient, previousSound
	})
	SoloQuestSelectionWord_4D6F30 = func() int { return 0 }
	ClientPlaySoundSpecial = nil
	if !noxflags.HasGame(noxflags.GameHost) {
		noxflags.SetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.UnsetGame(noxflags.GameHost) })
	}

	settings := PublishedServerSettings_416640()
	previousSettings := *settings
	t.Cleanup(func() { *settings = previousSettings })
	settings.AccessFlags = server.ServerClosed
	settings.DisplayModeAndFlags = 0
	settings.RestrictedPingMin, settings.RestrictedPingMax = [2]byte{0xff, 0xff}, [2]byte{0xff, 0xff}
	settings.JoinPassword = [9]uint16{}

	heads, freeHeads := alloc.MakeHigh([]accessListNode416720{}, 2)
	t.Cleanup(freeHeads)
	accessListNativeClear416720(&heads[0])
	accessListNativeClear416720(&heads[1])
	pop := pushAccessListNativeHooks416720(&accessListNativeHooks416720{
		Allowed: &heads[0], Banned: &heads[1],
		Allocate: accessListNativeFixtureAlloc416720, Free: accessListNativeFixtureFree416720,
	})
	t.Cleanup(func() {
		for firstAllowedUser_4168E0() != nil {
			removeAllowedUserAt_416860(0)
		}
		for firstBannedUser_416900() != nil {
			removeBannedUserAt_416820(0)
		}
		pop()
	})

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 240, 270, serverAccessEvent)
	newControl := func(id uint, flags gui.StatusFlags) *gui.Window {
		control := g.NewWindowRaw(root, flags, 0, 0, 10, 10, nil)
		control.SetID(id)
		return control
	}
	newList := func(id uint, flags gui.StatusFlags) *gui.Window {
		list := gui.NewScrollListBoxRaw(g, root, flags, 125, 200, 77, 50,
			&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{Capacity: 4, LineHeight: 10})
		if list == nil {
			t.Fatal("could not create the Access list")
		}
		list.SetID(id)
		return list
	}
	allowed := newList(10109, gui.StatusEnabled|gui.StatusHidden)
	banned := newList(10105, gui.StatusEnabled)
	allowedRadio, bannedRadio := newControl(10206, gui.StatusEnabled), newControl(10207, gui.StatusEnabled)
	remove := newControl(10113, gui.StatusEnabled)
	*serverAccessWindows = serverAccessWindowState{
		root: root, closedCheckbox_6D39A4: newControl(10102, gui.StatusEnabled),
		allowedUsers_6D39B0: allowed, bannedUsers_6D39AC: banned,
		accessNameEntry_6D39B8: newControl(10111, 0), removeUserButton_6D39C0: remove,
	}
	initializeServerAccessSettings_454740()
	addAllowedUser_4168A0(unsafe.Pointer(alloc.InternCString16("Allowed Player")))
	addServerBan_416770(0, unsafe.Pointer(alloc.InternCString16("Banned Player")), nil)

	activate := func(control *gui.Window) {
		root.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventControlActivated, control.C(), 0))
	}
	selectFirst := func(list *gui.Window) {
		list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
	}
	checkVisible := func(wantAllowed bool) {
		t.Helper()
		wantOwner := banned
		if wantAllowed {
			wantOwner = allowed
		}
		if allowed.Flags.IsHidden() == wantAllowed || banned.Flags.IsHidden() != wantAllowed ||
			(allowedRadio.DrawData().StateFlags&4 != 0) != wantAllowed ||
			(bannedRadio.DrawData().StateFlags&4 != 0) == wantAllowed ||
			serverAccessWindows.selectedAccessList_6D39F0 != wantOwner {
			t.Fatalf("Access list visibility, radio and edit target do not agree for allowed=%t", wantAllowed)
		}
	}
	checkRemoveEnabled := func(want bool) {
		t.Helper()
		drawServerAccessTab_454A90(root, nil)
		if got := remove.Flags.Has(gui.StatusEnabled); got != want {
			t.Errorf("Del enabled = %t, want %t", got, want)
		}
	}

	checkVisible(true)
	checkRemoveEnabled(false)
	selectFirst(allowed)
	checkRemoveEnabled(true)

	activate(bannedRadio)
	checkVisible(false)
	checkRemoveEnabled(false)
	selectFirst(banned)
	checkRemoveEnabled(true)
	activate(remove)
	if firstBannedUser_416900() != nil || firstAllowedUser_4168E0() == nil {
		t.Fatal("Del in the visible Banned List did not remove only the banned player")
	}

	activate(allowedRadio)
	checkVisible(true)
	checkRemoveEnabled(true)
	activate(remove)
	if firstAllowedUser_4168E0() != nil {
		t.Fatal("Del in the visible Allowed List left the selected player")
	}
}
