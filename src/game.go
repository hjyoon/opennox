package opennox

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	useXWIS                      = true
	gameLog                      = log.New("game")
	nox_game_playState_811372    int
	movieFilesStackCur           int
	movieFilesStack              [2]string
	endingCampaignIndex_5D304C   = -1 // GAME.EXE 0x578C98 selects the ending's campaign.
	campaignProgressFlags_83AB90 byte // GAME.EXE 0x578C9E reads the completion and intro bits.
	useSoloSaveMap_751F48        bool // GAME.EXE 0x4DB234 selects the saved solo map path.
	restoreSoloMap_751F44        bool // GAME.EXE 0x4DB224 sets the solo restoration flag.
	defaultChatMap               string
)

func init() {
	configBoolPtr("network.xwis.register", "NOX_XWIS", true, &useXWIS)
	configStrPtr("server.maps.default_chat", "NOX_CHAT_MAP", "so_lod", &defaultChatMap)
	gui.RegisterState(client.StateMovies, "Movies", nox_game_rollLogoAndStart_4AB1F0)
	gui.RegisterState(client.StateMainMenu, "MainMenu", showMainMenu_4A1C00)
	gui.RegisterState(client.StateCharSelect, "CharSelect", func() bool {
		legacy.Sub_4A7A70(1)
		return showCharacterSelection_4A4DB0()
	})
	noxCmdShow.Register(&console.Command{
		Token:  "game",
		HelpID: "showgamehelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) != 0 {
				return false
			}
			s := noxServer
			players := s.Players.Count()
			if noxflags.HasEngine(noxflags.EngineNoRendering) {
				players--
			}
			subVer := ""
			if noxHighRes {
				subVer = " HD"
			}
			c.Printf(console.ColorRed, "OpenNox%s %s", subVer, version.ClientVersion())
			if noxflags.HasGame(noxflags.GameOnline) {
				sname := s.getServerName()
				str := c.Strings().GetStringInFile("Name", "parsecmd.c")
				c.Printf(console.ColorRed, "%s %s", str, sname)

				v16 := legacy.Nox_xxx_guiServerOptionsGetGametypeName_4573C0(noxflags.GetGame())
				str = c.Strings().GetStringInFile("Type", "parsecmd.c")
				c.Printf(console.ColorRed, "%s %s", str, v16)

				p := getCurrentSettings2()
				ind := p.GameFlags
				timeLimit := legacy.GameModeTimeLimit_40A180(noxflags.GameFlag(ind))
				lessons := legacy.GameModeScoreLimit_40A020(ind)
				maxPlayers := s.getServerMaxPlayers()
				mname := s.nox_server_currentMapGetFilename_409B30()
				format := c.Strings().GetStringInFile("GameInfo", "parsecmd.c")
				format = strings.ReplaceAll(format, "%S", "%s")
				c.Printf(console.ColorRed, format, mname, players, maxPlayers, lessons, timeLimit)
				c.Print(console.ColorRed, s.GetExtIP(s.NetStr.Host()).String())
			} else {
				maxPlayers := s.getServerMaxPlayers()
				mname := s.nox_server_currentMapGetFilename_409B30()
				format := c.Strings().GetStringInFile("GameInfo", "parsecmd.c")
				format = strings.ReplaceAll(format, "%S", "%s")
				c.Printf(console.ColorRed, format, mname, players, maxPlayers, 0, 0)
			}
			return true
		},
	})
}

func gameGetPlayState() int {
	return nox_game_playState_811372
}

func gameSetPlayState(st int) {
	gameLog.Println("play state:", st)
	nox_game_playState_811372 = st
}

func nox_game_setMovieFile_4CB230(name string) (string, bool) {
	filename := filepath.Join("movies", name)
	_, err := ifs.Stat(filename)
	if err != nil {
		gameLog.Printf("movie not found: %q", filename)
		return "", false
	}
	gameLog.Printf("movie found: %q", filename)
	return filename, true
}

func pushMovieFile(path string) {
	if movieFilesStackCur < 2 {
		movieFilesStack[movieFilesStackCur] = path
		movieFilesStackCur++
	}
}

func clearEndingCampaignIndex_578E00() {
	endingCampaignIndex_5D304C = -1
}

func getCampaignProgressFlags_578DF0() byte {
	return campaignProgressFlags_83AB90
}

func setCampaignProgressFlags_578DE0(flags byte) {
	campaignProgressFlags_83AB90 = flags
}
func nox_xxx_GetEndgameDialog() string {
	if endingCampaignIndex_5D304C == 0 {
		if campaignProgressFlags_83AB90&2 == 0 {
			return "gmcap14e.wav"
		}
		if campaignProgressFlags_83AB90&4 == 0 {
			return "gmcap13e.wav"
		}
	} else if endingCampaignIndex_5D304C == 1 {
		if campaignProgressFlags_83AB90&1 == 0 {
			return "gmcap17e.wav"
		}
		if campaignProgressFlags_83AB90&4 == 0 {
			return "gmcap18e.wav"
		}
	} else if endingCampaignIndex_5D304C == 2 {
		if campaignProgressFlags_83AB90&2 == 0 {
			return "gmcap16e.wav"
		}
		if campaignProgressFlags_83AB90&1 == 0 {
			return "gmcap15e.wav"
		}
	}
	return ""
}

func playCampaignEndingMovie_578CD0() {
	if endingCampaignIndex_5D304C != -1 {
		names := []string{
			"warrior", "wizard", "conjurer",
		}
		name := names[endingCampaignIndex_5D304C] + ".vqa"
		if path, ok := nox_game_setMovieFile_4CB230(name); ok {
			pushMovieFile(path)
			sub4B0640(showEndingBriefing_578C60)
			if err := noxClient.DrawGeneral(true); err != nil {
				videoLog.Println(err)
			}
		} else {
			showEndingBriefing_578C60()
		}
	}
}

func showEndingBriefing_578C60() {
	if legacy.Sub_44E560() != nil {
		legacy.Nox_client_lockScreenBriefing_450160(255, 1, 0)
		hideMainMenuWindows_4A2530()
	}
}

func nox_game_rollLogoAndStart_4AB1F0() bool {
	if isServer || isServerQuest {
		// FIXME: switch to server state directly
		return startServer()
	}
	noxClient.GamePopState()
	if noxflags.HasGame(noxflags.GameFlag26) {
		nox_game_rollIntroAndStart_4AB170()
		return true
	}
	path, ok := nox_game_setMovieFile_4CB230("wwlogo.vqa")
	if !ok {
		nox_game_rollIntroAndStart_4AB170()
		return true
	}
	pushMovieFile(path)
	sub4B0640(nox_game_rollIntroAndStart_4AB170)
	if err := noxClient.DrawGeneral(false); err != nil {
		videoLog.Println(err)
	}
	return true
}

func nox_game_rollIntroAndStart_4AB170() {
	if getCampaignProgressFlags_578DF0()&0x80 != 0 || noxflags.HasGame(noxflags.GameFlag26) {
		nox_game_rollNoxLogoAndStart_4AB0F0()
		return
	}
	path, ok := nox_game_setMovieFile_4CB230("intro.vqa")
	if !ok {
		nox_game_rollNoxLogoAndStart_4AB0F0()
		return
	}
	pushMovieFile(path)
	sub4B0640(nox_game_rollNoxLogoAndStart_4AB0F0)
	if err := noxClient.DrawGeneral(true); err != nil {
		videoLog.Println(err)
	}
	setCampaignProgressFlags_578DE0(getCampaignProgressFlags_578DF0() | 0x80)
}

func nox_game_rollNoxLogoAndStart_4AB0F0() {
	if noxflags.HasGame(noxflags.GameFlag26) {
		nox_game_showLegal_4CC4E0()
		return
	}
	path, ok := nox_game_setMovieFile_4CB230("noxlogo.vqa")
	if !ok {
		nox_game_showLegal_4CC4E0()
		return
	}
	pushMovieFile(path)
	sub4B0640(nox_game_showLegal_4CC4E0)
	if err := noxClient.DrawGeneral(false); err != nil {
		videoLog.Println(err)
	}
}

func nox_xxx_parseGamedataBinPre_4D1630() int {
	s := noxServer
	if err := s.Balance.Read(); err != nil {
		return 0
	}
	s.abilities.reloadGamedata()
	s.CalcClassStats()
	return bool2int(legacy.Nox_xxx_loadMonsterBin_517010() != 0)
}

func startServer() bool {
	legacy.SetLobbyHostSelectionActive_69B55C(1)
	noxflags.SetEngine(noxflags.EngineAdmin)
	noxflags.UnsetEngine(noxflags.EngineGodMode)
	noxflags.SetGame(noxflags.GameOnline)
	if !isServerQuest {
		noxflags.SetGame(noxflags.GameNotQuest)
	} else {
		noxflags.UnsetGame(noxflags.GameNotQuest)
	}
	noxflags.UnsetGame(noxflags.GameModeCoop)
	legacy.Sub_461440(0)
	sub4D6F40(false)
	sub_4D6F90(0)
	if !isServerQuest {
		noxServer.nox_xxx_setQuest_4D6F60(0)
	} else {
		noxServer.nox_xxx_setQuest_4D6F60(1)
		legacy.Nox_xxx_cliShowHideTubes_470AA0(1)
	}
	legacy.Sub_4D6F80(0)
	if minimapVisible_473670() == 0 {
		toggleMinimap_473610()
	}
	if !isServerQuest {
		legacy.Nox_xxx_cliShowHideTubes_470AA0(0)
	}
	legacy.Nox_xxx_cliSetMinimapZoom_472520(2300)
	legacy.ResetInternetGameFlag_43AF50()
	if nox_xxx_parseGamedataBinPre_4D1630() == 0 {
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		menuShellActive_69B5B0 = 0
		return false
	}
	nox_xxx_serverHost_43B4D0()
	return true
}

func (s *Server) getServerName() string {
	return legacy.Nox_xxx_serverOptionsGetServername_40A4C0()
}

func (s *Server) getServerMap() string {
	return legacy.Nox_xxx_mapGetMapName_409B40()
}

func (s *Server) getServerMaxPlayers() int {
	return legacy.Nox_xxx_servGetPlrLimit_409FA0()
}

func (s *Server) nox_xxx_isQuest_4D6F50() bool {
	return memmap.Uint32(0x5D4594, 1556160) != 0
}

func (s *Server) nox_xxx_setQuest_4D6F60(v int) {
	*memmap.PtrUint32(0x5D4594, 1556160) = uint32(v)
}

func sub_4D6F90(a1 uint32) {
	*memmap.PtrUint32(0x5D4594, 1556104) = a1
}

type srvReg struct {
	cur xwisInfoShort
	srv *discover.RegServer
}

func nox_xxx_serverHost_43B4D0() {
	isHost := legacy.LobbyHostSelectionActive_69B55C() != 0
	gameLog.Println("host:", isHost)
	if isHost {
		// host
		if strings.TrimSpace(noxServer.getServerName()) == "" {
			// The stock default.cfg supplies User_Game for a new host.
			legacy.Nox_xxx_gameSetServername_40A440("User Game")
		}
		legacy.Nox_client_xxx_switchChatMap_43B510()
		legacy.Nox_client_guiXxx_43A9D0()
		nox_client_guiXxxDestroy_4A24A0()
		noxServer.ai.nox_xxx_gameSetAudioFadeoutMb(0)
	} else {
		// join
		legacy.ShowWOLConnectingDialog_43B630()
		if noxWorldSelected != nil && legacy.Sub_43B6D0() != 0 {
			// The native browser owns password and Cancel while it is hidden.
			modalDialogConfirm_69F0A0 = noxWorldJoinDialogOK
			modalDialogCancel_69F09C = noxWorldJoinDialogCancel
		}
		nox_client_createSockAndJoin_43B440()
	}
	legacy.ClearLobbyMapGeometry_49FF20()
	if isHost {
		noxServer.maybeRegisterGameOnline()
	} else {
		noxServer.maybeStopRegister()
	}
}

type xwisInfoShort struct {
	Name       string
	Map        string
	Port       int
	Flags      noxflags.GameFlag
	Access     lobby.GameAccess
	Players    []lobby.PlayerInfo
	MaxPlayers int
	Level      int
	Res        image.Point
}

func (v *xwisInfoShort) Equal(v2 *xwisInfoShort) bool {
	return v.Name == v2.Name && v.Map == v2.Map &&
		v.Port == v2.Port && v.Flags == v2.Flags &&
		v.Access == v2.Access && slices.Equal(v.Players, v2.Players) &&
		v.MaxPlayers == v2.MaxPlayers && v.Level == v2.Level &&
		v.Res == v2.Res
}

func (s *Server) getGameInfo() xwisInfoShort {
	access := lobby.AccessOpen
	if sst := getServerSettings(); sst.AccessFlags.Has(server.ServerPrivate) {
		access = lobby.AccessPassword
	} else if sst.AccessFlags.Has(server.ServerClosed) {
		access = lobby.AccessClosed
	}
	players := s.Players.List()
	list := make([]lobby.PlayerInfo, 0, len(players))
	for _, p := range players {
		list = append(list, lobby.PlayerInfo{
			Name:  p.Name(),
			Class: p.PlayerClass().String(),
		})
	}
	res := videoGetMaxSize()
	if !isDedicatedServer {
		res = noxClient.videoGetGameMode()
	}
	return xwisInfoShort{
		Port:       s.ServerPort(),
		Name:       s.getServerName(),
		Map:        s.getServerMap(),
		Flags:      noxflags.GetGame(),
		Players:    list,
		MaxPlayers: s.getServerMaxPlayers(),
		Level:      s.nox_game_getQuestStage_4E3CC0(),
		Access:     access,
		Res:        res,
	}
}

func xwisIsQuest(info *xwis.GameInfo) bool {
	flags := int(info.Flags) | int(info.MapType)
	return flags&int(xwis.MapTypeQuest) != 0
}

func gameFlagsToMode(f noxflags.GameFlag) lobby.GameMode {
	switch {
	case f.Has(noxflags.GameModeKOTR):
		return lobby.ModeKOTR
	case f.Has(noxflags.GameModeCTF):
		return lobby.ModeCTF
	case f.Has(noxflags.GameModeFlagBall):
		return lobby.ModeFlagBall
	case f.Has(noxflags.GameModeChat):
		return lobby.ModeChat
	case f.Has(noxflags.GameModeArena):
		return lobby.ModeArena
	case f.Has(noxflags.GameModeElimination):
		return lobby.ModeElimination
	case f.Has(noxflags.GameModeQuest):
		return lobby.ModeQuest
	case f.Has(noxflags.GameModeCoop):
		return lobby.ModeCoop
	}
	return lobby.ModeCustom
}

func gameAccessToXWIS(v lobby.GameAccess) xwis.Access {
	switch v {
	case lobby.AccessOpen:
		return xwis.AccessOpen
	case lobby.AccessClosed:
		return xwis.AccessClosed
	case lobby.AccessPassword:
		return xwis.AccessPrivate
	}
	return xwis.AccessOpen
}

func (v xwisInfoShort) GameInfo() discover.GameInfo {
	info := discover.GameInfo{
		Game: lobby.Game{
			Name:   v.Name,
			Port:   v.Port,
			Map:    v.Map,
			Access: v.Access,
			Res: lobby.Resolution{
				Width:   v.Res.X,
				Height:  v.Res.Y,
				HighRes: noxHighRes,
			},
			Mode: gameFlagsToMode(v.Flags),
			Vers: version.Version(),
			Players: lobby.PlayersInfo{
				Cur:  len(v.Players),
				Max:  v.MaxPlayers,
				List: v.Players,
			},
		},
		XWIS: xwis.GameInfo{
			Port:       uint16(v.Port),
			Name:       v.Name,
			Map:        v.Map,
			Resolution: xwis.Res1024x768,
			Flags:      xwis.GameFlags(v.Flags),
			Access:     gameAccessToXWIS(v.Access),
			Players:    len(v.Players),
			MaxPlayers: v.MaxPlayers,
		},
	}
	if v.Flags.Has(noxflags.GameModeQuest) {
		info.Game.Quest = &lobby.QuestInfo{Stage: v.Level}
	}
	if xwisIsQuest(&info.XWIS) {
		info.XWIS.FragLimit = v.Level
	}
	return info
}

func (s *Server) maybeRegisterGameOnline() {
	if !useXWIS || !noxflags.HasGame(noxflags.GameOnline) || env.IsE2E() || !(isDedicatedServer || s.Announce) {
		s.maybeStopRegister()
		return
	}
	info := s.getGameInfo()
	if s.srvReg.srv == nil {
		s.srvReg.cur = info
		var account *xwis.Client
		if lobby := winWestwoodLobby; !isDedicatedServer && lobby != nil {
			account = lobby.client
		}
		s.srvReg.srv = discover.NewServerWithXWISClient(info.GameInfo(), account)
		return
	}
	if s.srvReg.cur.Equal(&info) {
		return
	}
	s.srvReg.cur = info
	s.srvReg.srv.Update(info.GameInfo())
}

func (s *Server) maybeStopRegister() {
	if s.srvReg.srv != nil {
		s.srvReg.srv.Close()
		s.srvReg.srv = nil
	}
}

func initGameSession435CC0() error {
	c := noxClient
	ctx := context.Background()
	legacy.Sub_445450()
	legacy.Sub_45DB90()
	legacy.SetQuestSaveTransferStatus_41D1A0(0)
	legacy.Nox_xxx_initTime_435570()
	legacy.Set_nox_client_gui_flag_1556112(0)

	c.Objs.Init(5000)

	if legacy.Nox_xxx_allocArrayHealthChanges_49A5F0() == 0 {
		return errors.New("nox_xxx_allocArrayHealthChanges_49A5F0 failed")
	}

	if err := nox_xxx_parseThingBinClient_44C840_read_things(); err != nil {
		return err
	}

	if legacy.Nox_xxx_loadGuides_427070() == 0 {
		return errors.New("nox_xxx_loadGuides_427070 failed")
	}

	if legacy.LoadClientSparkTypes_494F00() == 0 {
		return errors.New("sub_494F00 failed")
	}

	if !isDedicatedServer {
		if err := nox_game_guiInit_473680(); err != nil {
			return fmt.Errorf("game gui Init failed: %w", err)
		}
	}
	c.Server.NPCs.Init()
	if legacy.Nox_xxx_loadReflSheild_499360() == 0 {
		return errors.New("nox_xxx_loadReflSheild_499360 failed")
	}

	c.nox_xxx_initSight_485F80()
	c.Sight.Init(nox_win_width, nox_win_height)

	c.InitDrawableLists()

	if initDrawableEffectPool_495AB0() == 0 {
		return errors.New("nox_xxx_allocArrayDrawableFX_495AB0 failed")
	}

	if legacy.Nox_xxx_allocClassListFriends_495980() == 0 {
		return errors.New("nox_xxx_allocClassListFriends_495980 failed")
	}
	legacy.InitDeathFeed_4958F0()
	nox_xxx_gameSetCliConnected(false)
	noxflags.SetGame(noxflags.GameMapChangePending)
	if noxflags.HasGame(noxflags.GameHost) {
		if !isDedicatedServer {
			legacy.Nox_xxx_netPlayerIncomingServ_4DDF60(server.HostPlayerIndex)
		}
	} else {
		c.Nox_xxx_netSendIncomingClient_43CB00()
	}
	c.SetDrawFunc(c.clientDraw)
	gameSetPlayState(3)
	c.Objs.LoadError = false
	sz := videoGetWindowSize()
	vp := c.Viewport()
	vp.Screen = image.Rect(0, 0, sz.X-1, sz.Y-1)
	vp.Size = sz
	vp.Field10 = 0
	vp.Field11 = 0
	vp.CameraShakeY = 0
	v1 := nox_video_getCutSize()
	c.nox_draw_setCutSize(v1, 0)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		sendServerPlayerSave_41CC00(clientCurSave().Path())
	} else if c.srv.nox_xxx_isQuest_4D6F50() || sub_4D6F70() {
		if c.srv.nox_xxx_isQuest_4D6F50() || sub_4D6F70() {
			legacy.Sub_460380()
			legacy.Nox_xxx_cliPrepareGameplay1_460E60()
			legacy.Nox_xxx_cliPrepareGameplay2_4721D0()
		}
		if !noxflags.HasGame(noxflags.GameHost) {
			sendServerPlayerSave_41CC00(clientCurSave().Path())
		}
	}
	if !isServer {
		legacy.LoadClientPlayerSave_41A480(clientCurSave().Path())
	}
	if isServer && !isDedicatedServer {
		c.srv.PlayerGoObserver(c.Server.Players.List()[0], false, true)
	}
	execGameStartupCommands(ctx)
	legacy.Sub_4951C0()
	legacy.SetInventoryQuestLevel_465DE0(0)
	return nil
}

func sendServerPlayerSave_41CC00(savePath string) {
	wireSize := 4 + serverPlayerSaveBufferSize_41CC50(savePath)
	data, _ := alloc.Make([]byte{}, wireSize)
	legacy.CopyServerPlayerSaveWire_41CAC0(savePath, data)
	const act = server.NetXferSaveServer
	noxServer.NetXferSendHost(netxfer.Data{
		Action: act,
		Type:   server.NetXferSaveServerType,
		Data:   data,
	}, func() {
		netXferSendDone(act)
	}, func(_ netxfer.Error) {
		netXferSendAborted(act)
	})
}

func sub_4464D0(a1 int32) []byte {
	sz := int(memmap.Uint32(0x5D4594, 826040+4*uintptr(a1)))
	return unsafe.Slice(legacy.Get_dword_5d4594_826036(), sz)
}

func nox_xxx_playerSendMOTD_4DD140(ind ntype.PlayerInd) {
	buf := sub_4464D0(1)
	if len(buf) == 0 {
		return
	}
	const act = server.NetXferMOTD
	noxServer.NetXferSend(ind, netxfer.Data{
		Action: act,
		Type:   server.NetXferMOTDType,
		Data:   buf,
	}, func() {
		netXferSendDone(act)
	}, func(_ netxfer.Error) {
		netXferSendAborted(act)
	})
}

func execConsoleCmd(ctx context.Context, cmd string) bool { // nox_server_parseCmdText_443C80
	cmd = strings.TrimSpace(cmd)
	if len(cmd) == 0 {
		return false
	}
	if consoleWaitSysOpPass {
		nox_console_sendSysOpPass_4409D0(cmd)
		consoleWaitSysOpPass = false
		return true
	}
	return execConsoleCmdAuthed(ctx, cmd)
}

func execConsoleCmdAuthed(ctx context.Context, cmd string) bool {
	cmd = normalizeConsoleInput(noxConsole, cmd)
	if len(cmd) == 0 {
		return false
	}
	if noxflags.HasGame(noxflags.GameHost) {
		ctx = console.AsServer(ctx)
	} else {
		ctx = console.AsClient(ctx)
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		ctx = console.AsDedicated(ctx)
		if noxflags.HasGame(noxflags.GameHost) {
			// The dedicated operator historically has cheat permission. The
			// dependency's AsDedicated mistakenly stores a false flag.
			ctx = console.WithCheats(ctx)
		}
	}
	return noxConsole.Exec(ctx, cmd)
}

func execServerCmd(cmd string) {
	cmd = normalizeConsoleInput(noxConsole, cmd)
	if len(cmd) == 0 {
		return
	}
	ctx := context.Background()
	ctx = console.AsServer(ctx)
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		ctx = console.AsDedicated(ctx)
	}
	ctx = console.WithCheats(ctx)
	noxConsole.Exec(ctx, cmd)
}

func execRuleFile(ctx context.Context, c *console.Console, path string) bool {
	f, err := ifs.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		c.Printf(console.ColorWhite, "> %s", line)
		execConsoleCmd(ctx, line)
	}
	return true
}

func serverCmdLoadMap(name string) {
	if len(name) == 0 {
		return
	}
	execServerCmd("load " + name)
}

func (s *Server) nox_server_currentMapGetFilename_409B30() string {
	return memmap.String(0x5D4594, 2598188)
}

func getSoloSaveMapPath_4DB260() string {
	return soloSaveMapPath_75132C
}

func nox_client_getChatMap_49FF40() string {
	return defaultChatMap
}

func (s *Server) InitialMapLoad() error {
	legacy.SetUnitFreezeGate_4E79B0(0)
	if s.nox_server_currentMapGetFilename_409B30() == "" {
		s.nox_xxx_gameSetMapPath_409D70("tutorial.map")
	}
	s.MapSend.Reset()
	if err := s.nox_xxx_mapExitAndCheckNext_4D1860_server(); err != nil {
		return err
	}
	if debugMainloop {
		s.Log.Debug("gameStateFunc = nox_xxx_gameTick_4D2580_server")
	}
	s.SetUpdateFunc(s.nox_xxx_gameTick_4D2580_server)
	s.NetList.ResetAllInd(netlist.Kind1)
	noxflags.SetGame(noxflags.GameFlag18)
	legacy.Nox_xxx_netGameSettings_4DEF00()
	legacy.Nox_server_gameUnsetMapLoad_40A690()
	return nil
}

func (s *Server) nox_xxx_servInitialMapLoad_4D17F0() bool {
	if err := s.InitialMapLoad(); err != nil {
		gameLog.Println(err)
		return false
	}
	return true
}

func (s *Server) nox_xxx_gameTick_4D2580_server() bool {
	defer s.RunTickHooks()
	ticks := platformTicks()
	v2 := false
	if legacy.InternetGameFlag_85B7B0() == 0 {
		s.NetList.ResetAllInd(netlist.Kind1)
	} else {
		v4 := serverUpdateRate_40A6C0()
		if legacy.WOLGameListingUpdatePending_416650() != 0 && legacy.WOLState_41E2F0() == 8 {
			v2 = true
		}
		if v4 == 1 || noxflags.HasGame(noxflags.GameFlag4) || s.Frame()%uint32(v4) == 1 {
			s.NetList.ResetAllInd(netlist.Kind1)
		}
	}
	s.Audio.Reset()
	s.NetStr.Update()
	if noxflags.HasEngine(noxflags.EngineReplayRead) {
		s.nox_xxx_replayTickMB_4D3580_net_playback(true)
	}
	if noxflags.HasEngine(noxflags.EngineLogBand) {
		noxPerfmon.LogBandwidth(s.Server, s.NetStr)
	}
	if noxflags.HasGame(noxflags.GameFlag4) {
		nox_xxx_gameTick_4D2580_server_A1()
		s.nox_xxx_gameTick_4D2580_server_A2(v2)
	} else if legacy.Get_dword_5d4594_1548524() == 0 {
		if !s.nox_xxx_gameTick_4D2580_server_B(ticks) {
			return true
		}
	} else if true || !v2 {
		if !s.nox_xxx_gameTick_4D2580_server_C() {
			return false
		}
	}
	s.nox_xxx_gameTick_4D2580_server_E()
	return true
}

func nox_xxx_gameTick_4D2580_server_A1() {
	if memmap.Uint64(0x5D4594, 1548676) == 0 {
		*memmap.PtrUint64(0x5D4594, 1548676) = platformTicks() + 10000
		legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
		netstr.Log.Println("EndGame")
		legacy.Sub_46DCC0()
	}
}

func (s *Server) nox_xxx_gameTick_4D2580_server_A2(v2 bool) {
	s.Nox_server_netMaybeSendInitialPackets_4DEB30()
	s.nox_xxx_netlist_4DEB50()
	if platformTicks() <= memmap.Uint64(0x5D4594, 1548676) || v2 {
		return
	}
	*memmap.PtrUint32(0x5D4594, 1548676) = 0
	*memmap.PtrUint32(0x5D4594, 1548680) = 0
	legacy.Set_dword_5d4594_1548524(1)
	clearLegacyInputSlotFrame_416170(12)
	noxflags.UnsetGame(noxflags.GameFlag4)
	for _, u := range s.Players.ListUnits() {
		asObjectS(u).dropAllItems()
		legacy.MakePlayerDefaultItems_4EF7D0(u, 1, 0)
	}
	s.ObjectsAddPending()
	if noxflags.HasGame(noxflags.GameModeCoopTeam) {
		return
	}
	v7 := getSettings2ByInd(0)
	if v7.NewGame != 0 {
		v8 := legacy.Sub_409B80() + ".map"
		s.nox_xxx_gameSetMapPath_409D70(v8)
		v7.NewGame = 0
	} else if legacy.Sub_4D0D70() != 0 {
		legacy.Nox_xxx_loadMapCycle_4D0A30()
		v11 := legacy.Nox_xxx_getSomeMapName_4D0CF0()
		if v11 != "" {
			v12 := s.nox_server_currentMapGetFilename_409B30()
			if strings.ToLower(v11) == strings.ToLower(v12) {
				v11 = legacy.Nox_xxx_getSomeMapName_4D0CF0()
			}
			if v11 != "" {
				s.nox_xxx_gameSetMapPath_409D70(v11)
			}
		}
	}
}

var _ = [1]struct{}{}[20-unsafe.Sizeof(server.Settings3{})]

var _ = [1]struct{}{}[60-unsafe.Sizeof(server.Settings2{})] // FIXME: must be 58

var _ = [1]struct{}{}[168-unsafe.Sizeof(server.Settings{})]

func getCurrentSettings2Ind() int { // sub_416580
	return int(memmap.Int32(0x5D4594, 371688))
}
func setCurrentSettings2Ind(ind int) {
	*memmap.PtrInt32(0x5D4594, 371688) = int32(ind)
}
func getSettings2ByInd(ind int) *server.Settings2 { // nox_xxx_cliGamedataGet_416590
	return memmap.PtrT[server.Settings2](0x5D4594, 371380+uintptr(ind)*58)
}
func getCurrentSettings2() *server.Settings2 { // sub_4165B0
	ind := getCurrentSettings2Ind()
	return getSettings2ByInd(ind)
}
func sub_4165D0(ind int) *server.Settings2 {
	setCurrentSettings2Ind(ind)
	return getSettings2ByInd(ind)
}

func setUseSoloSaveMap_4DB230(enabled int) {
	useSoloSaveMap_751F48 = enabled != 0
}

func useSoloSaveMap_4DB250() bool {
	return useSoloSaveMap_751F48
}

func setRestoreSoloMapPending_4DB220(pending int) {
	restoreSoloMap_751F44 = pending != 0
}

func restoreSoloMap_4DB240() bool {
	return restoreSoloMap_751F44
}

func (s *Server) runCoopSaveOnTick_4D2580() {
	host := s.Players.ByInd(server.HostPlayerIndex)
	if host == nil {
		return
	}
	unit := host.PlayerUnit
	if unit == nil || canSaveOrUseCoopExit_4DCC10(unit) != 1 {
		return
	}
	saved := false
	dead := unit.Flags().Has(object.FlagDead)
	if !dead {
		s.scriptOnEvent(script.EventMapShutdown)
		noxflags.SetGame(noxflags.GameFlag28)
		saved = saveCoopGame(coopSaveSlotName_750B20)
		noxflags.UnsetGame(noxflags.GameFlag28)
		if !saved && noxflags.HasGame(noxflags.GameClient) {
			errorTitle := strMan.GetStringInFile("GUISave.c:SaveErrorTitle", "C:\\NoxPost\\src\\Server\\System\\server.c")
			NewDialogWindow(nil, errorTitle, errorTitle, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
		}
	}
	exit := coopSaveExit_4DB1C0()
	exitData := exitCollideData4DB600(exit)
	if dead || !saved {
		if exitData != nil && !saved {
			asObjectS(unit).SetPos(types.Pointf{X: exitData.DestinationX, Y: exitData.DestinationY})
		}
	} else if exitData != nil {
		nextMap := string(exitData.MapName[:])
		if i := strings.IndexByte(nextMap, 0); i >= 0 {
			nextMap = nextMap[:i]
		}
		savedMapPath, err := nox_client_checkSaveMapExistsTmp(nextMap)
		if err == nil && savedMapPath != "" {
			setRestoreSoloMapPending_4DB220(1)
			setUseSoloSaveMap_4DB230(1)
			setSoloSaveMapPath_4DB270(savedMapPath)
		} else {
			gameLog.Println("check tmp map exists:", err)
		}
		s.SwitchMap(nextMap)
	}
	setCoopSaveRequest_4DB170(false, exit, 0)
}

func (s *Server) nox_xxx_gameTick_4D2580_server_C() bool {
	legacy.Sub_4EDD70()
	s.sub_417160()
	legacy.Sub_4573B0()
	if noxflags.HasGamePlay(noxflags.GameplayFlag2) && !noxflags.HasGame(noxflags.GameFlag15|noxflags.GameFlag16) &&
		noxflags.HasGamePlay(noxflags.GameplayFlag4) && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.TeamAutoAssign4181F0(true)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && false && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.Sub_4264D0()
	}
	noxflags.SetGame(noxflags.GameFlag28)
	serviceAudioDuringBlockingWork_43F140(500)
	err := s.nox_xxx_mapExitAndCheckNext_4D1860_server()
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameFlag28)
	mname := s.getServerMap()
	if err != nil {
		gameLog.Println(err)
		format := s.Strings().GetStringInFile("MapAccessError", "C:\\NoxPost\\src\\Server\\System\\server.c")
		legacy.PrintToPlayers(fmt.Sprintf(format, mname))
		//v36 := strMan.GetStringInFile("Error", "C:\\NoxPost\\src\\Server\\System\\server.c")
		//v15 := strMan.GetStringInFile("MapCorrupt", "C:\\NoxPost\\src\\Server\\System\\server.c")
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		return false
	}
	crc := currentMapCRC_409B00()
	s.nox_xxx_netUseMap_4DEE00(mname+".map", crc)
	if false {
		legacy.Sub_416690()
		if noxflags.HasGame(noxflags.GameModeChat) {
			if noxflags.HasGame(noxflags.GameFlag16) {
				s.TeamsRemoveActive(true)
			}
			noxflags.UnsetGame(noxflags.GameFlag15 | noxflags.GameFlag16)
		} else {
			legacy.Sub_426060()
			legacy.ReportWOLLadderResults_41D6C0()
			markLegacyInputSlotFrame_4160D0(15)
		}
	}
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
	return true
}

func nox_game_guiInit_473680() error {
	*memmap.PtrPtr(0x5D4594, 1096420) = unsafe.Pointer(nox_xxx_gLoadImg("CursorBitmap").C())
	if legacy.LoadCTFHUD_455C30() == 0 {
		return errors.New("sub_455C30 failed")
	}
	if legacy.LoadFlagBallHUD_456070() == 0 {
		return errors.New("sub_456070 failed")
	}
	if noxClient.guiFPS.initGuiFPS(noxClient.Render(), noxClient.GUI) == 0 {
		return errors.New("sub_470710 failed")
	}
	if legacy.Nox_xxx_guiHealthManaInit_4714E0() == 0 {
		return errors.New("nox_xxx_guiHealthManaInit_4714E0 failed")
	}
	if legacy.Nox_xxx_bookInit_45B9D0() == 0 {
		return errors.New("nox_xxx_bookInit_45B9D0 failed")
	}
	if legacy.Sub_476E20() == nil {
		return errors.New("sub_476E20 failed")
	}
	if legacy.Sub_4BFAD0() == 0 {
		return errors.New("sub_4BFAD0 failed")
	}
	if legacy.Nox_xxx_wndCreateInventoryMB_465E00() == nil {
		return errors.New("nox_xxx_wndCreateInventoryMB_465E00 failed")
	}
	if legacy.Nox_game_initOptionsInGame_4ADAD0() == 0 {
		return errors.New("nox_game_initOptionsInGame_4ADAD0 failed")
	}
	if legacy.InitVoteWindow_48D000() == 0 {
		// This window is not present in Nox Demo and this must not prevent the game from booting
		gameLog.Printf("failed to initialize GuiKick.wnd")
	}
	if legacy.Sub_4C3760() == 0 {
		return errors.New("sub_4C3760 failed")
	}
	if initCampaignSaveWindow_46C730() == 0 {
		return errors.New("nox_savegame_sub_46C730 failed")
	}
	if legacy.Sub_4C09D0() == 0 {
		return errors.New("sub_4C09D0 failed")
	}
	if legacy.Sub_478110() == 0 {
		return errors.New("sub_478110 failed")
	}
	if legacy.Sub_49B3E0() == 0 {
		// This window is not present in Nox Demo and this must not prevent the game from booting
		gameLog.Printf("failed to initialize GGOver.wnd")
	}
	if legacy.Sub_4BFC90() == 0 {
		// This window is not present in Nox Demo and this must not prevent the game from booting
		gameLog.Printf("failed to initialize SKey.wnd")
	}
	if legacy.Nox_gui_itemAmount_init_4BFEF0() == 0 {
		return errors.New("nox_gui_itemAmount_init_4BFEF0 failed")
	}
	if legacy.Sub_4799A0() == 0 {
		return errors.New("sub_4799A0 failed")
	}
	if legacy.Nox_xxx_cliPrepareGameplay1_460E60() == 0 {
		return errors.New("nox_xxx_cliPrepareGameplay1_460E60 failed")
	}
	vsz := videoGetWindowSize()
	consoleRoot := guiCon.Init(vsz)
	if consoleRoot == nil {
		return errors.New("nox_gui_console_Create_450C70 failed")
	}
	*memmap.PtrPtr(0x5D4594, 1096352) = unsafe.Pointer(consoleRoot.C())
	if legacy.Sub_46A730() == nil {
		return errors.New("sub_46A730 failed")
	}
	if legacy.Sub_44E560() == nil {
		return errors.New("sub_44E560 failed")
	}
	if legacy.Sub_4C3500() == 0 {
		return errors.New("sub_4C3500 failed")
	}
	rankRoot := legacy.Nox_xxx_guiDrawRank_46E870()
	if rankRoot == nil {
		return errors.New("nox_xxx_guiDrawRank_46E870 failed")
	}
	tmp := legacy.Nox_xxx_guiMotdLoad_4465C0()
	*memmap.PtrPtr(0x5D4594, 1096324) = tmp
	if tmp == nil {
		return errors.New("nox_xxx_guiMotdLoad_4465C0 failed")
	}
	if legacy.Nox_xxx_guiSummonCreatureLoad_4C1D80() == 0 {
		return errors.New("nox_xxx_guiSummonCreatureLoad_4C1D80 failed")
	}
	if nox_xxx_wndLoadQuitMenu_445790() == 0 {
		return errors.New("nox_xxx_wndLoadQuitMenu_445790 failed")
	}
	if legacy.Sub_4AB260() == 0 {
		return errors.New("sub_4AB260 failed")
	}
	if legacy.Nox_xxx_guiChatIconLoad_445650() == 0 {
		return errors.New("nox_xxx_guiChatIconLoad_445650 failed")
	}
	if legacy.InitVoteIndicator_4C3390() == 0 {
		return errors.New("sub_4C3390 failed")
	}
	if legacy.Sub_48C980() == 0 {
		return errors.New("sub_48C980 failed")
	}
	guiCon.Enable(true)
	legacy.Sub_4AB4A0(0)
	legacy.Sub_4AB4D0(0)
	if !nox_client_renderGUI_80828 || noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.Sub_4721A0(0)
		legacy.Sub_460EA0(0)
		legacy.Nox_window_set_visible_unk5(0)
		legacy.Sub_45D500(0)
		legacy.Sub_455A00(0)
		legacy.Sub_455F10(0)
	}
	return nil
}

func (s *Server) nox_xxx_mapFindPlayerStart_4F7AB0(a2 *server.Object) types.Pointf {
	return s.Server.MapFindPlayerStart4F7AB0(a2)
}

func (s *Server) nox_xxx_mapExitAndCheckNext_4D1860_server() error {
	if noxflags.HasGame(noxflags.GameClient) {
		noxClient.Nox_client_setCursorType(gui.CursorBusy)
	}
	legacy.Sub_4D22B0()
	s.Nox_xxx_netMsgFadeBegin_4D9800(false, true)
	s.scriptOnEvent(script.EventMapExit)
	v2 := s.getServerMap()
	legacy.Sub_500510(v2)
	s.nox_xxx_mapSwitchLevel_4D12E0(true)
	for _, obj := range s.Objs.AllNonMissiles() {
		obj.ObjFlags |= object.FlagMarked
	}
	for _, obj := range s.Objs.AllMissiles() {
		obj.ObjFlags |= object.FlagMarked
	}
	if noxflags.HasGame(noxflags.GameModeCoop) {
		s.Spells.EnableAll()
		s.Sub4537F0()
	}
	var merr error
	if restoreSoloMap_4DB240() {
		v5 := getSoloSaveMapPath_4DB260()
		merr = s.nox_server_loadMapFile_4CF5F0(v5, false)
	} else {
		stt := getCurrentSettings2()
		if noxflags.HasGame(noxflags.GameOnline) {
			if stt.NewGame == 0 {
				stt2, freeStt := alloc.New(server.Settings2{})
				defer freeStt()
				stt2.MapAndServerName = stt.MapAndServerName
				v8 := legacy.ServerOptionsRuleList_459870()
				legacy.Sub_57A1E0(stt2, "user.rul", v8, 3, noxflags.GameFlag(stt.GameFlags))
				v9 := legacy.ServerOptionsRuleList_459870()
				legacy.Sub_57AAA0("user.rul", stt, v9)
			}
			s.Spells.EnableAll()
			s.Sub4537F0()
		}
		v10 := s.nox_server_currentMapGetFilename_409B30()
		merr = s.nox_server_loadMapFile_4CF5F0(v10, false)
		if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeChat) {
			v13 := 0
			if legacy.Nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 {
				v12 := noxflags.GetGame()
				if legacy.GameModeTimeLimit_40A180(v12) != 0 {
					v13 = 1
				}
			}
			legacy.SetMatchTimerState_40A1F0(v13)
			legacy.ResetMatchTimerFromModeLimit_40A250()
			v60 := noxflags.GetGame()
			v58 := legacy.ServerOptionsRuleList_459870()
			stt0 := getSettings2ByInd(0)
			legacy.Sub_57A1E0(stt0, "user.rul", v58, 3, v60)
			sub_4D2230()
		}
	}
	if merr != nil {
		*memmap.PtrUint32(0x5D4594, 1548520) = 1
		return merr
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		s.MapSend.ReadMapFile()
	}
	s.ObjectsAddPending()
	for _, k := range s.Players.ListUnits() {
		s.PlayerRespawnStateReset4EF660(k)
		spawn := s.nox_xxx_mapFindPlayerStart_4F7AB0(k)
		if noxflags.HasGame(noxflags.GameModeChat) && s.Teams.Count() != 0 &&
			!noxflags.HasGamePlay(noxflags.GameplayFlag2) && !noxflags.HasGame(noxflags.GameFlag16) {
			if team := k.Team(); team != nil && team.ChatSpawnFlag != nil {
				s.RandomReachablePointAroundInto4ED970(50, &team.ChatSpawnFlag.PosVec, &spawn)
			}
		}
		asObjectS(k).SetPos(spawn)
		if !noxflags.HasGame(noxflags.GameModeCoopTeam) {
			plx := k.ControllingPlayer()
			plx.Lessons = 0
			plx.DeathCount = 0
			plx.ScoreReportFrame = s.Frame()
			s.ReportPlayerScore_4D8EF0(k)
		}
	}
	s.AI.Paths.Sub50AFA0()
	s.AI.Paths.IndexObjects()
	*memmap.PtrUint32(0x5D4594, legacy.ScavengerTreasureGoalOffset_74E684) = 0
	legacy.Set_dword_5d4594_1548532(nil)
	if memmap.Uint32(0x5D4594, 1548708) == 0 {
		*memmap.PtrUint32(0x5D4594, 1548708) = uint32(s.Types.ByID("PlayerStart").Ind())
	}
	if memmap.Uint32(0x5D4594, 1548712) == 0 {
		*memmap.PtrUint32(0x5D4594, 1548712) = uint32(s.Types.ByID("GameBallStart").Ind())
	}
	var starts struct {
		playerN int
		flagN   int
		ballN   int
	}
	for _, v22 := range s.Objs.AllNonMissiles() {
		if v22.Class().Has(0x10000000) {
			v22.StateFrame = 0
			legacy.Set_dword_5d4594_1548532(v22.CObj())
			starts.flagN++
		}
		ti := uint32(v22.TypeInd)
		if ti == memmap.Uint32(0x5D4594, 1548712) {
			starts.ballN++
		}
		if ti == memmap.Uint32(0x5D4594, 1548708) {
			starts.playerN++
		}
	}
	if starts.playerN == 0 {
		v24 := s.Strings().GetStringInFile("StartingPositionError", "C:\\NoxPost\\src\\Server\\System\\server.c")
		legacy.PrintToPlayers(v24)
		return errors.New("cannot find player starting position")
	}
	if noxflags.HasGame(noxflags.GameModeCTF|noxflags.GameModeFlagBall) && starts.flagN < 2 {
		v24 := s.Strings().GetStringInFile("FlagCountError", "C:\\NoxPost\\src\\Server\\System\\server.c")
		legacy.PrintToPlayers(v24)
		return errors.New("invalid flag starting position(s)")
	}
	if noxflags.HasGame(noxflags.GameModeFlagBall) && starts.ballN < 1 {
		v24 := s.Strings().GetStringInFile("BallStartCountError", "C:\\NoxPost\\src\\Server\\System\\server.c")
		legacy.PrintToPlayers(v24)
		return errors.New("invalid ball starting position(s)")
	}

	if noxflags.HasGamePlay(noxflags.GameplayFlag4) || noxflags.HasGame(noxflags.GameFlag16) {
		s.Teams.ResetYyy()
	}
	s.Map.Debug.Each([]string{"spring", "SentryGlobe"}, func(key, val string) {
		switch key {
		case "spring":
			val = strings.TrimSpace(val)
			if sub := strings.Fields(val); len(sub) >= 2 {
				ind1, _ := strconv.Atoi(sub[0])
				obj1 := s.Objs.GetObjectByInd(ind1)
				ind2, _ := strconv.Atoi(sub[1])
				obj2 := s.Objs.GetObjectByInd(ind2)
				if obj1 != nil && obj2 != nil {
					s.springs.Add(obj1, obj2)
				}
			}
		case "SentryGlobe":
			val = strings.TrimSpace(val)
			if sub := strings.Fields(val); len(sub) >= 3 {
				v34, _ := strconv.Atoi(sub[0])
				if v35 := s.Objs.GetObjectByInd(v34); v35 != nil {
					v36 := unsafe.Slice((*float32)(v35.UpdateData), 3)
					v38, _ := strconv.ParseFloat(sub[1], 64)
					v36[0] = float32(v38 * memmap.Float64(0x581450, 10008))
					v36[1] = v36[0]
					v40, _ := strconv.ParseFloat(sub[2], 64)
					v36[2] = float32(v40 * memmap.Float64(0x581450, 10000) / float64(s.TickRate()))
				}
			}
		}
	})
	legacy.Set_dword_5d4594_1548524(0)
	v41 := s.getServerMap()
	legacy.Sub_500510(v41)
	if !restoreSoloMap_4DB240() {
		s.SetMapInitState4FC570(1)
	}
	noxflags.SetGame(noxflags.GameFlag28)
	serviceAudioDuringBlockingWork_43F140(500)
	restoringSoloMap := restoreSoloMap_4DB240()
	legacy.RestoreSavedMapObjects_4DBA30(restoringSoloMap)
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameFlag28)
	s.SetMapEntryState4FC580(1)
	if s.mapSwitchWPName != "" {
		if wp := s.WPs.ByID(s.mapSwitchWPName); wp != nil {
			gameLog.Printf("moving player to waypoint: %q", s.mapSwitchWPName)
			wpos := wp.Pos()
			for _, u := range s.Players.ListUnits() {
				asObjectS(u).SetPos(wpos)
			}
		} else {
			gameLog.Printf("cannot find map waypoint %q!", s.mapSwitchWPName)
		}
	}
	s.mapSwitchWPName = ""
	if coopExitMigrationPending_4DCC00() {
		for _, m := range s.Players.ListUnits() {
			for _, np := range m.OwnedObjects() {
				if legacy.IsUnit_4E5B50(np) != 0 {
					ud := np.UpdateDataMonster()
					v61 := s.RandomReachablePointAround(50.0, m.Pos())
					asObjectS(np).SetPos(v61)
					ud.HeardSoundID = 0
					np.ClearActionStack()
					np.DamageSource = nil
					ud.MonsterClearSeenEnemies528560()
					ud.PreferredEnemy = nil
					ud.CurrentPolygonID = 0xDEADFACE
					p := m.Pos()
					np.MonsterPushAction(ai.ACTION_ESCORT, p.X, p.Y, m)
					if np.Class().Has(object.ClassMonster) && np.SubClass().AsMonster().HasAny(object.MonsterNPC|object.MonsterFemaleNPC) {
						np.Nox_xxx_setNPCColor_4E4A90(0, &ud.Color[0])
					}
				} else if m.Class().Has(1) && legacy.IsCoopPlayerPixie_4E5B80(m) != 0 {
					legacy.ClearPixieTarget_4E81D0(m)
				}
			}
		}
		setCoopExitMigrationPending_4DCBF0(0)
	}
	_ = object.FlagMarked
	for _, obj := range s.Objs.AllNonMissiles() {
		obj.ObjFlags &= 0x7FFFFFFF
	}
	for _, obj := range s.Objs.AllMissiles() {
		obj.ObjFlags &= 0x7FFFFFFF
	}
	if noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayFlag4) {
		legacy.Sub_4D2160()
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		s.nox_server_questMapNextLevel()
	}
	if noxflags.HasGame(noxflags.GameModeCoop) && legacy.CoopLoadPending_4DCC80() == 0 {
		SaveCoopX(common.SaveAuto, 30)
	}
	legacy.SetCoopLoadPending_4DCC70(0)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		setTimedCoopPause_413980(30)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		legacy.Sub_4D7140(s.Frame() + s.SecToFrames(1))
	} else {
		legacy.Sub_4D7140(0)
	}
	nox_ticks_reset_416D40()
	legacy.Sub_40A970()
	s.eliminationObserverRulesApplied_74E734 = false
	if noxflags.HasGame(noxflags.GameModeQuest) {
		legacy.Sub_4D71E0(0)
		if s.Doors.QuestSilverKeySharing_4D72C0() {
			s.Doors.SetQuestSilverKeySharing_4D72B0(false)
			keySharing := s.Doors.QuestSilverKeySharing_4D72C0()
			s.SendQuestSilverKeySharing_4D7280(255, keySharing)
		}
	}
	return nil
}

func sub_4D2230() {
	if noxflags.HasGame(0xC000) {
		if legacy.GameModeScoreLimit_40A020(uint16(noxflags.GetGame())) == 0 {
			if legacy.GameModeTimeLimit_40A180(noxflags.GetGame()) == 0 {
				legacy.Sub_409FB0_settings(uint16(noxflags.GetGame()), 0xF)
			}
		}
	} else if noxflags.HasGame(1024) && legacy.GameModeScoreLimit_40A020(1024) == 0 {
		legacy.Sub_409FB0_settings(1024, 0xF)
	}
}

func coopExitMigrationPending_4DCC00() bool {
	return coopExitMigrationPending_751F4C
}

func setTimedCoopPause_413980(durationInputTicks int) {
	if durationInputTicks != 0 {
		setCoopPaused_413A00(1)
		legacy.SetTimedPauseDeadline_611CF4(durationInputTicks + int(noxClient.GetInputSeq()))
	} else {
		legacy.SetTimedPauseDeadline_611CF4(0)
	}
}

func updateTimedCoopPause_4139C0() {
	if legacy.TimedPauseDeadline_611CF4() != 0 {
		if int(noxClient.GetInputSeq()) >= int(legacy.TimedPauseDeadline_611CF4()) {
			legacy.SetTimedPauseDeadline_611CF4(0)
			if !sub_450560() {
				setCoopPaused_413A00(0)
			}
		}
	}
}

func (s *Server) sub_417160() {
	for _, it := range s.Players.List() {
		legacy.Nox_xxx_playerUnsetStatus_417530(it, 16)
	}
}

func nox_xxx_calcDistance_4E6C00(obj1, obj2 server.Obj) float32 {
	return legacy.ObjectDistance_4E6C00(server.ToObject(obj1), server.ToObject(obj2))
}

var doDamageWalls = true

func nox_xxx_gameSetWallsDamage_4E25A0(v int) {
	doDamageWalls = v != 0
}

func (s *Server) Nox_xxx_mapDamageUnitsAround(pos types.Pointf, r1, r2 float32, dmg int, dtyp object.DamageType, who *server.Object, a7 server.Obj, damageWalls bool) {
	doDamageWalls = damageWalls
	s.MapDamageUnitsAroundNative4E25B0(&pos, r1, r2, int32(dmg), dtyp, who, server.ToObject(a7))
}

func sub_473840() {
	guiCon.Enable(false)
	legacy.Nox_gui_itemAmount_free_4C03E0()
	destroyCampaignSaveWindow_46CCB0()
	legacy.Sub_4AE3B0()
	legacy.DestroyVoteWindow_48D450()
	legacy.Sub_4C4220()
	legacy.Nox_xxx_closeP2PTradeWnd_4C12A0()
	legacy.Sub_4BFD10()
	legacy.Sub_49B490()
	legacy.Sub_478F80()
	legacy.Sub_479D10()
	legacy.Sub_4AB470()
	legacy.DestroyVoteIndicator_4C34A0()
	legacy.Sub_445770()
	legacy.DestroyFlagBallHUD_456240()
	legacy.DestroyCTFHUD_455EE0()
	sub_460E90()
	legacy.Sub_4505E0()
	legacy.Sub_46A860()
	legacy.Sub_49C7A0()
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(1)
	legacy.Sub_467980()
	noxClient.GUI.DestroyAll()
	nox_client_renderGUI_80828 = nox_xxx_xxxRenderGUI_587000_80832
}

func sub_460E90() {
	if legacy.Sub_460D40() {
		legacy.Sub_460D50()
	}
}

func (s *Server) nox_xxx_netlist_4DEB50() {
	if !noxflags.HasGame(noxflags.GameClient) {
		return
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) {
		s.nox_xxx_replayTickMB_4D3580_net_playback(false)
		s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	} else if !isDedicatedServer {
		s.NetList.HandlePacketsA(server.HostPlayerIndex, netlist.Kind0, func(data []byte) {
			if len(data) == 0 {
				return
			}
			s.onPacketRaw(server.HostPlayerIndex, data)
		})
	}
}

func (c *Client) returnToPreviousMenu_43C1E0() {
	if c.GameGetStateCode() < 0 {
		return
	}
	animation := gui.FindAnimForStateID(c.GameGetStateCode())
	if animation != nil {
		animation.StartSlideOut()
		animation.AfterSlideOutCallback = legacy.ShowCurrentMenuStateCallback_43C0A0()
		c.GamePopState()
	}
}

func (c *Client) openOptionsAfterSlideOut_43C220() {
	if c.GameGetStateCode() < 0 {
		return
	}
	animation := gui.FindAnimForStateID(c.GameGetStateCode())
	if animation != nil {
		animation.StartSlideOut()
		animation.AfterSlideOutCallback = legacy.Get_nox_game_showOptions_4AA6B0()
	}
}

func (c *Client) returnToMainMenu_43C2F0() {
	if c.GameGetStateCode() < 0 {
		return
	}
	animation := gui.FindAnimForStateID(c.GameGetStateCode())
	if animation != nil {
		if c.GameGetStateCode() == client.StateMainMenu {
			showMainMenuLegacy_4A1C00()
		} else {
			animation.StartSlideOut()
			_ = showMainMenuLegacy_4A1C00
			animation.AfterSlideOutCallback = legacy.ShowMainMenuCallback_4A1C00()
		}
	}
	c.GamePopStateUntil(client.StateMainMenu)
}
