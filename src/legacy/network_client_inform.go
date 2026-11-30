package legacy

import (
	"bytes"
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const informStringsFile = `C:\NoxPost\src\client\Network\inform.c`

var informFixedSize = [...]uint8{
	6, 6, 6, 6, 6, 10, 10, 10, 6, 10, 10, 10, 6, 6, 11, 0, 6, 2, 6, 6, 6, 6,
}

type informText struct {
	key   string
	line  int32
	sound int32
}

var informPlayerText = [...]informText{
	3:    {"netserv.c:PlayerTimeout", 147, 0},
	4:    {"objcoll.c:FlagRetrieveNotice", 164, 305},
	5:    {"objcoll.c:FlagCaptureNotice", 196, 306},
	6:    {"objcoll.c:FlagPickupNotice", 213, 303},
	7:    {"drop.c:FlagDropNotice", 230, 304},
	0x12: {"objcoll.c:PlayerExited", 247, 0},
	0x13: {"objcoll.c:PlayerExitedWarp", 265, 0},
	0x14: {"GeneralPrint:SecretFoundOther", 90, 0},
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

func clientInformPacket(data []byte) int {
	if len(data) < 2 || int(data[1]) >= len(informFixedSize) {
		return 0
	}
	subtype := data[1]
	size := int(informFixedSize[subtype])
	if subtype == 0xF {
		if len(data) < 4 {
			return 0
		}
		end := bytes.IndexByte(data[3:], 0)
		if end < 0 {
			return 0
		}
		size = 4 + end
		if GameGetPlayState() == 3 {
			key := string(data[3 : size-1])
			if data[2] != 0 {
				value := informString(key, 397)
				informPrint("use.c:SignSays", 396, value, nil)
			} else {
				printCenteredText445490(informString(key, 402))
			}
		}
		return size
	}
	if len(data) < size {
		return 0
	}
	var value uint32
	if size >= 6 {
		value = binary.LittleEndian.Uint32(data[2:6])
	}
	switch subtype {
	case 0:
		GetClient().SpellResult4FB0B0(value)
	case 1:
		title := spellTitleWide(int(int32(value)))
		informPrint("plyrspel.c:SpellCastSuccess", 117, title, nil)
	case 2:
		GetClient().AbilityResult4FB960(value)
	case 3, 4, 5, 6, 7, 0x12, 0x13, 0x14:
		player := lookupPlayerByNetCode417040(value)
		if player == nil {
			return size
		}
		var team *uint16
		if size == 10 {
			team = informTeamTitle(binary.LittleEndian.Uint32(data[6:10]))
		}
		message := informPlayerText[subtype]
		informPrint(message.key, message.line, &player.NameFinal[0], team)
		if message.sound != 0 {
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(message.sound), 100)
		}
	case 8:
		title := informTeamTitle(value)
		informPrint("update.c:FlagRespawnNotice", 179, title, nil)
		Nox_xxx_clientPlaySoundSpecial_452D80(305, 100)
	case 9:
		team := GetServer().S().Teams.ByID(server.TeamID(binary.LittleEndian.Uint32(data[6:10])))
		player := lookupPlayerByNetCode417040(value)
		if team != nil {
			if player == nil {
				informPrint("objcoll.c:FlagBallUnknownNotice", 374, team.NameUTF16(), nil)
			} else {
				informPrint("objcoll.c:FlagBallNotice", 365, &player.NameFinal[0], team.NameUTF16())
			}
		}
	case 0xA, 0xB:
		player := lookupPlayerByNetCode417040(value)
		team := GetServer().S().Teams.ByID(server.TeamID(binary.LittleEndian.Uint32(data[6:10])))
		if player == nil {
			return size
		}
		if subtype == 0xA {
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
	case 0xC:
		printCenteredText445490(informString("Netserv.c:InObservationMode", 128))
		if value != 0 {
			printCenteredText445490(informString("Netserv.c:PressJump", 132))
		}
	case 0xD:
		if value < uint32(len(informEffectText)) {
			message := informEffectText[value]
			printCenteredText445490(informString(message.key, message.line))
		}
	case 0xE:
		addDeathFeedMessage(data[:11])
	case 0x10:
		title := informTeamTitle(value)
		informPrint("pickup.c:WrongTeam", 105, title, nil)
	case 0x11:
		message := informString("Noxworld.c:ErrChangedClass", 51)
		title := informString("guiserv.c:Notice", 50)
		Nox_xxx_dialogMsgBoxCreate_449A10(nil, alloc.GoString16(title), alloc.GoString16(message), 33, nil, nil)
	case 0x15:
		var text [256]uint16
		formatWithArgs(&text[0], 0x3fffffff, informString("GeneralPrint:AdvanceToStage1", 281), formatArguments{values: []formatValue{{number: int32(value)}}})
		informPrint("use.c:SignSays", 282, &text[0], nil)
	}
	return size
}

func informTeamTitle(value uint32) *uint16 {
	return alloc.InternCString16(GetServer().S().Teams.TeamTitle(server.TeamColor(int32(value))))
}
