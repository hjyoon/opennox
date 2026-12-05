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

	"github.com/opennox/libs/binenc"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/serial"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

var (
	lastServerPacketTick_69B7F8         uint64 // GAME.EXE 0043C8B3 records the receive time.
	clientNetworkWaitSince_69B808       uint64
	clientWaitingForPackets_69B7EC      bool
	clientTimestampResyncPending_69B7F0 bool

	noxUseMapFrame = 0
	noxServerHost  = "localhost"
)

const (
	clientNetworkPortOffset_5D535C            = 3528  // GAME.EXE 0040A414 stores the local UDP port.
	receivedServerUpdateIntervalOffset_59D6E4 = 91876 // GAME.EXE 0049046D sets the interval from MSG_RATE_CHANGE.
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

func clientNetworkPort_40A420() int {
	return int(memmap.Uint32(0x5D4594, clientNetworkPortOffset_5D535C))
}

func setClientNetworkPort_40A410(port int) {
	*memmap.PtrUint32(0x5D4594, clientNetworkPortOffset_5D535C) = uint32(port)
}

func noxGetUseMapFrame() int {
	return noxUseMapFrame
}

func noxSetUseMapFrame(frame int) {
	if noxServer.NetStr.Debug {
		netstr.Log.Printf("use map frame: %d", frame)
	}
	noxUseMapFrame = frame
}

func noxOnCliPacketDebug(op netmsg.Op, buf []byte) {
	if noxServer.NetStr.Debug && len(buf) != 0 {
		netstr.Log.Printf("CLIENT: op=%d (%s) [%d:%d]\n%02x %x", int(op), op.String(), int(len(buf))-1, op.Len(), buf[0], buf[1:])
	}
}

func convSendToServerErr(n int, err error) int {
	if err == client.ErrLobbyNoSocket {
		return -17
	} else if err != nil {
		return -1
	}
	return n
}

func nox_client_createSockAndJoin_43B440() error {
	return nox_client_joinGame()
}

func nox_client_joinGame_438A90() int {
	if err := nox_client_joinGame(); err != nil {
		return convSendToServerErr(0, err)
	}
	return 1
}

func nox_client_joinGame() error {
	endianess := binary.LittleEndian
	buf, freeBuf := alloc.Make([]byte{}, 100)
	defer freeBuf()
	if s, ok := serial.Serial(); ok {
		copy(buf[56:], s)
	}
	save := clientCurSave()
	ci := &save.Player
	alloc.StrCopy16B(buf[4:54], ci.Name())
	buf[54] = byte(ci.PlayerClass())
	buf[55] = save.PlayerLevel
	endianess.PutUint32(buf[80:], uint32(NOX_CLIENT_VERS_CODE))
	endianess.PutUint32(buf[84:], uint32(legacy.WOLPrivateTeamID_85DC54()))

	copy(buf[88:98], alloc.GoString((*byte)(memmap.PtrOff(0x85B3FC, 10344))))
	buf[98] = byte(bool2int(!nox_xxx_checkHasSoloMaps()))

	legacy.SetClientJoinState_43AF90(legacy.LobbyJoinWaitingForReply)
	legacy.SetLobbyConnectDeadline_69B500(platformTicks() + 20000)

	addr := legacy.SelectedLobbyIPv4_43B300()
	port := legacy.SelectedLobbyPort_43B320()
	netstr.Log.Printf("join server: %s:%d", addr.String(), port)
	_, err := sendJoinGame(netip.AddrPortFrom(addr, uint16(port)), buf)
	return err
}

func sendJoinGame(addr netip.AddrPort, data []byte) (int, error) {
	data[0] = 0
	data[1] = 0
	data[2] = 14 // 0x0E
	return sendToServer(addr, data)
}

func sendServerPassword(addr netip.AddrPort, data []byte) (int, error) {
	data[0] = 0
	data[1] = 0
	data[2] = 17 // 0x11
	return sendToServer(addr, data)
}

func nox_xxx_netClientSendSocial(recipient int, emote byte, relatedObject *server.Object, removeIfDisconnected int) {
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_SOCIAL)
	buf[1] = emote
	nox_xxx_netClientSend2_4E53C0(recipient, buf[:], relatedObject, removeIfDisconnected)
}

func nox_xxx_netClientSend2_4E53C0(
	recipient int, buf []byte, relatedObject *server.Object, removeIfDisconnected int,
) int {
	return legacy.Nox_xxx_netClientSend2_4E53C0(recipient, buf, relatedObject, removeIfDisconnected)
}

func (c *Client) clientSendInput(pli ntype.PlayerInd) bool {
	packets := c.ctrl.preparedInputPackets
	if len(packets) == 0 {
		return true
	}
	return c.srv.NetList.AddToMsgListCli(pli, netlist.Kind0, packets)
}

func (c *Client) clientSendInputMouse(pli ntype.PlayerInd, mp image.Point) bool {
	sp := legacy.HighlightedDrawable_476F80()
	if sp != nil {
		mp.Y = sp.Pos().Y
	}
	if mp == c.netPrevMouse {
		return true
	}
	c.netPrevMouse = mp

	buf, err := netmsg.Append(nil, &noxnet.MsgMouse{
		X: uint16(mp.X),
		Y: uint16(mp.Y),
	})
	if err != nil {
		panic(err)
	}
	return c.srv.NetList.AddToMsgListCli(pli, netlist.Kind0, buf)
}

func (s *Server) listen(ctx context.Context, port int) error {
	narg := &netstr.Options{
		Port:       port,
		Max:        s.getServerMaxPlayers(),
		BufferSize: 2048,
		OnReceive: func(conn netlib.StreamID, buf []byte) int {
			// should pass the pointer unchanged, otherwise expect bugs!
			s.onPacketRaw(conn.Player(), buf)
			return 1
		},
		SendPoll:  s.writeServerUpdate_4DF630,
		OnJoin:    noxnetJoinCheck,
		CheckPass: noxnetCheckPassword,
	}
	s.SetUpdateFunc2(s.checkPingLimits)
	return s.Listen(ctx, narg)
}

func nox_xxx_servNetInitialPackets_552A80_discover(src, dst []byte) int {
	// received a lobby info request from the client
	// send server info packet
	return legacy.MakeServerDiscoveryResponse_554040(src, dst)
}

func netSendGauntlet() {
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_GAUNTLET)
	buf[1] = 27
	nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, buf[:2], nil, 0)
}

func (s *Server) nox_xxx_netSendBySock_40EE10(conn *netstr.Conn, ind ntype.PlayerInd, kind netlist.Kind) {
	var scratch netlist.PacketBuffer
	data := s.NetList.CopyPacketsAInto(ind, kind, &scratch)
	if len(data) == 0 {
		return
	}
	conn.SendUnreliable(data, false)
	conn.Flush()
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

func noxnetCheckPassword(request *noxnet.MsgServerPass) netmsg.Message {
	settings := getServerSettings()
	expectedPassword := alloc.GoString16(&settings.JoinPassword[0])

	if request.Pass != expectedPassword {
		return &noxnet.MsgServerError{Err: noxnet.ErrWrongPassword}
	}
	if *(*int16)(unsafe.Pointer(&settings.RestrictedPingMin)) == -1 && *(*int16)(unsafe.Pointer(&settings.RestrictedPingMax)) == -1 {
		return &noxnet.MsgJoinOK{}
	}
	return nil
}

func noxnetJoinCheck(request *noxnet.MsgServerTryJoin, atCapacity bool, add func(pid ntype.Player) bool) netmsg.Message {
	s := noxServer
	canReplaceObserver := false
	settings := getServerSettings()
	gameSettingsRecord_416590(0)

	// TODO: This code is disabled because it causes issues with players reconnecting to the server.
	//       For some reason the player record gets stuck in the server's player list, so this check fails.
	if false {
		for it := s.Players.First(); it != nil; it = s.Players.Next(it) {
			if byte(it.JoinFlags) == request.Unk95 {
				if it.Serial() == request.Serial {
					return &noxnet.MsgServerError{Err: noxnet.ErrDupSerial}
				}
			}
		}
	}

	if vers := NoxVersion(request.Version); vers != NOX_CLIENT_VERS_CODE {
		return &noxnet.MsgServerError{Err: noxnet.ErrWrongVer}
	}
	if legacy.PrivateChatTeamsEnabled_40A740() != 0 {
		observerCount := legacy.Nox_xxx_countObserverPlayers_425BF0()
		privateTeamID := request.Team
		if privateTeamID == 0 {
			if byte(observerCount) >= settings.PrivateObserverLimit {
				return &noxnet.MsgServerError{Err: noxnet.ErrFull}
			}
		} else if s.Teams.ByPrivateTeamID_418AE0(int(privateTeamID)) != nil {
			if observerCount > 0 {
				canReplaceObserver = true
			}
		} else {
			if byte(legacy.RegisteredTeamCount_417DE0()) >= settings.PrivateTeamLimit {
				if byte(observerCount) >= settings.PrivateObserverLimit {
					return &noxnet.MsgServerError{Err: noxnet.ErrFull}
				}
			} else if observerCount > 0 {
				canReplaceObserver = true
			}
		}
	}
	if atCapacity {
		if !canReplaceObserver || *(*uint32)(unsafe.Pointer(&settings.AllowObserverReplacement)) == 0 {
			return &noxnet.MsgServerError{Err: noxnet.ErrFull}
		}
		var found *Player
		s.Players.EachReplaceable(func(it *server.Player) bool {
			candidate := it
			if add(it) {
				found = candidate
				return false
			}
			return true // continue
		})
		if found != nil {
			s.PlayerDisconnect(s.Players.ByInd(found.PlayerIndex()), 4)
			return &noxnet.MsgJoinFailed{}
		}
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
	if *(*int16)(unsafe.Pointer(&settings.RestrictedPingMin)) == -1 && *(*int16)(unsafe.Pointer(&settings.RestrictedPingMax)) == -1 {
		return &noxnet.MsgJoinOK{}
	}
	return nil
}

func playerLatency_554240(playerIndex ntype.PlayerInd) int {
	if playerIndex != server.HostPlayerIndex {
		return noxServer.NetStr.GetTimingByInd1(playerIndex)
	}
	return int(inputLatencyCompensation_42E630())
}

func closeClientConnection_43CC80() {
	noxClient.Conn.SendClientClose()
	legacy.SetImportantRecipientMask_85B404(0)
}

func (s *Server) checkPingLimits() bool {
	sst := getServerSettings()
	min := int(*(*int16)(unsafe.Pointer(&sst.RestrictedPingMin)))
	max := int(*(*int16)(unsafe.Pointer(&sst.RestrictedPingMax)))
	var tmin, tmax time.Duration = -1, -1
	if min >= 0 {
		tmin = time.Millisecond * time.Duration(min)
	}
	if max >= 0 {
		tmax = time.Millisecond * time.Duration(max)
	}
	s.NetStr.ProcessStats(tmin, tmax)
	return true
}

func receivedServerUpdateInterval_43C790() uint32 {
	return memmap.Uint32(0x587000, receivedServerUpdateIntervalOffset_59D6E4)
}

func setReceivedServerUpdateInterval_43C7A0(frameInterval uint32) {
	*memmap.PtrUint32(0x587000, receivedServerUpdateIntervalOffset_59D6E4) = frameInterval
}

func getCurPlayer() *server.Player {
	return legacy.LocalClientPlayer_853BB0()
}

func setCurPlayer(p *Player) {
	legacy.SetLocalClientPlayer_853BB0(p)
}

func nox_xxx_netTestHighBit_578B70(v uint16) bool    { return (v>>15)&1 != 0 }
func nox_xxx_netClearHighBit_578B30(v uint16) uint16 { return v & 0x7FFF }

func nox_xxx_playerCantTalkMB_57A160(pl *server.Player) bool {
	return server.PlayerCantTalkNative57A160(pl)
}

func clientConnectionResponsive_43C6E0() int {
	return bool2int(!clientWaitingForPackets_69B7EC && !clientTimestampResyncPending_69B7F0)
}

func finishClientTimestampResync_43CF40() {
	clientNetworkWaitSince_69B808 = platformTicks()
	clientTimestampResyncPending_69B7F0 = false
	legacy.ShowDisconnectDialog_4AB4D0(0)
}

func requestClientTimestampResync_43CF70() {
	if !clientTimestampResyncPending_69B7F0 {
		legacy.ShowDisconnectDialog_4AB4D0(1)
		clientTimestampResyncPending_69B7F0 = true
		if localPlayer := getCurPlayer(); localPlayer != nil {
			legacy.SetPlayerStatus_4174F0(localPlayer, server.PlayerStatusFullTimestampPending) // GAME.EXE 0043CFAA.
			var buf [1]byte
			buf[0] = byte(netmsg.MSG_NEED_TIMESTAMP)
			nox_xxx_netClientSend2_4E53C0(server.HostPlayerIndex, buf[:1], nil, 1)
		}
	}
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

	settings := gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
	timeLimitMinutes := legacy.GameModeTimeLimitMinutes_40A180(noxflags.GameFlag(settings.GameFlags))
	packet := server.GameSettingsPacket(s.Frame(), uint32(NOX_CLIENT_VERS_CODE), uint32(noxflags.GetGame()),
		legacy.ServerRuleFlags_409E60(), byte(s.getServerMaxPlayers()),
		byte(legacy.GameModeScoreLimit_40A020(settings.GameFlags)), byte(timeLimitMinutes))
	s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet[:])

	details := server.GameSettingsDetailsPacket(s.getServerName(), settings)
	if legacy.MatchTimerEnabled_40A220() != 0 && (s.MatchCountdownOverrideActive_40A300() || timeLimitMinutes != 0) {
		binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], legacy.MatchTimerRemainingMillis_40A230())
	}
	s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, details[:])
	{
		var announcement [server.NewPlayerPacketSize]byte
		encodeNewPlayerAnnouncement_4DDA90(announcement[:], player)
		s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, announcement[:])
		s.Nox_xxx_netSendBySock_4DDDC0(player.PlayerIndex())
	}
	{
		buf, err := netmsg.Append(nil, &noxnet.MsgUseMap{
			MapName: binenc.String{Value: legacy.CurrentMapFilename_409B30()},
			CRC:     currentMapCRC_409B00(),
			T:       noxnet.Timestamp(s.Frame()),
		})
		if err != nil {
			panic(err)
		}
		s.NetStr.ByPlayer(player).SendReliable(buf)
		legacy.ReportJoinInventoryAppearances_4DDE10(player.Index(), player)
	}
}

func (s *Server) nox_xxx_netUseMap_4DEE00(mname string, crc uint32) {
	pck, err := netmsg.Append(nil, &noxnet.MsgUseMap{
		MapName: binenc.String{Value: mname},
		CRC:     crc,
		T:       noxnet.Timestamp(s.Frame()),
	})
	if err != nil {
		panic(err)
	}
	for pl := s.Players.First(); pl != nil; pl = s.Players.Next(pl) {
		u := pl.PlayerUnit
		if u == nil {
			continue
		}
		s.NetList.AddToMsgListCli(pl.PlayerIndex(), netlist.Kind1, pck)
		s.netPlayerObjectSendNative518C30(u, u, false)
		if !noxflags.HasGame(noxflags.GameClient) || pl.PlayerIndex() != server.HostPlayerIndex {
			buf := s.NetList.CopyPacketsA(pl.PlayerIndex(), netlist.Kind1)
			if len(buf) != 0 {
				s.NetStr.ByPlayer(pl).SendReliable(buf)
			}
		}
	}
}

func sendMatchTimerStatus_4D8F50(recipient ntype.PlayerInd, enabled int) {
	s := noxServer
	remainingMillis := int32(legacy.MatchTimerRemainingMillis_40A230())
	packet := server.EncodeMatchTimerStatus_4D8F50(int32(enabled), remainingMillis, s.Frame())
	s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1)
}

func (s *Server) netSendAudioEvent(u *server.Object, ev *server.AudioEvent, perc int32) bool {
	return s.Server.SendAudioEvent501FD0(u, ev, perc, server.AudioEventPacketRuntime501FD0{
		WindowWidth: func() int32 {
			return int32(videoGetWindowSize().X)
		},
	})
}

func (s *Server) queueObserverCamera_519330(recipientUnit *server.Object) bool {
	updateData := recipientUnit.UpdateDataPlayer()
	player := updateData.Player
	var packet [12]byte
	packet[0] = byte(netmsg.MSG_PLAYER_OBJ)
	binary.LittleEndian.PutUint16(packet[1:], 0)
	binary.LittleEndian.PutUint16(packet[3:], 0)
	cameraCenter := player.ViewCenter()
	binary.LittleEndian.PutUint16(packet[5:], uint16(cameraCenter.X))
	binary.LittleEndian.PutUint16(packet[7:], uint16(cameraCenter.Y))
	packet[9] = 0
	packet[10] = 0xff
	packet[11] = 0
	return nox_netlist_addToMsgListSrv(player.PlayerIndex(), packet[:12])
}
