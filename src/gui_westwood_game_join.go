package opennox

import (
	"context"
	"errors"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/legacy"
)

// westwoodClientJoin outlives the browser because the account stays in the
// game channel for the entire remote session. The game loop owns this state.
type westwoodClientJoin struct {
	account *xwis.Client
	channel string
	request *westwoodGameJoinRequest
	game    *xwis.JoinedGame
	closing <-chan struct{}
}

type westwoodGameJoinRequest struct {
	cancel context.CancelFunc
	result chan westwoodGameJoinResult
	done   chan struct{}
}

type westwoodGameJoinResult struct {
	game *xwis.JoinedGame
	err  error
}

func (j *westwoodClientJoin) selectChannel(account *xwis.Client, channel string) {
	j.leave()
	if account != nil && channel != "" {
		j.account, j.channel = account, channel
	}
}

func (j *westwoodClientJoin) start() bool {
	if j.account == nil {
		return false
	}
	if j.request != nil || j.game != nil {
		return true
	}
	ctx, cancel := context.WithCancel(context.Background())
	request := &westwoodGameJoinRequest{
		cancel: cancel,
		result: make(chan westwoodGameJoinResult),
		done:   make(chan struct{}),
	}
	j.request = request
	account, channel, closing := j.account, j.channel, j.closing
	go func() {
		defer close(request.done)
		if closing != nil {
			// Keep the release order intact even when this attempt is also canceled.
			<-closing
		}
		if ctx.Err() != nil {
			return
		}
		work, stop := context.WithTimeout(ctx, 20*time.Second)
		game, err := account.JoinWestwoodGame(work, channel)
		stop()
		select {
		case request.result <- westwoodGameJoinResult{game: game, err: err}:
		case <-ctx.Done():
			if game != nil {
				_ = game.Close()
			}
		}
	}()
	return true
}

func (j *westwoodClientJoin) poll() {
	if j.request == nil {
		return
	}
	select {
	case result := <-j.request.result:
		j.request.cancel()
		j.request = nil
		if result.err != nil {
			gameLog.Printf("Westwood game channel %s: %v", j.channel, result.err)
			code := noxnet.ErrFindFailed
			switch {
			case errors.Is(result.err, xwis.ErrGameFull):
				code = noxnet.ErrFull
			case errors.Is(result.err, context.DeadlineExceeded):
				code = noxnet.ErrTimeOut
			}
			setLobbyJoinError_43AFA0(code)
			return
		}
		j.game = result.game
		if err := joinSelectedLobbyServer_43B440(); err != nil {
			gameLog.Printf("send lobby join after Westwood channel %s: %v", j.channel, err)
			setLobbyJoinError_43AFA0(noxnet.ErrTimeOut)
		}
	default:
	}
}

func (j *westwoodClientJoin) applyRoundID() {
	if j.game != nil {
		if id, ok := j.game.TakeRoundID(); ok {
			legacy.ApplyWOLGameID_416670(id)
		}
	}
}

func (j *westwoodClientJoin) leave() {
	j.account, j.channel = nil, ""
	if request := j.request; request != nil {
		request.cancel()
		j.closing = request.done
		j.request = nil
	}
	if game := j.game; game != nil {
		done := make(chan struct{})
		j.closing = done
		j.game = nil
		go func() {
			defer close(done)
			_ = game.Close()
		}()
	}
}
