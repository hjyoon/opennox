package server

import (
	"context"
	"encoding/binary"
	"image"
	"io"
	"net/netip"
	"strings"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/nat"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/internal/questwire"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// DefaultServerUpdateRate_588278 is the initial interval in GAME.EXE .data.
const DefaultServerUpdateRate_588278 = 1

// GAME.EXE 004DDA90 (PE32 file offset 0xDDA90) packs the announcement fields.
const (
	NewPlayerNetCodeOffset       = 0x01 // 004DDAA6
	NewPlayerInfoOffset          = 0x03 // 004DDB25
	NewPlayerScoreOffset         = 0x64 // 004DDAB1
	NewPlayerDeathCountOffset    = 0x66 // 004DDABC
	NewPlayerArmorMaskOffset     = 0x68 // 004DDAC2
	NewPlayerWeaponMaskOffset    = 0x6C // 004DDAC8
	NewPlayerStatusFlagsOffset   = 0x70 // 004DDAFF
	NewPlayerTreasureCountOffset = 0x74 // 004DDAD1
	NewPlayerTreasureGoalOffset  = 0x75 // 004DDADA
	NewPlayerJoinReadyOffset     = 0x76 // 004DDAEE
	NewPlayerWOLLoginOffset      = 0x77 // 004DDB0A
	NewPlayerPacketSize          = 0x81 // 004DD831 sends 129 bytes.
	NewPlayerPacketBufferSize    = 0x84 // 004DE300 reserves 132 bytes for encoding.
)

// GAME.EXE 004DDAF7 (PE32 file offset 0xDDAF7) selects the advertised status bits.
const newPlayerAdvertisedStatusMask_4DDAF7 = 0x423

var _ = [1]struct{}{}[NewPlayerScoreOffset-NewPlayerInfoOffset-PlayerInfoWireSize]

// EncodeNewPlayerPacket writes the announcement and its NUL-terminated WOL
// login name. The supplied buffer length limits the name copy.
func (p *Player) EncodeNewPlayerPacket(packet []byte) {
	packet[0] = byte(netmsg.MSG_NEW_PLAYER)
	binary.LittleEndian.PutUint16(packet[NewPlayerNetCodeOffset:], uint16(p.NetCode()))
	binary.LittleEndian.PutUint16(packet[NewPlayerScoreOffset:], uint16(p.Score))
	binary.LittleEndian.PutUint16(packet[NewPlayerDeathCountOffset:], uint16(p.DeathCount))
	binary.LittleEndian.PutUint32(packet[NewPlayerArmorMaskOffset:], p.ArmorEquip)
	binary.LittleEndian.PutUint32(packet[NewPlayerWeaponMaskOffset:], p.WeaponEquip)
	binary.LittleEndian.PutUint32(packet[NewPlayerStatusFlagsOffset:], p.StatusFlags&newPlayerAdvertisedStatusMask_4DDAF7)
	packet[NewPlayerTreasureCountOffset] = byte(p.TreasureCount)
	packet[NewPlayerTreasureGoalOffset] = byte(p.TreasureGoal)
	packet[NewPlayerJoinReadyOffset] = 0
	if p.JoinPhase == PlayerJoinReady {
		packet[NewPlayerJoinReadyOffset] = 1
	}
	alloc.StrCopyZero(packet[NewPlayerWOLLoginOffset:], p.WOLLoginName())
	if err := p.Info().MarshalBinaryTo(packet[NewPlayerInfoOffset:NewPlayerScoreOffset]); err != nil {
		panic(err)
	}
}

// ObjectTypePacket encodes an opcode, unit code, and object type.
func ObjectTypePacket(op netmsg.Op, obj *Object) [5]byte {
	packet := [5]byte{byte(op)}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(ObjectNetCode(obj)))
	binary.LittleEndian.PutUint16(packet[3:5], obj.TypeInd)
	return packet
}

// CreatureTotalHealthPacket encodes current and maximum health when available.
func CreatureTotalHealthPacket(obj *Object) ([7]byte, bool) {
	if obj.HealthData == nil {
		return [7]byte{}, false
	}
	packet := [7]byte{byte(netmsg.MSG_REPORT_TOTAL_HEALTH)}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(ObjectNetCode(obj)))
	health := obj.HealthData
	binary.LittleEndian.PutUint16(packet[3:5], health.Cur)
	binary.LittleEndian.PutUint16(packet[5:7], health.Max)
	return packet, true
}

func (s *Server) advanceLatencyReportPlayer() *Player {
	player := s.Players.Next(s.Players.latencyReportPlayer)
	if player == nil {
		player = s.Players.First()
	}
	s.Players.latencyReportPlayer = player
	return player
}

// NetReportAllLatency4D3050 advances the report cursor and queues a sample
// for every active player. Host samples are sent even when their value is zero.
func (s *Server) NetReportAllLatency4D3050(readLatency func(ntype.PlayerInd) int32) {
	player := s.advanceLatencyReportPlayer()
	for attempts := 0; player != nil && player.PlayerIndex() != HostPlayerIndex && attempts < 32; attempts++ {
		latency := readLatency(player.PlayerIndex())
		player = s.Players.latencyReportPlayer
		if latency != 0 {
			break
		}
		player = s.advanceLatencyReportPlayer()
	}
	if player == nil {
		return
	}

	packet := [5]byte{byte(netmsg.MSG_REPORT_ALL_LATENCY)}
	binary.LittleEndian.PutUint16(packet[1:3], uint16(player.NetCode()))
	binary.LittleEndian.PutUint16(packet[3:5], uint16(readLatency(player.PlayerIndex())))
	for recipient := s.Players.First(); recipient != nil; recipient = s.Players.Next(recipient) {
		s.NetList.AddToMsgListCli(recipient.PlayerIndex(), netlist.Kind1, packet[:])
	}
}

func (s *Server) GameListenerAddressText_554230() string {
	return s.OwnIPStr
}

func (s *Server) GetExtIP(conn *netstr.Conn) netip.Addr {
	if conn.IsHost() {
		return s.OwnIP
	}
	return conn.IP()
}

func (s *Server) Listen(ctx context.Context, narg *netstr.Options) error {
	s.OwnIPStr = ""
	lis, err := s.NetStr.Listen(narg)
	s.lis = lis
	if err != nil {
		return err
	}
	s.SetServerPort(narg.Port)
	if ip, err := nat.ExternalIP(ctx); err == nil {
		s.OwnIP, _ = netip.AddrFromSlice(ip.To4())
		s.OwnIPStr = ip.String()
	} else if ips, err := nat.InternalIPs(ctx); err == nil && len(ips) != 0 {
		ip = ips[0].IP
		s.OwnIP, _ = netip.AddrFromSlice(ip.To4())
		s.OwnIPStr = ip.String()
	}
	return nil
}

func (s *Server) StartServices(dedicated bool) error {
	if err := s.startHTTP(); err != nil {
		return err
	}
	if dedicated || s.Announce {
		if err := s.startNAT(); err != nil {
			return err
		}
	} else {
		s.stopNAT()
	}
	return nil
}

// CloseGameListener_4DEC60 sends the server-close message before releasing
// the game listener. GAME.EXE PE32 file offset 0xDEC60.
func (s *Server) CloseGameListener_4DEC60() {
	s.lis.SendServerClose()
	_ = s.lis.Close()
	s.Players.SetHost(nil, nil)
	s.SetMainLoopCallback_43DE40(nil)
	s.stopNAT()
	s.stopHTTP()
}

// Deprecated: Use CloseGameListener_4DEC60.
func (s *Server) Nox_server_netCloseHandler_4DEC60() {
	s.CloseGameListener_4DEC60()
}

// SendPlayerServerClose_4DEC50 sends the close message at PE32 file offset 0xDEC50.
func (s *Server) SendPlayerServerClose_4DEC50(playerIndex ntype.PlayerInd) {
	s.NetStr.ConnByPlayerInd(playerIndex).SendServerClose()
}

// FlushPlayerServerMessages_4DDDC0 sends ordinary messages before resetting
// their storage. GAME.EXE 004DDE03 resets after the send attempt.
func (s *Server) FlushPlayerServerMessages_4DDDC0(ind ntype.PlayerInd) {
	if noxflags.HasGame(noxflags.GameClient) && ind == HostPlayerIndex {
		return
	}
	var batch netlist.PacketBuffer
	data := s.NetList.DrainServerMessagesInto_40ED60(ind, &batch)
	if len(data) != 0 {
		s.NetStr.ConnByPlayerInd(ind).SendReliable(data)
	}
	s.NetList.ResetByInd(ind, netlist.ServerMessageQueue)
}

// Deprecated: Use FlushPlayerServerMessages_4DDDC0.
func (s *Server) Nox_xxx_netSendBySock_4DDDC0(ind ntype.PlayerInd) {
	s.FlushPlayerServerMessages_4DDDC0(ind)
}

// ReceiveClientDatagrams_4DEB30 polls the server socket during live play.
// GAME.EXE PE32 file offset 0xDEB30.
func (s *Server) ReceiveClientDatagrams_4DEB30() {
	if !noxflags.HasEngine(noxflags.EngineReplayRead) {
		s.lis.RecvLoop(false)
	}
}

// Nox_server_netMaybeSendInitialPackets_4DEB30 polls the server socket.
//
// Deprecated: Use ReceiveClientDatagrams_4DEB30.
func (s *Server) Nox_server_netMaybeSendInitialPackets_4DEB30() {
	s.ReceiveClientDatagrams_4DEB30()
}

const (
	ImportantPacketUnsequenced = 0 // GAME.EXE 004E542C passes zero to 004E5030.
	ImportantPacketSequenced   = 1 // GAME.EXE 004E539C requests per-recipient sequence numbers.

	ImportantBroadcastRecipient = 0xFF // GAME.EXE 004E5035 tests the broadcast sentinel.
	ImportantExcludeRecipient   = 0x80 // GAME.EXE 004E503D tests the broadcast exclusion bit.
	ImportantExcludedIndexMask  = 0x7F // GAME.EXE 004E5214 removes the exclusion bit.
)

// NPCAppearancePayload_4D93A0 uses the raw NetCode WORD from 004D93B0.
// GAME.EXE 004D93C9 sets bit 15 on a nonzero poison level.
func NPCAppearancePayload_4D93A0(netCode uint32, poisonLevel byte, colors [6]Color3) [21]byte {
	payload := [21]byte{byte(netmsg.MSG_REPORT_NPC)}
	code := uint16(netCode)
	if poisonLevel != 0 {
		code |= 0x8000
	}
	binary.LittleEndian.PutUint16(payload[1:3], code)
	for i, color := range colors {
		pos := 3 + 3*i
		payload[pos], payload[pos+1], payload[pos+2] = color.R, color.G, color.B
	}
	return payload
}

// QueueImportantPacket_4E5030 dispatches to the installed important packet queue.
func (s *Server) QueueImportantPacket_4E5030(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected, sequenceMode int) int {
	return s.NetSendPacketXxx(recipient, packet, relatedObject, removeIfDisconnected, sequenceMode)
}

// QueueUnsequencedImportantPacket_4E5420 queues the original raw important payload.
func (s *Server) QueueUnsequencedImportantPacket_4E5420(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueImportantPacket_4E5030(recipient, packet, relatedObject, removeIfDisconnected, ImportantPacketUnsequenced)
}

// QueueSequencedImportantPacket_4E5390 assigns the original per-recipient sequences.
func (s *Server) QueueSequencedImportantPacket_4E5390(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueImportantPacket_4E5030(recipient, packet, relatedObject, removeIfDisconnected, ImportantPacketSequenced)
}

func (s *Server) QueueUnsequencedImportantMessage(recipient int, message netmsg.Message, relatedObject *Object, removeIfDisconnected int) int {
	packet, err := netmsg.Append(nil, message)
	if err != nil {
		panic(err)
	}
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, packet, relatedObject, removeIfDisconnected)
}

func (s *Server) QueueSequencedImportantMessage(recipient int, message netmsg.Message, relatedObject *Object, removeIfDisconnected int) int {
	packet, err := netmsg.Append(nil, message)
	if err != nil {
		panic(err)
	}
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet, relatedObject, removeIfDisconnected)
}

// Deprecated: Use QueueUnsequencedImportantPacket_4E5420.
func (s *Server) NetSendPacketXxx0(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, packet, relatedObject, removeIfDisconnected)
}

// Deprecated: Use QueueSequencedImportantPacket_4E5390.
func (s *Server) NetSendPacketXxx1(recipient int, packet []byte, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet, relatedObject, removeIfDisconnected)
}

// Deprecated: Use QueueUnsequencedImportantMessage.
func (s *Server) NetSendMsgXxx0(recipient int, message netmsg.Message, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueUnsequencedImportantMessage(recipient, message, relatedObject, removeIfDisconnected)
}

// Deprecated: Use QueueSequencedImportantMessage.
func (s *Server) NetSendMsgXxx1(recipient int, message netmsg.Message, relatedObject *Object, removeIfDisconnected int) int {
	return s.QueueSequencedImportantMessage(recipient, message, relatedObject, removeIfDisconnected)
}

func (s *Server) OnPacketOpSub(pli ntype.PlayerInd, op netmsg.Op, data []byte, pl *Player, u *Object) (int, bool, error) {
	if len(data) == 0 {
		return 0, false, io.ErrUnexpectedEOF
	}
	switch op {
	case netmsg.MSG_KEEP_ALIVE:
		return 1, true, nil
	case netmsg.MSG_CODE38: // GAME.EXE 0051CE41 consumes two bytes without a handler call.
		if len(data) < 2 {
			return 0, false, io.ErrUnexpectedEOF
		}
		return 2, true, nil
	case netmsg.MSG_MOUSE:
		var p noxnet.MsgMouse
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, io.ErrUnexpectedEOF
		}
		pl.SetCursorPos(image.Point{
			X: int(p.X),
			Y: int(p.Y),
		})
		return 1 + n, true, nil
	case netmsg.MSG_PLAYER_INPUT:
		n, err := s.receivePlayerInput_51A960(pl, data[1:])
		if err != nil {
			return 0, false, err
		}
		return 1 + n, true, nil
	case netmsg.MSG_IMPORTANT:
		if len(data) < 5 {
			return 0, false, io.ErrUnexpectedEOF
		}
		id := binary.LittleEndian.Uint32(data[1:])

		var buf [5]byte
		buf[0] = byte(netmsg.MSG_IMPORTANT_ACK)
		binary.LittleEndian.PutUint32(buf[1:], id)
		s.NetList.AddToMsgListCli(pl.PlayerIndex(), netlist.Kind1, buf[:5])
		return 5, true, nil
	case netmsg.MSG_CANCEL_MAP:
		// GAME.EXE 0051C586, PE32 file offset 0x11C586.
		s.MapSend.Cancel(pl.PlayerIndex())
		return 1, true, nil
	case netmsg.MSG_RECEIVED_MAP:
		// GAME.EXE 0051C59D, PE32 file offset 0x11C59D.
		// MSG_CLIENT_READY enables player input after the subsequent map load.
		pl.JoinPhase = PlayerJoinReady
		s.MapSend.EndReceive(pl.PlayerIndex())
		return 1, true, nil
	case netmsg.MSG_XFER_MSG:
		var p netxfer.MsgXfer
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, err
		}
		conn := s.NetStr.ByPlayer(pl)
		s.NetXfer.Handle(XferConn{conn}, s.FrameTS(), p.Msg)
		return 1 + n, true, nil
	}
	return 0, false, nil
}

func (s *Server) receivePlayerInput_51A960(sourcePlayer *Player, packet []byte) (int, error) {
	return s.ReceivePlayerInputWithTrace(sourcePlayer, packet, s.PlayerInputWireLayout(sourcePlayer.PlayerIndex()), nil)
}

// PlayerInputWireLayout returns the format of the connection that owns this
// player slot. The local host uses its in-process OpenNox format.
func (s *Server) PlayerInputWireLayout(index ntype.PlayerInd) player.InputWireLayout {
	if s.NetStr != nil && index >= 0 && index < HostPlayerIndex {
		if conn := s.NetStr.ConnByPlayerInd(index); conn != nil {
			return conn.PlayerInputLayout()
		}
	}
	return player.InputWireOpenNox
}

// ReceivePlayerInputWithTrace uses the original decoder and accepts optional
// Go-side IDs for controls admitted to the local host's queue.
func (s *Server) ReceivePlayerInputWithTrace(sourcePlayer *Player, packet []byte, layout player.InputWireLayout, mark func(int, player.CtrlCode) uint64) (int, error) {
	if len(packet) == 0 {
		return 0, io.ErrUnexpectedEOF
	}
	bodyLength := int(packet[0])
	if len(packet)-1 < bodyLength {
		return 0, io.ErrUnexpectedEOF
	}
	body := packet[1 : 1+bodyLength]
	if sourcePlayer.StatusFlags&PlayerStatusMapReady == 0 {
		return 1 + bodyLength, nil
	}
	controls, err := decodePlayerInputRecords_51AAA0(body, nil, layout)
	if err != nil {
		return 0, err
	}
	queue := s.Players.Control.Player(sourcePlayer.Index())
	start := queue.queuedCount
	queue.Append(controls)
	if mark != nil && queue.queuedCount == start+len(controls) {
		offset := 1 // Skip the length byte in packet.
		for i, control := range controls {
			if id := mark(offset, control.Code); id != 0 {
				queue.markTrace(start+i, id)
			}
			offset += playerInputRecordHeaderSize + layout.PayloadSize(control.Code)
		}
	}
	return 1 + bodyLength, nil
}

const playerInputRecordHeaderSize = 4 // GAME.EXE 0051AAC9 advances past the code byte and three padding bytes.

func decodePlayerInputRecords_51AAA0(body []byte, controls []PlayerCtrl, layout player.InputWireLayout) ([]PlayerCtrl, error) {
	// Validate the complete declared body before appending anything, including
	// into a caller-owned backing array. An incomplete tail must not apply its
	// otherwise valid prefix to the player's control buffer.
	for remaining := body; len(remaining) > 0; {
		if len(remaining) < playerInputRecordHeaderSize {
			return controls, io.ErrUnexpectedEOF
		}
		recordSize := playerInputRecordHeaderSize + layout.PayloadSize(player.CtrlCode(remaining[0]))
		if len(remaining) < recordSize {
			return controls, io.ErrUnexpectedEOF
		}
		remaining = remaining[recordSize:]
	}
	for len(body) > 0 {
		code := player.CtrlCode(body[0])
		body = body[playerInputRecordHeaderSize:]
		control := PlayerCtrl{
			Code:   code,
			Active: true,
		}
		if payloadSize := layout.PayloadSize(code); payloadSize != 0 {
			var payload [4]byte
			copy(payload[:], body[:payloadSize])
			control.Data = binary.LittleEndian.Uint32(payload[:])
			body = body[payloadSize:]
		}
		controls = append(controls, control)
	}
	return controls, nil
}

// NetInformTextMsg sends a message to one player at GAME.EXE 004DA0F0 (PE32 file offset 0xDA0F0).
func (s *Server) NetInformTextMsg(recipient ntype.PlayerInd, subtype byte, value int) bool {
	if recipient < 0 {
		return false
	}
	switch subtype {
	case InformSpellResult, InformSpellCastSuccess, InformAbilityResult, InformObservationMode,
		InformPlayerCondition, InformWrongTeam, InformSecretFound, InformQuestStage:
		packet := EncodeInformSingleValue(subtype, uint32(value))
		return s.NetList.AddToMsgListCli(recipient, netlist.Kind1, packet[:])
	case InformClassChanged:
		packet := [InformFirstValueOffset]byte{byte(netmsg.MSG_INFORM), subtype}
		return s.NetList.AddToMsgListCli(recipient, netlist.Kind1, packet[:])
	default:
		return true
	}
}

func (s *Server) NetPrintLineToAll(id strman.ID) { // nox_xxx_netPrintLineToAll_4DA390
	for _, u := range s.Players.ListUnits() {
		s.NetPriMsgToPlayer(u, id, 0)
	}
}

// NetPriMsgToPlayer implements GAME.EXE 004DA2C0. It sends the C-string prefix
// of the key. The byte at +0x02 selects the client's SignSays template when nonzero.
func (s *Server) NetPriMsgToPlayer(unit *Object, messageID strman.ID, formatAsSign byte) {
	var buf [52]byte
	if unit == nil || !unit.Class().Has(object.ClassPlayer) {
		return
	}
	key, _, _ := strings.Cut(string(messageID), "\x00")
	if key == "" || len(key) > len(buf)-InformSignKeyOffset-1 || s.Players.IsPlayerSaveLoading_419E60(unit) {
		return
	}
	buf[0] = byte(netmsg.MSG_INFORM)
	buf[InformSubtypeOffset] = InformSign
	buf[InformSignSpeakerOffset] = formatAsSign
	keyLength := copy(buf[InformSignKeyOffset:len(buf)-1], key)
	keyEnd := InformSignKeyOffset + keyLength
	buf[keyEnd] = 0
	s.NetList.AddToMsgListCli(unit.ControllingPlayer().PlayerIndex(), netlist.Kind1, buf[:keyEnd+1])
}

func (s *Server) NetPrintCompToAll(i int) {
	switch i {
	case 0:
		s.NetPrintLineToAll("report.c:NoComp")
	case 1:
		s.NetPrintLineToAll("report.c:MinComp")
	case 2:
		s.NetPrintLineToAll("report.c:AveComp")
	case 3:
		s.NetPrintLineToAll("report.c:UserComp")
	}
}

func (s *Server) NetRayStop(typ byte, val byte, u1, u2 *Object) {
	var buf [7]byte
	buf[0] = byte(netmsg.MSG_FX_DURATION_SPELL)
	buf[1] = typ
	buf[2] = val
	binary.LittleEndian.PutUint16(buf[3:], uint16(s.GetUnitNetCode(u1)))
	binary.LittleEndian.PutUint16(buf[5:], uint16(s.GetUnitNetCode(u2)))
	s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, buf[:7], nil, 1)
}

func (s *Server) NetTeamRemove(tm *Team) {
	var buf [6]byte
	buf[0] = byte(netmsg.MSG_TEAM_MSG)
	buf[1] = 0x6
	binary.LittleEndian.PutUint32(buf[2:], uint32(tm.ID()))
	s.QueueSequencedImportantPacket_4E5390(ImportantExcludeRecipient|HostPlayerIndex, buf[:6], nil, 1)
}

func (s *Server) sendTeamScore_419090(team *Team, score int32) {
	packet := EncodeTeamScoreReport_419090(team.ID(), score)
	s.QueueSequencedImportantPacket_4E5390(ImportantExcludeRecipient|HostPlayerIndex, packet[:], nil, 1)
}

func (s *Server) SendTeamPacket(op byte) int {
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_TEAM_MSG)
	buf[1] = op
	return s.QueueSequencedImportantPacket_4E5390(ImportantExcludeRecipient|HostPlayerIndex, buf[:], nil, 1)
}

func (s *Server) NetMusic(trackIndex int, volumePercent int) {
	packet := [3]byte{byte(netmsg.MSG_MUSIC_EVENT), byte(trackIndex), byte(volumePercent)}
	s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, packet[:], nil, 1)
}

func (s *Server) NetMusicPushEvent() {
	s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_PUSH_EVENT, 0)
}

func (s *Server) NetMusicPopEvent() {
	s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_POP_EVENT, 0)
}

func (s *Server) NetMusicEvent() {
	s.QueueScriptMusicControl_5164CB(netmsg.MSG_MUSIC_EVENT, 0)
}

// QueueScriptMusicControl_5164CB reproduces the three-byte control packet.
// GAME.EXE keeps the middle bytes of the dispatch word and overwrites the
// track byte with zero for MusicEvent. PE32 file offset 0x1164CB.
func (s *Server) QueueScriptMusicControl_5164CB(opcode netmsg.Op, dispatchWord uint32) {
	packet := [3]byte{byte(opcode), byte(dispatchWord >> 8), byte(dispatchWord >> 16)}
	if opcode == netmsg.MSG_MUSIC_EVENT {
		packet[1] = 0
	}
	s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, packet[:], nil, 1)
}

// NetHarpoonAttach sends the rope event at GAME.EXE 004D9840.
func (s *Server) NetHarpoonAttach(owner, bolt *Object) {
	if owner != nil && bolt != nil {
		var buf [7]byte
		buf[0] = byte(netmsg.MSG_FX_DURATION_SPELL)
		buf[1] = 7
		buf[2] = 0
		binary.LittleEndian.PutUint16(buf[3:], uint16(s.GetUnitNetCode(owner)))
		binary.LittleEndian.PutUint16(buf[5:], uint16(s.GetUnitNetCode(bolt)))
		s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, buf[:7], nil, 1)
	}
}

// NetHarpoonBreak sends the rope removal event at GAME.EXE 004D98A0.
func (s *Server) NetHarpoonBreak(owner, bolt *Object) {
	if owner != nil && bolt != nil {
		var buf [7]byte
		buf[0] = byte(netmsg.MSG_FX_DURATION_SPELL)
		buf[1] = 14
		buf[2] = 0
		binary.LittleEndian.PutUint16(buf[3:], uint16(s.GetUnitNetCode(owner)))
		binary.LittleEndian.PutUint16(buf[5:], uint16(s.GetUnitNetCode(bolt)))
		s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, buf[:7], nil, 1)
	}
}

func (s *Server) ReportLostCreature_4D9200(recipient int, creature *Object) int {
	code := uint16(creature.NetCode)
	if s.GameFlags.Flags_5D53A4.Has(noxflags.GameMapIOInProgress) {
		code |= 0x8000
	}
	var buf [3]byte
	buf[0] = byte(netmsg.MSG_REPORT_LOSE_CREATURE)
	binary.LittleEndian.PutUint16(buf[1:], code)
	return s.QueueSequencedImportantPacket_4E5390(recipient, buf[:], nil, 1)
}

func (s *Server) Nox_xxx_netMsgFadeBegin_4D9800(out, menu bool) int {
	var m noxnet.MsgFadeBegin
	if out {
		m.Out = 1
	}
	if menu {
		m.Menu = 1
	}
	return s.QueueSequencedImportantMessage(ImportantBroadcastRecipient, &m, nil, 1)
}

func (s *Server) ReportSpellFlash_4D9630(recipient int, spellID spell.ID, flashCount byte) bool {
	var buf [6]byte
	buf[0] = byte(netmsg.MSG_REPORT_SPELL_STAT)
	binary.LittleEndian.PutUint32(buf[1:], uint32(spellID))
	buf[5] = flashCount
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, buf[:], nil, 1) != 0
}

// ReportPlayerScore_4D8EF0 publishes a player's score and deaths as a sequenced report.
func (s *Server) ReportPlayerScore_4D8EF0(unit *Object) {
	player := unit.ControllingPlayer()
	packet := EncodePlayerScoreReport_4D8EF0(uint16(unit.NetCode), player.Score, player.DeathCount)
	s.QueueSequencedImportantPacket_4E5390(ImportantBroadcastRecipient, packet[:], nil, 1)
}

// ClearPlayerScriptMessages_4D9760 sends the message-clear opcode to the
// controlling player's slot. GAME.EXE PE32 file offset 0x0D9760.
func (s *Server) ClearPlayerScriptMessages_4D9760(unit *Object) {
	if !unit.Class().Has(object.ClassPlayer) {
		return
	}
	player := unit.ControllingPlayer()
	packet := [1]byte{byte(netmsg.MSG_MESSAGES_KILL)}
	s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
}

// Deprecated: Use ClearPlayerScriptMessages_4D9760.
func (s *Server) Nox_xxx_netScriptMessageKill_4D9760(unit *Object) {
	s.ClearPlayerScriptMessages_4D9760(unit)
}

func (s *Server) Nox_xxx_netKillChat_528D00(speaker *Object) {
	packet := chatRemovalPacket_528D00(uint16(s.GetUnitNetCode(speaker)))
	for _, player := range s.Players.List() {
		if player.PlayerUnit == nil {
			continue
		}
		s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet[:])
	}
}

// DestroyEveryChat528D60 is the native-width form of GAME.EXE 00528D60.
// The original sends MSG_CHAT_KILL with the reserved 0xDEAD object code to
// every connected player unit. Iterating Player values avoids the 32-bit
// PlayerUpdateData and Player pointer walk used by the legacy routine.
func (s *Server) DestroyEveryChat528D60() {
	buf := clearChatPacket528D60()
	for _, pl := range s.Players.List() {
		if pl.PlayerUnit == nil {
			continue
		}
		s.NetList.AddToMsgListCli(pl.PlayerIndex(), netlist.Kind1, buf[:])
	}
}

func (s *Server) SendQuestSaveTransferStatus_4DCF80(playerIndex ntype.PlayerInd, status byte) {
	packet := [questwire.SaveTransferSize]byte{byte(netmsg.MSG_GAUNTLET), questwire.SaveTransferStatus, status}
	s.QueueSequencedImportantPacket_4E5390(int(playerIndex), packet[:], nil, 0)
}

func (s *Server) NetSendServerQuit() {
	var buf [1]byte
	buf[0] = byte(netmsg.MSG_SERVER_QUIT)
	s.QueueUnsequencedImportantPacket_4E5420(ImportantExcludeRecipient|HostPlayerIndex, buf[:1], nil, 1)
}

func (s *Server) SendGameBallStatus_4D95F0(recipient int32, ballState uint8, carrierNetCode uint16) int32 {
	packet := EncodeGameBallStatusPacket_4D95F0(ballState, carrierNetCode)
	return int32(s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}

func (s *Server) SendTeamFlagStatus_4D95A0(
	recipient int32,
	teamID, flagState, flagMaterialIndex uint8,
	carrierNetCode uint16,
) int32 {
	packet := EncodeTeamFlagStatusPacket_4D95A0(teamID, flagState, flagMaterialIndex, carrierNetCode)
	return int32(s.QueueSequencedImportantPacket_4E5390(int(recipient), packet[:], nil, 1))
}

// SendObjectOutOfSight_528A60 uses opcode 0x32 at PE32 file offset 0x128A60.
func (s *Server) SendObjectOutOfSight_528A60(recipientIndex int, worldObject *Object) int {
	packet := visibilityPacket528A60(netmsg.MSG_OBJECT_OUT_OF_SIGHT, uint16(s.GetUnitNetCode(worldObject)))
	return s.QueueUnsequencedImportantPacket_4E5420(recipientIndex, packet[:], nil, 1)
}

// SendObjectInShadows_528A90 uses opcode 0x33 at PE32 file offset 0x128A90.
func (s *Server) SendObjectInShadows_528A90(recipientIndex int, worldObject *Object) int {
	packet := visibilityPacket528A60(netmsg.MSG_OBJECT_IN_SHADOWS, uint16(s.GetUnitNetCode(worldObject)))
	return s.QueueUnsequencedImportantPacket_4E5420(recipientIndex, packet[:], nil, 1)
}

// SendDestroyedWall_4DF0A0 queues the original wall packet at PE32 offset 0x0DF0A0.
func (s *Server) SendDestroyedWall_4DF0A0(wallTile *Wall, recipient int) {
	wallTile.WallSendDestroyedNative4DF0A0(int32(recipient), SecretWallPacketRuntime4DF120{
		FirstUnit: s.Players.FirstUnit,
		NextUnit:  s.NextPlayerUnit4DA7F0,
		Send:      s.QueueUnsequencedImportantPacket_4E5420,
	})
}

func (s *Server) SendVoteActive_507190(recipient int, visibility byte) int {
	packet := EncodeVoteIndicatorPacket_507190(visibility)
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet[:], nil, 1)
}

func (s *Server) SendQuestDoorUnlock_4D6A20(recipient int, door *Object) int {
	var buf [4]byte
	buf[0] = byte(netmsg.MSG_GAUNTLET)
	buf[1] = 15
	binary.LittleEndian.PutUint16(buf[2:], uint16(door.Extent))
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, buf[:4], nil, 1)
}

func (s *Server) SendQuestSilverKeySharing_4D7280(recipient int, enabled bool) int {
	var status byte
	if enabled {
		status = 1
	}
	return s.SendQuestSilverKeySharingStatus_4D7280(recipient, status)
}

// EncodeQuestSilverKeySharingPacket_4D7280 preserves the low byte of the stored status.
func EncodeQuestSilverKeySharingPacket_4D7280(status byte) [3]byte {
	return [3]byte{byte(netmsg.MSG_GAUNTLET), 24, status}
}

func (s *Server) SendQuestSilverKeySharingStatus_4D7280(recipient int, status byte) int {
	packet := EncodeQuestSilverKeySharingPacket_4D7280(status)
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet[:], nil, 1)
}

type effectViewport523030 struct {
	left, top, right, bottom float64
}

func effectViewportForPlayer523030(unit *Object, player *Player) effectViewport523030 {
	center := unit.WorldPosition
	if player.StatusFlags&3 != 0 && player.CameraFollowTarget != nil {
		center = player.CameraFollowTarget.WorldPosition
	}
	x, y := float64(center.X), float64(center.Y)
	halfWidth, halfHeight := float64(player.ViewportHalfWidth), float64(player.ViewportHalfHeight)
	const margin = 50 // GAME.EXE 00583A88.
	left := legacycrt.Add53TowardZero(legacycrt.Add53TowardZero(x, -halfWidth), -margin)
	top := legacycrt.Add53TowardZero(legacycrt.Add53TowardZero(y, -halfHeight), -margin)
	// Both original filters retain the right boundary on the x87 stack.
	right := legacycrt.Add53TowardZero(legacycrt.Add53TowardZero(x, halfWidth), margin)
	bottom := legacycrt.Add53TowardZero(legacycrt.Add53TowardZero(y, halfHeight), margin)
	return effectViewport523030{
		left:   float64(legacycrt.Float32TowardZero(left)),
		top:    float64(legacycrt.Float32TowardZero(top)),
		right:  right,
		bottom: float64(legacycrt.Float32TowardZero(bottom)),
	}
}

func (s *Server) QueuePointFXForVisiblePlayers_523030(effectPosition types.Pointf, packet []byte) {
	x, y := float64(effectPosition.X), float64(effectPosition.Y)
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.Players.NextUnit(unit) {
		player := unit.UpdateDataPlayer().Player
		view := effectViewportForPlayer523030(unit, player)
		if x > view.left && x < view.right && y > view.top && y < view.bottom {
			s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet)
		}
	}
}

func (s *Server) SendPointFX_522FF0(opcode netmsg.Op, effectPosition types.Pointf) {
	var packet [5]byte
	packet[0] = byte(opcode)
	binary.LittleEndian.PutUint16(packet[1:], uint16(X87TruncateSignedDWORD419A70(effectPosition.X)))
	binary.LittleEndian.PutUint16(packet[3:], uint16(X87TruncateSignedDWORD419A70(effectPosition.Y)))
	s.QueuePointFXForVisiblePlayers_523030(effectPosition, packet[:5])
}

func (s *Server) SendSparkExplosionFX_5231B0(effectPosition types.Pointf, strength byte) {
	var packet [6]byte
	packet[0] = byte(netmsg.MSG_FX_SPARK_EXPLOSION)
	binary.LittleEndian.PutUint16(packet[1:], uint16(X87TruncateSignedDWORD419A70(effectPosition.X)))
	binary.LittleEndian.PutUint16(packet[3:], uint16(X87TruncateSignedDWORD419A70(effectPosition.Y)))
	packet[5] = strength
	s.QueuePointFXForVisiblePlayers_523030(effectPosition, packet[:6])
}

func (s *Server) SendGreenBoltFX_523790(from, to image.Point, duration int) {
	var packet [11]byte
	packet[0] = byte(netmsg.MSG_FX_GREEN_BOLT)
	binary.LittleEndian.PutUint16(packet[1:], uint16(from.X))
	binary.LittleEndian.PutUint16(packet[3:], uint16(from.Y))
	binary.LittleEndian.PutUint16(packet[5:], uint16(to.X))
	binary.LittleEndian.PutUint16(packet[7:], uint16(to.Y))
	binary.LittleEndian.PutUint16(packet[9:], uint16(duration))
	midpoint := types.Pointf{
		X: greenBoltMidpointAxis_523790(int32(from.X), int32(to.X)),
		Y: greenBoltMidpointAxis_523790(int32(from.Y), int32(to.Y)),
	}
	s.QueuePointFXForVisiblePlayers_523030(midpoint, packet[:11])
}

func greenBoltMidpointAxis_523790(from, to int32) float32 {
	// GAME.EXE 005237A3 wraps the difference as a signed DWORD. The FPU
	// keeps the half-difference and sum until the final binary32 store.
	delta := to - from
	return legacycrt.Float32TowardZero(float64(from) + float64(delta)*0.5)
}

func VampirismFXPacket523270(fx netmsg.Op, p1, p2 image.Point, amount uint16) [11]byte {
	var buf [11]byte
	buf[0] = byte(fx)
	binary.LittleEndian.PutUint16(buf[1:], uint16(p1.X))
	binary.LittleEndian.PutUint16(buf[3:], uint16(p1.Y))
	binary.LittleEndian.PutUint16(buf[5:], uint16(p2.X))
	binary.LittleEndian.PutUint16(buf[7:], uint16(p2.Y))
	binary.LittleEndian.PutUint16(buf[9:], amount)
	return buf
}

func (s *Server) SendVampirismFX_523270(opcode netmsg.Op, from, to image.Point, amount int) {
	packet := VampirismFXPacket523270(opcode, from, to, uint16(amount))
	effectPosition := types.Pointf{
		X: float32(to.X),
		Y: float32(to.Y),
	}
	s.QueuePointFXForVisiblePlayers_523030(effectPosition, packet[:11])
}

func (s *Server) SendRayFX_5232F0(opcode netmsg.Op, from, to image.Point) {
	var packet [9]byte
	packet[0] = byte(opcode)
	binary.LittleEndian.PutUint16(packet[1:], uint16(from.X))
	binary.LittleEndian.PutUint16(packet[3:], uint16(from.Y))
	binary.LittleEndian.PutUint16(packet[5:], uint16(to.X))
	binary.LittleEndian.PutUint16(packet[7:], uint16(to.Y))
	s.QueueRayFXForVisiblePlayers_523340(from, to, packet[:9])
}

func (view effectViewport523030) rayOutcode523340(x, y float64) uint8 {
	var code uint8
	if !(x >= view.left) {
		code = 4
	} else if x > view.right {
		code = 8
	}
	if !(y >= view.top) {
		code |= 1
	} else if y > view.bottom {
		code |= 2
	}
	return code
}

func (s *Server) QueueRayFXForVisiblePlayers_523340(from, to image.Point, packet []byte) {
	fromX, fromY := float64(from.X), float64(from.Y)
	toX, toY := float64(to.X), float64(to.Y)
	rayLeft, rayRight := min(fromX, toX), max(fromX, toX)
	rayTop, rayBottom := min(fromY, toY), max(fromY, toY)
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.Players.NextUnit(unit) {
		player := unit.UpdateDataPlayer().Player
		view := effectViewportForPlayer523030(unit, player)
		if view.rayOutcode523340(fromX, fromY)&view.rayOutcode523340(toX, toY) == 0 &&
			rayLeft <= view.right && rayRight >= view.left && rayTop <= view.bottom && rayBottom >= view.top {
			s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, packet)
		}
	}
}

func (s *Server) NetSendFxJiggle(ind ntype.PlayerInd, dy int8) {
	s.QueueCameraShake_4D90E0(ind, dy)
}

func (s *Server) NetQueueFxJiggle(ind ntype.PlayerInd, dy int8) bool {
	return s.QueueCameraShake_4D90E0(ind, dy)
}

// QueueCameraShake_4D90E0 appends the original screen-shake packet.
func (s *Server) QueueCameraShake_4D90E0(ind ntype.PlayerInd, dy int8) bool {
	packet := [2]byte{byte(netmsg.MSG_FX_JIGGLE), byte(dy)}
	return s.NetList.AddToMsgListCli(ind, netlist.Kind1, packet[:])
}

func (s *Server) Nox_xxx_earthquakeSend_4D9110(pos types.Pointf, jiggle int) {
	for it := s.Players.FirstUnit(); it != nil; it = s.Players.NextUnit(it) {
		s.sendEarthquake4D9110(it.UpdateDataPlayer().Player, pos, jiggle)
	}
}

// EarthquakeFromNative4D9110 follows the native player iterator and reads the
// source position for each recipient.
func (s *Server) EarthquakeFromNative4D9110(pos *types.Pointf, jiggle int32) {
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		update := (*PlayerUpdateData)(unit.UpdateData)
		s.sendEarthquake4D9110(update.Player, *pos, int(jiggle))
	}
}

func (s *Server) sendEarthquake4D9110(player *Player, center types.Pointf, strength int) {
	// GAME.EXE keeps the coordinate deltas and the scaled distance in x87
	// registers. FCOM tests C0, so an unordered distance reaches truncation.
	dx := logicRandomFloatAddChop53_416030(float64(center.X), -float64(player.ViewCenterPos.X))
	dy := logicRandomFloatAddChop53_416030(float64(center.Y), -float64(player.ViewCenterPos.Y))
	xSquared := logicRandomFloatMulChop53_416030(dx, dx)
	ySquared := logicRandomFloatMulChop53_416030(dy, dy)
	squared := logicRandomFloatAddChop53_416030(xSquared, ySquared)
	if squared >= 90000 {
		return
	}
	const distanceScale = float32(0x1.74d3b8p-17)
	scaled := logicRandomFloatMulChop53_416030(squared, float64(distanceScale))
	falloff := logicRandomFloatAddChop53_416030(1, -scaled)
	amount := logicRandomFloatMulChop53_416030(falloff, float64(strength))
	s.NetSendFxJiggle(player.PlayerIndex(), int8(x87TruncSignedQwordLow566DCC(amount)))
}

func classStatsToNet(stats ClassStats) noxnet.MsgStatMult {
	return noxnet.MsgStatMult{
		Health:   stats.Health,
		Mana:     stats.Mana,
		Strength: stats.Strength,
		Speed:    stats.Speed,
	}
}

func (s *Server) NetWriteClassStats(pind ntype.PlayerInd, stats ClassStats) int {
	msg := classStatsToNet(stats)
	return s.QueueUnsequencedImportantMessage(int(pind), &msg, nil, 1)
}

// SendPlayerStatMultipliers_4D9C20 sends the four class multipliers.
// GAME.EXE PE32 file offset 0xD9C20.
func (s *Server) SendPlayerStatMultipliers_4D9C20(playerUnit *Object) int {
	if playerUnit == nil {
		return 0
	}
	update := playerUnit.PlayerSlotUpdateData()
	playerClass := update.Player.info.PlayerClass()
	stats := s.Players.ClassStatsMult(playerClass)
	if stats == nil {
		// The original class dispatch leaves the byte value minus 2 in EAX.
		return int(playerClass) - int(player.Conjurer)
	}
	return s.NetWriteClassStats(ntype.PlayerInd(update.Player.PlayerInd), *stats)
}

// Deprecated: Use SendPlayerStatMultipliers_4D9C20.
func (s *Server) NetStatsMultiplier(playerUnit *Object) int {
	return s.SendPlayerStatMultipliers_4D9C20(playerUnit)
}
func (s *Server) Nox_xxx_netCreatureCmd_4D7EE0(player ntype.PlayerInd, orderType byte) int {
	var buf [2]byte
	buf[0] = byte(netmsg.MSG_REPORT_CREATURE_CMD)
	buf[1] = orderType
	return s.QueueSequencedImportantPacket_4E5390(int(player), buf[:2], nil, 1)
}
func (s *Server) Nox_xxx_orderUnitLocal_500C70(owner ntype.PlayerInd, orderType uint32) int {
	return localUnitOrder500C70(owner, orderType, localUnitOrderHooks500C70[*Player]{
		playerByIndex: s.Players.ByInd,
		storeOrder: func(player *Player, order uint32) {
			player.SummonOrderAll = order
		},
		sendCreatureCommand: s.Nox_xxx_netCreatureCmd_4D7EE0,
	})
}
func playerCampingMarkerPacket(unit *Object, markerAction byte) [7]byte {
	var packet [7]byte
	packet[0] = byte(netmsg.MSG_INTERESTING_ID)
	binary.LittleEndian.PutUint16(packet[1:], uint16(ObjectNetCode(unit)))
	binary.LittleEndian.PutUint16(packet[3:], unit.TypeInd)
	packet[5] = markerAction
	packet[6] = ntype.MinimapMarkerCamping
	return packet
}

func (s *Server) ShowCampingMarker_4D7B60(unit *Object) {
	packet := playerCampingMarkerPacket(unit, ntype.MinimapMarkerAdd)
	for it := s.Players.FirstUnit(); it != nil; it = s.questNextPlayerUnit4DA7F0(it) {
		s.QueueUnsequencedImportantPacket_4E5420(it.UpdateDataPlayer().Player.Index(), packet[:], nil, 1)
	}
}

func (s *Server) HideCampingMarker_4D7BE0(unit *Object) {
	packet := playerCampingMarkerPacket(unit, ntype.MinimapMarkerRemove)
	for it := s.Players.FirstUnit(); it != nil; it = s.questNextPlayerUnit4DA7F0(it) {
		s.QueueUnsequencedImportantPacket_4E5420(it.UpdateDataPlayer().Player.Index(), packet[:], nil, 1)
	}
}

func (s *Server) SendIncomingCampingMarkers4DE270(player *Player) int {
	result := 0
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		if unit.NetCode != player.NetCodeVal && unit.UpdateDataPlayer().IsCamping != 0 {
			packet := playerCampingMarkerPacket(unit, ntype.MinimapMarkerAdd)
			result = s.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
		}
	}
	return result
}

// ResetPlayerCamping_4D7E50 clears the movement sample at PE32 offsets
// +0xF8 and +0xFC and refreshes the camp timer and marker at +0x100 and +0x104.
func (s *Server) ResetPlayerCamping_4D7E50(unit *Object) {
	if !unit.Class().Has(object.ClassPlayer) {
		return
	}
	update := unit.UpdateDataPlayer()
	update.CampPreviousXBits = 0
	update.CampPreviousYBits = 0
	update.CampStationaryFrame = s.Frame()
	if update.IsCamping != 0 {
		s.HideCampingMarker_4D7BE0(unit)
	}
	update.IsCamping = 0
}

func (s *Server) ResetAllPlayerCamping_4D7EA0() {
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		s.ResetPlayerCamping_4D7E50(unit)
	}
}

func (s *Server) ReportObjectPoison_4D7F40(recipient, poisonedObject *Object, poisonState int8) int {
	update := recipient.UpdateDataPlayer()
	var buf [4]byte
	buf[0] = byte(netmsg.MSG_REPORT_OBJECT_POISON)
	binary.LittleEndian.PutUint16(buf[1:], uint16(s.GetUnitNetCode(poisonedObject)))
	buf[3] = uint8(poisonState)
	return s.QueueUnsequencedImportantPacket_4E5420(int(update.Player.PlayerInd), buf[:4], nil, 1)
}

func (s *Server) NetReportExperience(recipient *Object) {
	s.ReportPlayerExperience_4D81A0(recipient)
}

// ReportPlayerExperience_4D81A0 queues the original player experience packet.
func (s *Server) ReportPlayerExperience_4D81A0(recipient *Object) {
	if !recipient.Class().Has(object.ClassPlayer) {
		return
	}
	var packet [5]byte
	packet[0] = byte(netmsg.MSG_REPORT_EXPERIENCE)
	experienceWord := x87TruncSignedQwordLow566DCC(float64(recipient.Experience))
	update := recipient.UpdateDataPlayer()
	binary.LittleEndian.PutUint32(packet[1:], uint32(experienceWord))
	s.QueueUnsequencedImportantPacket_4E5420(int(update.Player.PlayerInd), packet[:], nil, 1)
}
func (s *Server) NetReportAnimFrame_4D81F0(recipient int, obj *Object) int {
	var buf [7]byte
	buf[0] = byte(netmsg.MSG_REPORT_ANIMATION_FRAME)
	binary.LittleEndian.PutUint16(buf[1:], uint16(s.GetUnitNetCode(obj)))
	binary.LittleEndian.PutUint32(buf[3:], obj.SyncAnimFrame)
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, buf[:7], nil, 1)
}
func (s *Server) NetReportXStatus_4D8230(recipient int, obj *Object) int {
	var packet [7]byte
	packet[0] = byte(netmsg.MSG_REPORT_X_STATUS)
	binary.LittleEndian.PutUint16(packet[1:], uint16(s.GetUnitNetCode(obj)))
	binary.LittleEndian.PutUint32(packet[3:], obj.XStatusFlags)
	return s.QueueUnsequencedImportantPacket_4E5420(recipient, packet[:7], nil, 1)
}
