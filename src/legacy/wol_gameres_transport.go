package legacy

import (
	"bytes"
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

const wolGameresTimeout = 45 * time.Second // WOLAPI.dll 2100F0B0

// NetUtil owns the request slot for the lifetime of Westwood Online. Leaving
// a game channel does not retire a pending result upload.
var wolGameresUpload *wolGameresRequest

type wolGameresRequest struct {
	wolNetUtilConnection
	deadline time.Time
	packet   []byte
}

// GAME.EXE 0040DEA0 returns whether WOLAPI.dll 2100EFF3 accepted the
// request. NetUtil has one socket for Gameres and rejects a second request
// until the message pump retires the first.
func startWOLGameresUpload_40DEA0(endpoint string, packet []byte) bool {
	if len(packet) == 0 || wolGameresUpload != nil {
		return false
	}
	req := &wolGameresRequest{deadline: time.Now().Add(wolGameresTimeout)}
	if !req.start(endpoint, req.deadline) {
		return false
	}
	req.packet = bytes.Clone(packet)
	wolGameresUpload = req
	return true
}

// advance performs one nonblocking NetUtil update. The game thread owns the
// socket and packet; only hostname lookup runs in the background.
func (req *wolGameresRequest) advance(now time.Time) bool {
	if now.After(req.deadline) {
		return true
	}
	if req.lookup != nil {
		if req.pollLookup() {
			if !req.address.Addr().Is4() {
				return true
			}
			req.connect()
		}
		return false
	}
	if !req.connected {
		req.connected = req.socket != nil && req.socket.ready()
		if !req.connected {
			req.retry(now)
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
