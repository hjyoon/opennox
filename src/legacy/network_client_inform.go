package legacy

import (
	"bytes"
	"encoding/binary"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	informStringsFile_5B44D8 = `C:\NoxPost\src\client\Network\inform.c`
	informNoticeVolume       = 100 // GAME.EXE 004C9F7B and the other flag sound call sites.
)

// Fixed return sizes of the handlers selected by the jump table at 004CA4D8.
var clientInformPacketSizes = [...]uint8{
	server.InformSpellResult:      server.InformSingleValueSize,
	server.InformSpellCastSuccess: server.InformSingleValueSize,
	server.InformAbilityResult:    server.InformSingleValueSize,
	server.InformPlayerTimeout:    server.InformSingleValueSize,
	server.InformFlagRetrieved:    server.InformSingleValueSize,
	server.InformFlagCaptured:     server.InformTwoValueSize,
	server.InformFlagPickedUp:     server.InformTwoValueSize,
	server.InformFlagDropped:      server.InformTwoValueSize,
	server.InformFlagRespawned:    server.InformSingleValueSize,
	server.InformFlagBallGoal:     server.InformTwoValueSize,
	server.InformCrownPickedUp:    server.InformTwoValueSize,
	server.InformCrownDropped:     server.InformTwoValueSize,
	server.InformObservationMode:  server.InformSingleValueSize,
	server.InformPlayerCondition:  server.InformSingleValueSize,
	server.InformPlayerDeath:      server.InformDeathSize,
	server.InformSign:             0, // The terminated key determines the packet size.
	server.InformWrongTeam:        server.InformSingleValueSize,
	server.InformClassChanged:     server.InformFirstValueOffset,
	server.InformPlayerExited:     server.InformSingleValueSize,
	server.InformPlayerExitedWarp: server.InformSingleValueSize,
	server.InformSecretFound:      server.InformSingleValueSize,
	server.InformQuestStage:       server.InformSingleValueSize,
}

type informPlayerNotice struct {
	messageKey string
	soundID    sound.ID
}

var informPlayerNotices = [...]informPlayerNotice{
	server.InformPlayerTimeout:    {messageKey: "netserv.c:PlayerTimeout"},
	server.InformFlagRetrieved:    {messageKey: "objcoll.c:FlagRetrieveNotice", soundID: sound.SoundFlagRespawn},
	server.InformFlagCaptured:     {messageKey: "objcoll.c:FlagCaptureNotice", soundID: sound.SoundFlagCapture},
	server.InformFlagPickedUp:     {messageKey: "objcoll.c:FlagPickupNotice", soundID: sound.SoundFlagPickup},
	server.InformFlagDropped:      {messageKey: "drop.c:FlagDropNotice", soundID: sound.SoundFlagDrop},
	server.InformPlayerExited:     {messageKey: "objcoll.c:PlayerExited"},
	server.InformPlayerExitedWarp: {messageKey: "objcoll.c:PlayerExitedWarp"},
	server.InformSecretFound:      {messageKey: "GeneralPrint:SecretFoundOther"},
}

// These condition values index the separate jump table at 004CA530.
var informConditionNoticeKeys = [...]string{
	"atckexec.c:PlayerStunned",
	"atckexec.c:PlayerConfused",
	"atckexec.c:PlayerPoisoned",
	"player.c:TooHeavy",
}

func printFormattedInformNotice(key string, firstText, secondText *uint16) {
	var text [256]uint16
	template := loadOriginalLocalizedString_40F1D0(key, informStringsFile_5B44D8)
	formatWideStringArgs(text[:], template, firstText, secondText)
	printCenteredText445490(&text[0])
}

// receiveClientInform_4C9BF0 dispatches MSG_INFORM and returns the number
// of consumed bytes to the network loop at 00491D35. PE32 file offset 0x0C9BF0.
func receiveClientInform_4C9BF0(packet []byte) int {
	if len(packet) < server.InformFirstValueOffset {
		return 0
	}
	subtype := packet[server.InformSubtypeOffset]
	if int(subtype) >= len(clientInformPacketSizes) {
		return 0
	}
	if subtype == server.InformSign {
		return receiveSignInformNotice_4CA42F(packet)
	}
	packetSize := int(clientInformPacketSizes[subtype])
	if len(packet) < packetSize {
		return 0
	}
	readWordAt := func(offset int) uint32 {
		return binary.LittleEndian.Uint32(packet[offset:packetSize])
	}
	switch subtype {
	case server.InformSpellResult:
		status := readWordAt(server.InformFirstValueOffset)
		GetClient().SpellResult4FB0B0(status)
	case server.InformSpellCastSuccess:
		spellID := int32(readWordAt(server.InformFirstValueOffset))
		spellTitle := spellTitleWide(int(spellID))
		printFormattedInformNotice("plyrspel.c:SpellCastSuccess", spellTitle, nil)
	case server.InformAbilityResult:
		status := readWordAt(server.InformFirstValueOffset)
		GetClient().AbilityResult4FB960(status)
	case server.InformPlayerTimeout, server.InformFlagRetrieved, server.InformFlagCaptured, server.InformFlagPickedUp,
		server.InformFlagDropped, server.InformPlayerExited, server.InformPlayerExitedWarp, server.InformSecretFound:
		playerNetCode := readWordAt(server.InformFirstValueOffset)
		player := lookupPlayerByNetCode417040(playerNetCode)
		if player == nil {
			return packetSize
		}
		var flagTitle *uint16
		if packetSize == server.InformTwoValueSize {
			flagMaterialIndex := readWordAt(server.InformSecondValueOffset)
			flagTitle = teamMaterialTitleWide_418C20(flagMaterialIndex)
		}
		notice := informPlayerNotices[subtype]
		printFormattedInformNotice(notice.messageKey, &player.NameFinal[0], flagTitle)
		if notice.soundID != 0 {
			Nox_xxx_clientPlaySoundSpecial_452D80(notice.soundID, informNoticeVolume)
		}
	case server.InformFlagRespawned:
		flagMaterialIndex := readWordAt(server.InformFirstValueOffset)
		flagTitle := teamMaterialTitleWide_418C20(flagMaterialIndex)
		printFormattedInformNotice("update.c:FlagRespawnNotice", flagTitle, nil)
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundFlagRespawn, informNoticeVolume)
	case server.InformFlagBallGoal:
		scoringTeamID := readWordAt(server.InformSecondValueOffset)
		scoringTeam := GetServer().S().Teams.ByID_418AB0(scoringTeamID)
		scoringPlayerNetCode := readWordAt(server.InformFirstValueOffset)
		scoringPlayer := lookupPlayerByNetCode417040(scoringPlayerNetCode)
		if scoringTeam == nil {
			return packetSize
		}
		if scoringPlayer == nil {
			printFormattedInformNotice("objcoll.c:FlagBallUnknownNotice", scoringTeam.NameUTF16(), nil)
		} else {
			printFormattedInformNotice("objcoll.c:FlagBallNotice", &scoringPlayer.NameFinal[0], scoringTeam.NameUTF16())
		}
	case server.InformCrownPickedUp, server.InformCrownDropped:
		playerNetCode := readWordAt(server.InformFirstValueOffset)
		player := lookupPlayerByNetCode417040(playerNetCode)
		teamID := readWordAt(server.InformSecondValueOffset)
		team := GetServer().S().Teams.ByID_418AB0(teamID)
		if player == nil {
			return packetSize
		}
		if subtype == server.InformCrownPickedUp {
			if team == nil {
				printFormattedInformNotice("pickup.c:PickUpCrown", &player.NameFinal[0], nil)
			} else {
				printFormattedInformNotice("pickup.c:PickUpTeamCrown", &player.NameFinal[0], team.NameUTF16())
			}
		} else if team == nil {
			printFormattedInformNotice("drop.c:DropCrown", &player.NameFinal[0], nil)
		} else {
			printFormattedInformNotice("drop.c:DropTeamCrown", &player.NameFinal[0], team.NameUTF16())
		}
	case server.InformObservationMode:
		printOriginalLocalizedCenterMessage_445490("Netserv.c:InObservationMode", informStringsFile_5B44D8)
		showJumpPrompt := readWordAt(server.InformFirstValueOffset) != 0
		if showJumpPrompt {
			printOriginalLocalizedCenterMessage_445490("Netserv.c:PressJump", informStringsFile_5B44D8)
		}
	case server.InformPlayerCondition:
		condition := readWordAt(server.InformFirstValueOffset)
		if condition < uint32(len(informConditionNoticeKeys)) {
			printOriginalLocalizedCenterMessage_445490(informConditionNoticeKeys[condition], informStringsFile_5B44D8)
		}
	case server.InformPlayerDeath:
		addDeathFeedMessage_495210(packet[:packetSize])
	case server.InformWrongTeam:
		flagMaterialIndex := readWordAt(server.InformFirstValueOffset)
		flagTitle := teamMaterialTitleWide_418C20(flagMaterialIndex)
		printFormattedInformNotice("pickup.c:WrongTeam", flagTitle, nil)
	case server.InformClassChanged:
		message := loadOriginalLocalizedString_40F1D0("Noxworld.c:ErrChangedClass", informStringsFile_5B44D8)
		title := loadOriginalLocalizedString_40F1D0("guiserv.c:Notice", informStringsFile_5B44D8)
		flags := gui.DialogOKButton | gui.DialogCloseOnResponse // 004C9CD5.
		OpenModalDialog_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), flags, nil, nil)
	case server.InformQuestStage:
		targetStage := int32(readWordAt(server.InformFirstValueOffset))
		stageTemplate := loadOriginalLocalizedString_40F1D0("GeneralPrint:AdvanceToStage1", informStringsFile_5B44D8)
		var text [256]uint16
		values := [...]formatValue{{number: targetStage}}
		formatWithArgs(&text[0], uintptr(len(text)-1), stageTemplate, formatArguments{values: values[:]})
		printFormattedInformNotice("use.c:SignSays", &text[0], nil)
	}
	return packetSize
}

// receiveSignInformNotice_4CA42F consumes the terminated string key even
// outside active play. The byte at packet +0x02 selects the SignSays template.
// GAME.EXE PE32 file offset 0x0CA42F.
func receiveSignInformNotice_4CA42F(packet []byte) int {
	if len(packet) <= server.InformSignKeyOffset {
		return 0
	}
	keyField := packet[server.InformSignKeyOffset:]
	keyLength := bytes.IndexByte(keyField, 0)
	if keyLength < 0 {
		return 0
	}
	packetSize := server.InformSignKeyOffset + keyLength + 1
	const activePlayState = 3 // Compared against the 004356B0 result at 004CA447.
	if GameGetPlayState() == activePlayState {
		key := string(keyField[:keyLength])
		if packet[server.InformSignSpeakerOffset] == 0 {
			printOriginalLocalizedCenterMessage_445490(key, informStringsFile_5B44D8)
		} else {
			signText := loadOriginalLocalizedString_40F1D0(key, informStringsFile_5B44D8)
			printFormattedInformNotice("use.c:SignSays", signText, nil)
		}
	}
	return packetSize
}

func teamMaterialTitleWide_418C20(materialIndex uint32) *uint16 {
	return alloc.InternCString16(GetServer().S().Teams.TeamTitle_418C20(materialIndex))
}
