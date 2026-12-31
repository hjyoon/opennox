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
			if err := checkWestwoodShellLayer(st.root, true); err != nil {
				e2eError(err)
				return
			}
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
		sawLobbySlide := false
		sc.addWhen(0, "wait for Westwood Online lobby", 120, func() bool {
			st := winWestwoodLobby
			if st == nil || st.anim == nil {
				return false
			}
			if st.anim.State() == gui.AnimIn && !sawLobbySlide {
				if err := checkWestwoodShellLayer(st.root, false); err != nil {
					e2eError(err)
					return false
				}
				entry := st.root.ChildByID(westwoodLobbyEntry)
				if st.root.GlobalPos().Y >= 0 || entry == nil || entry.GlobalPos() != st.root.GlobalPos().Add(entry.Offs()) {
					e2eError(fmt.Errorf("Westwood chat entry did not move with the sliding lobby"))
					return false
				}
				sawLobbySlide = true
			}
			return st.anim.State() == gui.AnimInDone
		}, func() {
			if !sawLobbySlide {
				e2eError(fmt.Errorf("Westwood lobby entered without a visible slide phase"))
			}
			e2eLog.Println("WESTWOOD SHELL CHECK: shared controls visible on login and behind sliding lobby")
		})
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

func checkWestwoodShellLayer(panel *gui.Window, login bool) error {
	shared := optionsBackWindow_713830
	if shared == nil || shared.GetFlags().IsHidden() || !shared.GetFlags().Has(gui.StatusAbove) {
		return fmt.Errorf("Westwood shared Options and Back window is missing from the front layer")
	}
	for _, id := range []uint{151, 152} {
		button := shared.ChildByID(id)
		if button == nil || button.GetFlags().IsHidden() {
			return fmt.Errorf("Westwood shared control %d is hidden", id)
		}
	}
	if login {
		if panel.GetFlags().Has(gui.StatusAbove) || !shared.ChildByID(152).GetFlags().IsEnabled() {
			return fmt.Errorf("Westwood login must leave the shared Back control in front and enabled")
		}
		return nil
	}
	// Above windows draw in creation order. The shared root must be before
	// the lobby so the part of it covered by the sliding panel stays behind it.
	if panel.GetFlags().Has(gui.StatusAbove) {
		for earlier := panel.Prev(); earlier != nil; earlier = earlier.Prev() {
			if earlier == shared {
				return nil
			}
		}
	}
	return fmt.Errorf("Westwood lobby does not draw over the shared Options and Back controls")
}
