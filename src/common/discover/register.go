package discover

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/opennox/lobby"
	"github.com/opennox/xwis"
	"golang.org/x/sync/errgroup"

	"github.com/opennox/libs/log"
)

const (
	lobbyInterval      = lobby.DefaultTimeout / 3
	defaultServerName  = "OpenNox Server"
	xwisPublishTimeout = 10 * time.Second
)

var (
	lobbyLog = log.New("lobby")
	xwisLog  = log.New("xwis")
)

type GameInfo struct {
	lobby.Game
	XWIS xwis.GameInfo
}

// NewServer registers the server with initial game info.
// It will automatically retry the registration until the server is closed.
func NewServer(info GameInfo) *RegServer {
	return NewServerWithXWISClient(info, nil)
}

// NewServerWithXWISClient publishes the game under the signed-in XWIS account.
// The caller owns the connection and can use it again after Close. Passing nil
// opens a separate connection for hosts without a signed-in account.
func NewServerWithXWISClient(info GameInfo, account *xwis.Client) *RegServer {
	return newServer(info, account, false)
}

// NewServerWithWestwoodClient publishes a game on a chat server whose
// directory advertised the classic Westwood results service.
func NewServerWithWestwoodClient(info GameInfo, account *xwis.Client) *RegServer {
	return newServer(info, account, true)
}

func newServer(info GameInfo, account *xwis.Client, classicWestwood bool) *RegServer {
	ctx, stop := context.WithCancel(context.Background())
	s := &RegServer{
		stop:        stop,
		done:        ctx.Done(),
		ticks:       make(chan time.Time, 1),
		xwis:        make(chan struct{}, 1),
		roundStarts: make(chan chan WestwoodRoundStartResult, 1),
		cur:         info,
	}
	if account == nil {
		s.guestLogin = xwis.NewGuestLogin()
	}
	s.wg.Go(func() error {
		ticker := time.NewTicker(lobbyInterval)
		defer ticker.Stop()
		var t time.Time
		for {
			select {
			case <-ctx.Done():
				return nil
			case t = <-ticker.C:
			}
			select {
			case <-ctx.Done():
				return nil
			case s.ticks <- t:
			}
		}
	})
	s.wg.Go(func() error {
		return s.doLobby(ctx)
	})
	s.wg.Go(func() error {
		return s.doXWIS(ctx, account, classicWestwood)
	})
	return s
}

type RegServer struct {
	wg          errgroup.Group
	stop        func()
	done        <-chan struct{}
	ticks       chan time.Time
	xwis        chan struct{}
	roundStarts chan chan WestwoodRoundStartResult

	guestLogin string // Kept for the lifetime of the registration, including reconnects.

	mu  sync.RWMutex
	cur GameInfo
}

// WestwoodRoundStartResult carries the ID assigned by the game channel.
type WestwoodRoundStartResult struct {
	ID  uint32
	Err error
}

// RequestWestwoodRoundStart queues a classic game start on this registration.
func (s *RegServer) RequestWestwoodRoundStart() <-chan WestwoodRoundStartResult {
	select {
	case <-s.done:
		return nil
	default:
	}
	reply := make(chan WestwoodRoundStartResult, 1)
	select {
	case s.roundStarts <- reply:
		return reply
	default:
		return nil
	}
}

// GuestLogin returns the temporary username used to publish a game without an account.
func (s *RegServer) GuestLogin() string {
	if s == nil {
		return ""
	}
	return s.guestLogin
}

func (s *RegServer) Update(info GameInfo) {
	infoSetDefaults(&info.XWIS)
	s.mu.Lock()
	s.cur = info
	s.mu.Unlock()
	select {
	case s.ticks <- time.Now():
	default:
	}
	select {
	case s.xwis <- struct{}{}:
	default:
	}
}

func (s *RegServer) Close() error {
	if s.stop == nil {
		return nil
	}
	s.stop()
	s.stop = nil
	return s.wg.Wait()
}

func (s *RegServer) info() GameInfo {
	s.mu.RLock()
	info := s.cur
	s.mu.RUnlock()
	return info
}

type gameRegHost struct {
	s *RegServer
}

func (h gameRegHost) GameInfo(ctx context.Context) (*lobby.Game, error) {
	game := h.s.info().Game
	// The HTTP lobby requires a nonempty name without surrounding whitespace.
	game.Name = strings.TrimSpace(game.Name)
	if game.Name == "" {
		game.Name = defaultServerName
	}
	return &game, nil
}

func (s *RegServer) doLobby(ctx context.Context) error {
	cli := newLobbyClient()
	for {
		if err := lobby.KeepRegistered(ctx, cli, s.ticks, gameRegHost{s: s}); err != nil {
			lobbyLog.Println(err)
		}
		select {
		case <-ctx.Done():
			return nil
		default:
		}
	}
}

func (s *RegServer) doXWIS(ctx context.Context, account *xwis.Client, classicWestwood bool) error {
	var disconnected <-chan struct{}
	if account != nil {
		disconnected = account.Done()
	}
	for ctx.Err() == nil {
		if err := s.publishXWISGame(ctx, account, classicWestwood); err != nil && ctx.Err() == nil {
			xwisLog.Println(err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-disconnected:
			return nil
		case <-time.After(3 * time.Second):
		}
	}
	return nil
}

func (s *RegServer) publishXWISGame(ctx context.Context, cli *xwis.Client, classicWestwood bool) error {
	if cli == nil {
		login, cancel := context.WithTimeout(ctx, xwisPublishTimeout)
		var err error
		cli, err = xwis.NewClient(login, s.guestLogin, "")
		cancel()
		if err != nil {
			return err
		}
		defer cli.Close()
	}
	reg, cancel := context.WithTimeout(ctx, xwisPublishTimeout)
	registerGame := cli.RegisterGame
	if classicWestwood {
		registerGame = cli.RegisterWestwoodGame
	}
	game, err := registerGame(reg, s.info().XWIS)
	cancel()
	if err != nil {
		return err
	}
	defer game.Close()
	roundCtx, cancelRound := context.WithCancel(ctx)
	nextRound := s.roundStarts
	var roundDone <-chan struct{}
	defer func() {
		cancelRound()
		if roundDone != nil {
			<-roundDone
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-cli.Done():
			return xwis.ErrClientClosed
		case reply := <-nextRound:
			info := s.info().XWIS
			done := make(chan struct{})
			roundDone, nextRound = done, nil
			go func() {
				defer close(done)
				id, err := game.StartRound(roundCtx, info)
				reply <- WestwoodRoundStartResult{ID: id, Err: err}
			}()
		case <-roundDone:
			roundDone, nextRound = nil, s.roundStarts
		case <-s.xwis:
			update, cancel := context.WithTimeout(ctx, xwisPublishTimeout)
			err := game.Update(update, s.info().XWIS)
			cancel()
			if err != nil {
				return err
			}
		}
	}
}

func infoSetDefaults(info *xwis.GameInfo) {
	if info.Name == "" {
		info.Name = defaultServerName
	}
	if info.Map == "" {
		info.Map = "estate"
	}
	if info.HasRoomRules() {
		return
	}
	if info.MapType == 0 && info.Flags == 0 {
		info.MapType = xwis.MapTypeChat
	}
	if info.Resolution == 0 {
		info.Resolution = xwis.Res1024x768
	}
	if info.MaxPlayers == 0 {
		info.MaxPlayers = 32
	}
}
