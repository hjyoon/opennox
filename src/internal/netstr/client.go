package netstr

import (
	"encoding"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
)

type Client struct {
	*Conn
}

// StartQueuedWrites moves socket writes off the game loop once a joined client
// is playing. The handshake uses synchronous writes.
func (ns *Client) StartQueuedWrites() {
	if ns == nil || ns.Conn == nil || ns.pc == nil || ns.id <= 0 || ns.udpSend != nil {
		return
	}
	ns.udpSend = newUDPSender(ns.pc, ns.g.Log, ns.g.Debug)
}

func (g *Streams) NewClient(narg *Options) (*Client, error) {
	g.reset()
	if narg == nil {
		return nil, NewConnectErr(-2, errors.New("empty options"))
	}
	ns := g.newStream(0, narg)
	if ns == nil {
		return nil, NewConnectErr(-8, errors.New("no more slots for net structs"))
	}
	return &Client{ns}, nil
}

func (ns *Client) Dial(host string, port int, cport int, opts encoding.BinaryMarshaler) error {
	if !ns.hasRegisteredStream() {
		return NewConnectErr(-3, errors.New("no net struct"))
	}
	if ns.g.Debug {
		ns.g.Log.Println("NET_CONNECT", host, port)
	}
	if len(host) == 0 {
		return NewConnectErr(-4, errors.New("empty hostname"))
	}
	if port < 1024 || port > 0x10000 {
		return NewConnectErr(-15, errors.New("invalid port"))
	}
	var ip netip.Addr
	if host[0] < '0' || host[0] > '9' {
		list, err := net.LookupIP(host)
		if err != nil || len(list) == 0 {
			Log.Printf("error: cannot find ip for a host %q: %v", host, err)

			return NewConnectErr(-4, err)
		}
		for _, candidate := range list {
			if ipv4 := candidate.To4(); ipv4 != nil {
				ip, _ = netip.AddrFromSlice(ipv4)
				break
			}
		}
		if !ip.IsValid() {
			return NewConnectErr(-4, fmt.Errorf("host %q has no IPv4 address", host))
		}
	} else {
		var err error
		ip, err = netip.ParseAddr(host)
		if err != nil {
			Log.Printf("error: cannot parse host %q: %v", host, err)
			return NewConnectErr(-4, err)
		}
	}
	addr := netip.AddrPortFrom(ip, uint16(port))
	ns.setAddr(addr)

	for {
		sock, err := listen(ns.g.Log, netip.AddrPortFrom(netip.IPv4Unspecified(), uint16(cport)))
		if err == nil {
			ns.pc = sock
			break
		} else if !ErrIsInUse(err) {
			return NewConnectErr(-1, err)
		}
		cport++
	}
	ns.g.Responded = false
	ns.playerInputLayout = player.InputWireWestwood
	var request [1 + len(extendedPlayerInputTag)]byte
	request[0] = byte(netmsg.MSG_SERVER_CONNECT)
	connectRequest := request[:1]
	if ns.extendedPlayerInput {
		connectRequest = append(connectRequest, extendedPlayerInputTag...)
	}
	seq, err := ns.SendReliable(connectRequest)
	if err != nil {
		return fmt.Errorf("cannot send data: %w", err)
	}

	// GAME.EXE 00554937 uses the same response wait as the map and session messages.
	if code := ns.WaitServerResponse(seq, 60, RecvNoHooks|RecvJustOne); code != 0 {
		return NewConnectErr(code, errors.New("timeout"))
	}

	// GAME.EXE 005549C6 returns the signed stream status to the connection dialog.
	if ns.id < 0 {
		return NewConnectErr(ns.id, errors.New("server refused connection"))
	}
	if !ns.handle().Valid() {
		return NewConnectErr(-1, errors.New("invalid net struct id"))
	}
	if ns.g.Responded {
		data, err := opts.MarshalBinary()
		if err != nil {
			return err
		}
		buf := make([]byte, 3+len(data))
		buf[0] = byte(netmsg.MSG_ACCEPTED)
		buf[1] = ns.data2hdr()[1]
		buf[2] = byte(netmsg.MSG_CLIENT_ACCEPT)
		if len(data) > 0 {
			copy(buf[3:], data)
		}
		_, _ = ns.SendReliable(buf)
	}

	return nil
}

// WaitForInitialMap_43CFF0 receives the first map announcement after the
// stream handshake. GAME.EXE PE32 file offset 0x3CFF0.
func (ns *Client) WaitForInitialMap_43CFF0(flushOutgoing func(), mapAnnounced func() bool) error {
	const mapWaitLimit = 10 * time.Second
	const mapPollInterval = 5 * time.Millisecond
	deadline := ns.g.Now() + mapWaitLimit
	if ns.g.Debug {
		ns.g.Log.Println("waiting for initial map announcement", deadline)
	}
	for {
		ns.recvLoop(RecvCanRead)
		flushOutgoing()
		ns.g.MaybeSendReliable()
		if mapAnnounced() {
			return nil
		}

		remaining := deadline - ns.g.Now()
		if remaining <= 0 {
			break
		}
		// Keep the Go poll delay to avoid spinning and to advance the headless clock.
		ns.g.Sleep(min(mapPollInterval, remaining))
		if ns.g.Now() >= deadline {
			break
		}
	}
	return NewConnectErr(-19, errors.New("initial map announcement timeout"))
}

func (ns *Client) hasRegisteredStream() bool {
	return ns != nil && ns.Conn.isRegistered()
}

// WaitServerResponse follows GAME.EXE 005525B0 (PE32 0x1525B0).
func (ns *Client) WaitServerResponse(sequence int, tries int, flags RecvFlags) int {
	if !ns.hasRegisteredStream() {
		return -3
	}
	if ns.g.Debug {
		ns.g.Log.Printf("WaitServerResponse_5525B0: %d, %d, %d\n", sequence, tries, flags)
	}

	// The original compares signed sequence bytes and checks the poll limit after sleeping.
	target := int8(sequence)
	pollLimit := int32(tries) * 20
	for poll := int32(1); ns.seqRecv < target; poll++ {
		ns.g.Sleep(50 * time.Millisecond)
		if poll > pollLimit {
			return -23
		}
		ns.recvLoop(flags | RecvCanRead)
		ns.g.MaybeSendReliable()
	}
	return 0
}
