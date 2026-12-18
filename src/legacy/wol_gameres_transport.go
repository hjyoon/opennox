package legacy

import (
	"bytes"
	"context"
	"net"
	"net/netip"
	"strconv"
	"time"
)

// ActiveWestwoodGameresServer supplies the report service for the current
// confirmed round on the signed-in Go game channel.
var ActiveWestwoodGameresServer func() (address string, sku uint32)

func westwoodGameresService() (string, uint32) {
	if ActiveWestwoodGameresServer == nil {
		return "", 0
	}
	return ActiveWestwoodGameresServer()
}

func WOLGameStatsEnabled() bool {
	if ConnectionMode_43AF70() == 1 {
		return true
	}
	address, _ := westwoodGameresService()
	return address != ""
}

func wolStatsProductSKU() uint32 {
	if address, sku := westwoodGameresService(); ConnectionMode_43AF70() != 1 && address != "" {
		return sku
	}
	return wolProductSKU_4200E0()
}

const (
	wolGameresTimeout         = 45 * time.Second       // WOLAPI.dll 2100F0B0
	wolGameresConnectInterval = 200 * time.Millisecond // WOLAPI.dll 21001EA7
)

// NetUtil owns the request slot for the lifetime of Westwood Online. Leaving
// a game channel does not retire a pending result upload.
var wolGameresUpload *wolGameresRequest

type wolGameresRequest struct {
	deadline     time.Time
	retryConnect time.Time
	address      netip.AddrPort
	packet       []byte
	socket       wolGameresSocket
	connected    bool
	lookup       <-chan netip.Addr
	cancelLookup context.CancelFunc
}

type wolGameresSocket interface {
	connect(netip.AddrPort) (connected bool, err error)
	ready() bool
	write([]byte) (int, error) // A zero count without an error means the socket would block.
	close()
}

// GAME.EXE 0040DEA0 returns whether WOLAPI.dll 2100EFF3 accepted the
// request. NetUtil has one socket for Gameres and rejects a second request
// until the message pump retires the first.
func startWOLGameresUpload_40DEA0(endpoint string, packet []byte) bool {
	if len(packet) == 0 || wolGameresUpload != nil {
		return false
	}
	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil || host == "" {
		return false
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil || port == 0 {
		return false
	}
	req := &wolGameresRequest{
		deadline: time.Now().Add(wolGameresTimeout),
		address:  netip.AddrPortFrom(netip.Addr{}, uint16(port)),
		packet:   bytes.Clone(packet),
	}
	if host[0] >= '0' && host[0] <= '9' {
		// WOLAPI.dll 21001D36 passes digit-leading hosts to inet_addr.
		req.address = netip.AddrPortFrom(parseLegacyIPv4(host), uint16(port))
		req.connect()
	} else {
		ctx, cancel := context.WithDeadline(context.Background(), req.deadline)
		lookup := make(chan netip.Addr, 1)
		req.lookup, req.cancelLookup = lookup, cancel
		resolver := net.DefaultResolver
		go func() {
			addrs, _ := resolver.LookupNetIP(ctx, "ip4", host)
			var ip netip.Addr
			if len(addrs) != 0 {
				ip = addrs[0].Unmap()
			}
			lookup <- ip
		}()
	}
	wolGameresUpload = req
	return true
}

func (req *wolGameresRequest) connect() {
	if req.socket == nil {
		socket, err := openWOLGameresSocket()
		if err != nil {
			return
		}
		req.socket = socket
	}
	connected, err := req.socket.connect(req.address)
	if err != nil {
		// WOLAPI.dll 21001F0D replaces a failed socket and tries again
		// on a subsequent pump, within the original request's deadline.
		req.socket.close()
		req.socket = nil
	}
	req.connected = connected
}

// advance performs one nonblocking NetUtil update. The game thread owns the
// socket and packet; only hostname lookup runs in the background.
func (req *wolGameresRequest) advance(now time.Time) bool {
	if now.After(req.deadline) {
		return true
	}
	if req.lookup != nil {
		select {
		case ip := <-req.lookup:
			req.lookup = nil
			req.cancelLookup()
			req.cancelLookup = nil
			if !ip.Is4() {
				return true
			}
			req.address = netip.AddrPortFrom(ip, req.address.Port())
			req.connect()
		default:
		}
		return false
	}
	if !req.connected {
		req.connected = req.socket != nil && req.socket.ready()
		if !req.connected {
			if req.socket == nil {
				req.connect()
			} else if !now.Before(req.retryConnect) {
				req.retryConnect = now.Add(wolGameresConnectInterval)
				req.connect()
			}
			// WOLAPI.dll 2100F75B waits for the next pump even when
			// Connect establishes the socket during this call.
			return false
		}
	}
	// WOLAPI.dll 2100F796 drains the queue and closes the socket without
	// reading a response. Keep any tail that would block for the next pump.
	for len(req.packet) != 0 {
		n, err := req.socket.write(req.packet)
		if err != nil {
			return true
		}
		if n == 0 {
			return false
		}
		req.packet = req.packet[n:]
	}
	return true
}

func (req *wolGameresRequest) close() {
	if req.cancelLookup != nil {
		req.cancelLookup()
	}
	if req.socket != nil {
		req.socket.close()
	}
}

// CancelWOLGameresUpload releases the upload at Westwood Online or application shutdown.
// GAME.EXE 0040D0F0 releases NetUtil independently of the game session.
func CancelWOLGameresUpload() {
	if req := wolGameresUpload; req != nil {
		wolGameresUpload = nil
		req.close()
	}
}

// PumpWOLNetUtil_40DF90 advances Westwood result reports and ladder requests.
func PumpWOLNetUtil_40DF90() {
	if req := wolGameresUpload; req != nil && req.advance(time.Now()) {
		CancelWOLGameresUpload()
	}
	PumpWOLLadder_40DF90()
}
