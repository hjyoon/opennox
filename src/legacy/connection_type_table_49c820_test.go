package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestConnectionTypeTable49C820UsesPackedPointerSlots(t *testing.T) {
	InitBlobData()

	const (
		tableBase = uintptr(0x587000)
		tableOff  = uintptr(164928)
	)
	wantPacked := []byte{
		0x50, 0xf4, 0x5a, 0x00,
		0x60, 0xf4, 0x5a, 0x00,
		0x70, 0xf4, 0x5a, 0x00,
		0x80, 0xf4, 0x5a, 0x00,
	}
	if got := memmap.Slice(tableBase, tableOff)[:len(wantPacked)]; unsafe.Sizeof(uintptr(0)) > 4 && !bytes.Equal(got, wantPacked) {
		t.Fatalf("packed PE32 connection-type table = %x, want %x", got, wantPacked)
	}

	want := []string{
		"general.c:T1",
		"general.c:Cable",
		"general.c:ISDN",
		"general.c:Modem",
	}
	for i, expected := range want {
		off := tableOff + 4*uintptr(i)
		ptr := *memmap.PtrPtr(tableBase, off)
		if ptr == nil {
			t.Fatalf("connection type %d pointer at offset %d is nil", i, off)
		}
		if got := GoStringP(ptr); got != expected {
			t.Fatalf("connection type %d = %q, want %q", i, got, expected)
		}
	}
}

func TestConnectionTypeAcceptRestoresOptionsBeforeReadingSelection49CA60(t *testing.T) {
	InitBlobData()
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	previousClient := GetClient
	previousOptions, previousDialog := serverWindows.options, gameSetupWindows.connectionDialog_7131E8
	previousFlags := noxflags.GetGame()
	previousConnection, previousRate := ServerConnectionType_5D53A0(), serverUpdateRate_40A6C0()
	t.Cleanup(func() {
		GetClient = previousClient
		serverWindows.options, gameSetupWindows.connectionDialog_7131E8 = previousOptions, previousDialog
		SetServerConnectionType_5D53A0(previousConnection)
		*memmap.PtrInt32(0x587000, serverUpdateRateOffset_588278) = previousRate
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
	noxflags.UnsetGame(noxflags.GameModeChat | noxflags.GameInitialMapLoaded)
	SetServerConnectionType_5D53A0(0)

	options := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 100, 100, nil)
	serverWindows.options = options
	dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 50, 50, nil)
	storeGUIWindowReference(&gameSetupWindows.connectionDialog_7131E8, dialog)
	dialog.StackPush()
	dialog.Capture(true)
	list := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 40, 30, nil)
	list.SetID(gameConnectionTypeListID)
	list.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == gui.EventListGetSelection {
			if options.GetFlags().IsHidden() || g.Captured() != nil || ServerConnectionType_5D53A0() != 0 {
				t.Error("server options, capture or connection changed in the wrong order")
			}
			return gui.RawEventResp(3)
		}
		return nil
	})
	ok := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 30, 20, 10, nil)
	ok.SetID(gameConnectionTypeAcceptID)
	gameConnectionTypeEvent_49CA60(dialog, gui.AsWindowPointerEvent(gui.EventControlActivated, ok.C(), 0))
	if ServerConnectionType_5D53A0() != 4 || serverUpdateRate_40A6C0() != 3 || gameSetupWindows.connectionDialog_7131E8 != nil {
		t.Fatal("Modem selection did not apply its rate and clear the dialog owner")
	}
}
