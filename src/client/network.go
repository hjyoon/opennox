package client

import (
	"errors"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/noxnet/netxfer"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

var (
	ErrLobbyNoSocket = errors.New("no broadcast socket")
)

type CurPlayerInfo struct {
	Connected bool
	Class     player.Class
}

func classStatsFromNet(p noxnet.MsgStatMult) server.ClassStats {
	return server.ClassStats{
		Health:   p.Health,
		Mana:     p.Mana,
		Strength: p.Strength,
		Speed:    p.Speed,
	}
}

// SendClientMapReady_43C9F0 reports the completed map load. GAME.EXE PE32 file offset 0x3C9F0.
func (c *Client) SendClientMapReady_43C9F0() int {
	ready := [...]byte{byte(netmsg.MSG_CLIENT_READY)}
	c.Conn.SendReliable(ready[:])
	return 1
}

// Deprecated: Use SendClientMapReady_43C9F0.
func (c *Client) Nox_xxx_netSendClientReady_43C9F0() int {
	return c.SendClientMapReady_43C9F0()
}

// SendMapDownloadKeepAlive_43CA20 flushes the map wait keep-alive.
// GAME.EXE PE32 file offset 0x3CA20.
func (c *Client) SendMapDownloadKeepAlive_43CA20() int {
	packet := [...]byte{byte(netmsg.MSG_KEEP_ALIVE)}
	c.Conn.SendUnreliable(packet[:], true)
	return 1
}

// RequestMapDownload_43CA50 requests the current map over reliable UDP.
// GAME.EXE PE32 file offset 0x3CA50.
func (c *Client) RequestMapDownload_43CA50() int {
	request := [...]byte{byte(netmsg.MSG_REQUEST_MAP)}
	c.Conn.SendReliable(request[:])
	return 1
}

// AcknowledgeMapDownload_43CA80 acknowledges receipt of the archive.
// GAME.EXE PE32 file offset 0x3CA80.
func (c *Client) AcknowledgeMapDownload_43CA80() int {
	confirmation := [...]byte{byte(netmsg.MSG_RECEIVED_MAP)}
	c.Conn.SendReliable(confirmation[:])
	return 1
}

// SendMapDownloadCancellation_43CAB0 notifies the host, then clears the
// outgoing game queue after its acknowledgment.
// GAME.EXE PE32 file offset 0x3CAB0.
func (c *Client) SendMapDownloadCancellation_43CAB0() int {
	if !c.sendClientNoticeAndWait(netmsg.MSG_CANCEL_MAP) {
		return 0
	}
	c.Server.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	return 1
}

// SendClientEntry_43CB00 reports entry into the game. GAME.EXE PE32 file offset 0x3CB00.
func (c *Client) SendClientEntry_43CB00() int {
	if !c.sendClientNoticeAndWait(netmsg.MSG_INCOMING_CLIENT) {
		return 0
	}
	c.Server.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	return 1
}

// SendClientDeparture_43CB50 drains incoming packets after the host
// acknowledges departure. GAME.EXE PE32 file offset 0x3CB50.
func (c *Client) SendClientDeparture_43CB50() int {
	if !c.sendClientNoticeAndWait(netmsg.MSG_OUTGOING_CLIENT) {
		return 0
	}
	c.Conn.RecvLoop(true)
	c.Server.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	return 1
}

func (c *Client) sendClientNoticeAndWait(op netmsg.Op) bool {
	packet := [...]byte{byte(op)}
	sequence, _ := c.Conn.SendReliable(packet[:])
	return c.Conn.WaitServerResponse(sequence, 20, netstr.RecvNoHooks|netstr.RecvJustOne) == 0
}

// Deprecated: Use SendMapDownloadKeepAlive_43CA20.
func (c *Client) Nox_xxx_netKeepAliveSocket_43CA20() int {
	return c.SendMapDownloadKeepAlive_43CA20()
}

// Deprecated: Use RequestMapDownload_43CA50.
func (c *Client) Nox_xxx_netRequestMap_43CA50() int {
	return c.RequestMapDownload_43CA50()
}

// Deprecated: Use AcknowledgeMapDownload_43CA80.
func (c *Client) Nox_xxx_netMapReceived_43CA80() int {
	return c.AcknowledgeMapDownload_43CA80()
}

// Deprecated: Use SendMapDownloadCancellation_43CAB0.
func (c *Client) Nox_xxx_cliSendCancelMap_43CAB0() int {
	return c.SendMapDownloadCancellation_43CAB0()
}

// Deprecated: Use SendClientEntry_43CB00.
func (c *Client) Nox_xxx_netSendIncomingClient_43CB00() int {
	return c.SendClientEntry_43CB00()
}

// Deprecated: Use SendClientDeparture_43CB50.
func (c *Client) Nox_xxx_cliSendOutgoingClient_43CB50() int {
	return c.SendClientDeparture_43CB50()
}

func (c *Client) OnClientPacketOpSub(pli ntype.PlayerInd, op netmsg.Op, data []byte, localFrame *uint32, localFrame16 *uint16, cur CurPlayerInfo) (int, bool, error) {
	switch op {
	case netmsg.MSG_SERVER_CLOSE_ACK:
		return 1, true, nil
	case netmsg.MSG_STAT_MULTIPLIERS:
		var p noxnet.MsgStatMult
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, err
		}
		c.Server.OnClassStats(cur.Class, classStatsFromNet(p))
		return 1 + n, true, nil
	case netmsg.MSG_DESTROY_WALL:
		var p noxnet.MsgWallDestroy
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, err
		}
		if cur.Connected && !noxflags.HasGame(noxflags.GameHost) {
			c.Server.Walls.BreakByID(p.ID)
		}
		return 1 + n, true, nil
	case netmsg.MSG_FX_JIGGLE:
		var p noxnet.MsgFxJiggle
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, err
		}
		if cur.Connected {
			c.Viewport().CameraShakeY = int(p.Val) / 3
		}
		return 1 + n, true, nil
	case netmsg.MSG_XFER_MSG:
		var p netxfer.MsgXfer
		n, err := p.Decode(data[1:])
		if err != nil {
			return 0, false, err
		}
		c.Server.NetXfer.Handle(server.XferConn{c.Conn}, c.Server.FrameTS(), p.Msg)
		return 1 + n, true, nil
	}
	return 0, false, nil
}
