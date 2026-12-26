package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func applySelectedMapRules_57A950(mapFilename string) bool {
	if len(mapFilename) < 4 {
		return false
	}
	path := "maps\\" + mapFilename[:len(mapFilename)-4] + "\\" + mapFilename
	return applyMapRuleFiles_4D0550(path, applyMapRuleConsoleFile_4D0670)
}

func finishServerOptionApply_459150() int8 {
	draft := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	if draft.GameFlags&uint16(noxflags.GameModeCTF|noxflags.GameModeFlagBall) != 0 {
		for existingTeamCount := uint8(GetServer().S().Teams.Count()); existingTeamCount < 2; existingTeamCount++ {
			team := GetServer().S().Teams.Create(0)
			if team == nil {
				continue
			}
			colorIndex := server.TeamColor(existingTeamCount + 1)
			var teamName *uint16
			var nameMode uint32
			if privateChatTeamsEnabled_40A740() != 0 {
				teamName = serverOptionsTextBuffer(1046564)
			} else {
				teamName = teamMaterialTitleWide_418C20(uint32(colorIndex))
				nameMode = 1
			}
			team.SetNameUTF16(teamName, nameMode)
			team.ColorInd = colorIndex // GAME.EXE 004591B7 writes Team +0x38.
			sendTeamDescriptor_4184D0(team)
		}
		noxflags.SetGamePlay(noxflags.GameplayUseTeams)
	}
	readMapName := draft.MapName
	var emptyMapResult int8
	if draft.NewGame != 0 {
		readMapName = PendingMapStem_409B80
		// An empty pending stem returns the low byte of the original pointer.
		emptyMapResult = int8(pendingMapStemAddress_5D5310 & 0xff)
	}
	mapName := readMapName()
	if mapName == "" {
		return emptyMapResult
	}
	changingMap := legacycrt.ASCIINameKey_407B00(mapName) != legacycrt.ASCIINameKey_407B00(CurrentMapName_409B40())
	copyGameSettingsRecord_4165F0(server.GameSettingsOptionsRecordIndex, server.GameSettingsLiveRecordIndex)
	settings := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(server.GameSettingsLiveRecordIndex))
	setServerName_40A440(unsafe.Pointer(&settings.MapAndServerName[server.SettingsMapNameSize]))
	if mode := settings.GameFlags; mode&uint16(noxflags.GameModeQuest) == 0 {
		setGameModeScoreLimit_409FB0(int16(mode), settings.ScoreLimit)
		GetServer().SetGameModeTimeLimitMinutes_40A040(int(mode), int(settings.TimeLimitMinutes))
	}
	if changingMap {
		if FinishWOLRoundStats_4D26A1() {
			SetLegacyInputSlotFrame_416150(WOLStatsReportInputSlot, 0)
		}
		RequestWOLMapStart_41D650(settings.NewGame)
	}
	if noxflags.HasGame(noxflags.GameModeChat) {
		const optionFlags = noxflags.GameIndividualLadder | noxflags.GameClanLadder
		noxflags.UnsetGame(optionFlags)
		// GAME.EXE 004592A6 reads the ladder bits after the callbacks.
		noxflags.SetGame(noxflags.GameFlag(settings.GameFlags) & optionFlags)
	}
	settings.NewGame = 0
	if changingMap {
		// GAME.EXE 004592CD rereads the selected buffer after copying the
		// settings and running the Westwood callbacks.
		const mapSuffixOffset_5A7254 = 0x5A7254 - 0x587000
		suffix := memmap.PtrT[[5]byte](0x587000, mapSuffixOffset_5A7254)
		mapFilename := readMapName() + alloc.GoStringS(suffix[:])
		GetServer().SwitchMap(mapFilename)
		PublishUpdatedWOLRules_416690()
		selectGameSettingsRecord_4165D0(server.GameSettingsOptionsRecordIndex)
	} else {
		GetServer().S().Spells.EnableAll()
		GetServer().S().EnableAllEquipmentTypes_4537F0()
		options := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
		saveMapRuleFile_57AAA0("user.rul", options, serverOptionsRuleNotes_6D3B58)
		applySelectedMapRules_57A950(alloc.GoString((*byte)(currentMapFilenamePtr_409B30())))
		mode := uint16(noxflags.GetGame())
		loadMapRuleDefaults_57A1E0(settings, alloc.InternCString("user.rul"),
			serverOptionsRuleNotes_6D3B58, MapRulesFromMap|MapRulesFromUser, mode)
	}
	closeServerOptionsWindow_4597E0(false)
	return 0
}

const serverOptionNeedTeamsTitleOffset_6D3DB4 = 0x6D3DB4 - 0x5D4594

// applyServerOptionsFromWindow_458A46 checks team counts after copying the options
// record. GAME.EXE 00458AB4 and 00458B26 read the parent after localization.
func applyServerOptionsFromWindow_458A46() {
	world := activeGameSettingsWorld()
	record := (*server.GameSettingsRecord)(gameSettingsRecordInWorld_416590(world, server.GameSettingsOptionsRecordIndex))
	readServerGUISettings_459AA0(record)
	copyGameSettingsRecordInWorld_4165F0(world, server.GameSettingsOptionsRecordIndex, server.GameSettingsLiveRecordIndex)
	count := int(uint8(GetServer().S().Teams.Count()))
	if noxflags.HasGame(noxflags.GameModeChat) {
		mode := record.GameFlags
		tooManyTeams := false
		if mode&uint16(noxflags.GameModeCTF|noxflags.GameModeFlagBall) != 0 {
			if int16(mode) >= 0 && count < 2 {
				message := GetServer().S().OriginalLocalizedText_40F1D0("NeedTeams", serverOptionsStringsFile)
				title := memmapWideText(serverOptionNeedTeamsTitleOffset_6D3DB4)
				OpenModalDialog_449A10(serverWindows.options, title, message, gui.DialogFlags(56),
					func() { finishServerOptionApply_459150() }, nil)
				SetModalDialogFont_44A360(1)
				return
			}
			tooManyTeams = count > 2
		} else if noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			tooManyTeams = count > 2
		}
		if tooManyTeams {
			message := GetServer().S().OriginalLocalizedText_40F1D0("TooManyTeams", serverOptionsStringsFile)
			title := GetServer().S().OriginalLocalizedText_40F1D0("Notice", serverOptionsStringsFile)
			OpenModalDialog_449A10(serverWindows.options, title, message, gui.DialogFlags(33), nil, nil)
			SetModalDialogFont_44A360(1)
			return
		}
	}
	finishServerOptionApply_459150()
}

func memmapWideText(offset uintptr) string {
	return alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, offset)))
}
