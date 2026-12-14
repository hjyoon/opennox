package opennox

import "time"

func (sc *e2eScenario) scheduleMapTransitionStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "switch-map":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SwitchMap(step.Map, step.Name)
	case "enter-quest-exit":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.EnterQuestExit(step.Name)
	case "assert-quest-stage":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuestStage(step.Count, step.Map, step.Name)
	case "observe-quest-map-selection":
		sc.Wait(dt, "")
		sc.ObserveQuestMapSelection(step.Name)
	case "assert-quest-selected-map":
		sc.Wait(dt, "")
		sc.AssertQuestSelectedMap(step.Count, step.Name)
	case "capture-quest-map-audit-frame":
		sc.Wait(dt, "")
		sc.CaptureQuestMapAuditFrame(step.Name)
	case "walk-quest":
		sc.WalkQuest(step.Ang, dt, step.Name)
	case "assert-quest-minion":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuestMinion(step.Creature, step.Count, step.Name)
	case "assert-quest-generators":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuestGenerators(step.Count, step.Name)
	case "check-quest-minion-combat":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckQuestMinionCombat(step.Creature, step.Name)
	case "check-quest-player-deaths":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckQuestPlayerDeaths(step.Name)
	case "check-quest-golem-pierce":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckQuestGolemPierce(step.Count, step.Name)
	case "wait-map":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.WaitMap(step.Map, step.Name)
	case "create-transition-summons":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CreateTransitionSummons(step.Name)
	case "create-transition-spell-pets":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CreateTransitionSpellPets(step.Name)
	case "create-transition-pixies":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CreateTransitionPixies(step.Name)
	case "enter-pet-transition-exit":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.EnterPetTransitionExit(step.Map, step.Name)
	case "contact-pet-transition-exit":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ContactPetTransitionExit(step.Map, step.Name)
	case "assert-transition-summons":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertTransitionSummons(step.Name)
	case "capture-campaign-pet-save":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CaptureCampaignPetSave(step.Name)
	case "assert-campaign-pets-reloaded":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertCampaignPetsReloaded(step.Name)
	case "assert-quest-transition-pets-removed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuestTransitionPetsRemoved(step.Name)
	default:
		return false
	}
	return true
}

func (sc *e2eScenario) scheduleAIStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-ai-script-slot-reuse":
		sc.Wait(dt, "")
		sc.CheckAIScriptSlotReuse(step.Text, step.Name)
	case "arm-monster-food-consumption":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ArmMonsterFoodConsumption(step.Creature, step.Item, step.Name)
	case "assert-monster-food-consumed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMonsterFoodConsumed(step.Name)
	case "check-ai-first-attack":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIFirstAttack(step.Text, step.Name)
	case "check-ai-sustained-attack":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAISustainedAttack(step.Text, step.Name)
	case "check-npc-attack-animation":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckNPCAttackAnimation(step.Item, step.Name)
	case "check-npc-incoming-attack":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckNPCIncomingAttack(step.Item, step.Name)
	case "check-charm-effect":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckCharmEffect(step.Name)
	case "check-ai-inversion":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIInversion(step.Text, step.Name)
	case "check-ai-fear":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIFear(step.Text, step.Name)
	case "check-ai-blink":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIBlink(step.Text, step.Name)
	case "check-ai-retreat":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIRetreat(step.Text, step.Name)
	case "check-ai-retreat-food":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIRetreatFood(step.Text, step.Name)
	case "check-ai-retreat-periodic-food":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckAIRetreatPeriodicFood(step.Text, step.Name)
	default:
		return false
	}
	return true
}

func (sc *e2eScenario) scheduleShopStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "assert-item-amount-icon":
		sc.Wait(dt, "")
		sc.AssertItemAmountIcon(step.Item, step.Name)
	case "check-shop-audio":
		sc.Wait(dt, "")
		sc.CheckShopAudio(step.Mode, step.Count, step.Text, step.Name)
	case "open-peer-shop":
		sc.Wait(dt, "")
		sc.OpenPeerShop(step.Item, step.Name)
	case "assert-peer-player-gold":
		sc.Wait(dt, "")
		sc.AssertPeerPlayerGold(step.Gold, step.Name)
	case "check-shop-movement":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckShopMovement(false, true, step.Name)
	case "check-arena-shop-movement":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckShopMovement(false, false, step.Name)
	case "check-dialog-movement":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckShopMovement(true, true, step.Name)
	case "set-player-gold":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SetPlayerGold(step.Gold, step.Name)
	case "assert-player-gold":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertPlayerGold(step.Gold, step.Name)
	case "assert-item-amount":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertItemAmount(step.Amount, step.Max, step.Price, step.Name)
	case "assert-item-amount-closed":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertItemAmountClosed(step.Name)
	case "assert-shop-sale-rejection":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertShopSaleRejection(step.Text, step.Name)
	case "check-p2p-trade-preview":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckP2PTradePreview(step.Name)
	case "open-shop-fixture":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.OpenShopFixture(step.Item, step.Count, step.Price, step.Name)
	case "close-shop-fixture":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CloseShopFixture(step.Name)
	case "open-server-shop-fixture":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.OpenServerShopFixture(step.Item, step.Count, step.Name)
	case "assert-map-shopkeeper-field-guide":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertMapShopkeeperFieldGuide(step.Item, step.Creature, step.Name, step.Count)
	case "open-map-shopkeeper":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.OpenMapShopkeeper(step.Item, step.Name)
	case "assert-server-shop":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertServerShop(step.Active, step.Item, step.Count, step.Name)
	case "assert-server-shop-field-guide":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertServerShopFieldGuide(step.Creature, step.Count, step.Name)
	case "click-shop-field-guide":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ClickShopFieldGuide(step.Creature, step.Name)
	case "assert-shop-field-guide-purchased":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertShopFieldGuidePurchased(step.Creature, step.Name)
	case "assert-shop":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertShop(step.Active, step.Mode, step.Count, step.Name)
	default:
		return false
	}
	return true
}
