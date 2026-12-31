package opennox

import (
	"context"
	"fmt"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/xwis"
)

func (sc *e2eScenario) scheduleSaveLoadStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-manual-save-load":
		sc.Wait(dt, "")
		sc.CheckManualSaveLoad(step.Slot, step.Name)
	case "select-manual-campaign-save":
		sc.Wait(dt, "")
		sc.SelectManualCampaignSave(step.Slot, step.Name)
	case "assert-manual-save-restored":
		sc.Wait(dt, "")
		sc.AssertManualSaveRestored(step.Name)
	case "assert-coop-autosave-selected":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertCoopAutosaveSelected(step.Map, step.Class, step.Name)
	case "wait-forced-coop-autosave":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitForcedCoopAutosave(step.Name)
	case "click-save-load":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ClickSaveLoad(step.Name)
	case "wait-player-reloaded":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitPlayerReloaded(step.Name)
	case "assert-player-moved-after-reload":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerMovedAfterReload(step.Name)
	case "assert-native-exit-save-location":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertNativeExitSaveLocation(step.Name)
	case "assert-native-exit-coop-save":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertNativeExitCoopSave(step.Name)
	default:
		return false
	}
	return true
}

func (sc *e2eScenario) scheduleMultiplayerStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-multiplayer-chat":
		sc.Wait(dt, "")
		sc.CheckMultiplayerChat(step.Role, step.Name)
	case "check-multiplayer-chat-exchange":
		sc.Wait(dt, "")
		sc.CheckMultiplayerChatExchange(step.Role, step.Name)
	case "open-multiplayer":
		sc.Wait(dt, "")
		sc.ClickLeft(step.X, step.Y, step.Name)
		sc.addWhen(0, "wait for connection selector", 120, func() bool {
			st := winConnection4AA270
			return st != nil && st.top.State() == gui.AnimInDone && st.bottom.State() == gui.AnimInDone
		}, nil)
		sc.ClickSlowLeft(512, 318, "choose Westwood Online")
		sc.addWhen(0, "wait for Westwood Online login screen", 120, func() bool {
			return winWestwoodOnline != nil && winWestwoodOnline.anim.State() == gui.AnimInDone
		}, func() {
			st := winWestwoodOnline
			st.profiles.Country = 1
			gui.SetEntryFieldValue(st.name, "TestNox")
			gui.SetEntryFieldValue(st.password, "Fixture1")
			st.listServers = func(context.Context) ([]xwis.LobbyServer, error) {
				return []xwis.LobbyServer{{Name: "XWIS", Addr: xwis.DefaultAddress}}, nil
			}
			st.authenticate = func(context.Context, xwis.LobbyServer, westwoodProfile, int, westwoodChatOptions) westwoodLoginResult {
				return westwoodLoginResult{}
			}
			// The layout without Register places Login one row higher.
			login := st.root.ChildByID(westwoodOnlineLogin)
			pos := login.GlobalPos().Add(login.Size().Div(2))
			e2eQueueInput(&seat.MouseMoveEvent{Pos: pos})
		})
		sc.Input(1, "log in to Westwood Online", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		sc.addWhen(0, "wait for the Westwood Online server list", 120, func() bool {
			st := winWestwoodOnline
			return st != nil && st.attempt != nil && st.attempt.serverList != nil
		}, nil)
		sc.ClickSlowLeft(381, 519, "confirm the XWIS server")
		sc.addWhen(0, "wait for Westwood Online lobby", 120, func() bool {
			return winWestwoodLobby != nil && winWestwoodLobby.anim.State() == gui.AnimInDone
		}, nil)
		sc.ClickSlowLeft(851, 699, "open the online server list")
	case "set-objective-game-mode":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SetObjectiveGameMode(step.GameMode, step.Name)
	case "assert-objective-game-mode":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertObjectiveGameMode(step.GameMode, step.Name)
	case "join-objective-team":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.JoinObjectiveTeam(step.Name)
	case "create-objective-teams":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CreateObjectiveTeams(step.Name)
	case "reset-objective-teams":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ResetObjectiveTeams(step.Name)
	case "wait-client-connected":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitClientConnected(step.Name)
	case "assert-host-server-name":
		sc.add(dt, step.Name, func() {
			text := gui.EntryFieldValue(noxClient.GUI.ChildByID(10101))
			name := noxServer.getServerName()
			if text != step.Text || name != step.Text {
				e2eError(fmt.Errorf("host server name: entry=%q live=%q, want %q", text, name, step.Text))
			}
		})
	default:
		return false
	}
	return true
}
