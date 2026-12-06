package legacy

import (
	"bytes"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const informStringsFile = `C:\NoxPost\src\client\Network\inform.c`

var informPacketSizeBySubtype = [...]uint8{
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

type informText struct {
	key   string
	line  int32
	sound int32
}

var informPlayerText = [...]informText{
	server.InformPlayerTimeout:    {"netserv.c:PlayerTimeout", 147, 0},
	server.InformFlagRetrieved:    {"objcoll.c:FlagRetrieveNotice", 164, int32(sound.SoundFlagRespawn)},
	server.InformFlagCaptured:     {"objcoll.c:FlagCaptureNotice", 196, int32(sound.SoundFlagCapture)},
	server.InformFlagPickedUp:     {"objcoll.c:FlagPickupNotice", 213, int32(sound.SoundFlagPickup)},
	server.InformFlagDropped:      {"drop.c:FlagDropNotice", 230, int32(sound.SoundFlagDrop)},
	server.InformPlayerExited:     {"objcoll.c:PlayerExited", 247, 0},
	server.InformPlayerExitedWarp: {"objcoll.c:PlayerExitedWarp", 265, 0},
	server.InformSecretFound:      {"GeneralPrint:SecretFoundOther", 90, 0},
}

var informEffectText = [...]informText{
	{"atckexec.c:PlayerStunned", 27, 0},
	{"atckexec.c:PlayerConfused", 31, 0},
	{"atckexec.c:PlayerPoisoned", 35, 0},
	{"player.c:TooHeavy", 39, 0},
}

func informString(key string, _ int32) *uint16 {
	return loadLocalizedString(key, informStringsFile)
}

func informPrintTemplate(format, name, team *uint16) {
	var text [256]uint16
	formatWideStringArgs(text[:], format, name, team)
	printCenteredText445490(&text[0])
}

func informPrint(key string, line int32, name, team *uint16) {
	informPrintTemplate(informString(key, line), name, team)
}

// GAME.EXE 004C9BF0 (PE32 file offset 0xC9BF0) dispatches MSG_INFORM and
// returns the consumed packet size to the client network loop.
func clientInformPacket(data []byte) int {
	if len(data) < server.InformFirstValueOffset || int(data[server.InformSubtypeOffset]) >= len(informPacketSizeBySubtype) {
		return 0
	}
	subtype := data[server.InformSubtypeOffset]
	size := int(informPacketSizeBySubtype[subtype])
	if subtype == server.InformSign {
		if len(data) <= server.InformSignKeyOffset {
			return 0
		}
		end := bytes.IndexByte(data[server.InformSignKeyOffset:], 0)
		if end < 0 {
			return 0
		}
		size = server.InformSignKeyOffset + end + 1
		if GameGetPlayState() == 3 {
			key := string(data[server.InformSignKeyOffset : size-1])
			if data[server.InformSignSpeakerOffset] != 0 {
				value := informString(key, 397)
				informPrint("use.c:SignSays", 396, value, nil)
			} else {
				printLocalizedCenterMessage(key, informStringsFile)
			}
		}
		return size
	}
	if len(data) < size {
		return 0
	}
	var value uint32
	if size >= server.InformSingleValueSize {
		value = binary.LittleEndian.Uint32(data[server.InformFirstValueOffset:server.InformSingleValueSize])
	}
	switch subtype {
	case server.InformSpellResult:
		GetClient().SpellResult4FB0B0(value)
	case server.InformSpellCastSuccess:
		title := spellTitleWide(int(int32(value)))
		informPrint("plyrspel.c:SpellCastSuccess", 117, title, nil)
	case server.InformAbilityResult:
		GetClient().AbilityResult4FB960(value)
	case server.InformPlayerTimeout, server.InformFlagRetrieved, server.InformFlagCaptured, server.InformFlagPickedUp,
		server.InformFlagDropped, server.InformPlayerExited, server.InformPlayerExitedWarp, server.InformSecretFound:
		player := lookupPlayerByNetCode417040(value)
		if player == nil {
			return size
		}
		var team *uint16
		if size == server.InformTwoValueSize {
			materialIndex := binary.LittleEndian.Uint32(data[server.InformSecondValueOffset:server.InformTwoValueSize])
			team = informTeamTitle(materialIndex)
		}
		message := informPlayerText[subtype]
		informPrint(message.key, message.line, &player.NameFinal[0], team)
		if message.sound != 0 {
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(message.sound), 100)
		}
	case server.InformFlagRespawned:
		title := informTeamTitle(value)
		informPrint("update.c:FlagRespawnNotice", 179, title, nil)
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundFlagRespawn, 100)
	case server.InformFlagBallGoal:
		scoringTeamID := binary.LittleEndian.Uint32(data[server.InformSecondValueOffset:server.InformTwoValueSize])
		scoringTeam := GetServer().S().Teams.ByID(server.TeamID(scoringTeamID))
		scoringPlayer := lookupPlayerByNetCode417040(value)
		if scoringTeam != nil {
			if scoringPlayer == nil {
				informPrint("objcoll.c:FlagBallUnknownNotice", 374, scoringTeam.NameUTF16(), nil)
			} else {
				informPrint("objcoll.c:FlagBallNotice", 365, &scoringPlayer.NameFinal[0], scoringTeam.NameUTF16())
			}
		}
	case server.InformCrownPickedUp, server.InformCrownDropped:
		player := lookupPlayerByNetCode417040(value)
		teamID := binary.LittleEndian.Uint32(data[server.InformSecondValueOffset:server.InformTwoValueSize])
		team := GetServer().S().Teams.ByID(server.TeamID(teamID))
		if player == nil {
			return size
		}
		if subtype == server.InformCrownPickedUp {
			if team == nil {
				informPrint("pickup.c:PickUpCrown", 343, &player.NameFinal[0], nil)
			} else {
				informPrint("pickup.c:PickUpTeamCrown", 334, &player.NameFinal[0], team.NameUTF16())
			}
		} else if team == nil {
			informPrint("drop.c:DropCrown", 312, &player.NameFinal[0], nil)
		} else {
			informPrint("drop.c:DropTeamCrown", 303, &player.NameFinal[0], team.NameUTF16())
		}
	case server.InformObservationMode:
		printLocalizedCenterMessage("Netserv.c:InObservationMode", informStringsFile)
		if value != 0 {
			printLocalizedCenterMessage("Netserv.c:PressJump", informStringsFile)
		}
	case server.InformPlayerCondition:
		if value < uint32(len(informEffectText)) {
			message := informEffectText[value]
			printLocalizedCenterMessage(message.key, informStringsFile)
		}
	case server.InformPlayerDeath:
		addDeathFeedMessage(data[:server.InformDeathSize])
	case server.InformWrongTeam:
		title := informTeamTitle(value)
		informPrint("pickup.c:WrongTeam", 105, title, nil)
	case server.InformClassChanged:
		message := informString("Noxworld.c:ErrChangedClass", 51)
		title := informString("guiserv.c:Notice", 50)
		OpenModalDialog_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), 33, nil, nil)
	case server.InformQuestStage:
		var text [256]uint16
		formatWithArgs(&text[0], 0x3fffffff, informString("GeneralPrint:AdvanceToStage1", 281), formatArguments{values: []formatValue{{number: int32(value)}}})
		informPrint("use.c:SignSays", 282, &text[0], nil)
	}
	return size
}

func informTeamTitle(materialIndex uint32) *uint16 {
	return alloc.InternCString16(GetServer().S().Teams.TeamTitle(server.TeamColor(int32(materialIndex))))
}
