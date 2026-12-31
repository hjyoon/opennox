package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestItemAmountSelectsButtonBeforeSound_4C01F1(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 22, 9, 160, 64, nil)
	if root.StackPush() != 0 {
		t.Fatal("could not put item amount window on the dialog stack")
	}
	button := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	button.SetID(3604)
	text := alloc.InternCString16("-1")
	input := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() == 16386 {
			return gui.RawEventResp(uintptr(unsafe.Pointer(text)))
		}
		return nil
	})
	input.DrawData().Style = gui.StyleStaticText
	oldDialog, oldSound := itemAmountDialog, ClientPlaySoundSpecial
	t.Cleanup(func() { itemAmountDialog, ClientPlaySoundSpecial = oldDialog, oldSound })
	itemAmountDialog.root, itemAmountDialog.amountInput, itemAmountDialog.drawable = root, input, nil
	itemAmountDialog.active, itemAmountDialog.maxAmount = true, 8
	clicked, accepted := false, false
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		if id != 766 || volume != 100 {
			t.Fatalf("unexpected sound %d at volume %d", id, volume)
		}
		clicked = true
		button.SetID(3605)
	}
	itemAmountDialog.accept = itemAmountAction{run: func(_ *ntype.Point32, _, _, amount, _ uint32) {
		if !clicked || amount != 8 {
			t.Fatalf("confirm after sound = %t, clamped amount = %d", clicked, amount)
		}
		accepted = true
	}}
	itemAmountDialog.cancel = itemAmountAction{run: func(_ *ntype.Point32, _, _, _, _ uint32) {
		t.Fatal("item amount reread the button ID after the sound callback")
	}}
	HandleItemAmountButton_4C01C0(root, 16391, button, 0)
	if !accepted || itemAmountDialog.active {
		t.Fatalf("confirm ran = %t, dialog still active = %t", accepted, itemAmountDialog.active)
	}
}
