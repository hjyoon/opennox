package opennox

import (
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestModalDialogResource449AAEOriginalLanguagesAndFontHeight(t *testing.T) {
	for language, want := range []string{
		"dlg.wnd", "dlg.wnd", "ldlg.wnd", "dlg.wnd", "dlg.wnd",
		"dlg.wnd", "ldlg.wnd", "dlg.wnd", "ldlg.wnd",
	} {
		require.Equal(t, want, modalDialogResource_449AAE(language, 10), "language %d", language)
		require.Equal(t, "ldlg.wnd", modalDialogResource_449AAE(language, 11), "language %d", language)
	}
}

func TestModalDialog449A10DistinguishesEmptyAndMissingText(t *testing.T) {
	oldClient, oldStrings := noxClient, strMan
	oldDialog, oldOwner := activeModalDialog_69F0A4, modalDialogOwner_69F0A8
	oldFocus := modalDialogDismissFocus_69F0AC
	oldConfirm, oldCancel := modalDialogConfirm_69F0A0, modalDialogCancel_69F09C
	flags := memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4)
	oldFlags := *flags
	t.Cleanup(func() {
		noxClient, strMan = oldClient, oldStrings
		activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = oldDialog, oldOwner
		modalDialogDismissFocus_69F0AC = oldFocus
		modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = oldConfirm, oldCancel
		*flags = oldFlags
	})

	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	noxClient = &Client{Client: &client.Client{GUI: g}}
	strMan = strman.New()
	dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 48, 36, nil)
	activeModalDialog_69F0A4, modalDialogCancel_69F09C = dialog, nil
	*flags = 0

	var writes []uint
	for _, id := range []uint{guiDialogTitleID, guiDialogTextID} {
		label := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 24, 12, nil)
		label.SetID(id)
		label.SetMessageProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if set, ok := event.(*gui.StaticTextSetText); ok {
				require.Empty(t, set.Str)
				writes = append(writes, win.ID())
			}
			return nil
		})
	}

	empty := ""
	openModalDialogWithText_449A10(nil, nil, &empty, 0, nil, nil)
	require.Equal(t, []uint{guiDialogTextID}, writes)
	openModalDialogWithText_449A10(nil, &empty, nil, 0, nil, nil)
	require.Equal(t, []uint{guiDialogTextID, guiDialogTitleID}, writes)
	NewDialogWindow(nil, "", "", 0, nil, nil)
	require.Equal(t, []uint{guiDialogTextID, guiDialogTitleID}, writes)
	require.Same(t, dialog, activeModalDialog_69F0A4)
}

func TestModalDialog449CA0ReadsCallbackAfterOwnerAndCloseFlagAfterCallback(t *testing.T) {
	for _, tc := range []struct {
		name string
		id   uint
		keep bool
	}{
		{"OK keeps updated window", guiDialogOKID, true},
		{"Yes dismisses window", guiDialogYesID, false},
		{"Cancel keeps updated window", guiDialogCancelID, true},
		{"No dismisses window", guiDialogNoID, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldClient := noxClient
			oldDialog, oldOwner := activeModalDialog_69F0A4, modalDialogOwner_69F0A8
			oldFocus, oldCapture := modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0
			oldConfirm, oldCancel := modalDialogConfirm_69F0A0, modalDialogCancel_69F09C
			flags := memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4)
			oldFlags := *flags
			t.Cleanup(func() {
				noxClient = oldClient
				activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = oldDialog, oldOwner
				modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = oldFocus, oldCapture
				modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = oldConfirm, oldCancel
				*flags = oldFlags
			})

			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g}}
			owner := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 64, 48, nil)
			dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 32, 24, handleModalDialogEvent_449CA0)
			button := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 16, 12, nil)
			button.SetID(tc.id)
			require.Zero(t, dialog.StackPush())
			activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = dialog, owner
			modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = nil, nil
			*flags = uint32(gui.DialogCloseOnResponse)
			modalDialogConfirm_69F0A0 = func() { t.Fatal("called the old confirm handler") }
			modalDialogCancel_69F09C = func() { t.Fatal("called the old cancel handler") }

			choice := &WindowControlActivated{Control: button}
			var calls []string
			owner.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				if ev != choice {
					return nil
				}
				require.Nil(t, g.StackHead(), "pop before notifying the owner")
				calls = append(calls, "owner")
				respond := func() {
					calls = append(calls, "response")
					if tc.keep {
						*flags = 0
					}
				}
				switch tc.id {
				case guiDialogOKID, guiDialogYesID:
					modalDialogConfirm_69F0A0 = respond
				case guiDialogCancelID, guiDialogNoID:
					modalDialogCancel_69F09C = respond
				}
				return nil
			})

			dialog.DispatchWindowMessage(choice)
			require.Equal(t, []string{"owner", "response"}, calls)
			require.Equal(t, tc.keep, activeModalDialog_69F0A4 == dialog)
			require.Equal(t, !tc.keep, dialog.Flags.Has(gui.StatusDestroyed))
		})
	}
}
