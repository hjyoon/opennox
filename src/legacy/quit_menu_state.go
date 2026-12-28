package legacy

import (
	"image"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const escapeMenuStringsFile = `C:\NoxPost\src\client\Gui\guiquit.c`

var escapeMenuWindow_69DF34 *gui.Window // GAME.EXE 0x446360 reads the escape menu window.

func SetEscapeMenuWindow_69DF34(win *gui.Window) {
	escapeMenuWindow_69DF34 = win
	win.AddCleanup(func() {
		if escapeMenuWindow_69DF34 == win {
			escapeMenuWindow_69DF34 = nil
		}
	})
}

func EscapeMenuVisible_446360() int {
	if win := escapeMenuWindow_69DF34; win != nil {
		return int((^uint32(windowFlags46ADA0(win)) >> 4) & 1)
	}
	return 0
}

// canAutoSaveFromEscapeMenu_445A81 is the player predicate in the original
// AutoSave button branch. Go also handles an unavailable local drawable.
func canAutoSaveFromEscapeMenu_445A81() bool {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	return local != nil && !local.ObjFlags.Has(object.FlagDead)
}

func setEscapeMenuText(win *gui.Window, id strman.ID) {
	text := GetServer().S().Strings().GetStringInFile(id, escapeMenuStringsFile)
	win.DispatchWindowMessage(&gui.StaticTextSetText{Str: text})
}

func showEscapeSolo(menu *gui.Window) {
	setEscapeMenuText(menu.ChildByID(9003), "SoloSaveLabel")
	for _, id := range [...]uint{9001, 9002} {
		menu.ChildByID(id).Show()
	}
	for _, id := range [...]uint{9007, 9008, 9009} {
		menu.ChildByID(id).Hide()
	}
	if vote := menu.ChildByID(9009); vote != nil {
		p := vote.Offs()
		menu.ChildByID(9004).SetPos(image.Pt(int(int32(p.X)), int(int32(p.Y))))
	}
	SetCoopPaused_413A00(1)
	menu.SetSize(image.Pt(220, 285))
}

func showEscapeMultiplayer(menu *gui.Window) {
	setEscapeMenuText(menu.ChildByID(9003), "MultiplayerSaveLabel")
	for _, id := range [...]uint{9001, 9002} {
		menu.ChildByID(id).Hide()
	}
	observer := menu.ChildByID(9007)
	observer.Show()
	observer.SetEnabled(true)
	menu.ChildByID(9008).Show()

	if vote := menu.ChildByID(9009); vote != nil {
		vote.Show()
		setEscapeMenuText(vote, "Vote")
		vote.SetEnabled(!noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) && uint8(GetServer().S().Teams.Count()) != 0)
		p := vote.Offs()
		menu.ChildByID(9004).SetPos(image.Pt(int(int32(p.X)), int(int32(p.Y)+45)))
	}

	menu.SetSize(image.Pt(220, 330))
	if noxflags.HasGame(noxflags.GameModeQuest) {
		observer.SetEnabled(false)
		menu.ChildByID(9003).SetEnabled(false)
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		observer.SetEnabled(false)
		menu.ChildByID(9005).SetEnabled(false)
		menu.ChildByID(9003).SetEnabled(false)
	}
}

func HideEscapeMenu_445C20() {
	if windowFlags46ADA0(escapeMenuWindow_69DF34)&int32(gui.StatusHidden) == 0 {
		ToggleEscapeMenu_445C40()
	}
}

func ToggleEscapeMenu_445C40() {
	menu := escapeMenuWindow_69DF34
	if menu == nil {
		return
	}
	if !menu.GetFlags().IsHidden() {
		menu.GUI().Focus(nil)
		menu.Capture(false)
		menu.Hide()
		menu.Flags &^= gui.StatusEnabled
		SetCoopPaused_413A00(0)
		return
	}
	if local := AsDrawableP(*memmap.PtrPtr(0x852978, 8)); local != nil && noxflags.HasGame(noxflags.GameModeCoop) {
		switch local.AnimationState {
		case 1, 2, 51:
			return
		}
	}
	if BookRewardActive_45D9B0() == 1 || checkPauseNative413A50() == 1 {
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	menu.ShowModal()
	menu.Flags |= gui.StatusEnabled
	menu.Capture(true)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		showEscapeSolo(menu)
	} else {
		showEscapeMultiplayer(menu)
	}
}
