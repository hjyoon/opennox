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
var wolGameresUpload struct {
	cancel context.CancelFunc
	done   <-chan struct{}
}

// GAME.EXE 0040DEA0 returns whether WOLAPI.dll 2100EFF3 accepted the
// request. NetUtil has one socket for Gameres and rejects a second request
// until the message pump retires the first.
func startWOLGameresUpload_40DEA0(endpoint string, packet []byte) bool {
	if len(packet) == 0 || wolGameresUpload.done != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), wolGameresTimeout)
	done := make(chan struct{})
	wolGameresUpload.cancel, wolGameresUpload.done = cancel, done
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
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	// WOLAPI.dll 2100F796 drains the packet, then closes the socket. The
	// original game does not consume a response packet from Gameres.
	_, err = bytes.NewReader(packet).WriteTo(conn)
	return err
}

func pumpWOLGameres() {
	select {
	case <-wolGameresUpload.done:
		CancelWOLGameresUpload()
	default:
	}
}

// CancelWOLGameresUpload releases the upload at Westwood Online or application shutdown.
// GAME.EXE 0040D0F0 releases NetUtil independently of the game session.
func CancelWOLGameresUpload() {
	if wolGameresUpload.cancel != nil {
		wolGameresUpload.cancel()
	}
	wolGameresUpload.cancel, wolGameresUpload.done = nil, nil
}

// PumpWOLNetUtil_40DF90 retires asynchronous Westwood results and ladder requests.
func PumpWOLNetUtil_40DF90() {
	pumpWOLGameres()
	PumpWOLLadder_40DF90()
}
