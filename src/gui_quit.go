package opennox

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
)

// GAME.EXE VA 0x445790, PE32 file offset 0x045790.
func loadEscapeMenu_445790() int {
	win := newWindowFromFile(noxClient.GUI, "QuitMenu.wnd", legacy.EscapeMenuButton)
	if win == nil {
		return 0
	}
	legacy.SetEscapeMenuWindow_69DF34(win)
	win.SetAllFuncs(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(1)
	}, func(win *gui.Window, draw *gui.WindowData) int {
		pos := win.GlobalPos()
		sz := win.Size()
		noxClient.r.DrawRectFilledAlpha(pos.X, pos.Y, sz.X, sz.Y)
		return 1
	}, nil)
	sz := win.Size()
	win.DrawData().SetBackgroundColor(nox_color_black_2650656)
	defaultY := win.Offs().Y
	layout := func(_, canvas image.Point) {
		y := defaultY
		if canvas.Y > 768 {
			y = (canvas.Y - sz.Y - canvas.Y/3) / 2
		}
		win.SetPos(image.Pt((canvas.X-sz.X)/2, y))
	}
	layout(image.Point{}, videoCanvasSize())
	win.OnCanvasResize(layout)
	legacy.ToggleEscapeMenu_445C40()
	serverQuitPendingAcks_69DF2C = 0
	quitStartFrame_69DF3C = 0
	return 1
}

func setInventoryExperience_467440(experience int) {
	*memmap.PtrUint32(0x5D4594, legacy.InventoryExperienceOffset_6D7C24) = uint32(experience)
}

func serverQuitPendingAckCount(players int, dedicated bool) int {
	if dedicated {
		// Dedicated servers have no local host player to exclude.
		return players
	}
	return players - 1
}

func startShutdown_446190() {
	s := noxServer
	shutdownRequested_69DF38 = false
	if noxflags.HasGame(noxflags.GameHost) {
		str := strMan.GetStringInFile("ServerManualShutdown", "guiquit.c")
		netstr.Log.Println(str)
	}
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
		noxClient.returnToWestwoodLogin_43C260()
		changeWOLState_41E300(9)
		legacy.MarkWOLConnectionLost_44B000()
	} else if s.questModeSelected_4D6F50() {
		if soloQuestSelected_4D6F30() {
			noxClient.returnToMainMenu_43C2F0()
		}
		legacy.RestoreQuestServerAccess_4D70B0()
		setSoloQuestSelection_4D6F40(false)
		setSoloQuestMenuRequest_4D6F90(0)
	}
	if quitStartFrame_69DF3C == 0 {
		serverQuitPendingAcks_69DF2C = 0
		quitStartFrame_69DF3C = noxServer.Frame()
		if noxflags.HasGame(noxflags.GameHost) {
			if legacy.ConnectionMode_43AF70() == 1 && noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
				clearLegacyInputSlotFrame_416170(inputSlotWOLStatsReport)
			}
			legacy.ClearQuestPlayerIdentities_509CB0()
		}
		if noxflags.HasGame(noxflags.GameHost) {
			serverQuitPendingAcks_69DF2C = serverQuitPendingAckCount(s.Players.Count(), isDedicatedServer)
			setInventoryExperience_467440(0)
			if serverQuitPendingAcks_69DF2C > 0 {
				s.NetSendServerQuit()
				if !isDedicatedServer {
					shutdownMessage := strMan.GetStringInFile("ShuttingDown", "C:\\NoxPost\\src\\client\\Gui\\guiquit.c")
					waitTitle := strMan.GetStringInFile("Wolchat.c:PleaseWait", "C:\\NoxPost\\src\\client\\Gui\\guiquit.c")
					NewDialogWindow(nil, waitTitle, shutdownMessage, 0, nil, nil)
					setModalDialogFont_44A360(1)
				}
				goto checkWOLLobbyShutdown
			}
		} else if !noxflags.HasGame(noxflags.GameOnline) {
			goto checkWOLLobbyShutdown
		}
		finishShutdown_446380()
	}
checkWOLLobbyShutdown:
	if legacy.InternetGameFlag_85B7B0() != 0 {
		if legacy.WOLState_41E2F0() == 9 {
			legacy.ClearWOLGameRecords_41F4B0()
			legacy.ClearWOLChannelEntries_41EC30()
			legacy.FreeMOTD_446490(0)
			legacy.MarkWOLConnectionLost_44B000()
		}
	}
}

func finishShutdown_446380() {
	dismissActiveDialog_44A400()
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) && !soloQuestSelected_4D6F30() {
		legacy.WriteClientPlayerSave_41CEE0(unsafe.Pointer(clientCurSave()), 1)
	}
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(1)
	nox_game_exit_xxx2()
	clearQuitStartFrame_446060()
}

func loadCoopAutosave_445B40() int {
	setCoopPaused_413A00(0)
	if clientLoadCoopGame(common.SaveAuto) {
		return 1
	}
	str := strMan.GetStringInFile("GUISave.c:SaveErrorTitle", "guiquit.c")
	NewDialogWindow(nil, str, str, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
	return 1
}
