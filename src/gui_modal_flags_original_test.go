package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestModalFlagsAndPointerBoundsMatchOriginal449EA0(t *testing.T) {
	var original struct {
		GameExeSHA256 string
		Viewport      [2]int
		InitialBounds [4]int
		Cases         []struct {
			Name, Op              string
			Before, Mask, Flags   uint32
			WindowBounds, Bounds  [4]int
			Visible, FinalVisible []uint
			Active                bool
			VisibilityCalls       []struct{ ID uint }
		}
		Warps []struct {
			Name                   string
			Bounds                 [4]int
			Start, Delta, Position [2]int
			Absolute               bool
		}
	}
	data, err := os.ReadFile("testdata/modal_flags_bounds_original_449ea0.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &original))
	require.Len(t, original.Cases, 16)
	require.Len(t, original.Warps, 8)
	require.Equal(t, "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a", original.GameExeSHA256)

	points := func(values [4]int) image.Rectangle {
		return image.Rectangle{Min: image.Pt(values[0], values[1]), Max: image.Pt(values[2], values[3])}
	}
	viewport := image.Pt(original.Viewport[0], original.Viewport[1])
	previousClient, previousStrings := noxClient, strMan
	previousDialog, previousOwner := activeModalDialog_69F0A4, modalDialogOwner_69F0A8
	previousFocus, previousCapture := modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0
	previousConfirm, previousCancel := modalDialogConfirm_69F0A0, modalDialogCancel_69F09C
	previousCanvas := videoCanvasSize()
	flags := memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4)
	previousFlags := *flags
	t.Cleanup(func() {
		noxClient, strMan = previousClient, previousStrings
		activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = previousDialog, previousOwner
		modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = previousFocus, previousCapture
		modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = previousConfirm, previousCancel
		setVideoCanvasSize(previousCanvas)
		*flags = previousFlags
	})
	setVideoCanvasSize(viewport)
	strMan = strman.New()
	modalDialogDismissFocus_69F0AC, modalDialogPreviousCapture_69F0B0 = nil, nil
	modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = nil, nil
	screen := seatheadless.New(viewport)
	t.Cleanup(func() { _ = screen.Close() })
	inp := input.New(slog.Default(), screen, false, 0)
	inp.SetDrawWinSize(viewport)
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	noxClient = &Client{Client: &client.Client{GUI: g, Inp: inp}}
	ids := []uint{guiDialogOKID, guiDialogCancelID, guiDialogDisconnectID, guiDialogHelpID,
		guiDialogYesID, guiDialogNoID, guiDialogTextEntry1ID, guiDialogTextEntry2ID}

	for _, tc := range original.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			dialog := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 155, nil)
			t.Cleanup(func() {
				dialog.Destroy()
				g.FreeDestroyed()
			})
			activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = dialog, nil
			dialog.SetOffs(points(tc.WindowBounds).Min)
			dialog.SetEnd(points(tc.WindowBounds).Max)
			dialog.StackPush()
			*flags = tc.Before
			for _, id := range ids {
				win := g.NewWindowRaw(dialog, gui.StatusEnabled, 0, 0, 20, 10, nil)
				win.SetID(id)
				win.SetHidden(!slices.Contains(tc.Visible, id))
			}
			noxClient.Nox_client_setCursorType(gui.CursorPickup)
			inp.SetMouseBounds(points(original.InitialBounds))

			switch tc.Op {
			case "set":
				setModalDialogFlags_449EA0(gui.DialogFlags(tc.Mask))
			case "clear":
				clearModalDialogFlags_44A200(gui.DialogFlags(tc.Mask))
			case "reuse":
				openModalDialogWithText_449A10(nil, nil, nil, gui.DialogFlags(tc.Mask), nil, nil)
			case "close":
				dismissActiveDialog_44A400()
			default:
				t.Fatal("unrecognized operation", tc.Op)
			}
			require.Equal(t, tc.Flags, *flags, "stored flags")
			require.Equal(t, tc.Active, activeModalDialog_69F0A4 != nil, "active dialog")
			if len(tc.VisibilityCalls) == len(modalDialogControls) {
				for i, call := range tc.VisibilityCalls {
					require.Equal(t, call.ID, modalDialogControls[i].id, "original control order")
				}
			}
			if tc.Active {
				require.Same(t, dialog, activeModalDialog_69F0A4)
				visible := []uint{}
				for _, id := range ids {
					if !dialog.ChildByID(id).GetFlags().IsHidden() {
						visible = append(visible, id)
					}
				}
				require.Equal(t, tc.FinalVisible, visible)
			} else {
				require.Nil(t, g.StackHead())
				require.Equal(t, gui.CursorSelect, noxClient.Cursor)
			}
			inp.ChangeMousePos(image.Pt(-16384, -16384), true)
			require.Equal(t, points(tc.Bounds).Min, inp.GetMousePos(), "lower mouse bounds")
			inp.ChangeMousePos(image.Pt(16384, 16384), true)
			require.Equal(t, points(tc.Bounds).Max, inp.GetMousePos(), "upper mouse bounds")
		})
	}
	for _, tc := range original.Warps {
		t.Run(tc.Name, func(t *testing.T) {
			inp.SetMouseBounds(image.Rect(-200, -200, 1024, 768))
			inp.ChangeMousePos(image.Pt(tc.Start[0], tc.Start[1]), true)
			inp.SetMouseBounds(points(tc.Bounds))
			inp.ChangeMousePos(image.Pt(tc.Delta[0], tc.Delta[1]), tc.Absolute)
			require.Equal(t, image.Pt(tc.Position[0], tc.Position[1]), inp.GetMousePos())
		})
	}
}
