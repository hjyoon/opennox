package legacy

import (
	"bytes"
	"context"
	"net"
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

// WOLAPI.dll 2100F0B0 gives NetUtil 45 seconds for a Gameres request.
const wolGameresTimeout = 45 * time.Second

// NetUtil owns the request slot for the lifetime of Westwood Online. Leaving
// a game channel does not retire a pending result upload.
var wolGameresUpload *wolGameresRequest

type wolGameresRequest struct {
	deadline time.Time
	cancel   context.CancelFunc
	done     <-chan struct{}
}

// GAME.EXE 0040DEA0 returns whether WOLAPI.dll 2100EFF3 accepted the
// request. NetUtil has one socket for Gameres and rejects a second request
// until the message pump retires the first.
func startWOLGameresUpload_40DEA0(endpoint string, packet []byte) bool {
	if len(packet) == 0 || wolGameresUpload != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), wolGameresTimeout)
	deadline, _ := ctx.Deadline()
	done := make(chan struct{})
	wolGameresUpload = &wolGameresRequest{deadline: deadline, cancel: cancel, done: done}
	go func() {
		defer close(done)
		_ = sendWOLGameres(ctx, endpoint, packet)
	}()
	return true
}

func sendWOLGameres(ctx context.Context, endpoint string, packet []byte) error {
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", endpoint)
	if err != nil {
		return err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetWriteDeadline(deadline); err != nil {
			return err
		}
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := ctx.Err(); err != nil {
		return err
	}

	// WOLAPI.dll 2100F796 drains the packet, then closes the socket. The
	// original game does not consume a response packet from Gameres.
	_, err = bytes.NewReader(packet).WriteTo(conn)
	return err
}

func (req *wolGameresRequest) finished(now time.Time) bool {
	// WOLAPI.dll 2100F72D expires the request in the pump once the clock
	// has passed the deadline, even while the socket is still connecting.
	if now.After(req.deadline) {
		return true
	}
	select {
	case <-req.done:
		return true
	default:
		return false
	}
}

// CancelWOLGameresUpload releases the upload at Westwood Online or application shutdown.
// GAME.EXE 0040D0F0 releases NetUtil independently of the game session.
func CancelWOLGameresUpload() {
	if req := wolGameresUpload; req != nil {
		wolGameresUpload = nil
		req.cancel()
	}
}

// PumpWOLNetUtil_40DF90 retires asynchronous Westwood results and ladder requests.
func PumpWOLNetUtil_40DF90() {
	if req := wolGameresUpload; req != nil && req.finished(time.Now()) {
		CancelWOLGameresUpload()
	}
	PumpWOLLadder_40DF90()
}
