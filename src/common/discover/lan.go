package discover

import (
	"context"
	"log/slog"
	"math/rand"
	"net"
	"time"

	"github.com/opennox/libs/common"
)

const (
	// LANResponseWindow is the original Network browser's response window.
	LANResponseWindow = time.Second
	mergedLANTimeout  = 400 * time.Millisecond
	lanBackend        = "lan"
)

// ListLANServers discovers servers with the local UDP broadcast.
func ListLANServers(ctx context.Context, log *slog.Logger) ([]Server, error) {
	ctx, cancel := context.WithTimeout(ctx, LANResponseWindow)
	defer cancel()
	var servers []Server
	_, err := eachServerWith(ctx, log, nil, func(s Server) error {
		servers = append(servers, s)
		return nil
	}, map[string]SearchFunc{lanBackend: collectLANServers})
	return servers, err
}

func init() {
	RegisterBackend(lanBackend, func(ctx context.Context, log *slog.Logger, out chan<- Server) error {
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) > mergedLANTimeout {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, mergedLANTimeout)
			defer cancel()
		}
		return collectLANServers(ctx, log, out)
	})
}

func collectLANServers(ctx context.Context, log *slog.Logger, out chan<- Server) error {
	// we don't care about our own port here, because we don't need to port-forward for LAN
	l, err := net.ListenUDP("udp4", &net.UDPAddr{IP: nil, Port: 0})
	if err != nil {
		return err
	}
	defer l.Close()

	token := rand.Uint32()
	sent, err := sendLANDiscovery(ctx, log, l, encodeGameDiscovery(token), common.GamePort, lanBroadcastTargets)
	if err != nil {
		return err
	}
	errc := make(chan error, 1)
	go func() {
		defer close(errc)
		buf := make([]byte, 256)
		for {
			buf = buf[:cap(buf)]
			n, addr, err := l.ReadFromUDPAddrPort(buf)
			received := time.Now()
			if err != nil {
				errc <- err
				return
			}
			buf = buf[:n]
			m := decodeGameInfo(buf)
			if m == nil || m.Token != token {
				continue
			}
			if !addr.Addr().Is4() {
				log.Warn("skipping IPv6 response", "addr", addr)
				continue
			}
			if g := convGameInfo(addr, m, buf); g != nil {
				g.Source = lanBackend
				g.Priority = priorityLAN
				g.Ping = received.Sub(sent)
				g.NoPing = true // already pinged
				select {
				case <-ctx.Done():
					return
				case out <- *g:
				}
			}
		}
	}()
	select {
	case <-ctx.Done():
		_ = l.Close()
		<-errc
		return ctx.Err()
	case err := <-errc:
		return err
	}
}
