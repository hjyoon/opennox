package opennox

import (
	"fmt"
	"maps"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// CheckLevelUpControls gives the minimum real XP award at level one. All
// subsequent actions use the stock keys and the visible confirmation buttons.
func (sc *e2eScenario) CheckLevelUpControls(abilityReward bool) {
	sc.playerPlasmaInventory(false, "close the inventory through input")
	var savedFiles map[string]string
	var savedMap string
	var savedLevel uint8
	var savedXP float32
	var effectStart uint64
	var pausedFrame uint32
	files := func() map[string]string { return e2eHashDir(datapath.Save(common.SaveAuto)) }
	dialogVisible := func() bool { return e2eSaveControlVisible(activeModalDialog_69F0A4.ChildByID(guiDialogYesID)) }
	paused := func() bool { return noxflags.HasGame(noxflags.GamePause) }
	effectActive := func() bool { return legacy.PauseFXActive_57AF20() != 0 }
	rewardActive := func() bool { return legacy.BookRewardActive_45D9B0() != 0 }
	menuVisible := func() bool { return legacy.EscapeMenuVisible_446360() != 0 }

	sc.addWhen(0, "wait for the Solo checkpoint to be available", 1200, func() bool {
		unit := noxServer.Players.HostUnit()
		return unit != nil && unit.ControllingPlayer() != nil && legacy.LocalClientPlayer_853BB0() != nil &&
			nox_client_isConnected() && noxflags.HasGame(noxflags.GameModeCoop) && !paused() && legacy.CanStartCoopSaveLoad_4DCCB0() != 0
	}, func() {
		unit := noxServer.Players.HostUnit()
		savedMap, savedLevel, savedXP = noxServer.getServerMap(), unit.ControllingPlayer().Level, unit.Experience
		if savedLevel != 1 || !noxClient.ctrl.hasDefBinding(keybind.EventAutoSave, keybind.KeyF2) ||
			!noxClient.ctrl.hasDefBinding(keybind.EventAutoLoad, keybind.KeyF4) {
			e2eError(fmt.Errorf("level-up regression requires level one and the stock F2/F4 bindings"))
		}
	})
	sc.Key(keybind.KeyF2, "save the level-one checkpoint")
	sc.addWhen(8, "wait for the level-one autosave", 120, func() bool {
		return !coopSaveRequested_4DB1B0() && len(files()) >= 2
	}, func() { savedFiles = files() })

	awardLevel := func() {
		sc.add(1, "award real XP to reach level two", func() {
			unit := noxServer.Players.HostUnit()
			xp := float32(noxServer.Balance.FloatInd("XPTable", int(savedLevel)+1)) - unit.Experience
			effectStart, pausedFrame = platformTicks(), noxServer.Frame()
			legacy.Nox_xxx_plyrGiveExp_4EF3A0_exp_level(unit, xp)
			if xp <= 0 || unit.ControllingPlayer().Level != savedLevel+1 || !effectActive() || !paused() {
				e2eError(fmt.Errorf("the XP award did not start the level-up effect"))
			}
		})
	}
	awardLevel()
	if abilityReward {
		sc.addWhen(45, "wait for Berserker Charge over the level-up effect", 120, rewardActive, nil)
		for _, key := range []keybind.Key{keybind.KeyF2, keybind.KeyF4} {
			sc.Key(key, "press a save shortcut during the ability reward")
			sc.add(8, "verify the ability reward blocked the shortcut", func() {
				if !rewardActive() || !effectActive() || !paused() || noxServer.Frame() != pausedFrame || dialogVisible() ||
					coopSaveRequested_4DB1B0() || legacy.CoopLoadPending_4DCC80() != 0 || !maps.Equal(files(), savedFiles) {
					e2eError(fmt.Errorf("the ability reward did not block save shortcut %v", key))
				}
			})
		}
		bookVisible := func() bool {
			_, _, visible, _, _ := legacy.Nox_client_guideRewardState45D140(0)
			return visible
		}
		sc.Key(keybind.KeyEsc, "finish the ability reward")
		sc.add(12, "verify the ability entered the quickbar and gameplay resumed", func() {
			entries, _, ready := legacy.ClientQuickbarSnapshot()
			var chargeOnBar bool
			for _, entry := range entries {
				chargeOnBar = chargeOnBar || entry[0] == uint32(server.AbilityBerserk)
			}
			if !ready || !chargeOnBar || !bookVisible() || rewardActive() || effectActive() || paused() || menuVisible() ||
				noxServer.Frame() <= pausedFrame || dialogVisible() || coopSaveRequested_4DB1B0() || !maps.Equal(files(), savedFiles) {
				e2eError(fmt.Errorf("Escape did not finish the ability reward without executing the blocked shortcuts"))
			}
		})
		sc.Key(keybind.KeyEsc, "close the remaining ability book")
		sc.add(12, "verify the book closed before the game menu opened", func() {
			if bookVisible() || menuVisible() || paused() {
				e2eError(fmt.Errorf("the second Escape did not just close the ability book"))
			}
		})
	} else {
		sc.Key(keybind.KeyEsc, "press Escape during the timed effect")
		sc.add(8, "verify Escape did not interrupt the level-up effect", func() {
			if !effectActive() || !paused() || menuVisible() || rewardActive() || noxServer.Frame() != pausedFrame ||
				legacy.DeferredEscapeRequest_42EBA0() != 0 {
				e2eError(fmt.Errorf("Escape interrupted the timed level-up effect"))
			}
		})
		confirmLoad := func(yes bool) {
			sc.Key(keybind.KeyF4, "request an autosave load during the effect")
			sc.addWhen(2, "wait for the autosave confirmation", 90, dialogVisible, func() {
				if !effectActive() || !paused() || !maps.Equal(files(), savedFiles) {
					e2eError(fmt.Errorf("F4 did not open a confirmation alongside the active effect"))
				}
			})
			sc.e2eSaveConfirmation(yes, "answer the autosave confirmation")
		}
		confirmLoad(false)
		sc.add(7, "verify No resumes frames while the effect continues", func() {
			if dialogVisible() || !effectActive() || paused() || noxServer.Frame() <= pausedFrame || !maps.Equal(files(), savedFiles) {
				e2eError(fmt.Errorf("canceling F4 did not resume gameplay while the effect continued"))
			}
		})
		confirmLoad(true)
		var restoredFrame uint32
		sc.addWhen(2, "wait for the level-one checkpoint to load", 1800, func() bool {
			unit := noxServer.Players.HostUnit()
			local := legacy.LocalClientPlayer_853BB0()
			return unit != nil && unit.ControllingPlayer() != nil && local != nil && nox_client_isConnected() &&
				legacy.CoopLoadPending_4DCC80() == 0 && legacy.MapTransitionPending_74E680() == 0 &&
				unit.ControllingPlayer().Level == savedLevel && local.Level == savedLevel && unit.Experience == savedXP
		}, func() {
			restoredFrame = noxServer.Frame()
			if noxServer.getServerMap() != savedMap || !maps.Equal(files(), savedFiles) ||
				int(legacy.TimedPauseDeadline_611CF4()) <= int(noxClient.GetInputSeq()) {
				e2eError(fmt.Errorf("F4 did not restore the saved map and its normal timed pause"))
			}
		})
		sc.addWhen(1, "wait for the loaded map to resume before the old effect ends", 500, func() bool {
			return !paused() && noxServer.Frame() >= restoredFrame+8
		}, func() {
			if !effectActive() {
				e2eError(fmt.Errorf("the old effect ended before the map-load pause"))
			}
		})
		waitForEffect := func() {
			sc.addWhen(1, "wait for the five-second effect to end naturally", 6500, func() bool { return !effectActive() }, func() {
				if platformTicks()-effectStart <= 5000 || paused() || menuVisible() || dialogVisible() {
					e2eError(fmt.Errorf("the timed effect ended early or left the game paused"))
				}
			})
		}
		waitForEffect()
		awardLevel()
		sc.Key(keybind.KeyF2, "write a new autosave during the timed effect")
		sc.addWhen(3, "verify F2 wrote the autosave while frames were frozen", 120, func() bool {
			return !coopSaveRequested_4DB1B0() && !maps.Equal(files(), savedFiles)
		}, func() {
			if !effectActive() || !paused() || noxServer.Frame() != pausedFrame {
				e2eError(fmt.Errorf("F2 did not save during the timed effect"))
			}
		})
		waitForEffect()
	}
	sc.Key(keybind.KeyEsc, "open the game menu with a fresh Escape")
	sc.add(12, "verify the game menu opened normally", func() {
		if !menuVisible() || !paused() {
			e2eError(fmt.Errorf("Escape did not open the game menu after the level-up"))
		}
	})
}
