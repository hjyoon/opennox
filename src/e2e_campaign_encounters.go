package opennox

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func e2eExitWithDestination() *server.Object {
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.Xfer != legacy.Get_nox_xxx_XFerExit_4F4B90() || obj.CollideData == nil {
			continue
		}
		data := exitCollideData4DB600(obj)
		if data.DestinationX != 0 || data.DestinationY != 0 {
			return obj
		}
	}
	return nil
}

func (sc *e2eScenario) AssertNativeExitSaveLocation(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("exit save location: host player is missing"))
			return
		}
		exit := e2eExitWithDestination()
		if exit == nil {
			e2eError(fmt.Errorf("exit save location: map %q has no loaded exit with a destination", legacy.CurrentMapName_409B40()))
			return
		}
		before := make(map[*server.Object]struct{})
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "SaveGameLocation" {
				before[obj] = struct{}{}
			}
		}
		if !createSavePlayerLocation_4DB600(exit) {
			e2eError(fmt.Errorf("exit save location: creation failed for exit %p", exit))
			return
		}
		data := exitCollideData4DB600(exit)
		want := types.Pointf{X: data.DestinationX, Y: data.DestinationY}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if typ := obj.ObjectTypeC(); typ != nil && typ.ID() == "SaveGameLocation" {
				if _, existed := before[obj]; existed {
					continue
				}
				if obj.WorldPosition != want || obj.ScriptIDVal != player.ScriptIDVal {
					e2eError(fmt.Errorf("exit save location: got pos=%v script=%d, want pos=%v script=%d", obj.WorldPosition, obj.ScriptIDVal, want, player.ScriptIDVal))
					return
				}
				e2eLog.Printf("EXIT SAVE LOCATION: map=%q exit=%p collide=%p saved=%p destination=%v pointers=native", legacy.CurrentMapName_409B40(), exit, exit.CollideData, obj, want)
				return
			}
		}
		e2eError(fmt.Errorf("exit save location: no new SaveGameLocation object was linked"))
	})
}

func (sc *e2eScenario) AssertNativeExitCoopSave(name string) {
	sc.add(0, name, func() {
		exit := e2eExitWithDestination()
		if exit == nil {
			e2eError(fmt.Errorf("exit coop save: map %q has no loaded exit with a destination", noxServer.getServerMap()))
			return
		}
		previousExit := coopSave.exit
		coopSave.exit = exit
		defer func() { coopSave.exit = previousExit }()
		mapIOWasInProgress := noxflags.HasGame(noxflags.GameMapIOInProgress)
		noxflags.SetGame(noxflags.GameMapIOInProgress)
		defer func() {
			if !mapIOWasInProgress {
				noxflags.UnsetGame(noxflags.GameMapIOInProgress)
			}
		}()
		if !saveCoopGame(common.SaveTmp) {
			e2eError(fmt.Errorf("exit coop save: saveCoopGame failed for exit %p", exit))
			return
		}
		mapName := noxServer.getServerMap()
		for _, path := range []string{
			datapath.Save(common.SaveTmp, mapName, mapName+".map"),
			datapath.Save(common.SaveTmp, common.PlayerFile),
		} {
			info, err := ifs.Stat(path)
			if err != nil || info.Size() == 0 {
				e2eError(fmt.Errorf("exit coop save: invalid output %q: %v", path, err))
				return
			}
		}
		exitData := exitCollideData4DB600(exit)
		e2eLog.Printf("EXIT COOP SAVE: map=%q exit=%p destination=(%.3f,%.3f)", mapName, exit,
			exitData.DestinationX, exitData.DestinationY)
	})
}

func (sc *e2eScenario) WaitForcedCoopAutosave(name string) {
	sc.add(0, name+" resume", func() {
		if !coopSaveRequested_4DB1B0() {
			return
		}
		// A forced E2E map switch does not generate client input while the
		// cooperative map-entry autosave delay is active. Release that input
		// pause and let the normal server save path finish and clear its gate.
		setTimedCoopPause_413980(0)
		setCoopPaused_413A00(0)
		e2eLog.Printf("FORCED MAP AUTOSAVE: resumed frame=%d", noxServer.Frame())
	})
	sc.addWhen(0, name, 1200, func() bool {
		return !coopSaveRequested_4DB1B0()
	}, func() {
		e2eLog.Printf("FORCED MAP AUTOSAVE: completed frame=%d", noxServer.Frame())
	})
}

func (sc *e2eScenario) RunCon02aNecromancerSetpiece(name string) {
	var (
		arrival       *server.Object
		start         *server.Object
		summonTrigger *server.Object
		necro         *server.Object
		clyde         *server.Object
		host          *server.Object
		player        *server.Player
		initial       map[*server.Object]struct{}
		startFrame    uint32
		arrivalFrame  uint32
		dialogFrame   uint32
		swordHitFrame uint32
		spider        *server.Object
		spiderCode    uint16
		summonEnabled bool
	)
	distanceSquared := func(a, b types.Pointf) float32 {
		dx, dy := a.X-b.X, a.Y-b.Y
		return dx*dx + dy*dy
	}

	sc.addWhen(0, name+" inspect map event", 1200, func() bool {
		return e2eMapBaseName(legacy.CurrentMapName_409B40()) == "con02a" &&
			noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		_, arrivalIndex := noxServer.S().NoxScriptVM.FuncByName("NecroInPosition")
		_, startIndex := noxServer.S().NoxScriptVM.FuncByName("StartNecroPiece")
		if arrivalIndex < 0 || startIndex < 0 {
			e2eError(fmt.Errorf("Con02A necromancer callbacks are missing: arrival=%d start=%d", arrivalIndex, startIndex))
			return
		}

		host = noxServer.Players.HostUnit()
		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		if player == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con02A player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}

		initial = make(map[*server.Object]struct{})
		bestRank := 4
		bestDistance := float32(math.MaxFloat32)
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			initial[obj] = struct{}{}
			switch {
			case obj.EqualID("Necromancer"):
				necro = obj
			case obj.EqualID("Clyde"):
				clyde = obj
			case obj.EqualID("SummonTrigger"):
				summonTrigger = obj
			}
			if !obj.Class().Has(object.ClassTrigger) || obj.UpdateData == nil {
				continue
			}
			ud := obj.UpdateDataTrigger()
			if ud.ScriptActivate.Func == int32(arrivalIndex) {
				if arrival != nil {
					e2eError(fmt.Errorf("multiple Con02A triggers invoke NecroInPosition"))
					return
				}
				arrival = obj
			}
			if !obj.Flags().Has(object.FlagEnabled) {
				continue
			}
			rank := 4
			switch {
			case ud.ScriptActivate.Func == int32(startIndex):
				rank = 0
			case ud.ScriptCollide.Func == int32(startIndex):
				rank = 1
			case ud.ScriptDeactivate.Func == int32(startIndex):
				rank = 2
			}
			if rank == 4 {
				continue
			}
			distance := distanceSquared(obj.WorldPosition, host.WorldPosition)
			if rank < bestRank || rank == bestRank && distance < bestDistance {
				start, bestRank, bestDistance = obj, rank, distance
			}
		}
		if arrival == nil || start == nil || summonTrigger == nil || necro == nil || clyde == nil {
			e2eError(fmt.Errorf("Con02A event objects missing: arrival=%p start=%p summon=%p Necromancer=%p Clyde=%p",
				arrival, start, summonTrigger, necro, clyde))
			return
		}
		arrivalData := arrival.UpdateDataTrigger()
		if arrival.TriggerCollideTarget() != nil || arrivalData.State != 0 {
			e2eError(fmt.Errorf("Con02A NecroInPosition trigger was consumed before simulation: target=%p state=%d flags=%#x",
				arrival.TriggerCollideTarget(), arrivalData.State, arrivalData.Flags))
			return
		}
		for _, index := range []int{145, 146, 149} {
			value, ok := noxServer.S().NoxScriptVM.GetGlobal(index)
			if !ok || value != 0 {
				e2eError(fmt.Errorf("Con02A event global %d has invalid initial value: value=%#x valid=%t", index, value, ok))
				return
			}
		}
		e2eLog.Printf("CON02A NECROMANCER READY: frame=%d arrival=%v start=%v summon=%v Necromancer=%v start-callback-rank=%d",
			noxServer.Frame(), arrival.WorldPosition, start.WorldPosition, summonTrigger.WorldPosition, necro.WorldPosition, bestRank)
		for _, index := range []int{125, 126, 129, 130} {
			id, _ := noxServer.S().NoxScriptVM.GetGlobal(index)
			actor := noxServer.S().ObjectByScriptID4ECF10(int32(id))
			if actor == nil || actor.UpdateData == nil || actor.HealthData == nil ||
				actor.UpdateDataMonster().DefinitionLoadOptions&0xff00 == 0 || actor.HealthData.Max != 0 || actor.HealthData.Cur != 0 {
				e2eError(fmt.Errorf("Con02A setpiece actor %d was not loaded with its original dormant health: %v", index, actor))
				return
			}
			e2eLog.Printf("CON02A DORMANT ACTOR: id=%q health=%d/%d", actor.ID(), actor.HealthData.Cur, actor.HealthData.Max)
		}
	})
	sc.add(0, name+" enter natural start trigger", func() {
		if arrival.TriggerCollideTarget() != nil || arrival.UpdateDataTrigger().State != 0 {
			e2eError(fmt.Errorf("Con02A arrival was consumed before the setpiece started: target=%p state=%d",
				arrival.TriggerCollideTarget(), arrival.UpdateDataTrigger().State))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con02A start-trigger client state is unavailable"))
			return
		}
		pos := start.WorldPosition
		asObjectS(host).SetPos(pos)
		player.SetViewCenter(pos)
		drawable.SetPos(image.Pt(int(pos.X), int(pos.Y)))
		noxClient.Viewport().World.Max = image.Pt(int(pos.X), int(pos.Y))
		startFrame = noxServer.Frame()
		e2eLog.Printf("CON02A START TRIGGER ENTERED: frame=%d pos=%v trigger=%p callbacks=%d/%d/%d",
			startFrame, pos, start, start.UpdateDataTrigger().ScriptCollide.Func,
			start.UpdateDataTrigger().ScriptActivate.Func, start.UpdateDataTrigger().ScriptDeactivate.Func)
	})

	sc.addWhen(0, name+" wait for setpiece start", 360, func() bool {
		return startFrame != 0 && host != nil && host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		e2eLog.Printf("CON02A SETPIECE STARTED: frame=%d elapsed=%d player-flags=%#x Necromancer=%v",
			noxServer.Frame(), noxServer.Frame()-startFrame, uint32(host.Flags()), necro.WorldPosition)
	})

	sc.addWhen(0, name+" wait for Necromancer arrival", 1200, func() bool {
		return arrival != nil && necro != nil && arrival.TriggerCollideTarget() == necro &&
			arrival.UpdateDataTrigger().State != 0
	}, func() {
		arrivalFrame = noxServer.Frame()
		e2eLog.Printf("CON02A NECROMANCER ARRIVED: frame=%d elapsed=%d pos=%v target=%q state=%d flags=%#x",
			arrivalFrame, arrivalFrame-startFrame, necro.WorldPosition, arrival.TriggerCollideTarget().ID(),
			arrival.UpdateDataTrigger().State, arrival.UpdateDataTrigger().Flags)
	})

	sc.addWhen(0, name+" wait for Necromancer dialog", 1200, func() bool {
		dialog := legacy.NPCDialogWindow_6E6A58()
		if dialog == nil || dialog.GetFlags().IsHidden() {
			return false
		}
		done := dialog.ChildByID(3906)
		return done != nil && !done.GetFlags().IsHidden() && done.GetFlags().IsEnabled()
	}, func() {
		dialogFrame = noxServer.Frame()
		e2eLog.Printf("CON02A NECROMANCER DIALOG READY: frame=%d elapsed=%d", dialogFrame, dialogFrame-arrivalFrame)
	})

	sc.Wait(30, name+" play Necromancer dialog")
	sc.ClickNPCDialogDone(name + " finish Necromancer dialog")

	sc.addWhen(0, name+" wait for NecroDone", 600, func() bool {
		value, ok := noxServer.S().NoxScriptVM.GetGlobal(149)
		return ok && value != 0
	}, func() {
		e2eLog.Printf("CON02A NECROMANCER DIALOG ACKNOWLEDGED: frame=%d elapsed=%d",
			noxServer.Frame(), noxServer.Frame()-dialogFrame)
		e2eLog.Printf("CON02A NECRODONE: frame=%d global149=1", noxServer.Frame())
	})

	sc.addWhen(0, name+" wait for summoned spider", 2400, func() bool {
		if summonTrigger != nil && summonTrigger.Flags().Has(object.FlagEnabled) {
			summonEnabled = true
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if _, existed := initial[obj]; existed || obj.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
				continue
			}
			typ := obj.ObjectTypeC()
			if typ == nil || typ.ID() != "Spider" {
				continue
			}
			code := noxServer.GetUnitNetCode(obj)
			if code <= 0 || code > int(^uint16(0)) || noxClient.Objs.ByNetCode(uint16(code)) == nil {
				continue
			}
			spider, spiderCode = obj, uint16(code)
			return true
		}
		return false
	}, func() {
		arrivals, arrivalsOK := noxServer.S().NoxScriptVM.GetGlobal(145)
		summoned, summonedOK := noxServer.S().NoxScriptVM.GetGlobal(146)
		dialogDone, dialogDoneOK := noxServer.S().NoxScriptVM.GetGlobal(149)
		if !arrivalsOK || arrivals < 4 || !summonedOK || summoned == 0 || !dialogDoneOK || dialogDone == 0 {
			e2eError(fmt.Errorf("Con02A summon globals are invalid: arrivals=%d/%t summoned=%#x/%t dialog=%#x/%t",
				arrivals, arrivalsOK, summoned, summonedOK, dialogDone, dialogDoneOK))
			return
		}
		if !summonEnabled {
			e2eError(fmt.Errorf("Con02A SummonTrigger was never enabled"))
			return
		}
		if dialog := legacy.NPCDialogWindow_6E6A58(); dialog != nil && !dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("Con02A Necromancer dialog remained visible after NecroDone"))
			return
		}
		if spider == nil || spiderCode == 0 || noxClient.Objs.ByNetCode(spiderCode) == nil {
			e2eError(fmt.Errorf("Con02A summoned spider is not synchronized: spider=%p code=%#x drawable=%p",
				spider, spiderCode, noxClient.Objs.ByNetCode(spiderCode)))
			return
		}
		health, maximum := spider.Health()
		if health <= 0 || maximum <= 0 || spider.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A summoned spider is not alive: health=%d/%d flags=%#x",
				health, maximum, uint32(spider.Flags())))
			return
		}
		want := types.Ptf(1374, 3207)
		if distanceSquared(spider.WorldPosition, want) > 96*96 {
			e2eError(fmt.Errorf("Con02A spider spawned too far from the scripted location: pos=%v want=%v", spider.WorldPosition, want))
			return
		}
		e2eLog.Printf("CON02A NECROMANCER SUMMON VERIFIED: frame=%d start=%d elapsed=%d arrivals=%d spider=%p wire=%#x pos=%v health=%d/%d client=%p dialog-closed=true player-frozen=%t",
			noxServer.Frame(), startFrame, noxServer.Frame()-startFrame, arrivals, spider, spiderCode,
			spider.WorldPosition, health, maximum, noxClient.Objs.ByNetCode(spiderCode), host.Flags().Has(object.FlagNoUpdate))
	})
	// The original Con02a map script keeps the player frozen through the summon and
	// attack; only SetpieceOver removes the Necromancer and releases control.
	sc.addWhen(0, name+" wait for natural setpiece completion", 2400, func() bool {
		// A guard's enemy probe can also invoke NecroHit. Require the real Sword
		// damage prefix rather than relying only on the script's global 148.
		if swordHitFrame == 0 && noxServer.Objs.GetObjectByID("Necromancer") == necro {
			update := necro.UpdateDataMonster()
			weapon := necro.DamageSource
			if weapon != nil && weapon.InvHolder == clyde && weapon.Class().Has(object.ClassWeapon) &&
				weapon.ObjectTypeC() != nil && weapon.ObjectTypeC().ID() == "Sword" &&
				update.LastHitKind == 1 && update.LastHitCode == uint32(weapon.TypeInd) &&
				necro.DamageType == uint32(object.DamageBlade) {
				swordHitFrame = necro.DamageFrame
				health, maximum := necro.Health()
				e2eLog.Printf("CON02A NPC SWORD HIT VERIFIED: frame=%d source=%q weapon-type=%d hit-latch=%d health=%d/%d",
					swordHitFrame, clyde.ID(), weapon.TypeInd, update.LastHitKind, health, maximum)
			}
		}
		hit, ok := noxServer.S().NoxScriptVM.GetGlobal(148)
		return ok && hit != 0 && noxServer.Objs.GetObjectByID("Necromancer") == nil &&
			!host.Flags().Has(object.FlagNoUpdate) && inGameHUDHidden_477600() == 0
	}, func() {
		if swordHitFrame == 0 {
			e2eError(fmt.Errorf("Con02A setpiece ended without a real Clyde Sword hit"))
			return
		}
		if dialog := legacy.NPCDialogWindow_6E6A58(); dialog != nil && !dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("Con02A Necromancer dialog remained visible after the setpiece ended"))
			return
		}
		e2eLog.Printf("CON02A NECROMANCER SETPIECE COMPLETED: frame=%d elapsed=%d sword-hit-frame=%d necro-hit=true necro-removed=true player-released=true dialog-closed=true cinematic=false",
			noxServer.Frame(), noxServer.Frame()-startFrame, swordHitFrame)
	})
}

func (sc *e2eScenario) RunCon02aCharmWolfSetpiece(name string) {
	var (
		start          *server.Object
		pepper         *server.Object
		henrick        *server.Object
		host           *server.Object
		player         *server.Player
		startIndex     int
		startFrame     uint32
		attackFrame    uint32
		charmFrame     uint32
		pepperWireCode uint16
		pepperDormant  bool
	)
	distanceSquared := func(a, b types.Pointf) float32 {
		dx, dy := a.X-b.X, a.Y-b.Y
		return dx*dx + dy*dy
	}

	sc.addWhen(0, name+" inspect map event", 1200, func() bool {
		return e2eMapBaseName(legacy.CurrentMapName_409B40()) == "con02a" &&
			noxServer.Players.HostUnit() != nil && noxClient.ClientPlayerUnit() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		vm := &noxServer.S().NoxScriptVM
		for _, function := range []string{
			"SetupCreatures", "StartWolfAttack", "ActivateWolf", "HenrickWarning", "CharmPepper", "CharmEnd",
		} {
			fn, index := vm.FuncByName(function)
			if fn == nil || index < 0 {
				e2eError(fmt.Errorf("Con02A Charm callback %q is missing", function))
				return
			}
			if function == "StartWolfAttack" {
				startIndex = index
			}
		}

		host = noxServer.Players.HostUnit()
		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		if player == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con02A Charm player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}

		bestDistance := float32(math.MaxFloat32)
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			switch {
			case obj.EqualID("Pepper"):
				pepper = obj
			case obj.EqualID("Henrick"):
				henrick = obj
			}
		}
		if pepper == nil || henrick == nil {
			e2eError(fmt.Errorf("Con02A Charm actors are missing: Pepper=%p Henrick=%p", pepper, henrick))
			return
		}

		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if !obj.Class().Has(object.ClassTrigger) || obj.UpdateData == nil || !obj.Flags().Has(object.FlagEnabled) {
				continue
			}
			data := obj.UpdateDataTrigger()
			if data.ScriptCollide.Func != int32(startIndex) {
				continue
			}
			distance := distanceSquared(obj.WorldPosition, henrick.WorldPosition)
			if start == nil || distance < bestDistance {
				start, bestDistance = obj, distance
			}
		}
		if start == nil {
			e2eError(fmt.Errorf("Con02A StartWolfAttack collision trigger is missing or disabled"))
			return
		}
		if !pepper.Class().Has(object.ClassMonster) || pepper.UpdateData == nil || pepper.HealthData == nil ||
			!henrick.Class().Has(object.ClassMonster) || henrick.UpdateData == nil {
			e2eError(fmt.Errorf("Con02A Charm actors are not initialized monsters: Pepper=%#x/%p Henrick=%#x/%p",
				uint32(pepper.Class()), pepper.UpdateData, uint32(henrick.Class()), henrick.UpdateData))
			return
		}
		for _, index := range []int{220, 221} {
			value, ok := vm.GetGlobal(index)
			if !ok || value != 0 {
				e2eError(fmt.Errorf("Con02A Charm global %d has invalid initial value: value=%#x valid=%t", index, value, ok))
				return
			}
		}
		if pepper.ObjOwner != host || pepper.FindOwnerChainPlayer() != host {
			e2eError(fmt.Errorf("Con02A Pepper setup ownership is invalid: direct=%p chain=%p host=%p",
				pepper.ObjOwner, pepper.FindOwnerChainPlayer(), host))
			return
		}
		wireCode := noxServer.GetUnitNetCode(pepper)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("Con02A Pepper has invalid wire code: %d", wireCode))
			return
		}
		pepperWireCode = uint16(wireCode)
		pepperDormant = pepper.UpdateDataMonster().DefinitionLoadOptions&0xff00 != 0
		health, maximum := pepper.Health()
		if pepperDormant && (health != 0 || maximum != 0) ||
			!pepperDormant && (health <= 0 || maximum <= 0) ||
			pepper.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A Pepper initial health is invalid: dormant=%t health=%d/%d flags=%#x",
				pepperDormant, health, maximum, uint32(pepper.Flags())))
			return
		}
		e2eLog.Printf("CON02A CHARM READY: frame=%d trigger=%v Pepper=%v Henrick=%v wire=%#x owner=%p client=%p callbacks=start:%d dormant=%t health=%d/%d",
			noxServer.Frame(), start.WorldPosition, pepper.WorldPosition, henrick.WorldPosition, pepperWireCode, pepper.ObjOwner,
			noxClient.Objs.ByNetCode(pepperWireCode), startIndex, pepperDormant, health, maximum)
	})

	sc.add(0, name+" enter natural wolf trigger", func() {
		if start == nil || pepper == nil || henrick == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con02A Charm setup did not complete"))
			return
		}
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil {
			e2eError(fmt.Errorf("Con02A Charm client state is unavailable"))
			return
		}
		pos := start.WorldPosition
		asObjectS(host).SetPos(pos)
		player.SetViewCenter(pos)
		drawable.SetPos(image.Pt(int(pos.X), int(pos.Y)))
		noxClient.Viewport().World.Max = image.Pt(int(pos.X), int(pos.Y))
		startFrame = noxServer.Frame()
		e2eLog.Printf("CON02A CHARM TRIGGER ENTERED: frame=%d pos=%v trigger=%p", startFrame, pos, start)
	})

	sc.addWhen(0, name+" wait for Pepper attack", 240, func() bool {
		if startFrame == 0 || pepper == nil || host == nil {
			return false
		}
		started, ok := noxServer.S().NoxScriptVM.GetGlobal(220)
		return ok && started != 0 && host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		attackFrame = noxServer.Frame()
		update := pepper.UpdateDataMonster()
		if math.Abs(float64(update.Aggression-0.83)) > 0.001 || math.Abs(float64(update.ConfiguredAggression-0.83)) > 0.001 {
			e2eError(fmt.Errorf("Con02A Pepper did not enter the scripted attack: aggression=%g/%g",
				update.Aggression, update.ConfiguredAggression))
			return
		}
		if start.Flags().Has(object.FlagEnabled) {
			e2eError(fmt.Errorf("Con02A wolf trigger group stayed enabled after activation: flags=%#x", uint32(start.Flags())))
			return
		}
		e2eLog.Printf("CON02A PEPPER ATTACK STARTED: frame=%d elapsed=%d aggression=%g player-frozen=%t",
			attackFrame, attackFrame-startFrame, update.Aggression, host.Flags().Has(object.FlagNoUpdate))
	})

	sc.addWhen(0, name+" wait for Charm effect", 240, func() bool {
		if attackFrame == 0 || pepper == nil || henrick == nil || host == nil {
			return false
		}
		pulses, ok := noxServer.S().NoxScriptVM.GetGlobal(221)
		return ok && pulses > 0 && pulses < 60 && host.Flags().Has(object.FlagNoUpdate) &&
			pepper.Flags().Has(object.FlagNoUpdate) && henrick.Flags().Has(object.FlagNoUpdate)
	}, func() {
		charmFrame = noxServer.Frame()
		pulses, _ := noxServer.S().NoxScriptVM.GetGlobal(221)
		if noxClient.Objs.ByNetCode(pepperWireCode) == nil {
			e2eError(fmt.Errorf("Con02A Pepper drawable disappeared during Charm: wire=%#x", pepperWireCode))
			return
		}
		e2eLog.Printf("CON02A CHARM EFFECT STARTED: frame=%d elapsed-from-attack=%d pulses=%d Pepper-frozen=%t Henrick-frozen=%t",
			charmFrame, charmFrame-attackFrame, pulses, pepper.Flags().Has(object.FlagNoUpdate), henrick.Flags().Has(object.FlagNoUpdate))
	})

	sc.addWhen(0, name+" wait for Charm completion", 240, func() bool {
		if charmFrame == 0 || pepper == nil || henrick == nil || host == nil {
			return false
		}
		pulses, ok := noxServer.S().NoxScriptVM.GetGlobal(221)
		return ok && pulses >= 60 && !host.Flags().Has(object.FlagNoUpdate) &&
			!pepper.Flags().Has(object.FlagNoUpdate) && !henrick.Flags().Has(object.FlagNoUpdate)
	}, func() {
		started, startedOK := noxServer.S().NoxScriptVM.GetGlobal(220)
		pulses, pulsesOK := noxServer.S().NoxScriptVM.GetGlobal(221)
		if !startedOK || started == 0 || !pulsesOK || pulses != 60 {
			e2eError(fmt.Errorf("Con02A Charm globals are invalid after completion: started=%d/%t pulses=%d/%t",
				started, startedOK, pulses, pulsesOK))
			return
		}
		if pepper.ObjOwner != host || pepper.FindOwnerChainPlayer() != host {
			e2eError(fmt.Errorf("Con02A Pepper ownership was not restored: direct=%p chain=%p host=%p",
				pepper.ObjOwner, pepper.FindOwnerChainPlayer(), host))
			return
		}
		update := pepper.UpdateDataMonster()
		if math.Abs(float64(update.Aggression-0.16)) > 0.001 || math.Abs(float64(update.ConfiguredAggression-0.16)) > 0.001 {
			e2eError(fmt.Errorf("Con02A Pepper did not become friendly: aggression=%g/%g",
				update.Aggression, update.ConfiguredAggression))
			return
		}
		head := update.AIStackHead()
		if head == nil || head.Type() != ai.ACTION_ESCORT || head.ArgObj(2) != henrick {
			var action ai.ActionType
			var target *server.Object
			if head != nil {
				action, target = head.Type(), head.ArgObj(2)
			}
			e2eError(fmt.Errorf("Con02A Pepper did not follow Henrick after Charm: action=%s target=%p Henrick=%p",
				action, target, henrick))
			return
		}
		health, maximum := pepper.Health()
		// The original tutorial Wolf is dormant/invulnerable (Cur=Max=0),
		// not dead. Verify that state survives Charm rather than requiring HP.
		if pepperDormant && (health != 0 || maximum != 0) ||
			!pepperDormant && (health <= 0 || maximum <= 0) ||
			pepper.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			e2eError(fmt.Errorf("Con02A Pepper is not alive after Charm: health=%d/%d flags=%#x",
				health, maximum, uint32(pepper.Flags())))
			return
		}
		if noxClient.Objs.ByNetCode(pepperWireCode) == nil {
			e2eError(fmt.Errorf("Con02A Pepper is not synchronized after Charm: wire=%#x", pepperWireCode))
			return
		}
		e2eLog.Printf("CON02A CHARM WOLF VERIFIED: frame=%d total-elapsed=%d pulses=%d aggression=%g owner=%p follow=%q health=%d/%d dormant=%t client=%p",
			noxServer.Frame(), noxServer.Frame()-startFrame, pulses, update.Aggression, pepper.ObjOwner,
			head.ArgObj(2).ID(), health, maximum, pepperDormant, noxClient.Objs.ByNetCode(pepperWireCode))
	})
}

func (sc *e2eScenario) RunWar01aWizardSetpiece(name string) {
	type npcState struct {
		id           string
		obj          *server.Object
		initialPos   types.Pointf
		initialFlags object.Flags
		initialAI    int8
		changed      bool
	}
	var (
		startFrame uint32
		polygonID  uint32
		host       *server.Object
		player     *server.Player
		npcs       [3]npcState
	)

	sc.addWhen(0, name+" enter polygon", 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxServer.Players.HostUnit() != nil && legacy.FirstActiveMapPolygon_4210A0() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		if got := strings.ToLower(legacy.CurrentMapName_409B40()); got != "war01a" {
			e2eError(fmt.Errorf("War01a setpiece simulation is on map %q", got))
			return
		}
		_, functionIndex := noxServer.S().NoxScriptVM.FuncByName("StartWizardSetpiece")
		if functionIndex < 0 {
			e2eError(fmt.Errorf("StartWizardSetpiece is missing"))
			return
		}

		var (
			polygon *legacy.Nox_player_polygon_check_data
			inside  [2]int32
		)
		for cur := legacy.FirstActiveMapPolygon_4210A0(); cur != nil; cur = legacy.NextActiveMapPolygon_4210E0(cur) {
			if int32(cur.Words[legacy.MapPolygonEnterFunctionWord]) == int32(functionIndex) {
				if point, ok := e2ePolygonInsidePoint(cur); ok {
					polygon, inside = cur, point
				}
			}
		}
		if polygon == nil {
			e2eError(fmt.Errorf("War01A:Setpiece polygon with StartWizardSetpiece callback is missing"))
			return
		}
		polygonID = polygon.Words[legacy.MapPolygonIndexWord]
		minX, minY := int32(polygon.Words[legacy.MapPolygonMinXWord]), int32(polygon.Words[legacy.MapPolygonMinYWord])
		maxX, maxY := int32(polygon.Words[legacy.MapPolygonMaxXWord]), int32(polygon.Words[legacy.MapPolygonMaxYWord])
		midX, midY := (minX+maxX)/2, (minY+maxY)/2
		var outside [2]int32
		outsideFound := false
		for pad := int32(1); pad <= 512 && !outsideFound; pad++ {
			for _, point := range [][2]int32{
				{minX - pad, midY}, {maxX + pad, midY}, {midX, minY - pad}, {midX, maxY + pad},
				{minX - pad, minY - pad}, {maxX + pad, minY - pad},
				{minX - pad, maxY + pad}, {maxX + pad, maxY + pad},
			} {
				if polygonAtIntPointNative4217B0(point, 0) == nil {
					outside, outsideFound = point, true
					break
				}
			}
		}
		if !outsideFound {
			e2eError(fmt.Errorf("could not find a safe point adjacent to War01A:Setpiece bounds=(%d,%d)-(%d,%d)", minX, minY, maxX, maxY))
			return
		}

		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		host = noxServer.Players.HostUnit()
		if player == nil || host == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("War01a setpiece player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}
		for i, id := range []string{"War01A:Jerry", "War01A:Bryan", "War01A:Wizard"} {
			var found *server.Object
			for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
				if obj.EqualID(id) {
					found = obj
					break
				}
			}
			if found == nil || !found.Class().Has(object.ClassMonster) {
				e2eError(fmt.Errorf("War01a setpiece NPC %q is missing", id))
				return
			}
			npcs[i] = npcState{
				id: id, obj: found, initialPos: found.WorldPosition, initialFlags: found.Flags(),
				initialAI: found.UpdateDataMonster().AIStackIndex,
			}
		}
		if latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135); !ok || latch != 0 {
			e2eError(fmt.Errorf("War01a setpiece already started before polygon entry: global135=%#x valid=%t", latch, ok))
			return
		}

		// Establish a real client-side outside state first, then cross into the
		// setpiece and let the normal server polygon callback dispatch the script.
		outsidePos := types.Ptf(float32(outside[0]), float32(outside[1]))
		asObjectS(host).SetPos(outsidePos)
		drawable.SetPos(image.Pt(int(outside[0]), int(outside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(outside[0]), int(outside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != 0 {
			e2eError(fmt.Errorf("War01a setpiece outside transition selected polygon %d", player.LocalPolygonID()))
			return
		}
		player.SetCurrentPolygonID(0)

		insidePos := types.Ptf(float32(inside[0]), float32(inside[1]))
		asObjectS(host).SetPos(insidePos)
		drawable.SetPos(image.Pt(int(inside[0]), int(inside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(inside[0]), int(inside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != polygonID {
			e2eError(fmt.Errorf("War01a setpiece client entry selected polygon %d, want %d", player.LocalPolygonID(), polygonID))
			return
		}
		noxServer.questCheckSecretAreaNative421C70(host)
		startFrame = noxServer.Frame()
		latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135)
		if player.CurrentPolygonID() != polygonID || !ok || latch == 0 || !host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("War01a setpiece did not start naturally: polygon=%d/%d latch=%#x valid=%t player-flags=%#x",
				player.CurrentPolygonID(), polygonID, latch, ok, uint32(host.Flags())))
			return
		}
		e2eLog.Printf("WAR01A SETPIECE STARTED: frame=%d polygon=%d point=%v latch=%#x player-flags=%#x",
			startFrame, polygonID, inside, latch, uint32(host.Flags()))
	})

	sc.addWhen(0, name+" wait for release", 3600, func() bool {
		if startFrame == 0 || host == nil || player == nil {
			return false
		}
		for i := range npcs {
			state := &npcs[i]
			obj := state.obj
			if obj == nil {
				continue
			}
			changed := obj.WorldPosition != state.initialPos || obj.Flags() != state.initialFlags ||
				obj.UpdateDataMonster().AIStackIndex != state.initialAI
			if changed && !state.changed {
				state.changed = true
				e2eLog.Printf("WAR01A SETPIECE NPC ACTED: frame=%d id=%q pos=%v->%v flags=%#x->%#x ai=%d->%d",
					noxServer.Frame(), state.id, state.initialPos, obj.WorldPosition,
					uint32(state.initialFlags), uint32(obj.Flags()), state.initialAI, obj.UpdateDataMonster().AIStackIndex)
			}
		}
		return noxServer.Frame() > startFrame+45 && !host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		e2eLog.Printf("WAR01A SETPIECE PLAYER RELEASED: frame=%d elapsed=%d player-flags=%#x",
			noxServer.Frame(), noxServer.Frame()-startFrame, uint32(host.Flags()))
	})

	sc.Wait(90, name+" settle after release")
	sc.add(0, name+" verify completion", func() {
		if host == nil || player == nil || startFrame == 0 {
			e2eError(fmt.Errorf("War01a setpiece completion state is missing"))
			return
		}
		if host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("War01a setpiece left the player frozen: flags=%#x", uint32(host.Flags())))
			return
		}
		var unchanged []string
		for i := range npcs {
			if !npcs[i].changed {
				unchanged = append(unchanged, npcs[i].id)
			}
		}
		if len(unchanged) != 0 {
			e2eError(fmt.Errorf("War01a setpiece did not exercise all three NPCs: unchanged=%v", unchanged))
			return
		}
		latch, ok := noxServer.S().NoxScriptVM.GetGlobal(135)
		if !ok || latch == 0 {
			e2eError(fmt.Errorf("War01a setpiece completion latch is invalid: global135=%#x valid=%t", latch, ok))
			return
		}
		for i := range npcs {
			state := &npcs[i]
			e2eLog.Printf("WAR01A SETPIECE NPC FINAL: id=%q pos=%v flags=%#x enabled=%t ai=%d",
				state.id, state.obj.WorldPosition, uint32(state.obj.Flags()), state.obj.Flags().Has(object.FlagEnabled),
				state.obj.UpdateDataMonster().AIStackIndex)
		}
		e2eLog.Printf("WAR01A SETPIECE VERIFIED: start=%d end=%d elapsed=%d polygon=%d latch=%#x three-npcs=true player-released=true",
			startFrame, noxServer.Frame(), noxServer.Frame()-startFrame, polygonID, latch)
	})
}

func (sc *e2eScenario) RunCon01aBearSetpiece(name string) {
	var (
		startFrame    uint32
		polygonID     uint32
		inside        [2]int32
		host          *server.Object
		player        *server.Player
		bear          *server.Object
		bearCode      uint16
		initialHealth int
		damageSeen    bool
		clientSeen    bool
		clientDamage  int16
		clientHitSeen bool
	)

	sc.addWhen(0, name+" enter polygon", 1200, func() bool {
		return noxClient.ClientPlayerUnit() != nil && noxClient.Viewport() != nil &&
			noxServer.Players.HostUnit() != nil && legacy.FirstActiveMapPolygon_4210A0() != nil &&
			legacy.MapTransitionPending_74E680() == 0
	}, func() {
		if got := strings.ToLower(legacy.CurrentMapName_409B40()); got != "con01a" {
			e2eError(fmt.Errorf("Con01a bear setpiece simulation is on map %q", got))
			return
		}
		_, functionIndex := noxServer.S().NoxScriptVM.FuncByName("BeginCollapseSetPiece")
		if functionIndex < 0 {
			e2eError(fmt.Errorf("BeginCollapseSetPiece is missing"))
			return
		}

		var polygon *legacy.Nox_player_polygon_check_data
		for cur := legacy.FirstActiveMapPolygon_4210A0(); cur != nil; cur = legacy.NextActiveMapPolygon_4210E0(cur) {
			if int32(cur.Words[legacy.MapPolygonEnterFunctionWord]) != int32(functionIndex) {
				continue
			}
			if point, ok := e2ePolygonInsidePoint(cur); ok {
				if polygon != nil {
					e2eError(fmt.Errorf("multiple Con01A polygons invoke BeginCollapseSetPiece"))
					return
				}
				polygon, inside = cur, point
			}
		}
		if polygon == nil {
			e2eError(fmt.Errorf("Con01A collapse polygon with BeginCollapseSetPiece callback is missing"))
			return
		}
		polygonID = polygon.Words[legacy.MapPolygonIndexWord]

		drawable := noxClient.ClientPlayerUnit()
		player = noxServer.Players.ByID(int(drawable.NetCode32))
		host = noxServer.Players.HostUnit()
		if player == nil || host == nil || player.PlayerUnit != host {
			e2eError(fmt.Errorf("Con01a bear setpiece player mapping is invalid: drawable=%p player=%p host=%p", drawable, player, host))
			return
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.EqualID("BigSpider") {
				bear = obj
				break
			}
		}
		if bear == nil || !bear.Class().Has(object.ClassMonster) || bear.ObjectTypeC() == nil || bear.ObjectTypeC().ID() != "Bear" {
			e2eError(fmt.Errorf("Con01A BigSpider bear is missing or has the wrong type: bear=%p", bear))
			return
		}
		initialHealth, _ = bear.Health()
		if initialHealth <= 0 || host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01A bear setpiece has invalid initial state: health=%d player-flags=%#x", initialHealth, uint32(host.Flags())))
			return
		}
		wireCode := noxServer.GetUnitNetCode(bear)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			e2eError(fmt.Errorf("Con01A bear setpiece has invalid bear wire code: %d", wireCode))
			return
		}
		bearCode = uint16(wireCode)
		outside, entryInside, ok := e2ePolygonEntryPoints(polygon, bear.WorldPosition, func(point [2]int32) bool {
			return noxServer.MapTraceRayAt(
				types.Ptf(float32(point[0]), float32(point[1])), bear.WorldPosition, nil, nil, server.MapTraceIncludeDoors|server.MapTraceIgnoreWindows|server.MapTraceSightBlockingWallsOnly,
			)
		})
		if !ok {
			e2eError(fmt.Errorf("could not find a safe Con01A collapse entry adjacent to the bear at %v", bear.WorldPosition))
			return
		}
		inside = entryInside

		// Establish a real client-side outside state first, then cross into the
		// collapse polygon and let the normal server callback start the timers.
		outsidePos := types.Ptf(float32(outside[0]), float32(outside[1]))
		asObjectS(host).SetPos(outsidePos)
		player.SetViewCenter(outsidePos)
		drawable.SetPos(image.Pt(int(outside[0]), int(outside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(outside[0]), int(outside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != 0 {
			e2eError(fmt.Errorf("Con01a collapse outside transition selected polygon %d", player.LocalPolygonID()))
			return
		}
		player.SetCurrentPolygonID(0)

		e2eLog.Printf("CON01A BEAR SETPIECE READY: frame=%d polygon=%d outside=%v inside=%v bear=%p bear-pos=%v wire=%#x type=%q health=%d flags=%#x class=%#x sync=%#x/%#x",
			noxServer.Frame(), polygonID, outside, inside, bear, bear.WorldPosition, bearCode, bear.ObjectTypeC().ID(), initialHealth,
			uint32(bear.Flags()), uint32(bear.Class()), bear.KnownPlayerMask, bear.PendingSyncMask)
	})

	sc.Wait(3, name+" settle outside collapse polygon")
	sc.add(0, name+" cross collapse polygon boundary", func() {
		drawable := noxClient.ClientPlayerUnit()
		if drawable == nil || noxClient.Viewport() == nil || host == nil || player == nil {
			e2eError(fmt.Errorf("Con01a collapse client entry state is unavailable"))
			return
		}
		insidePos := types.Ptf(float32(inside[0]), float32(inside[1]))
		asObjectS(host).SetPos(insidePos)
		player.SetViewCenter(insidePos)
		drawable.SetPos(image.Pt(int(inside[0]), int(inside[1])))
		noxClient.Viewport().World.Max = image.Pt(int(inside[0]), int(inside[1]))
		player.SetLocalPolygonID(playerPolygonUninitialized421C70)
		if !e2eRunClientPolygonDrawColor() {
			return
		}
		if player.LocalPolygonID() != polygonID {
			e2eError(fmt.Errorf("Con01a collapse client entry selected polygon %d, want %d", player.LocalPolygonID(), polygonID))
			return
		}
		noxServer.questCheckSecretAreaNative421C70(host)
		startFrame = noxServer.Frame()
		if player.CurrentPolygonID() != polygonID || !host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01a collapse setpiece did not start naturally: polygon=%d/%d player-flags=%#x",
				player.CurrentPolygonID(), polygonID, uint32(host.Flags())))
			return
		}
		clientSeen = noxClient.Objs.ByNetCode(bearCode) != nil
		e2eLog.Printf("CON01A BEAR SETPIECE STARTED: frame=%d polygon=%d point=%v bear=%p drawable=%p wire=%#x type=%q health=%d player-flags=%#x",
			startFrame, polygonID, inside, bear, noxClient.Objs.ByNetCode(bearCode), bearCode,
			bear.ObjectTypeC().ID(), initialHealth, uint32(host.Flags()))
	})

	sc.addWhen(0, name+" wait for bear damage and player release", 3600, func() bool {
		if startFrame == 0 || host == nil || bear == nil {
			return false
		}
		health, _ := bear.Health()
		if noxClient.Objs.ByNetCode(bearCode) != nil {
			clientSeen = true
		}
		if delta, ok := legacy.HealthChangeForDrawable(uint32(bearCode)); ok && delta < 0 {
			clientDamage = delta
			clientHitSeen = true
		}
		if health < initialHealth && !damageSeen {
			damageSeen = true
			e2eLog.Printf("CON01A BEAR DAMAGED: frame=%d health=%d->%d flags=%#x client-visible=%t client-damage=%d",
				noxServer.Frame(), initialHealth, health, uint32(bear.Flags()), clientSeen, clientDamage)
		}
		defeated := health <= 0 || bear.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
		return defeated && noxServer.Frame() > startFrame+100 && !host.Flags().Has(object.FlagNoUpdate)
	}, func() {
		health, _ := bear.Health()
		e2eLog.Printf("CON01A BEAR SETPIECE RELEASED: frame=%d elapsed=%d health=%d flags=%#x player-flags=%#x",
			noxServer.Frame(), noxServer.Frame()-startFrame, health, uint32(bear.Flags()), uint32(host.Flags()))
	})

	sc.Wait(30, name+" settle after release")
	sc.add(0, name+" verify completion", func() {
		if host == nil || player == nil || bear == nil || startFrame == 0 {
			e2eError(fmt.Errorf("Con01a bear setpiece completion state is missing"))
			return
		}
		health, _ := bear.Health()
		if !damageSeen || health > 0 {
			e2eError(fmt.Errorf("Con01a scripted bear did not take lethal damage: health=%d->%d flags=%#x",
				initialHealth, health, uint32(bear.Flags())))
			return
		}
		if !clientSeen || !clientHitSeen || clientDamage != int16(-initialHealth) {
			e2eError(fmt.Errorf("Con01a scripted bear damage was not visible to the client: drawable=%t hit=%t delta=%d want=%d",
				clientSeen, clientHitSeen, clientDamage, -initialHealth))
			return
		}
		if host.Flags().Has(object.FlagNoUpdate) {
			e2eError(fmt.Errorf("Con01a bear setpiece left the player frozen: flags=%#x", uint32(host.Flags())))
			return
		}
		e2eLog.Printf("CON01A BEAR SETPIECE VERIFIED: start=%d end=%d elapsed=%d polygon=%d health=%d->%d client-damage=%d bear-defeated=true player-released=true",
			startFrame, noxServer.Frame(), noxServer.Frame()-startFrame, polygonID, initialHealth, health, clientDamage)
	})
}

func wizard1UrchinStats() (int, int, *server.Object) {
	var horvath *server.Object
	var urchins, health int
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.EqualID("Horvath") {
			horvath = obj
		}
		typ := obj.ObjectTypeC()
		if typ == nil || typ.ID() != "Urchin" || obj.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			continue
		}
		urchins++
		cur, _ := obj.Health()
		health += cur
	}
	return urchins, health, horvath
}

func wizard1UrchinObjects() []*server.Object {
	var out []*server.Object
	for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
		typ := obj.ObjectTypeC()
		if typ != nil && typ.ID() == "Urchin" {
			out = append(out, obj)
		}
	}
	return out
}

func (sc *e2eScenario) CaptureWizard1Urchins(name string) {
	sc.add(0, name, func() {
		count, health, horvath := wizard1UrchinStats()
		if horvath == nil || count < 12 {
			e2eError(fmt.Errorf("WIZARD1 setup incomplete: Horvath=%p Urchins=%d", horvath, count))
			return
		}
		sc.wizard1InitialUrchins = make(map[*server.Object]struct{})
		for _, obj := range wizard1UrchinObjects() {
			sc.wizard1InitialUrchins[obj] = struct{}{}
		}
		sc.wizard1UrchinsBefore, sc.wizard1UrchinHPBefore = count, health
		e2eLog.Printf("WIZARD1 LIGHTNING BASELINE: frame=%d Urchins=%d HP=%d", noxServer.Frame(), count, health)
	})
}

func (sc *e2eScenario) EnterWizard1UrchinSetupTrigger(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("Wizard 1 player is missing"))
			return
		}
		_, setupIndex := noxServer.S().NoxScriptVM.FuncByName("UrchinSetup")
		if setupIndex < 0 {
			e2eError(fmt.Errorf("WIZARD1 UrchinSetup NoxScript function is missing"))
			return
		}
		var trigger *server.Object
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			if !obj.Class().Has(object.ClassTrigger) || !obj.Flags().Has(object.FlagEnabled) ||
				obj.UpdateDataTrigger().ScriptCollide.Func != int32(setupIndex) {
				continue
			}
			trigger = obj
			break
		}
		if trigger == nil {
			e2eError(fmt.Errorf("WIZARD1 UrchinSetup collision trigger is missing"))
			return
		}
		asObjectS(player).SetPos(trigger.WorldPosition)
		e2eLog.Printf("WIZARD1 PLAYER ENTERED SETUP TRIGGER: frame=%d id=%d pos=%v", noxServer.Frame(), trigger.ScriptID(), player.WorldPosition)
	})
}

func (sc *e2eScenario) AssertWizard1UrchinsSpawned(name string) {
	spawned := make(map[*server.Object]struct{})
	sc.addWhen(0, name, 1200, func() bool {
		for _, obj := range wizard1UrchinObjects() {
			if _, initial := sc.wizard1InitialUrchins[obj]; !initial {
				spawned[obj] = struct{}{}
			}
		}
		return len(spawned) >= 12
	}, func() {
		count, health, _ := wizard1UrchinStats()
		e2eLog.Printf("WIZARD1 URCHINS SPAWNED: frame=%d cumulative=%d alive=%d->%d HP=%d->%d",
			noxServer.Frame(), len(spawned), sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health)
		sc.wizard1UrchinsBefore, sc.wizard1UrchinHPBefore = count, health
	})
}

func (sc *e2eScenario) AssertWizard1LightningKills(name string) {
	sc.add(0, name, func() {
		count, health, horvath := wizard1UrchinStats()
		if horvath == nil || horvath.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
			sc.wizard1UrchinsBefore-count < 5 || sc.wizard1UrchinHPBefore-health < 40 {
			e2eError(fmt.Errorf("WIZARD1 lightning encounter: Horvath=%p Urchins=%d->%d HP=%d->%d frame=%d",
				horvath, sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health, noxServer.Frame()))
			return
		}
		e2eLog.Printf("WIZARD1 LIGHTNING KILLS: frame=%d Urchins=%d->%d HP=%d->%d",
			noxServer.Frame(), sc.wizard1UrchinsBefore, count, sc.wizard1UrchinHPBefore, health)
	})
}

func (sc *e2eScenario) WaitWizard1MultipleLightningHits(name string) {
	hits := make(map[int]uint32)
	sc.addWhen(0, name, 1200, func() bool {
		_, _, horvath := wizard1UrchinStats()
		if horvath == nil {
			return false
		}
		for obj := noxServer.Objs.First(); obj != nil; obj = obj.Next() {
			typ := obj.ObjectTypeC()
			if typ == nil || typ.ID() != "Urchin" || obj.DamageSource != horvath ||
				obj.DamageFrame < sc.wizard1LightningStart {
				continue
			}
			hitType := object.DamageType(obj.DamageType)
			if hitType != object.DamageElectric && hitType != object.DamageAirborneElectric {
				continue
			}
			hits[obj.ScriptID()] = obj.DamageFrame
		}
		return len(hits) >= 5
	}, func() {
		e2eLog.Printf("WIZARD1 HORVATH LIGHTNING HITS: frame=%d distinct Urchins=%d", noxServer.Frame(), len(hits))
	})
}

func (sc *e2eScenario) MoveWizard1PlayerNearHorvath(name string) {
	sc.add(0, name, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("Wizard 1 player is missing"))
			return
		}
		asObjectS(player).SetPos(types.Ptf(2365, 3500))
		sc.wizard1LightningStart = noxServer.Frame()
		e2eLog.Printf("WIZARD1 PLAYER MOVED: frame=%d pos=%v", noxServer.Frame(), player.WorldPosition)
	})
}

func (sc *e2eScenario) ClickChapterBriefing(name string) {
	var briefing *gui.Window
	sc.addWhen(0, name, 1200, func() bool {
		briefing = legacy.BriefingWindow_69F498()
		return briefing != nil && !briefing.GetFlags().IsHidden() &&
			noxClient.GUI.Captured() == briefing && legacy.BriefingActive_450560() != 0 &&
			memmap.Uint32(0x5D4594, 831248) != 0
	}, func() {
		// Map entry sends MSG_CHAPTER_END even after a forced map switch.
		// Dismiss the real captured briefing through mouse input before
		// exercising in-game dialogs; releasing the autosave pause alone
		// leaves the briefing intercepting all subsequent button clicks.
		pos := briefing.GlobalPos().Add(briefing.Size().Div(2))
		e2eLog.Printf("CHAPTER BRIEFING CLICK: point=%v map=%q", pos, legacy.CurrentMapName_409B40())
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
	sc.addWhen(0, name+" wait for release", 1200, func() bool {
		return briefing != nil && noxClient.GUI.Captured() != briefing && legacy.BriefingActive_450560() == 0
	}, func() {
		e2eLog.Printf("CHAPTER BRIEFING CLOSED: map=%q frame=%d", legacy.CurrentMapName_409B40(), noxServer.Frame())
	})
}
