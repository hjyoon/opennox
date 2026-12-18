package legacy

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"time"
)

const wolNetUtilConnectInterval = 200 * time.Millisecond // WOLAPI.dll 21001EA7

type wolNetUtilSocket interface {
	connect(netip.AddrPort) (connected bool, err error)
	ready() bool
	// For both operations, zero bytes and no error means the socket would block.
	write([]byte) (int, error)
	read([]byte) (int, error)
	close()
}

type wolNetUtilConnection struct {
	retryConnect time.Time
	address      netip.AddrPort
	socket       wolNetUtilSocket
	connected    bool
	lookup       <-chan netip.Addr
	cancelLookup context.CancelFunc
}

func (conn *wolNetUtilConnection) start(endpoint string, deadline time.Time) bool {
	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil || host == "" {
		return false
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil || port == 0 {
		return false
	}
	if host[0] >= '0' && host[0] <= '9' {
		// WOLAPI.dll 21001D36 passes digit-leading hosts to inet_addr.
		conn.address = netip.AddrPortFrom(parseLegacyIPv4(host), uint16(port))
		conn.connect()
		return true
	}

	conn.address = netip.AddrPortFrom(netip.Addr{}, uint16(port))
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	lookup := make(chan netip.Addr, 1)
	conn.lookup, conn.cancelLookup = lookup, cancel
	resolver := net.DefaultResolver
	go func() {
		addrs, _ := resolver.LookupNetIP(ctx, "ip4", host)
		var ip netip.Addr
		if len(addrs) != 0 {
			ip = addrs[0].Unmap()
		}
		lookup <- ip
	}()
	return true
}

func (conn *wolNetUtilConnection) pollLookup() bool {
	select {
	case ip := <-conn.lookup:
		conn.lookup = nil
		conn.cancelLookup()
		conn.cancelLookup = nil
		conn.address = netip.AddrPortFrom(ip, conn.address.Port())
		return true
	default:
		return false
	}
}

func (conn *wolNetUtilConnection) connect() {
	if conn.socket == nil {
		socket, err := openWOLNetUtilSocket()
		if err != nil {
			return
		}
		conn.socket = socket
	}
	connected, err := conn.socket.connect(conn.address)
	if err != nil {
		// WOLAPI.dll 21001F0D replaces a failed socket and tries again
		// on a subsequent pump, within the original request's deadline.
		conn.socket.close()
		conn.socket = nil
	}
	conn.connected = connected
}

func (conn *wolNetUtilConnection) retry(now time.Time) {
	if conn.socket == nil {
		conn.connect()
	} else if !now.Before(conn.retryConnect) {
		conn.retryConnect = now.Add(wolNetUtilConnectInterval)
		conn.connect()
	}
}

func (conn *wolNetUtilConnection) close() {
	if conn.cancelLookup != nil {
		conn.cancelLookup()
	}
	if conn.socket != nil {
		conn.socket.close()
	}
}
