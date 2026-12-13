package opennox

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"image"
	"path/filepath"
	"slices"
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
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	campaignWarriorComplete       byte = 1 << player.Warrior
	campaignWizardComplete        byte = 1 << player.Wizard
	campaignConjurerComplete      byte = 1 << player.Conjurer
	campaignIntroMoviesSeen       byte = 0x80
	campaignMovieExtension_5D3050      = ".vqa"
)

// campaignEndingMovieTitles_58E310 follows the three PE32 pointers at file
// offset 0x18E310, in the order indexed by the campaign-ending word.
var campaignEndingMovieTitles_58E310 = [...]string{
	player.Warrior:  "Warrior",
	player.Wizard:   "Wizard",
	player.Conjurer: "Conjurer",
}

var (
	useXWIS                      = true
	gameLog                      = log.New("game")
	nox_game_playState_811372    int
	queuedMovieCount_714A4C      int
	queuedMoviePaths_714A58      [2]string
	endingCampaignIndex_5D304C   = -1 // GAME.EXE 0x578C98 selects the ending's campaign.
	campaignProgressFlags_83AB90 byte // GAME.EXE 0x578C9E reads the completion and intro bits.
	useSoloSaveMap_751F48        bool // GAME.EXE 0x4DB234 selects the saved solo map path.
	restoreSoloMap_751F44        bool // GAME.EXE 0x4DB224 sets the solo restoration flag.
	defaultChatMap               string
)

func init() {
	configBoolPtr("network.xwis.register", "NOX_XWIS", true, &useXWIS)
	configStrPtr("server.maps.default_chat", "NOX_CHAT_MAP", "so_lod", &defaultChatMap)
	gui.RegisterState(client.StateMovies, "Movies", playWestwoodLogoAtStartup_4AB1F0)
	gui.RegisterState(client.StateMainMenu, "MainMenu", showMainMenu_4A1C00)
	gui.RegisterState(client.StateCharSelect, "CharSelect", func() bool {
		legacy.SetCharacterSelectionExtraPop_4A7A70(1)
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

				modeName := legacy.Nox_xxx_guiServerOptionsGetGametypeName_4573C0(noxflags.GetGame())
				str = c.Strings().GetStringInFile("Type", "parsecmd.c")
				c.Printf(console.ColorRed, "%s %s", str, modeName)

				p := activeGameSettingsRecord_4165B0()
				modeFlags := p.GameFlags
				timeLimitMinutes := legacy.GameModeTimeLimitMinutes_40A180(noxflags.GameFlag(modeFlags))
				scoreLimit := legacy.GameModeScoreLimit_40A020(modeFlags)
				maxPlayers := s.getServerMaxPlayers()
				mname := legacy.CurrentMapFilename_409B30()
				format := c.Strings().GetStringInFile("GameInfo", "parsecmd.c")
				format = strings.ReplaceAll(format, "%S", "%s")
				c.Printf(console.ColorRed, format, mname, players, maxPlayers, scoreLimit, timeLimitMinutes)
				c.Print(console.ColorRed, s.GetExtIP(s.NetStr.Host()).String())
			} else {
				maxPlayers := s.getServerMaxPlayers()
				mname := legacy.CurrentMapFilename_409B30()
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

func findMovieFile_4CB230(name string) (string, bool) {
	filename := filepath.Join("movies", name)
	_, err := ifs.Stat(filename)
	if err != nil {
		gameLog.Printf("movie not found: %q", filename)
		return "", false
	}
	gameLog.Printf("movie found: %q", filename)
	return filename, true
}

// queueMovieFile_4B0300 adds a path to one of the two pending movie slots.
// GAME.EXE PE32 file offset 0x0B0300.
func queueMovieFile_4B0300(path string) {
	if queuedMovieCount_714A4C < len(queuedMoviePaths_714A58) {
		queuedMoviePaths_714A58[queuedMovieCount_714A4C] = path
		queuedMovieCount_714A4C++
	}
}

// clearEndingCampaignIndex_578E00 resets the movie selector to minus one.
// GAME.EXE PE32 file offset 0x178E00.
func clearEndingCampaignIndex_578E00() {
	endingCampaignIndex_5D304C = -1
}

// getCampaignProgressFlags_578DF0 reads the progress byte at 0083AB90.
// GAME.EXE PE32 file offset 0x178DF0.
func getCampaignProgressFlags_578DF0() byte {
	return campaignProgressFlags_83AB90
}

// setCampaignProgressFlags_578DE0 stores the progress byte at 0083AB90.
// GAME.EXE PE32 file offset 0x178DE0.
func setCampaignProgressFlags_578DE0(flags byte) {
	campaignProgressFlags_83AB90 = flags
}

// campaignEndingNarration_578D80 selects the first unfinished campaign's
// narration in the order for the current ending. GAME.EXE PE32 offset 0x178D80.
func campaignEndingNarration_578D80() string {
	switch endingCampaignIndex_5D304C {
	case int(player.Warrior):
		if campaignProgressFlags_83AB90&campaignWizardComplete == 0 {
			return "gmcap14e.wav"
		}
		if campaignProgressFlags_83AB90&campaignConjurerComplete == 0 {
			return "gmcap13e.wav"
		}
	case int(player.Wizard):
		if campaignProgressFlags_83AB90&campaignWarriorComplete == 0 {
			return "gmcap17e.wav"
		}
		if campaignProgressFlags_83AB90&campaignConjurerComplete == 0 {
			return "gmcap18e.wav"
		}
	case int(player.Conjurer):
		if campaignProgressFlags_83AB90&campaignWizardComplete == 0 {
			return "gmcap16e.wav"
		}
		if campaignProgressFlags_83AB90&campaignWarriorComplete == 0 {
			return "gmcap15e.wav"
		}
	}
	return ""
}

// playCampaignEndingMovie_578CD0 queues the selected movie with an ending
// briefing callback. GAME.EXE PE32 file offset 0x178CD0.
func playCampaignEndingMovie_578CD0() {
	if endingCampaignIndex_5D304C == -1 {
		return
	}
	movieFilename := campaignEndingMovieTitles_58E310[endingCampaignIndex_5D304C] + campaignMovieExtension_5D3050
	if path, ok := findMovieFile_4CB230(movieFilename); ok {
		queueMovieFile_4B0300(path)
		setMovieCompletionCallback_4B0640(showEndingBriefing_578C60)
		if err := noxClient.DrawGeneral(true); err != nil {
			videoLog.Println(err)
		}
	} else {
		showEndingBriefing_578C60()
	}
}

// showEndingBriefing_578C60 opens briefing 255 and hides the main menu.
// GAME.EXE PE32 file offset 0x178C60.
func showEndingBriefing_578C60() {
	if legacy.CreateBriefingWindow_44E560() != nil {
		legacy.Nox_client_lockScreenBriefing_450160(255, 1, 0)
		hideMainMenuWindows_4A2530()
	}
}

const (
	startupNoxLogoFilename_5B14D0      = "NoxLogo.vqa"
	startupIntroFilename_5B14DC        = "Intro.vqa"
	startupWestwoodLogoFilename_5B14E8 = "WWLogo.vqa"
)

// playWestwoodLogoAtStartup_4AB1F0 removes the movie startup state and
// starts the logo chain. GAME.EXE PE32 file offset 0x0AB1F0.
func playWestwoodLogoAtStartup_4AB1F0() bool {
	if isServer || isServerQuest {
		// FIXME: switch to server state directly
		return startServer()
	}
	noxClient.GamePopState()
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) ||
		!playStartupMovie(startupWestwoodLogoFilename_5B14E8, false, playIntroAtStartup_4AB170) {
		playIntroAtStartup_4AB170()
	}
	return true
}

// playIntroAtStartup_4AB170 marks the intro as seen after its playback and
// completion callback return. GAME.EXE PE32 file offset 0x0AB170.
func playIntroAtStartup_4AB170() {
	if getCampaignProgressFlags_578DF0()&campaignIntroMoviesSeen != 0 ||
		noxflags.HasGame(noxflags.GameWOLDirectLaunch) ||
		!playStartupMovie(startupIntroFilename_5B14DC, true, playNoxLogoAtStartup_4AB0F0) {
		playNoxLogoAtStartup_4AB0F0()
		return
	}
	setCampaignProgressFlags_578DE0(getCampaignProgressFlags_578DF0() | campaignIntroMoviesSeen)
}

// playNoxLogoAtStartup_4AB0F0 opens the legal splash directly when playback
// is skipped or the logo file is absent. GAME.EXE PE32 file offset 0x0AB0F0.
func playNoxLogoAtStartup_4AB0F0() {
	if !noxflags.HasGame(noxflags.GameWOLDirectLaunch) &&
		playStartupMovie(startupNoxLogoFilename_5B14D0, false, func() { showLegalSplash_4CC4E0() }) {
		return
	}
	if !showLegalSplash_4CC4E0() {
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		menuShellActive_69B5B0 = 0
	}
}

func playStartupMovie(filename string, escapeOnly bool, onComplete func()) bool {
	path, ok := findMovieFile_4CB230(filename)
	if !ok {
		return false
	}
	queueMovieFile_4B0300(path)
	setMovieCompletionCallback_4B0640(onComplete)
	if err := noxClient.DrawGeneral(escapeOnly); err != nil {
		videoLog.Println(err)
	}
	return true
}

func nox_xxx_parseGamedataBinPre_4D1630() int {
	s := noxServer
	if err := s.Balance.Read(); err != nil {
		return 0
	}
	s.abilities.reloadGamedata()
	s.CalcClassStats()
	return bool2int(legacy.LoadMonsterDefinitions_517010() != 0)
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
	legacy.SetQuickbarRestorePending_461440(0)
	setSoloQuestSelection_4D6F40(false)
	setSoloQuestMenuRequest_4D6F90(0)
	if !isServerQuest {
		noxServer.setQuestModeSelection_4D6F60(0)
	} else {
		noxServer.setQuestModeSelection_4D6F60(1)
		legacy.SetFloatingPlayerTubesVisible_470AA0(1)
	}
	legacy.SetQuestJoinSelection_4D6F80(0)
	if minimapVisible_473670() == 0 {
		toggleMinimap_473610()
	}
	if !isServerQuest {
		legacy.SetFloatingPlayerTubesVisible_470AA0(0)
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
	return legacy.ServerName_40A4C0()
}

func (s *Server) getServerMap() string {
	return legacy.CurrentMapName_409B40()
}

func (s *Server) getServerMaxPlayers() int {
	return legacy.ServerPlayerLimit_409FA0()
}

func (s *Server) questModeSelected_4D6F50() bool {
	return memmap.Uint32(0x5D4594, legacy.QuestModeSelectionOffset_750454) != 0
}

func (s *Server) setQuestModeSelection_4D6F60(selected int) {
	*memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454) = uint32(selected)
}

func setSoloQuestMenuRequest_4D6F90(request uint32) {
	*memmap.PtrUint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) = request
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
			legacy.SetServerName_40A440("User Game")
		}
		legacy.Nox_client_xxx_switchChatMap_43B510()
		legacy.CloseLobbyBrowser_43A9D0()
		destroyMenuShell_4A24A0()
		noxServer.ai.setSoundFadeCutoff_501AC0(0)
	} else {
		// join
		legacy.ShowWOLConnectingDialog_43B630()
		if noxWorldSelected != nil && legacy.LobbyJoinRequestPending_43B6D0() != 0 {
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

func (info *xwisInfoShort) Equal(other *xwisInfoShort) bool {
	return info.Name == other.Name && info.Map == other.Map &&
		info.Port == other.Port && info.Flags == other.Flags &&
		info.Access == other.Access && slices.Equal(info.Players, other.Players) &&
		info.MaxPlayers == other.MaxPlayers && info.Level == other.Level &&
		info.Res == other.Res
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
	legacy.ResetCenterMessages_445450()
	legacy.ResetSpellFlashCounters_45DB90()
	legacy.SetQuestSaveTransferStatus_41D1A0(0)
	legacy.ResetRoundEndDisplayTimer_435570()
	legacy.Set_nox_client_gui_flag_1556112(0)

	c.Objs.Init(5000)

	if legacy.Nox_xxx_allocArrayHealthChanges_49A5F0() == 0 {
		return errors.New("nox_xxx_allocArrayHealthChanges_49A5F0 failed")
	}

	if err := reloadClientThingResources_44C840(); err != nil {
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
	if legacy.LoadReflectiveShieldDrawables_499360() == 0 {
		legacy.ReleaseReflectiveShieldDrawables_499450()
		return errors.New("nox_xxx_loadReflSheild_499360 failed")
	}

	c.initFloorRasterTables_485F80()
	c.Sight.Init(nox_win_width, nox_win_height)

	c.InitDrawableLists()

	if initDrawableEffectPool_495AB0() == 0 {
		return errors.New("nox_xxx_allocArrayDrawableFX_495AB0 failed")
	}

	if legacy.InitClientFriendList_495980() == 0 {
		return errors.New("nox_xxx_allocClassListFriends_495980 failed")
	}
	legacy.InitDeathFeed_4958F0()
	setClientConnected_43C720(false)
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
	vp.ReservedAt28 = 0
	vp.ReservedAt2C = 0
	vp.CameraShakeY = 0
	cutSize := nox_video_getCutSize()
	c.nox_draw_setCutSize(cutSize, 0)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		sendServerPlayerSave_41CC00(clientCurSave().Path())
	} else if c.srv.questModeSelected_4D6F50() || questJoinSelected_4D6F70() {
		if c.srv.questModeSelected_4D6F50() || questJoinSelected_4D6F70() {
			legacy.ClearQuickbarAndAbilityLevels_460380()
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
	legacy.ResetAllyHealthTracking_4951C0()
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

// GAME.EXE 004DD146 requests the server's MOTD from slot 1.
const serverMOTDSlot = 1

func motdPayload_4464D0(slot int32) []byte {
	byteCount := int(memmap.Uint32(0x5D4594, legacy.MOTDByteCountsOffset_69E04C+4*uintptr(slot)))
	return unsafe.Slice(legacy.MOTDBufferPointer_69E048(), byteCount)
}

func sendMOTDToPlayer_4DD140(playerIndex ntype.PlayerInd) {
	payload := motdPayload_4464D0(serverMOTDSlot)
	if len(payload) == 0 {
		return
	}
	const act = server.NetXferMOTD
	noxServer.NetXferSend(playerIndex, netxfer.Data{
		Action: act,
		Type:   server.NetXferMOTDType,
		Data:   payload,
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

func getSoloSaveMapPath_4DB260() string {
	return soloSaveMapPath_75132C
}

func nox_client_getChatMap_49FF40() string {
	return defaultChatMap
}

// loadFirstServerMap_4D17F0 selects the first map and starts the server tick
// after the map loads. GAME.EXE PE32 file offset 0xD17F0.
func (s *Server) loadFirstServerMap_4D17F0() error {
	legacy.SetUnitFreezeGate_4E79B0(0)
	if legacy.CurrentMapFilename_409B30() == "" {
		const defaultFirstMap_5B6F64 = "tutorial.map" // GAME.EXE PE32 data offset 0x1B6F64.
		s.setCurrentMapFilename_409D70(defaultFirstMap_5B6F64)
	}
	s.MapSend.ResetMapTransferTable_519870()
	if err := s.loadNextServerMap_4D1860(); err != nil {
		return err
	}
	if debugMainloop {
		s.Log.Debug("gameStateFunc = nox_xxx_gameTick_4D2580_server")
	}
	s.SetGameTickHandler_43DDF0(s.tickServer_4D2580)
	s.NetList.ClearPacketQueueForAll_40EE90(netlist.ServerMessageQueue)
	noxflags.SetGame(noxflags.GameInitialMapLoaded)
	legacy.BroadcastGameSettings_4DEF00()
	legacy.ClearServerSettingsDirty_40A690()
	return nil
}

// InitialMapLoad starts the first map using the original server entry point.
func (s *Server) InitialMapLoad() error { return s.loadFirstServerMap_4D17F0() }

const (
	// GAME.EXE 004D268E stores the end-of-round deadline in two DWORDs.
	roundEndDeadlineOffset_74E718 = 0x74E718 - 0x5D4594
	roundEndDelayMillis           = 10_000
	// GAME.EXE 004D15F0 records a server map-load failure.
	serverMapLoadFailureOffset_74E67C = 0x74E67C - 0x5D4594
	// GAME.EXE 004D1BB7 and 004D1BD1 cache the two starting-point type indices.
	playerStartTypeOffset_74E738   = 0x74E738 - 0x5D4594
	gameBallStartTypeOffset_74E73C = 0x74E73C - 0x5D4594
)

// tickServer_4D2580 advances the live match or its round transition.
// GAME.EXE PE32 file offset 0xD2580.
func (s *Server) tickServer_4D2580() bool {
	defer s.RunTickHooks()
	tickTime := platformTicks()
	wolListingUpdatePending := false
	if legacy.InternetGameFlag_85B7B0() == 0 {
		s.NetList.ClearPacketQueueForAll_40EE90(netlist.ServerMessageQueue)
	} else {
		clientUpdateInterval := serverUpdateRate_40A6C0()
		if legacy.WOLGameListingUpdatePending_416650() != 0 && legacy.WOLState_41E2F0() == 8 {
			wolListingUpdatePending = true
		}
		if clientUpdateInterval == 1 || noxflags.HasGame(noxflags.GameRoundEnded) || s.Frame()%uint32(clientUpdateInterval) == 1 {
			s.NetList.ClearPacketQueueForAll_40EE90(netlist.ServerMessageQueue)
		}
	}
	s.Audio.Reset()
	s.NetStr.Update()
	if noxflags.HasEngine(noxflags.EngineReplayRead) {
		s.playReplayFrame_4D3580(true)
	}
	if noxflags.HasEngine(noxflags.EngineLogBand) {
		noxPerfmon.LogBandwidth(s.Server, s.NetStr)
	}
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		beginRoundEndDelay_4D2670()
		s.waitForNextRound_4D26EE(wolListingUpdatePending)
	} else if legacy.MapTransitionPending_74E680() == 0 {
		if !s.tickRunningMatch_4D2A43(tickTime) {
			return true
		}
	} else if !s.performPendingMapTransition_4D2877() {
		return false
	}
	s.finishServerTick_4D2B4D()
	return true
}

// beginRoundEndDelay_4D2670 initializes the deadline and refreshes the results.
// GAME.EXE PE32 file offset 0xD2670.
func beginRoundEndDelay_4D2670() {
	if memmap.Uint64(0x5D4594, roundEndDeadlineOffset_74E718) == 0 {
		*memmap.PtrUint64(0x5D4594, roundEndDeadlineOffset_74E718) = platformTicks() + roundEndDelayMillis
		legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
		netstr.Log.Println("EndGame")
		legacy.RefreshClientRankRows_46DCC0()
	}
}

// waitForNextRound_4D26EE receives player input during intermission and prepares
// the next map after the deadline. GAME.EXE PE32 file offset 0xD26EE.
func (s *Server) waitForNextRound_4D26EE(wolListingUpdatePending bool) {
	s.ReceiveClientDatagrams_4DEB30()
	s.receiveHostClientPackets_4DEB50()
	if platformTicks() <= memmap.Uint64(0x5D4594, roundEndDeadlineOffset_74E718) || wolListingUpdatePending {
		return
	}
	*memmap.PtrUint64(0x5D4594, roundEndDeadlineOffset_74E718) = 0
	legacy.SetMapTransitionPending_74E680(1)
	clearLegacyInputSlotFrame_416170(12)
	noxflags.UnsetGame(noxflags.GameRoundEnded)
	// At 004D2763 the next player is selected after the inventory callbacks.
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.Players.NextUnit(playerUnit) {
		asObjectS(playerUnit).dropAllItems()
		legacy.MakePlayerDefaultItems_4EF7D0(playerUnit, 1, 0)
	}
	s.ObjectsAddPending()
	if noxflags.HasGame(noxflags.GameModeCoopTeam) {
		return
	}
	liveSettings := gameSettingsRecord_416590(0)
	if liveSettings.NewGame != 0 {
		requestedMapPath := legacy.PendingMapStem_409B80() + ".map"
		s.setCurrentMapFilename_409D70(requestedMapPath)
		liveSettings.NewGame = 0
	} else if legacy.MapCycleEnabled_4D0D70() != 0 {
		legacy.LoadMapCycle_4D0A30()
		nextMapPath := legacy.NextMapCycleName_4D0CF0()
		if nextMapPath != "" {
			currentMapPath := legacy.CurrentMapFilename_409B30()
			if strings.ToLower(nextMapPath) == strings.ToLower(currentMapPath) {
				nextMapPath = legacy.NextMapCycleName_4D0CF0()
			}
			if nextMapPath != "" {
				s.setCurrentMapFilename_409D70(nextMapPath)
			}
		}
	}
}

var _ = [1]struct{}{}[20-unsafe.Sizeof(server.Settings3{})]

// The Go struct ends in two padding bytes. The records in memory use the PE32 stride.
var _ = [1]struct{}{}[60-unsafe.Sizeof(server.Settings2{})]

var _ = [1]struct{}{}[168-unsafe.Sizeof(server.Settings{})]

func activeGameSettingsIndex_416580() int {
	return int(memmap.Int32(0x5D4594, legacy.ActiveGameSettingsIndexOffset_62F17C))
}
func setActiveGameSettingsIndex_62F17C(index int) {
	*memmap.PtrInt32(0x5D4594, legacy.ActiveGameSettingsIndexOffset_62F17C) = int32(index)
}
func gameSettingsRecord_416590(index int) *server.Settings2 {
	return memmap.PtrT[server.Settings2](0x5D4594, legacy.GameSettingsRecordTableOffset_62F048+uintptr(index)*legacy.GameSettingsRecordSizePE32)
}
func activeGameSettingsRecord_4165B0() *server.Settings2 {
	return gameSettingsRecord_416590(activeGameSettingsIndex_416580())
}
func selectGameSettingsRecord_4165D0(index int) *server.Settings2 {
	setActiveGameSettingsIndex_62F17C(index)
	return gameSettingsRecord_416590(index)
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
		noxflags.SetGame(noxflags.GameMapIOInProgress)
		saved = saveCoopGame(coopSaveSlotName_750B20)
		noxflags.UnsetGame(noxflags.GameMapIOInProgress)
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

func (s *Server) performPendingMapTransition_4D2877() bool {
	legacy.DropCarriedFlags_4EDD70()
	s.clearPlayerMapReadyStatus_417160()
	legacy.ResetRosterTeamJoinRequests_4573B0()
	if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) && !noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) &&
		noxflags.HasGamePlay(noxflags.GameplayUseTeams) && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.TeamAutoAssign4181F0(true)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && false && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.FinishGameStats_4264D0()
	}
	noxflags.SetGame(noxflags.GameMapIOInProgress)
	serviceAudioDuringBlockingWork_43F140(500)
	err := s.loadNextServerMap_4D1860()
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameMapIOInProgress)
	mapName := s.getServerMap()
	if err != nil {
		gameLog.Println(err)
		format := s.Strings().GetStringInFile("MapAccessError", "C:\\NoxPost\\src\\Server\\System\\server.c")
		legacy.PrintToPlayers(fmt.Sprintf(format, mapName))
		//v36 := strMan.GetStringInFile("Error", "C:\\NoxPost\\src\\Server\\System\\server.c")
		//v15 := strMan.GetStringInFile("MapCorrupt", "C:\\NoxPost\\src\\Server\\System\\server.c")
		nox_xxx_setContinueMenuOrHost_43DDD0(0)
		return false
	}
	mapCRC := currentMapCRC_409B00()
	s.announceMapToPlayers_4DEE00(mapName+".map", mapCRC)
	if false {
		legacy.PublishUpdatedWOLRules_416690()
		if noxflags.HasGame(noxflags.GameModeChat) {
			if noxflags.HasGame(noxflags.GameClanLadder) {
				s.TeamsRemoveActive(true)
			}
			noxflags.UnsetGame(noxflags.GameIndividualLadder | noxflags.GameClanLadder)
		} else {
			legacy.BeginGameStats_426060()
			legacy.ReportWOLLadderResults_41D6C0()
			markLegacyInputSlotFrame_4160D0(15)
		}
	}
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
	return true
}

func nox_game_guiInit_473680() error {
	*memmap.PtrPtr(0x5D4594, 1096420) = unsafe.Pointer(loadNamedImage_42F970("CursorBitmap").C())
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
	if legacy.CreateClientSpellGestureWindow_476E20() == nil {
		return errors.New("sub_476E20 failed")
	}
	if legacy.LoadPlayerDollTextures_4BFAD0() == 0 {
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
	if legacy.InitGameInputBindings_4C3760() == 0 {
		return errors.New("sub_4C3760 failed")
	}
	if initCampaignSaveWindow_46C730() == 0 {
		return errors.New("nox_savegame_sub_46C730 failed")
	}
	if legacy.InitializeTradeWindow_4C09D0() == 0 {
		return errors.New("sub_4C09D0 failed")
	}
	if legacy.InitializeShopWindow_478110() == 0 {
		return errors.New("sub_478110 failed")
	}
	if legacy.LoadQuestGameOverWindow_49B3E0() == 0 {
		// This window is not present in Nox Demo and this must not prevent the game from booting
		gameLog.Printf("failed to initialize GGOver.wnd")
	}
	if legacy.LoadServerKeySharingWindow_4BFC90() == 0 {
		// This window is not present in Nox Demo and this must not prevent the game from booting
		gameLog.Printf("failed to initialize SKey.wnd")
	}
	if legacy.Nox_gui_itemAmount_init_4BFEF0() == 0 {
		return errors.New("nox_gui_itemAmount_init_4BFEF0 failed")
	}
	if legacy.CreateNPCDialogWindow_4799A0() == 0 {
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
	if legacy.CreateClientChatWindow_46A730() == nil {
		return errors.New("sub_46A730 failed")
	}
	if legacy.CreateBriefingWindow_44E560() == nil {
		return errors.New("sub_44E560 failed")
	}
	if legacy.CreateHiddenYesNoDialog_4C3500() == 0 {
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
	if legacy.CreateDisconnectWindows_4AB260() == 0 {
		return errors.New("sub_4AB260 failed")
	}
	if legacy.Nox_xxx_guiChatIconLoad_445650() == 0 {
		return errors.New("nox_xxx_guiChatIconLoad_445650 failed")
	}
	if legacy.InitVoteIndicator_4C3390() == 0 {
		return errors.New("sub_4C3390 failed")
	}
	if legacy.LoadObserverStatusIcon_48C980() == 0 {
		return errors.New("sub_48C980 failed")
	}
	guiCon.Enable(true)
	legacy.ShowDisconnectIndicator_4AB4A0(0)
	legacy.ShowDisconnectDialog_4AB4D0(0)
	if !renderGUIEnabled_59ABBC || noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.SetClientMeterVisible_4721A0(0)
		legacy.SetQuickbarVisible_460EA0(0)
		legacy.Nox_window_set_visible_unk5(0)
		legacy.SetBookListVisible_45D500(0)
		legacy.UpdateCTFHUDVisibility_455A00(0)
		legacy.UpdateFlagBallHUDVisibility_455F10(0)
	}
	return nil
}

func (s *Server) nox_xxx_mapFindPlayerStart_4F7AB0(playerUnit *server.Object) types.Pointf {
	return s.Server.MapFindPlayerStart4F7AB0(playerUnit)
}

// loadNextServerMap_4D1860 exits the current map, loads the next one, and
// restores its players, objectives and saved state. GAME.EXE PE32 offset 0xD1860.
func (s *Server) loadNextServerMap_4D1860() error {
	if noxflags.HasGame(noxflags.GameClient) {
		noxClient.Nox_client_setCursorType(gui.CursorBusy)
	}
	legacy.ResetPlayersForMapChange_4D22B0()
	s.Nox_xxx_netMsgFadeBegin_4D9800(false, true)
	s.scriptOnEvent(script.EventMapExit)
	legacy.SetQuestJournalMapName_500510(s.getServerMap())
	s.resetServerMapState_4D12E0(legacy.MapCleanupPreservePlayerState)
	for worldObject := s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		worldObject.ObjFlags |= object.FlagMarked
	}
	for missile := s.Objs.MissileList; missile != nil; missile = missile.Next() {
		missile.ObjFlags |= object.FlagMarked
	}
	if noxflags.HasGame(noxflags.GameModeCoop) {
		s.Spells.EnableAll()
		s.EnableAllEquipmentTypes_4537F0()
	}
	if err := s.loadSelectedServerMap_4D1943(); err != nil {
		// GAME.EXE 004D15F0 records the file load failure before returning.
		*memmap.PtrUint32(0x5D4594, serverMapLoadFailureOffset_74E67C) = 1
		return err
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		s.MapSend.ReadMapFile()
	}
	s.ObjectsAddPending()
	s.respawnPlayersForMap_4D1A9A()
	s.AI.Paths.RebuildPathMapIndex_50AFA0()
	s.AI.Paths.IndexObjects()
	if err := s.validateMapStarts_4D1B8F(); err != nil {
		return err
	}
	if noxflags.HasGamePlay(noxflags.GameplayUseTeams) || noxflags.HasGame(noxflags.GameClanLadder) {
		s.Teams.ResetScores()
	}
	s.applyMapDebugObjects_4D1CBF()
	s.restoreMapEntryState_4D1DD0()
	s.relocateMigratingMonsters_4D1E75()

	// 004D1F94 and 004D1FB7 clear the transition mark from both lists.
	for worldObject := s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		worldObject.ObjFlags &^= object.FlagMarked
	}
	for missile := s.Objs.MissileList; missile != nil; missile = missile.Next() {
		missile.ObjFlags &^= object.FlagMarked
	}
	if noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
		legacy.AssignUnheldTeamCrowns_4D2160()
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
		legacy.SetQuestObserverRecoveryFrame_4D7140(s.Frame() + s.SecToFrames(1))
	} else {
		legacy.SetQuestObserverRecoveryFrame_4D7140(0)
	}
	nox_ticks_reset_416D40()
	legacy.ResetSuddenDeath_40A970()
	s.eliminationObserverRulesApplied_74E734 = false
	if noxflags.HasGame(noxflags.GameModeQuest) {
		legacy.SetQuestExitCountdownStart_4D71E0(0)
		if s.Doors.QuestSilverKeySharing_4D72C0() {
			s.Doors.SetQuestSilverKeySharing_4D72B0(false)
			s.SendQuestSilverKeySharing_4D7280(255, s.Doors.QuestSilverKeySharing_4D72C0())
		}
	}
	if err := s.CheckMapObjectUpdateBindings(); err != nil {
		return fmt.Errorf("map %q: %w", s.getServerMap(), err)
	}
	return nil
}

// loadSelectedServerMap_4D1943 selects a solo save or the configured map and
// applies online rules in the original order. GAME.EXE PE32 offset 0xD1943.
func (s *Server) loadSelectedServerMap_4D1943() error {
	if restoreSoloMap_4DB240() {
		savedMapPath := getSoloSaveMapPath_4DB260()
		return s.loadServerMapFile_4CF5F0(savedMapPath, false)
	}
	const userRuleFile = "user.rul"
	const mapRuleSources = legacy.MapRulesFromMap | legacy.MapRulesFromUser
	selectedSettings := activeGameSettingsRecord_4165B0()
	if noxflags.HasGame(noxflags.GameOnline) {
		if selectedSettings.NewGame == 0 { // 004D197A tests Settings2 +0x39.
			previousRules := server.Settings2{MapAndServerName: selectedSettings.MapAndServerName}
			legacy.LoadMapRuleDefaults_57A1E0(&previousRules, userRuleFile, legacy.ServerOptionsRuleNotes_459870(),
				mapRuleSources, noxflags.GameFlag(selectedSettings.GameFlags))
			legacy.SaveMapRuleFile_57AAA0(userRuleFile, selectedSettings, legacy.ServerOptionsRuleNotes_459870())
		}
		s.Spells.EnableAll()
		s.EnableAllEquipmentTypes_4537F0()
	}
	mapLoadErr := s.loadServerMapFile_4CF5F0(legacy.CurrentMapFilename_409B30(), false)
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeChat) {
		enableMatchTimer := legacy.HasMatchOpponents_40A8A0() != 0 &&
			legacy.GameModeTimeLimitMinutes_40A180(noxflags.GetGame()) != 0
		legacy.SetMatchTimerEnabled_40A1F0(bool2int(enableMatchTimer))
		legacy.ResetMatchTimerDeadlineFromModeLimit_40A250()
		liveSettings := gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
		legacy.LoadMapRuleDefaults_57A1E0(liveSettings, userRuleFile, legacy.ServerOptionsRuleNotes_459870(),
			mapRuleSources, noxflags.GetGame())
		ensureDefaultScoreLimit_4D2230()
	}
	return mapLoadErr
}

// respawnPlayersForMap_4D1A9A advances through the live player records, moves
// each player to a map start and reports reset scores. GAME.EXE offset 0xD1A9A.
func (s *Server) respawnPlayersForMap_4D1A9A() {
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.NextPlayerUnit4DA7F0(playerUnit) {
		s.PlayerRespawnStateReset4EF660(playerUnit)
		spawnPosition := s.nox_xxx_mapFindPlayerStart_4F7AB0(playerUnit)
		if noxflags.HasGame(noxflags.GameModeChat) && s.Teams.Count() != 0 &&
			!noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) && !noxflags.HasGame(noxflags.GameClanLadder) {
			if team := playerUnit.Team(); team != nil && team.ChatSpawnFlag != nil {
				s.RandomReachablePointAroundInto4ED970(50, &team.ChatSpawnFlag.WorldPosition, &spawnPosition)
			}
		}
		asObjectS(playerUnit).SetPos(spawnPosition)
		if !noxflags.HasGame(noxflags.GameModeCoopTeam) {
			player := playerUnit.ControllingPlayer()
			player.Score = 0
			player.DeathCount = 0
			player.LastScoreReportFrame = s.Frame()
			s.ReportPlayerScore_4D8EF0(playerUnit)
		}
	}
}

// validateMapStarts_4D1B8F counts spawn and objective markers and reports the
// first missing requirement. GAME.EXE PE32 file offsets 0xD1B8F to 0xD1C9A.
func (s *Server) validateMapStarts_4D1B8F() error {
	*memmap.PtrUint32(0x5D4594, legacy.ScavengerTreasureGoalOffset_74E684) = 0
	legacy.SetLastFlagStart_74E688(nil)
	playerStartType := memmap.PtrUint32(0x5D4594, playerStartTypeOffset_74E738)
	if *playerStartType == 0 {
		*playerStartType = uint32(s.Types.IndByID("PlayerStart"))
	}
	gameBallStartType := memmap.PtrUint32(0x5D4594, gameBallStartTypeOffset_74E73C)
	if *gameBallStartType == 0 {
		*gameBallStartType = uint32(s.Types.IndByID("GameBallStart"))
	}
	var playerStarts, teamFlags, ballStarts int
	for mapObject := s.Objs.First(); mapObject != nil; mapObject = mapObject.Next() {
		if mapObject.Class().Has(object.ClassFlag) {
			mapObject.StateFrame = 0 // 004D1BE9 clears Object +0x88.
			legacy.SetLastFlagStart_74E688(mapObject.CObj())
			teamFlags++
		}
		typeIndex := uint32(mapObject.TypeInd)
		if typeIndex == *gameBallStartType {
			ballStarts++
		}
		if typeIndex == *playerStartType {
			playerStarts++
		}
	}
	const serverSourceFile = "C:\\NoxPost\\src\\Server\\System\\server.c"
	switch {
	case playerStarts == 0:
		legacy.PrintToPlayers(s.Strings().GetStringInFile("StartingPositionError", serverSourceFile))
		return errors.New("cannot find player starting position")
	case noxflags.HasGame(noxflags.GameModeCTF|noxflags.GameModeFlagBall) && teamFlags < 2:
		legacy.PrintToPlayers(s.Strings().GetStringInFile("FlagCountError", serverSourceFile))
		return errors.New("invalid flag starting position(s)")
	case noxflags.HasGame(noxflags.GameModeFlagBall) && ballStarts == 0:
		legacy.PrintToPlayers(s.Strings().GetStringInFile("BallStartCountError", serverSourceFile))
		return errors.New("invalid ball starting position(s)")
	}
	return nil
}

// applyMapDebugObjects_4D1CBF processes spring and SentryGlobe records in the
// order provided by 0057C3E0. GAME.EXE PE32 file offset 0xD1CBF.
func (s *Server) applyMapDebugObjects_4D1CBF() {
	s.Map.Debug.Each(nil, func(key, value string) {
		if key != "spring" && key != "SentryGlobe" {
			return
		}
		// 004D1CEB and 004D1D52 split the saved record using ASCII space.
		fields := strings.FieldsFunc(value, func(character rune) bool { return character == ' ' })
		if len(fields) < 2 {
			return
		}
		extent, _ := server.ParseCRTDecimal32(fields[0])
		mapObject := s.Objs.GetObjectByInd(int(extent))
		if mapObject == nil {
			return
		}
		switch key {
		case "spring":
			otherExtent, _ := server.ParseCRTDecimal32(fields[1])
			if otherEndpoint := s.Objs.GetObjectByInd(int(otherExtent)); otherEndpoint != nil {
				s.springs.Add(mapObject, otherEndpoint)
			}
		case "SentryGlobe":
			if len(fields) >= 3 {
				initialAngle := legacycrt.Atof(fields[1])
				turnsPerSecond := legacycrt.Atof(fields[2])
				mapObject.UpdateDataSentry().ApplyMapAngles_4D1D81(initialAngle, turnsPerSecond, s.TickRate())
			}
		}
	})
}

// restoreMapEntryState_4D1DD0 restores saved objects, schedules map scripts
// and applies the requested entry waypoint. GAME.EXE PE32 offset 0xD1DD0.
func (s *Server) restoreMapEntryState_4D1DD0() {
	legacy.SetMapTransitionPending_74E680(0)
	legacy.SetQuestJournalMapName_500510(s.getServerMap())
	if !restoreSoloMap_4DB240() {
		s.SetMapInitState4FC570(1)
	}
	noxflags.SetGame(noxflags.GameMapIOInProgress)
	serviceAudioDuringBlockingWork_43F140(500)
	legacy.RestoreSavedMapObjects_4DBA30(restoreSoloMap_4DB240())
	serviceDigitalAudio_43F1A0()
	noxflags.UnsetGame(noxflags.GameMapIOInProgress)
	s.SetMapEntryState4FC580(1)

	if waypointName := s.mapEntryWaypointName_74E68C; waypointName != "" {
		if waypoint := s.WPs.ByID(waypointName); waypoint != nil {
			gameLog.Printf("moving player to waypoint: %q", waypointName)
			for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.NextPlayerUnit4DA7F0(playerUnit) {
				asObjectS(playerUnit).SetPos(waypoint.Pos())
			}
		} else {
			gameLog.Printf("cannot find map waypoint %q!", waypointName)
		}
		s.mapEntryWaypointName_74E68C = ""
	}
}

// relocateMigratingMonsters_4D1E75 places each campaign companion near its
// owner and restarts escort AI. GAME.EXE PE32 file offset 0xD1E75.
func (s *Server) relocateMigratingMonsters_4D1E75() {
	if !coopExitMigrationPending_4DCC00() {
		return
	}
	for owner := s.Players.FirstUnit(); owner != nil; owner = s.NextPlayerUnit4DA7F0(owner) {
		for ownedObject := owner.FirstOwned(); ownedObject != nil; ownedObject = ownedObject.NextOwned() {
			if !legacy.IsOfflineMigratingMonster_4E5B50(ownedObject) {
				// 004D1F4C tests the owner for the legacy pixie branch.
				if owner.Class().Has(object.ClassMissile) && legacy.IsCoopPlayerPixie_4E5B80(owner) != 0 {
					legacy.ClearPixieTarget_4E81D0(owner)
				}
				continue
			}
			monsterUpdate := ownedObject.UpdateDataMonster()
			var spawnPosition types.Pointf
			s.RandomReachablePointAroundInto4ED970(50, &owner.WorldPosition, &spawnPosition)
			asObjectS(ownedObject).SetPos(spawnPosition)
			monsterUpdate.HeardSoundID = 0
			ownedObject.ClearActionStack()
			ownedObject.DamageSource = nil
			monsterUpdate.ClearSightTargets_4D1F00()
			monsterUpdate.PreferredEnemy = nil
			monsterUpdate.CurrentPolygonID = 0xDEADFACE // GAME.EXE 004D1F06 forces a fresh polygon lookup.
			escort := ownedObject.MonsterPushActionImpl(ai.ACTION_ESCORT, "go", 0)
			escort.SetArgs(owner.WorldPosition, owner)
			if ownedObject.Class().Has(object.ClassMonster) && ownedObject.SubClass().AsMonster().HasAny(object.MonsterNPC|object.MonsterFemaleNPC) {
				ownedObject.SetNPCColor_4E4A90(0, &monsterUpdate.Color[0])
			}
		}
	}
	setCoopExitMigrationPending_4DCBF0(0)
}

// ensureDefaultScoreLimit_4D2230 supplies a fifteen-point goal for an
// untimed ladder match or for unlimited Elimination. GAME.EXE offset 0xD2230.
func ensureDefaultScoreLimit_4D2230() {
	const defaultScoreLimit = 15
	gameFlags := noxflags.GetGame()
	if gameFlags.Has(noxflags.GameIndividualLadder | noxflags.GameClanLadder) {
		if legacy.GameModeScoreLimit_40A020(uint16(gameFlags)) == 0 &&
			legacy.GameModeTimeLimitMinutes_40A180(gameFlags) == 0 {
			legacy.SetGameModeScoreLimit_409FB0(uint16(gameFlags), defaultScoreLimit)
		}
	} else if gameFlags.Has(noxflags.GameModeElimination) {
		const elimination = uint16(noxflags.GameModeElimination)
		if legacy.GameModeScoreLimit_40A020(elimination) == 0 {
			legacy.SetGameModeScoreLimit_409FB0(elimination, defaultScoreLimit)
		}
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
			if legacy.BriefingActive_450560() == 0 {
				setCoopPaused_413A00(0)
			}
		}
	}
}

// clearPlayerMapReadyStatus_417160 clears readiness before the next map using
// the live player list. GAME.EXE PE32 file offset 0x17160.
func (s *Server) clearPlayerMapReadyStatus_417160() {
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		legacy.Nox_xxx_playerUnsetStatus_417530(player, server.PlayerStatusMapReady)
	}
}

func nox_xxx_calcDistance_4E6C00(obj1, obj2 server.Obj) float32 {
	return legacy.ObjectDistance_4E6C00(server.ToObject(obj1), server.ToObject(obj2))
}

var doDamageWalls = true

func nox_xxx_gameSetWallsDamage_4E25A0(enabled int) {
	doDamageWalls = enabled != 0
}

func (s *Server) Nox_xxx_mapDamageUnitsAround(center types.Pointf, outerRadius, innerRadius float32, damage int, damageType object.DamageType, source *server.Object, excluded server.Obj, damageWalls bool) {
	doDamageWalls = damageWalls
	s.MapDamageUnitsAroundNative4E25B0(&center, outerRadius, innerRadius, int32(damage), damageType, source, server.ToObject(excluded))
}

func destroyGameplayWindows_473840() {
	guiCon.Enable(false)
	legacy.Nox_gui_itemAmount_free_4C03E0()
	destroyCampaignSaveWindow_46CCB0()
	legacy.DestroyInGameOptions_4AE3B0()
	legacy.DestroyVoteWindow_48D450()
	legacy.DestroyGameInputBindings_4C4220()
	legacy.Nox_xxx_closeP2PTradeWnd_4C12A0()
	legacy.DestroyServerKeySharingWindow_4BFD10()
	legacy.DestroyQuestGameOverWindow_49B490()
	legacy.DestroyShopWindow_478F80()
	legacy.DestroyNPCDialogWindow_479D10()
	legacy.DestroyDisconnectWindows_4AB470()
	legacy.DestroyVoteIndicator_4C34A0()
	legacy.DestroyChatStatusIcon_445770()
	legacy.DestroyFlagBallHUD_456240()
	legacy.DestroyCTFHUD_455EE0()
	destroyQuickbarIfInitialized_460E90()
	legacy.CloseBriefingWindow_4505E0()
	legacy.DestroyClientChatWindow_46A860()
	legacy.DismissClientGameHelp_49C7A0()
	legacy.Nox_xxx_guiServerOptionsHide_4597E0(1)
	legacy.ResetClientInventory_467980()
	if trace := noxClient.mouseInputTrace; trace != nil {
		trace.reset()
	}
	noxClient.GUI.DestroyAll()
	renderGUIEnabled_59ABBC = renderGUIPreference_59ABC0
}

func destroyQuickbarIfInitialized_460E90() {
	if legacy.QuickbarInitialized_460D40() {
		legacy.DestroyGameplayQuickbar_460D50()
	}
}

// receiveHostClientPackets_4DEB50 applies local input or the replay frame.
// GAME.EXE PE32 file offset 0xDEB50.
func (s *Server) receiveHostClientPackets_4DEB50() {
	if !noxflags.HasGame(noxflags.GameClient) {
		return
	}
	if noxflags.HasEngine(noxflags.EngineReplayRead) {
		s.playReplayFrame_4D3580(false)
		s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	} else if !isDedicatedServer {
		s.NetList.HandlePacketsAWithTrace(server.HostPlayerIndex, netlist.Kind0, func(data []byte, marks []inputtrace.ControlMark) {
			// The original parser refreshes the host's last packet frame even for an empty queue.
			s.processClientPacketWithTrace(server.HostPlayerIndex, data, marks)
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
