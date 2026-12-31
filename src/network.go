package opennox

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"net/netip"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/serial"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

var (
	clientUDPBindPort_5D535C uint32 // GAME.EXE 0040A414 stores the local UDP port.
	noxServerHost            = "localhost"
)

func networkLogPrint(str string) {
	if !noxflags.HasGame(noxflags.GameLobbySession) {
		return
	}
	netstr.Log.Println(str)
	noxConsole.Print(console.ColorGreen, str)
}

func networkLogPrintf(format string, args ...any) {
	networkLogPrint(fmt.Sprintf(format, args...))
}

func clientSetServerHost(host string) {
	netstr.Log.Printf("server host: %s", host)
	noxServerHost = host
}

func clientGetServerHost() string {
	return noxServerHost
}

// GAME.EXE 0043B3A5 and 00435C3C take the port WORD from the legacy DWORD slot.
func selectedLobbyUDPPort() uint16 {
	return uint16(legacy.SelectedLobbyPort_43B320())
}

func clientNetworkPort_40A420() int {
	return int(clientUDPBindPort_5D535C)
}

func setClientNetworkPort_40A410(port int) {
	clientUDPBindPort_5D535C = uint32(port)
}

// mapAnnouncementFrame_40A370 returns the frame used to finish joining.
// GAME.EXE PE32 file offset 0xA370.
func (s *Server) mapAnnouncementFrame_40A370() uint32 {
	return s.announcedMapFrame_5D5350
}

// setMapAnnouncementFrame_40A360 stores the frame from MSG_USE_MAP.
// GAME.EXE PE32 file offset 0xA360.
func (s *Server) setMapAnnouncementFrame_40A360(frame uint32) {
	if s.NetStr.Debug {
		netstr.Log.Printf("use map frame: %d", int(frame))
	}
	s.announcedMapFrame_5D5350 = frame
}

func (s *Server) logReceivedClientPacket(op netmsg.Op, packet []byte) {
	if s == nil || s.Server == nil || s.NetStr == nil || !s.NetStr.Debug {
		return
	}
	logger := s.NetStr.Log
	if logger == nil {
		logger = netstr.Log
	}
	logger.Printf("CLIENT: op=%d (%s) [%d:%d]\n%02x %x", int(op), op.String(), len(packet)-1, op.Len(), packet[0], packet[1:])
}

func convSendToServerErr(n int, err error) int {
	if err == client.ErrLobbyNoSocket {
		return -17
	} else if err != nil {
		return -1
	}
	return n
}

// GAME.EXE 0043B670 requests a Westwood channel before event 19 calls 0043B440.
func startSelectedLobbyJoin() error {
	if noxClient != nil && noxClient.westwoodJoin.start() {
		return nil
	}
	return joinSelectedLobbyServer_43B440()
}

// joinSelectedLobbyServer_43B440 starts the selected server's UDP join.
// GAME.EXE PE32 file offset 0x03B440.
func joinSelectedLobbyServer_43B440() error {
	return sendSelectedLobbyJoinRequest()
}

// requestLobbyJoin_438A90 adapts the join result to the original return value.
// GAME.EXE PE32 file offset 0x038A90.
func requestLobbyJoin_438A90() int {
	if err := sendSelectedLobbyJoinRequest(); err != nil {
		return convSendToServerErr(0, err)
	}
	return 1
}

// GAME.EXE 00438B2D reads the name copied into the lobby join packet.
const lobbyJoinNameOffset_85DC64 = 0x85DC64 - 0x85B3FC

func sendSelectedLobbyJoinRequest() error {
	characterSave := clientCurSave()
	character := &characterSave.Player
	privateTeamID := uint32(legacy.WOLPrivateTeamID_85DC54())
	nickname := alloc.GoString((*byte)(memmap.PtrOff(0x85B3FC, lobbyJoinNameOffset_85DC64)))
	if noxClient != nil && noxClient.westwoodJoin.game != nil {
		game := noxClient.westwoodJoin.game
		privateTeamID, nickname = game.SquadID, game.Nickname
	}
	serialNumber, _ := serial.Serial()
	request := noxnet.MsgServerTryJoin{
		PlayerName:      character.Name(),
		PlayerClass:     byte(character.PlayerClass()),
		PlayerLevel:     characterSave.PlayerLevel,
		Serial:          serialNumber,
		Version:         uint32(NOX_CLIENT_VERS_CODE),
		PrivateTeamID:   privateTeamID,
		MissingSoloMaps: byte(bool2int(!hasSoloCampaignMaps_40ABD0())),
	}
	copy(request.WOLNickname[:], nickname)
	// GAME.EXE 005550A0 prepends a zero stream and sequence before the opcode.
	packet, err := netmsg.Append([]byte{0, 0}, &request)
	if err != nil {
		return err
	}

	legacy.AwaitLobbyJoinReply()

	serverIP := legacy.SelectedLobbyIPv4_43B300()
	serverPort := selectedLobbyUDPPort()
	netstr.Log.Printf("join server: %s:%d", serverIP.String(), serverPort)
	_, err = sendToServer(netip.AddrPortFrom(serverIP, serverPort), packet)
	return err
}

// sendLegacyServerPassword_5550D0 fills the header of a prepared 22-byte packet.
// GAME.EXE PE32 file offset 0x1550D0.
func sendLegacyServerPassword_5550D0(addr netip.AddrPort, data []byte) (int, error) {
	data[0] = 0
	data[1] = 0
	data[2] = byte(netmsg.MSG_SERVER_PASSWORD)
	return sendToServer(addr, data)
}

func sendSocialGesture(recipient int, emote byte, relatedObject *server.Object, removeIfDisconnected int) {
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_SOCIAL)
	buf[1] = emote
	queueImportantGamePacket_4E53C0(recipient, buf[:], relatedObject, removeIfDisconnected)
}

// GAME.EXE VA 0x4E53C0, PE32 file offset 0x0E53C0.
func queueImportantGamePacket_4E53C0(
	recipient int, packet []byte, relatedObject *server.Object, removeIfDisconnected int,
) int {
	return noxServer.ImportantPackets().QueueClientPacket_4E53C0(recipient, packet, relatedObject, removeIfDisconnected)
}

// queuePreparedPlayerControls_43C918 queues the input prepared for this tick.
func (c *Client) queuePreparedPlayerControls_43C918(playerIndex ntype.PlayerInd) bool {
	packets := c.ctrl.preparedInputPackets
	if len(packets) == 0 {
		return true
	}
	if trace := c.mouseInputTrace; trace != nil && len(trace.prepared) != 0 {
		ok := c.srv.NetList.AddTracedPlayerInput(playerIndex, packets, trace.prepared)
		stage := "control_send_queue_rejected"
		if ok {
			stage = "control_send_queued"
		}
		for _, mark := range trace.prepared {
			trace.recordControl(stage, mark.ID, c.srv.Frame(), player.CtrlCode(packets[mark.Offset]), "")
		}
		return ok
	}
	return c.srv.NetList.AddToMsgListCli(playerIndex, netlist.Kind0, packets)
}

// queueChangedWorldMousePosition_43C97C reports changes in the world cursor and
// uses the highlighted drawable's Y coordinate when one is present.
func (c *Client) queueChangedWorldMousePosition_43C97C(playerIndex ntype.PlayerInd, position image.Point) bool {
	if highlighted := legacy.HighlightedDrawable_476F80(); highlighted != nil {
		position.Y = highlighted.Pos().Y
	}
	// 0043C989 compares incoming DWORDs to the previous zero-extended
	// WORDs. Only the stored and transmitted coordinates are truncated.
	last := c.mouseReportPosition_69B82C
	if int32(position.X) == int32(last.X) && int32(position.Y) == int32(last.Y) {
		return true
	}
	report := noxnet.MsgMouse{X: uint16(position.X), Y: uint16(position.Y)}
	c.mouseReportPosition_69B82C = image.Pt(int(report.X), int(report.Y))
	buf, err := netmsg.Append(nil, &report)
	if err != nil {
		panic(err)
	}
	return c.srv.NetList.AddToMsgListCli(playerIndex, netlist.Kind0, buf)
}

// openGameListener_4DEBC0 attaches the host's game stream callbacks and binds
// its UDP listener. GAME.EXE PE32 file offset 0xDEBC0.
func (s *Server) openGameListener_4DEBC0(ctx context.Context, port int) error {
	options := &netstr.Options{
		Port:                port,
		Max:                 s.getServerMaxPlayers(),
		BufferSize:          2048,
		ExtendedPlayerInput: true,
		OnReceive: func(conn netlib.StreamID, buf []byte) int {
			// should pass the pointer unchanged, otherwise expect bugs!
			s.processClientPacket_51BAD0(conn.Player(), buf)
			return 1
		},
		SendPoll:  s.writeServerUpdate_4DF630,
		OnJoin:    s.checkGameJoin_553607,
		CheckPass: s.checkJoinPassword_55354E,
	}
	s.NetStr.KeyRand = s.generateStreamKey_553B3F
	s.SetMainLoopCallback_43DE40(s.checkJoinPingLimits_5521A0)
	return s.Listen(ctx, options)
}

// GAME.EXE VA 0x552A80, PE32 file offset 0x152A80.
func (s *Server) buildDiscoveryReply_552A80(src, dst []byte) int {
	return legacy.MakeServerDiscoveryResponseInWorld_554040(s.Server, src, dst)
}

func sendQuestSaveAcknowledgement_41D170() {
	packet := [questwire.RequestSize]byte{byte(netmsg.MSG_GAUNTLET), questwire.SaveAcknowledgement}
	queueImportantGamePacket_4E53C0(server.HostPlayerIndex, packet[:], nil, 0)
}

// GAME.EXE VA 0x40EE10, PE32 file offset 0x00EE10.
func (c *Client) flushQueuedGamePackets_40EE10(conn *netstr.Conn) {
	s := c.srv
	var scratch netlist.PacketBuffer
	data, marks := s.NetList.CopyPacketsAIntoWithTrace(server.HostPlayerIndex, netlist.Kind0, &scratch)
	if len(data) == 0 {
		return
	}
	_, queueErr := conn.SendUnreliable(data, false)
	flushErr := conn.Flush()
	if trace := c.mouseInputTrace; len(marks) != 0 && trace != nil {
		stage := "control_transport_flushed"
		if queueErr != nil {
			stage = "control_transport_rejected"
		} else if flushErr != nil {
			stage = "control_transport_flush_failed"
		}
		for _, mark := range marks {
			trace.recordControl(stage, mark.ID, s.Frame(), player.CtrlCode(data[mark.Offset]), "")
		}
	}
}

func firstAllowedUser_4168E0() unsafe.Pointer {
	return legacy.Nox_server_accessAllowedFirst_4168E0()
}

func nextAllowedUser_4168F0(entry unsafe.Pointer) unsafe.Pointer {
	return legacy.Nox_server_accessAllowedNext_4168F0(entry)
}

func firstBannedUser_416900() unsafe.Pointer {
	return legacy.Nox_server_accessBannedFirst_416900()
}

func nextBannedUser_416910(entry unsafe.Pointer) unsafe.Pointer {
	return legacy.Nox_server_accessBannedNext_416910(entry)
}

// GAME.EXE 0055354E uses the published password and ping fields for admission.
func (s *Server) checkJoinPassword_55354E(password noxnet.LobbyPassword) netmsg.Message {
	settings := s.PublishedSettings_62F0D0()

	if !password.Matches(settings.JoinPassword) {
		return &noxnet.MsgServerError{Err: noxnet.ErrWrongPassword}
	}
	if !settings.HasPingLimits() {
		return &noxnet.MsgJoinOK{}
	}
	return nil
}

// GAME.EXE 00553607 starts admission by loading the published settings.
func (s *Server) checkGameJoin_553607(request *noxnet.MsgServerTryJoin, atCapacity bool, hasAcceptedPeer func(ntype.PlayerInd) bool) netmsg.Message {
	settings := s.PublishedSettings_62F0D0()

	// GAME.EXE 0055362E checks LAN serials before validating the version.
	// A listen host keeps departing records until its client processes
	// MSG_PLAYER_QUIT. Only a player still in the game owns a serial here.
	if legacy.ConnectionMode_43AF70() == 0 {
		for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
			if player.PlayerUnit == nil || player.JoinFlags != request.MissingSoloMaps || player.Serial() != request.Serial {
				continue
			}
			index := player.PlayerIndex()
			if index == server.HostPlayerIndex || hasAcceptedPeer(index) {
				return &noxnet.MsgServerError{Err: noxnet.ErrDupSerial}
			}
		}
	}
	if NoxVersion(request.Version) != NOX_CLIENT_VERS_CODE {
		return &noxnet.MsgServerError{Err: noxnet.ErrWrongVer}
	}
	canReplaceObserver := false
	// GAME.EXE 005536E4 uses observer space for unaffiliated players and
	// for teams that cannot register. Either kind cannot replace an observer.
	if legacy.PrivateChatTeamsEnabled_40A740() != 0 {
		observerCount := legacy.CountObserverPlayersInWorld_425BF0(s.Server)
		privateTeamID := request.PrivateTeamID
		teamAllowed := privateTeamID != 0 &&
			(s.Teams.ByPrivateTeamID_418AE0(int(privateTeamID)) != nil ||
				legacy.RegisteredTeamCountInWorld_417DE0(s.Server) < int(settings.PrivateTeamLimit))
		if teamAllowed {
			canReplaceObserver = observerCount > 0
		} else if observerCount >= int(settings.PrivateObserverLimit) {
			return &noxnet.MsgServerError{Err: noxnet.ErrFull}
		}
	}
	if atCapacity {
		if !canReplaceObserver || settings.AllowObserverReplacement == [4]byte{} {
			return &noxnet.MsgServerError{Err: noxnet.ErrFull}
		}
		observer := s.Players.FirstReplaceableObserver(hasAcceptedPeer)
		if observer == nil {
			return &noxnet.MsgServerError{Err: noxnet.ErrFull}
		}
		// Closing the observer's stream frees its seat before this reply.
		s.PlayerDisconnect(observer, server.PlayerDisconnectKicked)
		return &noxnet.MsgJoinFailed{}
	}
	if settings.AccessFlags.Has(server.ServerClosed) {
		allowed := false
		for entry := firstAllowedUser_4168E0(); entry != nil; entry = nextAllowedUser_4168F0(entry) {
			if strings.EqualFold(legacy.Nox_server_accessAllowedName_4168E0(entry), request.PlayerName) {
				allowed = true
				break
			}
		}
		if !allowed {
			return &noxnet.MsgServerError{Err: noxnet.ErrClosed}
		}
	} else {
		for entry := firstBannedUser_416900(); entry != nil; entry = nextBannedUser_416910(entry) {
			bannedSerial := legacy.Nox_server_accessBannedSerial_416900(entry)
			// GAME.EXE 004167BD stores an empty serial for a name-only ban.
			// The legacy file represents the same rule as "0".
			if bannedSerial == "" || bannedSerial == "0" {
				if strings.EqualFold(legacy.Nox_server_accessBannedName_416900(entry), request.PlayerName) {
					return &noxnet.MsgServerError{Err: noxnet.ErrBanned}
				}
			} else if strings.EqualFold(bannedSerial, request.Serial) {
				return &noxnet.MsgServerError{Err: noxnet.ErrBanned}
			}
		}
	}
	if settings.AccessFlags != 0 && settings.AccessFlags.Has(server.ServerFlags(1<<request.PlayerClass)) {
		return &noxnet.MsgServerError{Err: noxnet.ErrIllegalClass}
	}
	if settings.AccessFlags.Has(server.ServerPrivate) {
		return &noxnet.MsgPasswordRequired{}
	}
	if !settings.HasPingLimits() {
		return &noxnet.MsgJoinOK{}
	}
	return nil
}

func playerLatency_554240(playerIndex ntype.PlayerInd) int {
	return noxServer.playerLatency_554240(playerIndex)
}

func (s *Server) playerLatency_554240(playerIndex ntype.PlayerInd) int {
	if playerIndex != server.HostPlayerIndex {
		return s.NetStr.GetTimingByInd1(playerIndex)
	}
	if s == noxServer {
		return int(inputLatencyCompensation_42E630())
	}
	return int(inputLatencyCompensationInWorld_42E630(s.Server, s.PublishedSettings_62F0D0()))
}

// GAME.EXE VA 0x43CC80, PE32 file offset 0x03CC80.
func (c *Client) closeClientConnection_43CC80() {
	if c.Conn != nil {
		peer := server.XferConn{Conn: c.Conn.Conn}
		c.Conn.SendClientClose()
		c.Server.NetXfer.PeerClosed(peer)
	}
	c.srv.ImportantPackets().SetRecipientMask_85B404(0)
}

// GAME.EXE 005521A7 reads the published settings before processing probes.
func (s *Server) checkJoinPingLimits_5521A0() bool {
	min, max := s.PublishedSettings_62F0D0().PingLimits()
	s.NetStr.ProcessStats(pingLimitDuration(min), pingLimitDuration(max))
	return true
}

func pingLimitDuration(milliseconds uint16) time.Duration {
	if milliseconds == server.NoPingLimit {
		return -1
	}
	return time.Duration(milliseconds) * time.Millisecond
}

func getCurPlayer() *server.Player {
	return legacy.LocalClientPlayer_853BB0()
}

func setCurPlayer(p *Player) {
	legacy.SetLocalClientPlayer_853BB0(p)
}

// GAME.EXE VA 0x578B70, PE32 file offset 0x178B70.
func netCodeHasHighBit_578B70(code uint16) bool { return (code>>15)&1 != 0 }

// GAME.EXE VA 0x578B30, PE32 file offset 0x178B30.
func netCodeWithoutHighBit_578B30(code uint16) uint16 { return code & 0x7FFF }

// GAME.EXE VA 0x57A160, PE32 file offset 0x17A160.
func playerChatBlocked_57A160(player *server.Player) bool {
	return server.PlayerCantTalkNative57A160(player)
}

// GAME.EXE 004DDB40 (PE32 file offset 0xDDB40) sends a joining player's initial state.
func (s *Server) sendJoiningPlayerState_4DDB40(joiningUnit *server.Object) {
	player := joiningUnit.ControllingPlayer()
	{
		buf, err := netmsg.Append(nil, &noxnet.MsgFullTimestamp{
			T: noxnet.Timestamp(s.Frame()),
		})
		if err != nil {
			panic(err)
		}
		s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, buf)
	}
	{
		// GAME.EXE 004DDBA5 writes the player's private team ID at packet +0x03.
		buf, err := netmsg.Append(nil, &noxnet.MsgJoinData{
			NetCode: noxnet.NetCode(s.GetUnitNetCode(joiningUnit)),
			Unk2:    uint32(player.PrivateTeamID),
		})
		if err != nil {
			panic(err)
		}
		s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, buf)
		legacy.RefreshGameSettings_4161E0()
	}

	settings := legacy.GameSettingsRecordInWorld_416590(s.Server, server.GameSettingsLiveRecordIndex)
	primary := server.GameSettingsPacket(s.Frame(), uint32(NOX_CLIENT_VERS_CODE), uint32(legacy.GameFlagsInWorld_40A5B0(s.Server)),
		legacy.ServerRuleFlagsInWorld_409E60(s.Server), byte(s.getServerMaxPlayers()),
		byte(legacy.GameModeScoreLimitInWorld_40A020(s.Server, settings.GameFlags)),
		byte(legacy.GameModeTimeLimitMinutesInWorld_40A180(s.Server, noxflags.GameFlag(settings.GameFlags))))
	s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.ServerMessageQueue, primary[:])

	details := server.GameSettingsDetailsPacket(s.getServerName(), settings)
	// The detail packet reads the live time limit again after the primary packet.
	// GAME.EXE 004DDC99 (PE32 file offset 0xDDC99).
	if s.MatchTimer.Enabled_588234 != 0 && (s.MatchCountdownOverrideActive_40A300() ||
		legacy.GameModeTimeLimitMinutesInWorld_40A180(s.Server, noxflags.GameFlag(settings.GameFlags)) != 0) {
		binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], uint32(legacy.MatchTimerRemainingMillisInWorld_40A230(s.Server)))
	}
	s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.ServerMessageQueue, details[:])
	{
		var announcement [server.NewPlayerPacketSize]byte
		encodeNewPlayerAnnouncement_4DDA90(announcement[:], player)
		s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, announcement[:])
		s.FlushPlayerServerMessages_4DDDC0(player.PlayerIndex())
	}
	announcement := mapAnnouncementPacket_4DEE00(s.currentMapFilename_409B30(), s.publishedMapCRC_409B00(), s.Frame())
	s.NetStr.ByPlayer(player).SendReliable(announcement[:])
	legacy.ReportJoinInventoryAppearances_4DDE10(player.Index(), player)
}

// mapAnnouncementPacket_4DEE00 encodes the 41-byte announcement shared by
// player join and map changes. GAME.EXE PE32 file offset 0xDEE00.
func mapAnnouncementPacket_4DEE00(mapFilename string, mapCRC uint32, serverFrame uint32) [mapAnnouncementSize_491A94]byte {
	var announcement [mapAnnouncementSize_491A94]byte
	announcement[0] = byte(netmsg.MSG_USE_MAP)
	copy(announcement[mapAnnouncementFilenameOffset_491A26:mapAnnouncementCRCOffset_491A2F], mapFilename)
	binary.LittleEndian.PutUint32(announcement[mapAnnouncementCRCOffset_491A2F:], mapCRC)
	binary.LittleEndian.PutUint32(announcement[mapAnnouncementFrameOffset_491A0C:], serverFrame)
	return announcement
}

// announceMapToPlayers_4DEE00 queues the map and each recipient's player object.
func (s *Server) announceMapToPlayers_4DEE00(mapFilename string, mapCRC uint32) {
	announcement := mapAnnouncementPacket_4DEE00(mapFilename, mapCRC, s.Frame())
	var batch netlist.PacketBuffer
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.NextPlayerUnit4DA7F0(playerUnit) {
		update := playerUnit.PlayerSlotUpdateData()
		s.NetList.AddToMsgListCli(update.Player.PlayerIndex(), netlist.ServerMessageQueue, announcement[:])
		s.netPlayerObjectSendNative518C30(playerUnit, playerUnit, false)
		if noxflags.HasGame(noxflags.GameClient) && update.Player.PlayerIndex() == server.HostPlayerIndex {
			continue
		}
		// GAME.EXE 004DEEB1 drains the queue. The server tick resets its storage.
		packets := s.NetList.DrainServerMessagesInto_40ED60(update.Player.PlayerIndex(), &batch)
		if len(packets) != 0 {
			s.NetStr.ByPlayer(update.Player).SendReliable(packets)
		}
	}
}

func (s *Server) sendMatchTimerStatus_4D8F50(recipient ntype.PlayerInd) {
	enabled := int32(s.MatchTimer.Enabled_588234)
	remainingMillis := legacy.MatchTimerRemainingMillisInWorld_40A230(s.Server)
	packet := server.EncodeMatchTimerStatus_4D8F50(enabled, remainingMillis, s.Frame())
	s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1)
}

func (s *Server) netSendAudioEvent(u *server.Object, ev *server.AudioEvent, perc int32) bool {
	return s.Server.SendAudioEvent501FD0(u, ev, perc, server.AudioEventPacketRuntime501FD0{
		WindowWidth: func() int32 {
			return int32(videoCanvasSize().X)
		},
	})
}

func (s *Server) queueObserverCamera_519330(recipientUnit *server.Object) bool {
	player := recipientUnit.UpdateDataPlayer().Player
	packet := server.EncodeObserverCamera_519330(player.ViewCenter())
	return s.queueWorldUpdatePacket_40EF40(player.PlayerIndex(), packet[:])
}
