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
	draft := (*server.Settings2)(activeGameSettingsRecord_4165B0())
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
	result := int8(draft.NewGame)
	current := draft.MapName()
	if result != 0 {
		current = PendingMapStem_409B80()
	}
	if current == "" {
		return result
	}
	different := legacycrt.ASCIINameKey_407B00(current) != legacycrt.ASCIINameKey_407B00(CurrentMapName_409B40())
	copyGameSettingsRecord_4165F0(1, 0)
	settings := (*server.Settings2)(selectGameSettingsRecord_4165D0(0))
	setServerName_40A440(unsafe.Pointer(&settings.MapAndServerName[server.SettingsMapNameSize]))
	mode := settings.GameFlags
	if mode&0x1000 == 0 {
		setGameModeScoreLimit_409FB0(int16(mode), settings.ScoreLimit)
		GetServer().SetGameModeTimeLimitMinutes_40A040(int(int16(mode)), int(settings.TimeLimitMinutes))
	}
	if different {
		if FinishWOLRoundStats_4D26A1() {
			SetLegacyInputSlotFrame_416150(WOLStatsReportInputSlot, 0)
		}
		RequestWOLMapStart_41D650(settings.NewGame)
	}
	if noxflags.HasGame(noxflags.GameModeChat) {
		const optionFlags = noxflags.GameIndividualLadder | noxflags.GameClanLadder
		noxflags.UnsetGame(optionFlags)
		noxflags.SetGame(noxflags.GameFlag(mode) & optionFlags)
	}
	settings.NewGame = 0
	if different {
		suffix := memmap.PtrT[[5]byte](0x587000, 131668)
		mapFilename := current + alloc.GoStringS(suffix[:])
		GetServer().SwitchMap(mapFilename)
		PublishUpdatedWOLRules_416690()
		selectGameSettingsRecord_4165D0(1)
	} else {
		GetServer().S().Spells.EnableAll()
		GetServer().S().EnableAllEquipmentTypes_4537F0()
		current := (*server.Settings2)(gameSettingsRecordPointer_416590(1))
		saveMapRuleFile_57AAA0("user.rul", current, serverOptionsRuleNotes_6D3B58)
		applySelectedMapRules_57A950(alloc.GoString((*byte)(currentMapFilenamePtr_409B30())))
		mode := uint16(noxflags.GetGame())
		loadMapRuleDefaults_57A1E0((*server.Settings2)(gameSettingsRecordPointer_416590(0)), alloc.InternCString("user.rul"),
			serverOptionsRuleNotes_6D3B58, MapRulesFromMap|MapRulesFromUser, mode)
	}
	closeServerOptionsWindow_4597E0(false)
	return 0
}

func applyServerOptionsFromWindow() {
	record := gameSettingsRecordPointer_416590(1)
	readServerGUISettings_459AA0(record)
	copyGameSettingsRecord_4165F0(1, 0)
	count := int(uint8(GetServer().S().Teams.Count()))
	root := serverWindows.options
	if noxflags.HasGame(noxflags.GameModeChat) {
		mode := (*server.Settings2)(record).GameFlags
		tooManyTeams := false
		if mode&uint16(noxflags.GameModeCTF|noxflags.GameModeFlagBall) != 0 {
			if int16(mode) >= 0 && count < 2 {
				message := loadLocalizedString("NeedTeams", serverOptionsStringsFile)
				title := memmapWideText(1046560)
				OpenModalDialog_449A10(root, title, alloc.GoString16(message), gui.DialogFlags(56),
					func() { finishServerOptionApply_459150() }, nil)
				SetModalDialogFont_44A360(1)
				return
			}
			tooManyTeams = count > 2
		} else if noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			tooManyTeams = count > 2
		}
		if tooManyTeams {
			message := loadLocalizedString("TooManyTeams", serverOptionsStringsFile)
			title := loadLocalizedString("Notice", serverOptionsStringsFile)
			OpenModalDialog_449A10(root, alloc.GoString16(title), alloc.GoString16(message), gui.DialogFlags(33), nil, nil)
			SetModalDialogFont_44A360(1)
			return
		}
	}
	finishServerOptionApply_459150()
}

func memmapWideText(offset uintptr) string {
	return alloc.GoString16((*uint16)(memmap.PtrOff(0x5D4594, offset)))
}
