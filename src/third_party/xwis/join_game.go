package xwis

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"gopkg.in/irc.v3"
)

var ErrGameFull = errors.New("Westwood Online game channel is full")

// JoinedGame is the client's membership in a classic Westwood game channel.
type JoinedGame struct {
	c           *Client
	channel     string
	closed      bool // protected by c.mu
	roundID     atomic.Pointer[uint32]
	Nickname    string // spelling confirmed in the channel's JOIN or JOINGAME
	SquadID     uint32
	SquadAbbrev string
}

// LoginName returns the account name used to sign in to Westwood Online.
func (g *JoinedGame) LoginName() string { return g.c.login }

// TakeRoundID returns the latest game ID posted in the joined channel since
// the last call. Zero is a valid ID.
func (g *JoinedGame) TakeRoundID() (uint32, bool) {
	if id := g.roundID.Swap(nil); id != nil {
		return *id, true
	}
	return 0, false
}

func (c *Client) receiveJoinedGameStart(msg *irc.Message) {
	c.mu.Lock()
	defer c.mu.Unlock()
	game := c.joinedGame
	if game == nil || game.closed {
		return
	}
	if id, ok := startGameReplyID(msg, game.channel); ok {
		game.roundID.Store(&id)
	}
}

func (c *Client) isGameJoin(channel string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Keep filtering the most recent game after PART in case its JOIN
	// was already in flight when the user canceled.
	return strings.EqualFold(channel, c.gameChannel()) || c.joinedGame != nil &&
		(!c.joinedGame.closed || strings.EqualFold(channel, c.joinedGame.channel))
}

// JoinWestwoodGame joins the listed channel before the caller starts its game
// connection. The listed game's join key is empty. The game server may ask
// for its own password once the UDP connection starts.
func (c *Client) JoinWestwoodGame(ctx context.Context, channel string) (*JoinedGame, error) {
	if !validChatChannel(channel) {
		return nil, ErrChatJoinDenied
	}
	if err := c.lockWhenAvailable(ctx); err != nil {
		return nil, err
	}
	if c.joinedGame != nil && !c.joinedGame.closed || c.chat != nil && c.chat.currentChannel() != "" {
		c.mu.Unlock()
		return nil, ErrChatJoinDenied
	}
	// WOLAPI.dll 21009455 formats participant joins as "JOINGAME #%s 1 %s\r\n".
	if err := c.writeCommandsLocked(ctx, "JOINGAME "+channel+" 1 \r"); err != nil {
		c.mu.Unlock()
		return nil, err
	}
	game := &JoinedGame{c: c, channel: channel}
	c.joinedGame = game
	read := c.newStreamUnsafe()
	c.mu.Unlock()
	err := game.waitForJoin(ctx, read)
	_ = read.Close()
	if err != nil {
		// A rejection already ends the request on the relay. Otherwise
		// abandon the channel even if a cancellation raced with its echo.
		_ = game.close(!errors.Is(err, ErrGameFull) && !errors.Is(err, ErrChatJoinDenied))
		return nil, err
	}
	return game, nil
}

// Close leaves the game channel and keeps the account signed in.
func (g *JoinedGame) Close() error {
	return g.close(true)
}

func (g *JoinedGame) close(part bool) error {
	c := g.c
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	if g.closed {
		return nil
	}
	g.closed = true
	g.roundID.Store(nil)
	if !part {
		return nil
	}
	return c.writeCommandsLocked(ctx, "PART "+g.channel+"\r")
}

func (g *JoinedGame) waitForJoin(ctx context.Context, read *readStream) error {
	for {
		reply, err := read.WaitFor(ctx, "JOIN", "JOINGAME", "403", "405", "471", "473", "474", "475", "476")
		if err != nil {
			return err
		}
		room := ircChannel(reply.Params)
		if reply.Command == "JOIN" || reply.Command == "JOINGAME" {
			if !strings.EqualFold(room, g.channel) || reply.Prefix == nil || !strings.EqualFold(reply.Name, g.c.login) {
				continue
			}
			g.Nickname = reply.Name
			g.SquadID = joinSquadID(reply)
			if g.SquadID == 0 {
				return nil
			}
			return g.waitForSquad(ctx, read)
		}
		if room == "" || strings.EqualFold(room, g.channel) {
			if reply.Command == "471" {
				return ErrGameFull // GAME.EXE 0041E121 maps HRESULT 0x8004006e.
			}
			return ErrChatJoinDenied
		}
	}
}

func joinSquadID(reply *irc.Message) uint32 {
	if reply.Command == "JOINGAME" && len(reply.Params) >= 8 {
		return parseSquadID(reply.Params[4]) // WOLAPI.dll 2100BDD3
	}
	if reply.Command == "JOIN" && len(reply.Params) != 0 {
		if id, _, ok := strings.Cut(reply.Params[0], ","); ok {
			return parseSquadID(id) // WOLAPI.dll 2100B571
		}
	}
	return 0
}

func parseSquadID(s string) uint32 {
	if value, err := strconv.ParseUint(s, 10, 32); err == nil {
		return uint32(value)
	}
	value, err := strconv.ParseInt(s, 10, 32)
	if err != nil {
		return 0
	}
	return uint32(value)
}

func (g *JoinedGame) waitForSquad(ctx context.Context, read *readStream) error {
	c := g.c
	c.mu.Lock()
	if tag, ok := c.squadTags[g.SquadID]; ok {
		g.SquadAbbrev = tag
		c.mu.Unlock()
		return nil
	}
	// GAME.EXE 0040C3DE requests the squad record before allowing the join.
	err := c.writeCommandsLocked(ctx, "SQUADINFO "+strconv.FormatInt(int64(int32(g.SquadID)), 10)+"\r")
	c.mu.Unlock()
	if err != nil {
		return err
	}
	for {
		reply, err := read.WaitFor(ctx, "358")
		if err != nil {
			return err
		}
		if len(reply.Params) < 2 || !strings.EqualFold(reply.Params[0], g.c.login) {
			continue
		}
		// WOLAPI.dll 2100AF6B skips the recipient and parses backtick-delimited
		// fields. GAME.EXE 0040C910 copies nine bytes of the third field.
		payload := strings.TrimLeft(strings.Join(reply.Params[1:], " "), "` ")
		fields := strings.SplitN(payload, "`", 4)
		if len(fields) >= 3 && parseSquadID(fields[0]) == g.SquadID {
			g.SquadAbbrev = fields[2][:min(9, len(fields[2]))]
			c.mu.Lock()
			if c.squadTags == nil {
				c.squadTags = make(map[uint32]string)
			}
			c.squadTags[g.SquadID] = g.SquadAbbrev
			c.mu.Unlock()
			return nil
		}
	}
}
