package opennox

import (
	"image"
	"os"
	"time"

	"gopkg.in/yaml.v2"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/strman"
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
		case "check-award-frame-pacing":
			sc.Wait(dt, "")
			sc.CheckAwardFramePacing(l.Name)
		case "check-level-up-controls":
			sc.Wait(dt, "")
			sc.CheckLevelUpControls(l.Text == "ability-reward")
		case "check-npc-dialog-repeat":
			sc.Wait(dt, "")
			sc.CheckNPCDialogRepeat(l.Count, l.Name)
		case "check-wounded-apprentice":
			sc.Wait(dt, "")
			sc.CheckWoundedApprentice(l.Name)
		case "audit-client-options":
			sc.Wait(dt, "")
			sc.AuditClientOptions(l.Mode, l.Name)
		case "check-main-options-lifecycle":
			sc.Wait(dt, "")
			sc.CheckMainOptionsLifecycle4AA6B0(l.Mode, l.Name)
		case "click-main-options-back":
			sc.Wait(dt, "")
			sc.ClickMainOptionsBack4AA6B0(l.Name)
		case "slow":
			sc.Slow(dt)
		case "wait":
			sc.Wait(dt, l.Name)
		case "move":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Move(l.X, l.Y, l.Name)
		case "check-npc-hover-sound":
			sc.Wait(dt, "")
			sc.CheckNPCHoverSound(l.Item, l.Name)
		case "click":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickLeft(l.X, l.Y, l.Name)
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
		case "esc":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeyEsc, l.Name)
		case "jump":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.Key(keybind.KeySpace, l.Name)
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
		case "assert-manual-chat-spawn":
			sc.AssertManualChatSpawn(l.Name)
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
		case "check-secret-wall-touch":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.CheckSecretWallTouch(l.Name)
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
		case "wait-death-screen":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.WaitDeathScreen(l.Name)
		case "click-dialog-yes":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.ClickDialogYes(l.Name)
		case "assert-escape-menu":
			if dt != 0 {
				sc.Wait(dt, "")
			}
			sc.AssertEscapeMenu(l.Active, l.Name)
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
			if sc.scheduleMapTransitionStep(l, dt) || sc.scheduleAIStep(l, dt) ||
				sc.scheduleShopStep(l, dt) || sc.scheduleSaveLoadStep(l, dt) ||
				sc.scheduleMultiplayerStep(l, dt) || sc.scheduleInventoryStep(l, dt) ||
				sc.scheduleCombatStep(l, dt) || sc.scheduleRenderingStep(l, dt) {
				continue
			}
			panic("unsupported type: " + l.Action)
		}
	}
}
