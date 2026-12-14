package opennox

import (
	"context"
	"fmt"
	"image"
	"os"
	"time"

	"gopkg.in/yaml.v2"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/xwis"
)

type e2eFileYML struct {
	ScreenReference  *e2eScreenReference `yaml:"screen-reference,omitempty"`
	ScreenReferences e2eScreenReferences `yaml:"screen-references,omitempty"`
	MapProfile       string              `yaml:"map-profile,omitempty"`
	Steps            []e2eStepYML        `yaml:"steps"`
}

type e2eStepYML struct {
	AwardMessageVariant *int  `yaml:"award-message-variant,omitempty"`
	CastMessageVariants []int `yaml:"cast-message-variants,omitempty"`

	Action   string        `yaml:"action"`
	Time     uint64        `yaml:"dt,omitempty"`
	Dur      time.Duration `yaml:"dur,omitempty"`
	Name     string        `yaml:"name,omitempty"`
	Role     string        `yaml:"role,omitempty"`
	Text     string        `yaml:"text,omitempty"`
	TextID   strman.ID     `yaml:"text-id,omitempty"`
	X        int           `yaml:"x,omitempty"`
	Y        int           `yaml:"y,omitempty"`
	Ang      float64       `yaml:"ang,omitempty"`
	Row      int           `yaml:"row,omitempty"`
	Slot     int           `yaml:"slot,omitempty"`
	Extent   uint32        `yaml:"extent,omitempty"`
	Spell    int           `yaml:"spell,omitempty"`
	Item     string        `yaml:"item,omitempty"`
	Creature string        `yaml:"creature,omitempty"`
	Handler  string        `yaml:"handler,omitempty"`
	Expected string        `yaml:"expect-handler,omitempty"`
	Drop     string        `yaml:"drop-handler,omitempty"`
	Owned    bool          `yaml:"owned-by-player,omitempty"`
	Modifier string        `yaml:"modifier,omitempty"`
	Mask     uint32        `yaml:"mask,omitempty"`
	Count    int           `yaml:"count,omitempty"`
	Amount   int           `yaml:"amount,omitempty"`
	Max      int           `yaml:"max,omitempty"`
	Price    int           `yaml:"price,omitempty"`
	Gold     int           `yaml:"gold,omitempty"`
	Health   int           `yaml:"health,omitempty"`
	Color    int           `yaml:"color,omitempty"`
	Map      string        `yaml:"map,omitempty"`
	GameMode string        `yaml:"game-mode,omitempty"`
	Class    string        `yaml:"class,omitempty"`
	Function string        `yaml:"function,omitempty"`
	Full     bool          `yaml:"full,omitempty"`
	Mode     int           `yaml:"mode,omitempty"`
	Active   bool          `yaml:"active,omitempty"`
	Event    *e2eStepRaw   `yaml:"ev,omitempty"`
}

func (sc *e2eScenario) Load(path string) {
	e2eLog.Printf("LOAD: %s", path)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	var list e2eFileYML
	err = yaml.Unmarshal(data, &list)
	if err != nil {
		panic(err)
	}
	sc.screenReferences = list.ScreenReferences
	if list.ScreenReference != nil {
		sc.screenReferences = append(sc.screenReferences, list.ScreenReference)
	}
	for _, l := range list.Steps {
		dt := time.Duration(l.Time)
		if l.Dur != 0 {
			dt = l.Dur
		}
		switch l.Action {
		case "checkpoint":
			sc.Wait(dt, l.Name)
			// A blocking peer operation may advance virtual time. Queue the
			// following phase from the current clock after this one finishes.
			sc.Exec()
		case "quit":
			sc.Quit(dt)
		case "check-console-commands":
			sc.Wait(dt, "")
			sc.CheckConsoleCommands(l.Name)
		case "check-multiplayer-chat":
			sc.Wait(dt, "")
			sc.CheckMultiplayerChat(l.Role, l.Name)
		case "check-multiplayer-chat-exchange":
			sc.Wait(dt, "")
			sc.CheckMultiplayerChatExchange(l.Role, l.Name)
		case "assert-item-amount-icon":
			sc.Wait(dt, "")
			sc.AssertItemAmountIcon(l.Item, l.Name)
		case "check-trap-quickbar-icons":
			sc.Wait(dt, "")
			sc.CheckTrapQuickbarIcons(l.Name)
		case "check-book-reward-default":
			sc.Wait(dt, "")
			sc.CheckBookRewardDefault(spell.ID(l.Spell), l.Active, l.AwardMessageVariant, l.Name)
		case "check-award-frame-pacing":
			sc.Wait(dt, "")
			sc.CheckAwardFramePacing(l.Name)
		case "check-level-up-controls":
			sc.Wait(dt, "")
			sc.CheckLevelUpControls(l.Text == "ability-reward")
		case "check-ai-script-slot-reuse":
			sc.Wait(dt, "")
			sc.CheckAIScriptSlotReuse(l.Text, l.Name)
		case "check-quickbar-buff-cast":
			sc.Wait(dt, "")
			sc.CheckQuickbarBuffCast(spell.ID(l.Spell), l.AwardMessageVariant, l.CastMessageVariants, l.Name)
		case "check-npc-dialog-repeat":
			sc.Wait(dt, "")
			sc.CheckNPCDialogRepeat(l.Count, l.Name)
		case "check-wounded-apprentice":
			sc.Wait(dt, "")
			sc.CheckWoundedApprentice(l.Name)
		case "check-warrior-ability":
			sc.Wait(dt, "")
			sc.CheckWarriorAbility(server.Ability(l.Spell), l.Name, l.Text)
		case "check-manual-save-load":
			sc.Wait(dt, "")
			sc.CheckManualSaveLoad(l.Slot, l.Name)
		case "audit-client-options":
			sc.Wait(dt, "")
			sc.AuditClientOptions(l.Mode, l.Name)
		case "check-main-options-lifecycle":
			sc.Wait(dt, "")
			sc.CheckMainOptionsLifecycle4AA6B0(l.Mode, l.Name)
		case "click-main-options-back":
			sc.Wait(dt, "")
			sc.ClickMainOptionsBack4AA6B0(l.Name)
		case "select-manual-campaign-save":
			sc.Wait(dt, "")
			sc.SelectManualCampaignSave(l.Slot, l.Name)
		case "assert-manual-save-restored":
			sc.Wait(dt, "")
			sc.AssertManualSaveRestored(l.Name)
		case "check-warrior-charge-collision":
			sc.Wait(dt, "")
			sc.CheckWarriorChargeCollision(l.Text, l.Name)
		case "check-warrior-flagball-charge":
			sc.Wait(dt, "")
			sc.CheckWarriorFlagBallCharge(l.Name)
		case "slow":
			sc.Slow(dt)
		case "wait":
			sc.Wait(dt, l.Name)
		case "move":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Move(l.X, l.Y, l.Name)
		case "check-ground-item-tooltip":
			sc.Wait(dt, "")
			sc.CheckGroundItemTooltip(l.Item, l.Creature, l.Text, l.TextID, l.Amount, image.Pt(l.X, l.Y), l.Name)
		case "check-object-tooltip-cleared":
			sc.Wait(dt, "")
			sc.CheckObjectTooltipCleared(l.Name)
		case "check-object-hover-cursor":
			sc.Wait(dt, "")
			sc.CheckObjectHoverCursor(l.Item, l.Mode, l.Name)
		case "audit-npc-clothing":
			sc.Wait(dt, "")
			sc.AuditNPCClothing(l.Name)
		case "check-npc-hover-sound":
			sc.Wait(dt, "")
			sc.CheckNPCHoverSound(l.Item, l.Name)
		case "check-clothing-death":
			sc.Wait(dt, "")
			sc.CheckClothingDeath(l.Mode == 1, l.Item, l.Name)
		case "minimap":
			sc.Wait(dt, "")
			sc.Key(keybind.KeyTab, l.Name)
		case "check-minimap-clipping":
			sc.Wait(dt, "")
			sc.CheckMinimapClipping(l.Name)
		case "check-inventory-clipping":
			sc.Wait(dt, "")
			sc.CheckInventoryClipping(l.Mode, l.Name)
		case "click-inventory-scroll":
			sc.Wait(dt, "")
			sc.ClickInventoryScroll(l.Mode == 0, l.Name)
		case "click-inventory-identify":
			sc.Wait(dt, "")
			sc.ClickInventoryIdentify(l.Name)
		case "drag-inventory-alternate":
			sc.Wait(dt, "")
			sc.DragInventoryItemToAlternate(l.Item, l.Name)
		case "check-item-description-clipping":
			sc.Wait(dt, "")
			sc.CheckItemDescriptionClipping(l.Mode, l.Name)
		case "click-item-description-scroll":
			sc.Wait(dt, "")
			sc.ClickItemDescriptionScroll(l.Name)
		case "open-multiplayer":
			sc.Wait(dt, "")
			sc.ClickLeft(l.X, l.Y, l.Name)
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
				st.authenticate = func(context.Context, string, westwoodProfile, int, westwoodChatOptions) westwoodLoginResult {
					return westwoodLoginResult{}
				}
			})
			sc.ClickSlowLeft(202, 624, "log in to Westwood Online")
			sc.addWhen(0, "wait for the Westwood Online server list", 120, func() bool {
				st := winWestwoodOnline
				return st != nil && st.attempt != nil && st.attempt.serverList != nil
			}, nil)
			sc.ClickSlowLeft(381, 519, "confirm the XWIS server")
			sc.addWhen(0, "wait for Westwood Online lobby", 120, func() bool {
				return winWestwoodLobby != nil && winWestwoodLobby.anim.State() == gui.AnimInDone
			}, nil)
			sc.ClickSlowLeft(851, 699, "open the online server list")
		case "click":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickLeft(l.X, l.Y, l.Name)
		case "set-player-equipment-palette":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetPlayerEquipmentPalette(l.Color, l.Name)
		case "click-inventory-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickInventoryItem(l.Item, l.Name)
		case "click-item-amount-accept":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickItemAmountAccept(image.Pt(l.X, l.Y), l.Name)
		case "click-chapter-briefing":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickChapterBriefing(l.Name)
		case "interact-named-npc":
			sc.Wait(dt, "")
			sc.InteractNamedNPC(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "use-named-object":
			sc.Wait(dt, "")
			sc.UseNamedObject(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "pickup-named-object-input":
			sc.Wait(dt, "")
			sc.PickupNamedObject(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "pickup-map-object-input":
			sc.Wait(dt, "")
			sc.PickupMapObjectInput(l.Extent, l.Item, image.Pt(l.X, l.Y), l.Name)
		case "strike-named-monster":
			sc.Wait(dt, "")
			sc.StrikeNamedMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "strike-nearest-monster":
			sc.Wait(dt, "")
			sc.StrikeNearestMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "cast-at-nearest-monster-input":
			sc.Wait(dt, "")
			sc.CastAtNearestMonsterInput(l.Item, image.Pt(l.X, l.Y), l.Slot, l.Count, l.Name)
		case "click-npc-dialog-done":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickNPCDialogDone(l.Name)
		case "click-npc-dialog-yes":
			sc.Wait(dt, "")
			sc.ClickNPCDialogYes(l.Name)
		case "prepare-war03b-wolf-purchase":
			sc.Wait(dt, "")
			sc.PrepareWar03bWolfPurchase(l.Name)
		case "open-henrick-dialog":
			sc.Wait(dt, "")
			sc.OpenHenrickDialog(l.Name)
		case "assert-war03b-wolf-purchase":
			sc.Wait(dt, "")
			sc.AssertWar03bWolfPurchase(l.Count, l.Name)
		case "contact-purchased-wolf-exit":
			sc.Wait(dt, "")
			sc.ContactPurchasedWolfExit(l.Map, l.Name)
		case "assert-purchased-wolf-transition":
			sc.Wait(dt, "")
			sc.AssertPurchasedWolfTransition(l.Name)
		case "assert-openal-playback":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertOpenALPlayback(l.Full, l.Name)
		case "check-gameplay-audio":
			sc.Wait(dt, "")
			sc.CheckGameplayAudio(l.Mode, l.Text, l.Name)
		case "check-ambient-audio":
			sc.Wait(dt, "")
			sc.CheckAmbientAudio(l.Mode, l.Name)
		case "check-shop-audio":
			sc.Wait(dt, "")
			sc.CheckShopAudio(l.Mode, l.Count, l.Text, l.Name)
		case "open-peer-shop":
			sc.Wait(dt, "")
			sc.OpenPeerShop(l.Item, l.Name)
		case "assert-peer-player-gold":
			sc.Wait(dt, "")
			sc.AssertPeerPlayerGold(l.Gold, l.Name)
		case "check-door-audio":
			sc.Wait(dt, "")
			sc.CheckDoorAudio(l.Name)
		case "interact":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickSlowLeft(l.X, l.Y, l.Name)
		case "walk":
			sc.WalkFor(l.Ang, dt, l.Name)
		case "walk-start":
			sc.WalkStart(l.Ang, dt, l.Name)
		case "walk-dir":
			sc.WalkDir(l.Ang, dt, l.Name)
		case "walk-stop":
			sc.WalkEnd()
		case "run":
			sc.RunFor(l.Ang, dt, l.Name)
		case "run-to-world":
			sc.Wait(dt, "")
			sc.MoveToWorld(image.Pt(l.X, l.Y), false, l.Name)
		case "walk-to-world":
			sc.Wait(dt, "")
			sc.MoveToWorld(image.Pt(l.X, l.Y), true, l.Name)
		case "wait-player-near-world":
			sc.Wait(dt, "")
			sc.WaitPlayerNearWorld(image.Pt(l.X, l.Y), l.Name)
		case "run-start":
			sc.RunStart(l.Ang, dt, l.Name)
		case "run-dir":
			sc.RunDir(l.Ang, dt, l.Name)
		case "run-stop":
			sc.RunEnd()
		case "screen":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Screen(l.Name)
		case "assert-coop-autosave-selected":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCoopAutosaveSelected(l.Map, l.Class, l.Name)
		case "esc":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyEsc, l.Name)
		case "inventory":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyI, l.Name)
		case "jump":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeySpace, l.Name)
		case "melee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Melee(l.Ang, l.Name)
		case "switch-map":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SwitchMap(l.Map, l.Name)
		case "enter-quest-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.EnterQuestExit(l.Name)
		case "assert-quest-stage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestStage(l.Count, l.Map, l.Name)
		case "observe-quest-map-selection":
			sc.Wait(dt, "")
			sc.ObserveQuestMapSelection(l.Name)
		case "assert-quest-selected-map":
			sc.Wait(dt, "")
			sc.AssertQuestSelectedMap(l.Count, l.Name)
		case "capture-quest-map-audit-frame":
			sc.Wait(dt, "")
			sc.CaptureQuestMapAuditFrame(l.Name)
		case "walk-quest":
			sc.WalkQuest(l.Ang, dt, l.Name)
		case "assert-quest-minion":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestMinion(l.Creature, l.Count, l.Name)
		case "assert-quest-generators":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestGenerators(l.Count, l.Name)
		case "check-quest-minion-combat":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestMinionCombat(l.Creature, l.Name)
		case "check-quest-player-deaths":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestPlayerDeaths(l.Name)
		case "check-quest-golem-pierce":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckQuestGolemPierce(l.Count, l.Name)
		case "set-objective-game-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetObjectiveGameMode(l.GameMode, l.Name)
		case "assert-objective-game-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertObjectiveGameMode(l.GameMode, l.Name)
		case "reset-flagball":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ResetFlagball(l.Name)
		case "approach-flagball":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachFlagball(l.Name)
		case "join-objective-team":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.JoinObjectiveTeam(l.Name)
		case "create-objective-teams":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateObjectiveTeams(l.Name)
		case "reset-objective-teams":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ResetObjectiveTeams(l.Name)
		case "assert-flagball-carried":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFlagballCarried(l.Name)
		case "approach-flagball-goal":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachFlagballGoal(l.Name)
		case "assert-flagball-scored":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFlagballScored(l.Name)
		case "approach-stock-crown":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ApproachStockCrown(l.Name)
		case "assert-crown-state":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCrownState(l.Owned, l.Name)
		case "click-observer-mode":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickObserverMode(l.Name)
		case "wait-map":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitMap(l.Map, l.Name)
		case "assert-manual-chat-spawn":
			sc.AssertManualChatSpawn(l.Name)
		case "wait-client-connected":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitClientConnected(l.Name)
		case "wait-forced-coop-autosave":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitForcedCoopAutosave(l.Name)
		case "call-noxscript-function":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CallNoxScriptFunction(l.Function, l.Name)
		case "run-con02a-necromancer-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon02aNecromancerSetpiece(l.Name)
		case "run-con02a-charm-wolf-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon02aCharmWolfSetpiece(l.Name)
		case "create-transition-summons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionSummons(l.Name)
		case "create-transition-spell-pets":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionSpellPets(l.Name)
		case "create-transition-pixies":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CreateTransitionPixies(l.Name)
		case "enter-pet-transition-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.EnterPetTransitionExit(l.Map, l.Name)
		case "contact-pet-transition-exit":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ContactPetTransitionExit(l.Map, l.Name)
		case "assert-transition-summons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTransitionSummons(l.Name)
		case "capture-campaign-pet-save":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CaptureCampaignPetSave(l.Name)
		case "assert-campaign-pets-reloaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertCampaignPetsReloaded(l.Name)
		case "assert-quest-transition-pets-removed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuestTransitionPetsRemoved(l.Name)
		case "run-war01a-wizard-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunWar01aWizardSetpiece(l.Name)
		case "run-con01a-bear-setpiece":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.RunCon01aBearSetpiece(l.Name)
		case "capture-wizard1-urchins":
			sc.CaptureWizard1Urchins(l.Name)
		case "enter-wizard1-urchin-setup-trigger":
			sc.EnterWizard1UrchinSetupTrigger(l.Name)
		case "assert-wizard1-urchins-spawned":
			sc.AssertWizard1UrchinsSpawned(l.Name)
		case "assert-wizard1-lightning-kills":
			sc.AssertWizard1LightningKills(l.Name)
		case "wait-wizard1-multiple-lightning-hits":
			sc.WaitWizard1MultipleLightningHits(l.Name)
		case "move-wizard1-player-near-horvath":
			sc.MoveWizard1PlayerNearHorvath(l.Name)
		case "assert-door-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDoorXferLoaded(l.Name)
		case "assert-trigger-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTriggerXferLoaded(l.Name)
		case "assert-hole-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertHoleXferLoaded(l.Name)
		case "assert-transporter-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTransporterXferLoaded(l.Name)
		case "assert-elevator-xfer-loaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertElevatorXferLoaded(l.Name)
		case "observe-elevator-boarding":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObserveElevatorBoarding(l.Extent, l.Name)
		case "observe-player-target":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObservePlayerTarget(l.Name)
		case "exercise-elevator-round-trip":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ExerciseElevatorRoundTrip(l.Name)
		case "assert-npc-equipment-visible":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNPCEquipmentVisible(l.Name)
		case "assert-equipment-colors":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEquipmentColors(l.Mode, l.Name)
		case "place-player-on-lava":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PlacePlayerOnLava(l.Name)
		case "assert-player-lava-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerLavaDamage(l.Name)
		case "arm-player-flame-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerFlameDamage(l.Name)
		case "assert-player-flame-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerFlameDamage(l.Name)
		case "arm-monster-food-consumption":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmMonsterFoodConsumption(l.Creature, l.Item, l.Name)
		case "assert-monster-food-consumed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterFoodConsumed(l.Name)
		case "arm-player-hud-bars":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerHUDBars(l.Name)
		case "assert-player-hud-bars":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDBars(l.Name)
		case "arm-player-poison":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmPlayerPoison(l.Name)
		case "check-player-status-animation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerStatusAnimation(l.Text, l.Name)
		case "check-player-status-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerStatusSpell(l.Text, l.Name)
		case "check-mutual-status-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMutualStatusSpell(l.Text, l.Name)
		case "check-fist-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFistSpell(l.Count, l.Name)
		case "check-meteor-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorSpell(l.Count, l.Text, l.Name)
		case "check-restore-spell":
			sc.Wait(dt, "")
			sc.CheckRestoreSpell(l.Count, l.Text, l.Name)
		case "check-toxic-cloud-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckToxicCloudSpell(l.Count, l.Text, l.Name)
		case "check-trigger-glyph-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTriggerGlyphSpell(l.Count, l.Text, l.Name)
		case "check-telekinesis-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTelekinesisSpell(l.Count, l.Text, l.Name)
		case "check-lock-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckLockSpell(l.Count, l.Name)
		case "check-mark-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMarkSpell(l.Count, l.Name)
		case "check-mark-slots-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMarkSlotsSpell(l.Count, l.Name)
		case "check-earthquake-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEarthquakeSpell(l.Count, l.Text, l.Name)
		case "check-npc-earthquake-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCEarthquakeSpell(l.Count, l.Name)
		case "check-cleansing-flame-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckCleansingFlameSpell(l.Count, l.Text, l.Name)
		case "check-meteor-player-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorPlayerDamage(l.Count, l.Text, l.Name)
		case "check-meteor-shower-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMeteorShowerSpell(l.Count, l.Text, l.Name)
		case "check-fist-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFistUnitDamage(l.Count, l.Text, l.Name)
		case "check-sentry-globe":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSentryGlobe(l.Text, l.Name)
		case "check-player-spike-collision":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerSpikeCollision(l.Item, l.Name)
		case "check-spike-switch-visual":
			sc.Wait(dt, "")
			sc.CheckSpikeSwitchVisual(l.Name)
		case "check-ai-first-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIFirstAttack(l.Text, l.Name)
		case "check-ai-sustained-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAISustainedAttack(l.Text, l.Name)
		case "check-npc-attack-animation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCAttackAnimation(l.Item, l.Name)
		case "check-npc-incoming-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckNPCIncomingAttack(l.Item, l.Name)
		case "check-player-bow":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerBow(l.Item, l.Name)
		case "check-player-plasma":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerPlasma(l.Name)
		case "check-charm-effect":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckCharmEffect(l.Name)
		case "check-shop-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(false, true, l.Name)
		case "check-arena-shop-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(false, false, l.Name)
		case "check-dialog-movement":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShopMovement(true, true, l.Name)
		case "check-raw-regeneration-native":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckRawRegenerationNative(l.Name)
		case "check-modifier-native":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckModifierPredicatesNative(l.Text, l.Name)
		case "check-ai-inversion":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIInversion(l.Text, l.Name)
		case "check-ai-fear":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIFear(l.Text, l.Name)
		case "check-ai-blink":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIBlink(l.Text, l.Name)
		case "check-ai-retreat":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreat(l.Text, l.Name)
		case "check-ai-retreat-food":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreatFood(l.Text, l.Name)
		case "check-ai-retreat-periodic-food":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckAIRetreatPeriodicFood(l.Text, l.Name)
		case "check-fireball-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFireballUnitDamage(l.Count, l.Text, l.Name)
		case "check-powder-barrel-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPowderBarrelDamage(l.Item, l.Name)
		case "check-environment-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckEnvironmentDamage(l.Item, l.Name)
		case "check-spell-unit-matrix":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSpellUnitMatrix(l.Text, l.Name)
		case "check-trap-projectile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckTrapProjectileDamage(l.Item, l.Name)
		case "check-greatsword-missile-defense":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckGreatSwordMissileDefense(l.Count, l.Text, l.Name)
		case "check-magic-missile-unit-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckMagicMissileUnitDamage(l.Count, l.Text, l.Name)
		case "check-push-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPushSpell(l.Count, l.Text, l.Name)
		case "check-pull-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPullSpell(l.Count, l.Text, l.Name)
		case "check-fumble-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckFumbleSpell(l.Count, l.Text, l.Name)
		case "check-poison-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPoisonSpell(l.Count, l.Text, l.Name)
		case "check-shock-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShockSpell(l.Count, l.Text, l.Name)
		case "check-shock-retaliation":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckShockRetaliation(l.Text, l.Name)
		case "check-player-thrown-weapon":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerThrownWeapon(l.Item, l.Name)
		case "check-player-hammer":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerHammer(l.Name)
		case "check-player-armor-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerArmorReport(l.Item, l.Name)
		case "check-player-quest-keys-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerQuestKeysReport(l.Count, l.Amount, l.Name)
		case "check-secret-wall-touch":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSecretWallTouch(l.Name)
		case "check-wall-switch-minimap":
			sc.Wait(dt, "")
			sc.CheckWallSwitchMinimap(l.Mode, l.Name)
		case "check-player-item-enchantment-report":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerItemEnchantmentReport(l.Item, l.Name)
		case "assert-player-hud-poisoned":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDPoisoned(l.Name)
		case "assert-player-poison-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerPoisonDamage(l.Name)
		case "cure-player-poison":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CurePlayerPoison(l.Item, l.Name)
		case "assert-player-hud-poison-cleared":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerHUDPoisonCleared(l.Name)
		case "arm-oval-shield":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmOvalShield(l.Name)
		case "assert-oval-shield-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertOvalShieldUpdate(l.Name)
		case "assert-shield-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShieldDamage(l.Name)
		case "arm-channel-life":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmChannelLife(l.Name)
		case "assert-channel-life-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChannelLifeUpdate(l.Name)
		case "arm-firewalk":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmFirewalk(l.Name)
		case "assert-firewalk-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFirewalkUpdate(l.Name)
		case "arm-greater-heal":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmGreaterHeal(l.Name)
		case "assert-greater-heal-update":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGreaterHealUpdate(l.Name)
		case "arm-force-of-nature":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmForceOfNature(l.Name)
		case "assert-force-of-nature-charge-removed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureChargeRemoved(l.Name)
		case "assert-force-of-nature-launched":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureLaunched(l.Name)
		case "assert-force-of-nature-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertForceOfNatureCompleted(l.Name)
		case "arm-death-ball-fragment":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDeathBallFragment(l.Name)
		case "assert-death-ball-fragment-lifetime-boundary":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDeathBallFragmentLifetimeBoundary(l.Name)
		case "assert-death-ball-fragment-expired":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDeathBallFragmentExpired(l.Name)
		case "arm-mana-bomb":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmManaBomb(l.Name)
		case "assert-mana-bomb-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertManaBombUpdateAndCancel(l.Name)
		case "assert-mana-bomb-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertManaBombCompleted(l.Name)
		case "arm-chain-lightning":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmChainLightning(l.Name)
		case "arm-duration-ray-draws":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDurationRayDraws(l.Name)
		case "assert-duration-ray-draws-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDurationRayDrawsAndCleanup(l.Name)
		case "assert-chain-lightning-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChainLightningUpdateAndCancel(l.Name)
		case "assert-chain-lightning-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertChainLightningCompleted(l.Name)
		case "arm-energy-bolt":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmEnergyBolt(l.Name)
		case "assert-energy-bolt-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltUpdateAndCancel(l.Name)
		case "assert-energy-bolt-stem":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltStem(l.Name)
		case "assert-energy-bolt-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEnergyBoltCompleted(l.Name)
		case "arm-drain-mana":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmDrainMana(l.Name)
		case "assert-drain-mana-update-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDrainManaUpdateAndCancel(l.Name)
		case "assert-drain-mana-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertDrainManaCompleted(l.Name)
		case "arm-turn-undead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTurnUndead(l.Name)
		case "assert-turn-undead-active-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTurnUndeadActiveAndCancel(l.Name)
		case "assert-turn-undead-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTurnUndeadCompleted(l.Name)
		case "arm-blink":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmBlink(l.Name)
		case "assert-blink-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertBlinkCompleted(l.Name)
		case "arm-swap":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmSwap(l.Name)
		case "assert-swap-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertSwapCompleted(l.Name)
		case "arm-teleport-to-target":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportToTarget(l.Name)
		case "assert-teleport-to-target-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportToTargetCompleted(l.Name)
		case "arm-teleport-pop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportPop(l.Name)
		case "assert-teleport-pop-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportPopCompleted(l.Name)
		case "arm-teleport-to-mark":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmTeleportToMark(l.Name)
		case "assert-teleport-to-mark-completed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertTeleportToMarkCompleted(l.Name)
		case "arm-moonglow":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmMoonglow(l.Name)
		case "assert-moonglow-and-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMoonglowAndCancel(l.Name)
		case "assert-moonglow-destroyed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMoonglowDestroyed(l.Name)
		case "arm-color-light":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmColorLight(l.Name)
		case "assert-color-light-rendered-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertColorLightRenderedAndCleanup(l.Name)
		case "assert-polygons":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPolygons(l.Name)
		case "assert-host-server-name":
			sc.add(dt, l.Name, func() {
				text := gui.EntryFieldValue(noxClient.GUI.ChildByID(10101))
				name := noxServer.getServerName()
				if text != l.Text || name != l.Text {
					e2eError(fmt.Errorf("host server name: entry=%q live=%q, want %q", text, name, l.Text))
				}
			})
		case "arm-advanced-server-options":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmAdvancedServerOptions(l.Name)
		case "assert-advanced-server-options-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertAdvancedServerOptionsAndCleanup(l.Name)
		case "arm-rank-window":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmRankWindow(l.Name)
		case "assert-rank-window-and-cleanup":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertRankWindowAndCleanup(l.Name)
		case "place-ground-item-on-lava":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PlaceGroundItemOnLava(l.Name)
		case "assert-ground-item-lava-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemLavaDamage(l.Name)
		case "smoke-blast":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SmokeBlast(l.Name)
		case "damage-poof":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DamagePoof(l.Name)
		case "mana-bomb-cancel":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ManaBombCancel(l.Name)
		case "turn-undead-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.TurnUndeadFX(l.Name)
		case "projectile-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ProjectileFX(l.Name)
		case "misc-spell-fx":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.MiscSpellFX(l.Name)
		case "object-death-spawns":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ObjectDeathSpawns(l.Name)
		case "spawn-monster":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SpawnMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "select-placed-monster":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SelectPlacedMonster(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "assert-monster-encounter":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterEncounter(l.Name)
		case "prepare-urchin-ranged-attack":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinRangedAttack(l.Name)
		case "wait-urchin-projectile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinProjectileDamage(l.Name)
		case "prepare-urchin-flee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinFlee(l.Name)
		case "wait-urchin-flee":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinFlee(l.Name)
		case "prepare-urchin-pixie-swarm":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinPixieSwarm(l.Name)
		case "wait-urchin-pixie-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinPixieDamage(l.Name)
		case "prepare-urchin-magic-missile":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PrepareUrchinMagicMissile(l.Name)
		case "wait-urchin-magic-missile-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitUrchinMagicMissileDamage(l.Name)
		case "assert-monster-shield-wear":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterShieldWear(l.Name)
		case "wait-monster-dead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitMonsterDead(l.Name)
		case "kill-zombie-for-raise":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.KillZombieForRaise(l.Name)
		case "arm-zombie-raise":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ArmZombieRaise(l.Name)
		case "wait-zombie-raised":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitZombieRaised(l.Name)
		case "wait-player-dead":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitPlayerDead(l.Name)
		case "assert-monster-world-damage":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMonsterWorldDamage(l.Name)
		case "wait-death-screen":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitDeathScreen(l.Name)
		case "click-save-load":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickSaveLoad(l.Name)
		case "click-dialog-yes":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickDialogYes(l.Name)
		case "wait-player-reloaded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitPlayerReloaded(l.Name)
		case "assert-player-moved-after-reload":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerMovedAfterReload(l.Name)
		case "grant-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.GrantInventoryItems(l.Item, l.Count, l.Name)
		case "grant-engage-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.GrantEngageItem(l.Item, l.Modifier, l.Mask, l.Name)
		case "assert-engage-item-equipped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEngageItemEquipped(l.Name)
		case "check-player-regeneration":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckPlayerRegeneration(l.Name)
		case "assert-engage-item-dequipped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEngageItemDequipped(l.Name)
		case "spawn-ground-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SpawnGroundItem(l.Item, l.Handler, l.Expected, l.Drop, l.Owned, l.Amount, image.Pt(l.X, l.Y), l.Name)
		case "pickup-ground-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.PickupGroundItem(l.Name)
		case "assert-ground-item-picked":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemPicked(l.Name)
		case "drop-ground-trap-by-gameex":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DropGroundTrapByGameEx(l.Name)
		case "assert-ground-item-consumed-extra-life":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemConsumedExtraLife(l.Name)
		case "drag-inventory-item-out":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DragInventoryItemOut(l.Item, image.Pt(l.X, l.Y), l.Name)
		case "assert-ground-item-dropped":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertGroundItemDropped(l.Name)
		case "assert-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemCount(l.Item, l.Count, l.Name)
		case "assert-server-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerInventoryItemCount(l.Item, l.Count, l.Name)
		case "assert-client-inventory-count":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertClientInventoryItemCount(l.Item, l.Count, l.Name)
		case "damage-inventory-item":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.DamageInventoryItem(l.Item, l.Health, l.Name)
		case "set-inventory-charges":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetInventoryItemCharges(l.Item, l.Amount, l.Name)
		case "assert-inventory-charges":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemCharges(l.Item, l.Amount, l.Full, l.Name)
		case "assert-inventory-health":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertInventoryItemHealth(l.Item, l.Health, l.Full, l.Name)
		case "set-player-gold":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetPlayerGold(l.Gold, l.Name)
		case "assert-player-gold":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertPlayerGold(l.Gold, l.Name)
		case "assert-item-amount":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertItemAmount(l.Amount, l.Max, l.Price, l.Name)
		case "assert-item-amount-closed":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertItemAmountClosed(l.Name)
		case "assert-shop-sale-rejection":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShopSaleRejection(l.Text, l.Name)
		case "check-p2p-trade-preview":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckP2PTradePreview(l.Name)
		case "open-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenShopFixture(l.Item, l.Count, l.Price, l.Name)
		case "close-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CloseShopFixture(l.Name)
		case "open-server-shop-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenServerShopFixture(l.Item, l.Count, l.Name)
		case "assert-map-shopkeeper-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertMapShopkeeperFieldGuide(l.Item, l.Creature, l.Name, l.Count)
		case "open-map-shopkeeper":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.OpenMapShopkeeper(l.Item, l.Name)
		case "acquire-field-guide-fixture":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AcquireFieldGuideFixture(l.Item, l.Name)
		case "assert-field-guide-reward":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideReward(l.Item, l.Name)
		case "assert-field-guide-reward-open":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideRewardOpen(l.Item, l.Name)
		case "close-field-guide-reward":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CloseFieldGuideReward(l.Name)
		case "assert-server-shop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerShop(l.Active, l.Item, l.Count, l.Name)
		case "assert-server-shop-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertServerShopFieldGuide(l.Creature, l.Count, l.Name)
		case "click-shop-field-guide":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickShopFieldGuide(l.Creature, l.Name)
		case "assert-shop-field-guide-purchased":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShopFieldGuidePurchased(l.Creature, l.Name)
		case "assert-field-guide-learned":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertFieldGuideLearned(l.Creature, l.Name)
		case "assert-shop":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertShop(l.Active, l.Mode, l.Count, l.Name)
		case "cast":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			switch l.Slot {
			default:
				fallthrough
			case 1:
				sc.Key(keybind.KeyA, l.Name)
			case 2:
				sc.Key(keybind.KeyS, l.Name)
			case 3:
				sc.Key(keybind.KeyD, l.Name)
			case 4:
				sc.Key(keybind.KeyF, l.Name)
			case 5:
				sc.Key(keybind.KeyG, l.Name)
			}
		case "spell-set-next":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyE, l.Name)
		case "spell-set-prev":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyW, l.Name)
		case "spell-set-select":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyR, l.Name)
		case "assert-spell-set-row":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertSpellSetRow(l.Row, l.Name)
		case "assert-quickbar-expanded":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuickbarExpanded(l.Active, l.Name)
		case "assert-escape-menu":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEscapeMenu(l.Active, l.Name)
		case "toggle-expanded-quickbar":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.add(0, l.Name, legacy.Nox_xxx_quickBarToggle_460920)
		case "set-quickbar-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.SetQuickbarSpell(l.Spell, l.Slot, l.Name)
		case "assert-quickbar-spell":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertQuickbarSpell(l.Spell, l.Slot, l.Name)
		case "assert-native-exit-save-location":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNativeExitSaveLocation(l.Name)
		case "assert-native-exit-coop-save":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertNativeExitCoopSave(l.Name)
		case "assert-last-spell-slot":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertLastSpellSlot(l.Slot, l.Name)
		case "raw":
			ev := l.Event
			switch ev.Type {
			case "save":
				sc.Save(ev.SaveName, ev.Hashes)
			case "move":
				sc.RawInput(dt, &seat.MouseMoveEvent{
					Relative: ev.Relative, Pos: ev.Pos, Rel: ev.Rel,
				})
			case "button":
				sc.RawInput(dt, &seat.MouseButtonEvent{
					Pressed: ev.Pressed, Button: ev.Button,
				})
			case "wheel":
				sc.RawInput(dt, &seat.MouseWheelEvent{
					Wheel: ev.Wheel, PreciseY: ev.PreciseY,
				})
			case "key":
				sc.RawInput(dt, &seat.KeyboardEvent{
					Pressed: ev.Pressed, Key: ev.Key,
				})
			case "text_edit":
				sc.RawInput(dt, &seat.TextEditEvent{
					Text: ev.Text,
				})
			case "text_input":
				sc.RawInput(dt, &seat.TextInputEvent{
					Text: ev.Text,
				})
			case "closed":
				sc.RawInput(dt, seat.WindowClosed)
			default:
				panic("unsupported type: " + ev.Type)
			}
		default:
			panic("unsupported type: " + l.Action)
		}
	}
}
