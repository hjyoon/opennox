package opennox

import (
	"context"
	"os"
	"strconv"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	questWarpDefaultIncrement = 5
	questWarpLastCheckpoint   = 20
)

type questServer struct {
	mapName               string // 0x5D4594, 1563104
	questStartDelayFrames int    // PE32 0x750448. GAME.EXE 004D6FE1 stores the remaining start delay.
}

var (
	questLevel = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "nox_quest_level",
		Help: "The level of Quest game",
	})
	soloQuestSelection_750450       bool   // GAME.EXE 004D6F44 stores the Solo Quest selection.
	pendingQuestHostSavePath_75172C string // GAME.EXE 0x4DCF01 copies the path for the host.
	questHostSavePending_751F40     bool   // GAME.EXE 0x4DCF13 marks the host save ready.
	questLevelInc                   = 1
	questLevelWarpInc               = questWarpDefaultIncrement
	questLevelWarpInfinite          = os.Getenv("NOX_QUEST_WARP_INF") == "true"
	questLog                        = log.New("quest")
	noxCmdSetQuest                  = &console.Command{
		Token: "quest",
		Help:  "set Quest-related variables",
		Flags: console.Server | console.Cheat,
		Sub: []*console.Command{
			{
				Token: "level.inc", Flags: console.Server | console.Cheat, Func: cmdSetQuestLevelInc,
				Help: "set level increment for finishing the stage",
			},
			{
				Token: "warp.inc", Flags: console.Server | console.Cheat, Func: cmdSetQuestWarpInc,
				Help: "set level increment for the warp gate",
			},
			{
				Token: "warp.inf", Flags: console.Server | console.Cheat, Func: cmdSetQuestWarpInf,
				Help: "keep the warp gate working indefinitely",
			},
		},
	}
)

func init() {
	if str := os.Getenv("NOX_QUEST_LVL_INC"); str != "" {
		v, err := strconv.ParseUint(str, 10, 32)
		if err != nil {
			questLog.Printf("cannot parse level increment: %v", err)
		} else {
			questLog.Printf("setting level increment to %d", v)
			questLevelInc = int(v)
		}
	}
	if str := os.Getenv("NOX_QUEST_WARP_INC"); str != "" {
		v, err := strconv.ParseUint(str, 10, 32)
		if err != nil {
			questLog.Printf("cannot parse warp increment: %v", err)
		} else if v == 0 {
			questLog.Printf("warp increment must be nonzero")
		} else {
			questLog.Printf("setting warp increment to %d", v)
			questLevelWarpInc = int(v)
		}
	}
	noxCmdSet.Register(noxCmdSetQuest)
	noxConsole.Register(&console.Command{
		Token: "startSoloQuest", HelpID: "nohelp",
		Flags: console.Server | console.NoHelp,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if noxServer.questModeSelected_4D6F50() && !noxflags.HasGame(noxflags.GameModeQuest) {
				noxServer.startSoloQuestCountdown_4D7080()
			}
			return true
		},
	})
}

func cmdSetQuestLevelInc(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) != 1 {
		return false
	}
	v, err := strconv.Atoi(tokens[0])
	if err != nil {
		c.Print(console.ColorRed, "cannot parse value")
		return false
	}
	questLevelInc = v
	c.Printf(console.ColorLightYellow, "Quest completion will skip %d levels", v)
	return true
}

func cmdSetQuestWarpInc(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) != 1 {
		return false
	}
	v, err := strconv.Atoi(tokens[0])
	if err != nil {
		c.Print(console.ColorRed, "cannot parse value")
		return false
	}
	if v == 0 {
		c.Print(console.ColorRed, "warp increment must be nonzero")
		return false
	}
	questLevelWarpInc = v
	c.Printf(console.ColorLightYellow, "Quest warp gate will skip %d levels", v)
	return true
}

func cmdSetQuestWarpInf(ctx context.Context, c *console.Console, tokens []string) bool {
	if len(tokens) > 1 {
		return false
	}
	v := true
	if len(tokens) > 0 {
		b, err := strconv.ParseBool(tokens[0])
		if err != nil {
			c.Print(console.ColorRed, "cannot parse value")
			return false
		}
		v = b
	}
	questLevelWarpInfinite = v
	if v {
		c.Print(console.ColorLightYellow, "Quest warp gate will work indefinitely")
	} else {
		c.Print(console.ColorLightYellow, "Quest warp gate will cutoff at some point")
	}
	return true
}

func (s *Server) nox_game_getQuestStage_4E3CC0() int {
	return legacy.Nox_game_getQuestStage_4E3CC0()
}

func (s *Server) questGeneratorGroup_51A930() int {
	return legacy.QuestGeneratorGroup_51A930()
}

func (s *Server) nox_game_setQuestStage_4E3CD0(lvl int) {
	legacy.Nox_game_setQuestStage_4E3CD0(lvl)
}

func nox_server_questNextStageThreshold_4D74F0(stage int32) int32 {
	if !questLevelWarpInfinite {
		if stage >= questWarpLastCheckpoint {
			return stage
		}
		if questLevelWarpInc == questWarpDefaultIncrement {
			// GAME.EXE 004D74F4–004D74FE returns 5 for every signed stage below 5.
			stage = max(stage, 0)
		}
	}
	return int32((int(stage)/questLevelWarpInc + 1) * questLevelWarpInc)
}

func (s *Server) nox_server_questMapNextLevel() {
	// server loading next quest level
	legacy.SetQuestGeneratorGroup_51A920(s.Rand.Logic.IntClamp(0, 2))
	stage := s.nox_game_getQuestStage_4E3CC0()
	stage += questLevelInc
	questLog.Printf("switching level to %d", stage)
	questLevel.Set(float64(stage))
	s.nox_game_setQuestStage_4E3CD0(stage)
	group := s.questGeneratorGroup_51A930()
	legacy.ApplyQuestTheme_51A1F0(group)
	legacy.RecalculateQuestDifficulty_4E3D50()
	legacy.ApplyQuestDifficultyScaling_4E3DD0()
	legacy.PrepareQuestRewardContainers_4F1F20()
	name := legacy.CurrentMapFilename_409B30()
	questLog.Printf("loading map: %q", name)
	legacy.RecordQuestMapUse_4D10F0(name)
	legacy.SetQuestWarpEnabled_4D7520(1)
	if !questLevelWarpInfinite {
		cutoff := s.Balance.Float32("WarpGateCutoffStage")
		if questWarpCutoffReached_4D2075(uint32(s.nox_game_getQuestStage_4E3CC0()), cutoff) {
			legacy.SetQuestWarpEnabled_4D7520(0)
		}
	}
}

// 004D2069 passes the stored cutoff to the signed QWORD conversion.
// 004D2075–004D2077 compares the low DWORD as unsigned.
func questWarpCutoffReached_4D2075(stage uint32, cutoff float32) bool {
	return stage >= uint32(legacycrt.TruncateSignedQWORDLow(float64(cutoff)))
}

// GAME.EXE 004D6FEE retains a pointer to the requested name buffer.
// The name is read after Quest initialization at PE32 0x0D7005.
func (s *Server) switchQuestIfRequested_4D6FD0() {
	if s.quest.questStartDelayFrames == 0 {
		return
	}
	s.quest.questStartDelayFrames--
	if s.quest.questStartDelayFrames != 0 {
		return
	}
	s.setupQuestGame_4D6C70()
	mapName := s.getQuestMapName()
	var mapFile string
	if mapName != "" {
		mapFile = mapName + ".map"
	} else {
		mapFile = legacy.SelectQuestMapFile_4D0F60()
	}
	s.SwitchMap(mapFile)
	s.setQuestMapName("")
	s.nox_game_setQuestStage_4E3CD0(0)
	clearPublishedServerClosed_4169F0()
}

// setupQuestGame_4D6C70 resets the current roster, prepares each player,
// and establishes their Quest team. GAME.EXE PE32 file offset 0x0D6C70.
func (s *Server) setupQuestGame_4D6C70() {
	s.setLoadedMapMode(noxflags.GameModeQuest)
	if !soloQuestSelected_4D6F30() {
		legacy.Nox_game_setQuestStage_4E3CD0(0)
	}
	legacy.ResetQuestMapHistory_4D0F30()
	noxflags.UnsetEngine(noxflags.EngineAdmin)
	legacy.UnsetGameFlagsInWorld_40A540(s.Server, noxflags.GameNotQuest)
	s.ImportantPackets().SendQuestStartNotice_4D9CF0(server.ImportantBroadcastRecipient)
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		unit.ControllingPlayer().QuestParticipation = 0
	}
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		s.prepareQuestParticipant_4D6D06(unit)
	}
	s.createQuestTeam_4D6E8C()
	s.Players.SaveStatMultipliers()
	s.resetPlayerStatMultipliers_4D6A60()
}

// GAME.EXE 004D6D0B caches the update record and reloads its player after
// service calls. The caller finds the next active unit at PE32 0x0D6E7A.
func (s *Server) prepareQuestParticipant_4D6D06(unit *server.Object) {
	legacy.ResetQuestPlayerStats_4D6000(unit)
	update := unit.UpdateDataPlayer()
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasEngine(noxflags.EngineNoRendering) &&
		update.Player.Index() == server.HostPlayerIndex {
		update.Player.QuestParticipation = 0
	} else {
		participation := legacy.QuestCanJoin_4E4100()
		update.Player.QuestParticipation = participation
	}
	if update.Player.QuestParticipation == 1 {
		legacy.SendQuestParticipant_4D9D20(255, unit)
	}
	legacy.InitPlayerUnit_4EFE80(unit)
	legacy.Nox_xxx_playerSubGold_4FA5D0(unit, int(update.Player.GoldVal))
	s.pruneQuestStartInventory_4D6D8A(unit)
	s.giveQuestStartingWeapon_4D6DDD(unit, update.Player.PlayerClass())
	if player := update.Player; player.QuestParticipation == 0 {
		s.PlayerGoObserver(player, false, false)
	}
}

// GAME.EXE 004D6D9A reads the next inventory link before deleting an item.
func (s *Server) pruneQuestStartInventory_4D6D8A(unit *server.Object) {
	const retainedArmorEquipMask_4D6DC7 = 0x405
	var next *server.Object
	for item := unit.FirstItem(); item != nil; item = next {
		next = item.NextItem()
		class := item.Class()
		switch {
		case class.Has(object.ClassWeapon):
			if item.SubClass().AsWeapon().HasAny(object.WeaponLongSword | object.WeaponStaff) {
				asObjectS(item).Delete()
			}
		case class.Has(object.ClassArmor):
			if s.Armor.ArmorEquipBitForTypeIndex_415D10(int(item.TypeInd))&retainedArmorEquipMask_4D6DC7 == 0 {
				asObjectS(item).Delete()
			}
		}
	}
}

func (s *Server) giveQuestStartingWeapon_4D6DDD(unit *server.Object, class player.Class) {
	switch class {
	case player.Warrior:
		legacy.CreatePlayerInventoryItem_4EF750(unit, "Sword", nil, 1, 1)
	case player.Wizard:
		item := legacy.CreatePlayerInventoryItem_4EF750(unit, "SulphorousFlareWand", nil, 1, 1)
		modifiers, freeModifiers := alloc.New(server.ModifierInitData{})
		replenishment := s.Modif.ModifierEffectIndexByName_413290("Replenishment1")
		modifiers.Modifiers[2] = s.Modif.ModifierEffectByIndex_413330(replenishment)
		legacy.Nox_xxx_modifSetItemAttrs_4E4990(item, modifiers)
		freeModifiers()
	case player.Conjurer:
		legacy.CreatePlayerInventoryItem_4EF750(unit, "Bow", nil, 1, 1)
	}
}

func (s *Server) createQuestTeam_4D6E8C() {
	s.TeamsRemoveActive(true)
	team := s.Teams.Create(0)
	team.ColorInd = server.TeamOrange
	if title := s.Teams.TeamTitle(server.TeamOrange); title != "" {
		team.SetNameAndMode_418800(title, 1)
	}
	legacy.SendTeamDescriptor_4184D0(team.C())
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		if unit.ControllingPlayer().QuestParticipation == 1 {
			legacy.Nox_xxx_createAtImpl_4191D0(team.ID(), unit.TeamPtr(), 1, int(unit.NetCode), 0)
		}
	}
}

func (s *Server) setQuestStartDelay_4D6FB0(frames int) {
	s.quest.questStartDelayFrames = frames
}

func (s *Server) questStartDelay_4D6FC0() int {
	return s.quest.questStartDelayFrames
}

func (s *Server) startSoloQuestCountdown_4D7080() {
	legacy.SetQuestStartOverlayActive_750424(1)
	noxClient.showBlackScreen_44E0B0(true)
	*memmap.PtrUint32(0x5D4594, legacy.QuestServerWasClosedOffset_75044C) = uint32(bool2int(publishedServerClosed_416A00()))
	setPublishedServerClosed_4169E0()
	noxServer.setQuestStartDelay_4D6FB0(30)
}

func setSoloQuestSavedStage_4DCE60(stage int) {
	const soloQuestSavedStageOffset_751F70 = 0x751F70 - 0x5D4594
	*memmap.PtrUint32(0x5D4594, soloQuestSavedStageOffset_751F70) = uint32(stage)
}

func (s *Server) setQuestMapName(name string) {
	s.quest.mapName = name
}

func (s *Server) getQuestMapName() string {
	return s.quest.mapName
}

func setPendingQuestHostSavePath_4DCEE0(path string) {
	previous := pendingQuestHostSavePath_75172C
	pendingQuestHostSavePath_75172C = path
	questHostSavePending_751F40 = path != ""
	if previous != "" && previous != path {
		_ = ifs.Remove(previous)
	}
}

// GAME.EXE 004DCF23 resolves the host slot before checking the pending flag,
// transition delay and readiness. PE32 file offset 0x0DCF20.
func (s *Server) applyPendingQuestHostSave_4DCF20() {
	host := s.Players.ByInd(server.HostPlayerIndex)
	if !questHostSavePending_751F40 || s.questStartDelay_4D6FC0() != 0 || host == nil ||
		host.StatusFlags&server.PlayerStatusMapReady == 0 {
		return
	}
	path := pendingQuestHostSavePath_75172C
	legacy.LoadServerPlayerSave_41A2E0(path, server.HostPlayerIndex)
	if pendingQuestHostSavePath_75172C == path {
		pendingQuestHostSavePath_75172C = ""
		questHostSavePending_751F40 = false
	}
	_ = ifs.Remove(path)
}

func soloQuestSelectionWord_4D6F30() int {
	return bool2int(soloQuestSelected_4D6F30())
}

func soloQuestSelected_4D6F30() bool {
	return soloQuestSelection_750450
}

func setSoloQuestSelection_4D6F40(selected bool) {
	soloQuestSelection_750450 = selected
}
