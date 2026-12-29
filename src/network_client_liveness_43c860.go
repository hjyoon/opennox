package opennox

import (
	"encoding/binary"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/netlib"
)

const (
	serverPingReportSize           = 1 + 4  // GAME.EXE 0043C89F reads the 32-bit report after the opcode.
	clientPingProbeIntervalMillis  = 2_000  // GAME.EXE 0043CD79.
	disconnectIndicatorDelayMillis = 2_000  // GAME.EXE 0043CE09.
	disconnectDialogDelayMillis    = 20_000 // GAME.EXE 0043CE6A and 0043CE95.
)

type clientConnectionLiveness struct {
	disconnectIndicatorActive_69B7EC  bool   // GAME.EXE 0043CE1B sets the icon's latch.
	disconnectDialogActive_69B7F0     bool   // GAME.EXE 0043CF83 sets the dialog's latch.
	lastServerDatagramTick_69B7F8     uint64 // GAME.EXE 0043C8B3 and 0043C8C0 store the receive tick.
	lastClientPingProbeTick_69B800    uint64 // GAME.EXE 0043CD85 and 0043CD92 store the last probe timer tick.
	disconnectDialogDelayStart_69B808 uint64 // GAME.EXE 0043CE32 and 0043CF47 start the dialog delay.
}

func nox_client_isConnected() bool {
	return legacy.ClientConnectionWord_43C700() != 0
}

func (c *Client) ownsConnectionWord() bool {
	return c != nil && c.srv != nil && c != noxClient
}

func (c *Client) isConnected_43C700() bool {
	if c.ownsConnectionWord() {
		return c.connectionWord_69B828 != 0
	}
	return nox_client_isConnected()
}

func (c *Client) setClientConnected_43C720(connected bool) {
	callerName := caller(1)
	if connected {
		gameLog.Printf("client connected: %s", callerName)
	} else {
		gameLog.Printf("client not connected: %s", callerName)
	}
	word := uint32(bool2int(connected))
	if c.ownsConnectionWord() {
		previous := c.connectionWord_69B828
		c.connectionWord_69B828 = word
		if word == 0 && previous != 0 && c.srv.Server != nil {
			c.srv.ClientSettings.Acquired_62F18C = 0
		}
		return
	}
	legacy.SetClientConnectionWord_43C720(word)
}

// receiveServerStreamDatagram_43C860 handles the stream's receive callback.
// GAME.EXE PE32 file offset 0x3C860.
func (c *Client) receiveServerStreamDatagram_43C860(_ netlib.StreamID, datagram []byte) int {
	if len(datagram) == 0 {
		return 0
	}
	opcode := netmsg.Op(datagram[0])
	if opcode == netmsg.MSG_PING && len(datagram) < serverPingReportSize {
		return 0
	}
	c.networkDiagnostics.lastServerDatagramBytes_69B7F4 = len(datagram)
	switch {
	case opcode >= netmsg.MSG_TIMESTAMP:
		c.receiveClientDatagram_48EA70(server.HostPlayerIndex, datagram)
		if c.isConnected_43C700() {
			c.receivedSequences.Dispatch_48D660(c.receiveClientDatagram_48EA70)
		}
	case opcode == netmsg.MSG_SERVER_CLOSE_ACK:
		finishShutdown_446380()
	case opcode == netmsg.MSG_PING:
		roundTripMillis := binary.LittleEndian.Uint32(datagram[1:])
		c.networkDiagnostics.clientRoundTripTime_85298C = time.Duration(roundTripMillis) * time.Millisecond
	}
	liveness := &c.connectionLiveness
	liveness.lastServerDatagramTick_69B7F8 = platformTicks()
	if c != noxClient {
		return 1
	}
	if liveness.disconnectIndicatorActive_69B7EC {
		legacy.ShowDisconnectIndicator_4AB4A0(0)
		liveness.disconnectIndicatorActive_69B7EC = false
	}
	if liveness.disconnectDialogActive_69B7F0 {
		c.dismissClientDisconnectDialog_43CF40()
	}
	return 1
}

// pollClientDisconnectState_43CDD8 advances the warning and dialog timers after
// network processing. GAME.EXE PE32 file offset 0x3CDD8.
func (c *Client) pollClientDisconnectState_43CDD8() {
	liveness := &c.connectionLiveness
	if c != noxClient || liveness.lastServerDatagramTick_69B7F8 == 0 {
		return
	}
	if platformTicks()-liveness.lastServerDatagramTick_69B7F8 > disconnectIndicatorDelayMillis && !liveness.disconnectIndicatorActive_69B7EC {
		liveness.disconnectIndicatorActive_69B7EC = true
		legacy.ShowDisconnectIndicator_4AB4A0(1)
		liveness.disconnectDialogDelayStart_69B808 = platformTicks()
	}
	if liveness.lastServerDatagramTick_69B7F8 == 0 ||
		platformTicks()-liveness.lastServerDatagramTick_69B7F8 <= disconnectDialogDelayMillis ||
		liveness.disconnectDialogActive_69B7F0 {
		return
	}
	if platformTicks()-liveness.disconnectDialogDelayStart_69B808 > disconnectDialogDelayMillis {
		c.openClientDisconnectDialog_43CF70()
	}
}

// clientConnectionResponsive_43C6E0 checks the icon and dialog latches.
// GAME.EXE PE32 file offset 0x3C6E0.
func clientConnectionResponsive_43C6E0() int {
	if noxClient == nil {
		return 1
	}
	liveness := &noxClient.connectionLiveness
	return bool2int(!liveness.disconnectIndicatorActive_69B7EC && !liveness.disconnectDialogActive_69B7F0)
}

// dismissClientDisconnectDialog_43CF40 restarts the delay after Wait or packet
// receipt. GAME.EXE PE32 file offset 0x3CF40.
func (c *Client) dismissClientDisconnectDialog_43CF40() {
	c.connectionLiveness.disconnectDialogDelayStart_69B808 = platformTicks()
	c.connectionLiveness.disconnectDialogActive_69B7F0 = false
	legacy.ShowDisconnectDialog_4AB4D0(0)
}

// openClientDisconnectDialog_43CF70 opens the dialog and requests a full
// timestamp for an existing local player. GAME.EXE PE32 file offset 0x3CF70.
func (c *Client) openClientDisconnectDialog_43CF70() {
	if c.connectionLiveness.disconnectDialogActive_69B7F0 {
		return
	}
	legacy.ShowDisconnectDialog_4AB4D0(1)
	c.connectionLiveness.disconnectDialogActive_69B7F0 = true
	c.requestLocalPlayerFullTimestamp_43CFA0()
}

func (c *Client) requestLocalPlayerFullTimestamp_43CFA0() {
	if localPlayer := c.currentPlayer_853BB0(); localPlayer != nil {
		c.srv.NeedPlayerStatus4174F0(localPlayer, server.PlayerStatusFullTimestampPending)
		request := [...]byte{byte(netmsg.MSG_NEED_TIMESTAMP)}
		c.srv.ImportantPackets().QueueClientPacket_4E53C0(server.HostPlayerIndex, request[:], nil, 1)
	}
}
