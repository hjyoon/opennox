package legacy

import (
	"context"
	"strings"
	"unsafe"

	"github.com/opennox/libs/log"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var scriptLog = log.New("script")

func Nox_xxx_serverHandleClientConsole_443E90(player *server.Player, action byte, input string) {
	text, free := alloc.CString16(input)
	defer free()
	handlePlayerConsoleAction_443E90(player, action, text)
}

func handlePlayerConsoleAction_443E90(player *server.Player, action byte, text *uint16) int32 {
	if player == nil || player.PlayerUnit == nil {
		return 0
	}
	if action != 0 && action != 4 && action != 5 && noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		return 1
	}
	switch action {
	case 0:
		consolePlayerObserve(player, alloc.GoString16(text))
	case 1:
		if consoleRemoteAuthorized(player) {
			consoleRunScript(player, alloc.GoString16(text))
		}
	case 2:
		if consoleRemoteAuthorized(player) {
			printConsoleCommand(consoleCommandString("RemoteSysop"),
				formatValue{text: unsafe.Pointer(&player.NameFinal[0])}, formatValue{text: unsafe.Pointer(text)})
			if cmd := alloc.GoString16(text); cmd != "" {
				ExecConsoleCmd(context.Background(), cmd)
			}
		}
	case 3:
		consoleBroadcastText(0, text)
	case 4:
		consoleCameraFollow(player, text)
	case 5:
		consoleBroadcastText(16, text)
		players := &GetServer().S().Players
		for peer := players.First(); peer != nil; peer = players.Next(peer) {
			if peer.PlayerUnit != nil {
				GetServer().S().Audio.EventObj(902, peer.PlayerUnit, 0, 0)
			}
		}
	default:
		printConsoleCommand(consoleCommandString("invalidattempt"),
			formatValue{text: unsafe.Pointer(&player.NameFinal[0])}, formatValue{text: unsafe.Pointer(text)})
	}
	return 1
}

func consoleBroadcastText(tag byte, text *uint16) {
	var words [256]uint16
	alloc.StrCopy16(words[:], alloc.GoString16(text))
	broadcastPlayerText(tag, &words[0])
}

func consoleRemoteAuthorized(pl *server.Player) bool {
	return HasRemoteConsoleAccess_4D12A0(int(pl.PlayerInd)) != 0 ||
		uint32(pl.PlayerInd) == uint32(ClientPlayerNetCode()) || noxflags.HasGame(noxflags.GameModeCoop)
}

func consolePlayerObserve(pl *server.Player, text string) {
	if noxflags.HasGame(noxflags.GameRoundEnded|noxflags.GameModeQuest) || pl.StatusFlags&1 != 0 {
		return
	}
	forced := text == "\uf00d\uf0ad"
	if int32(EnterObserverMode_4E6860(pl, bool2int(forced), 0)) != 1 {
		return
	}
	label := consoleCommandString("set")
	if hasMatchOpponentsNative40A8A0() != 0 {
		if !forced {
			GetServer().S().NeedPlayerStatus4174F0(pl, 256)
		}
		if noxflags.HasGame(noxflags.GameModeElimination) && countRoundParticipantsNative_40A770() == 1 {
			deathmatchLowScoreWinnerCall5095E0()
		}
	}
	if unit := pl.PlayerUnit; unit != nil {
		Nox_xxx_netChangeTeamMb_419570(&unit.TeamVal, pl.NetCodeVal)
	}
	printConsoleCommand(consoleCommandString("observermode"), formatValue{text: unsafe.Pointer(label)})
}

func consoleRunScript(pl *server.Player, text string) {
	fields := strings.FieldsFunc(text, func(r rune) bool { return r == ' ' })
	var (
		name  *uint16
		index int32 = -1
	)
	if len(fields) >= 2 {
		var free func()
		name, free = alloc.CString16(fields[1])
		defer free()
		index = int32(GetServer().S().NoxScriptVM.ScriptIndexByName(fields[1]))
	}
	if index == -1 {
		printConsoleCommand(consoleCommandString("InvalidFunction"), formatValue{text: unsafe.Pointer(name)})
		return
	}
	printConsoleCommand(consoleCommandString("ExecutingFunction"), formatValue{text: unsafe.Pointer(name)})
	if err := GetServer().S().NoxScriptVM.CallByIndex(int(index), pl.PlayerUnit, pl.PlayerUnit); err != nil {
		scriptLog.Println(err)
	}
}

func consoleCameraFollow(pl *server.Player, text *uint16) {
	if pl.StatusFlags&1 == 0 && !noxflags.HasEngine(noxflags.EngineReplayRead) {
		if noxflags.HasGame(noxflags.GameHost) {
			printConsoleCommand(consoleCommandString("notinobserver"))
		}
		return
	}
	if text == nil || *text == 0 {
		Nox_xxx_playerCameraUnlock_4E6040(pl.PlayerUnit)
		return
	}
	players := &GetServer().S().Players
	for peer := players.First(); peer != nil; peer = players.Next(peer) {
		if compareLegacyStringWide(text, &peer.NameFinal[0]) == 0 {
			Nox_xxx_playerCameraFollow_4E6060(pl.PlayerUnit, peer.PlayerUnit)
		}
	}
}
