package xwis

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"gopkg.in/irc.v3"
)

// StartRound requests a new game ID from a classic Westwood chat server.
// WOLAPI.dll 21009AC4 writes the started TOPIC followed by STARTG.
func (g *Game) StartRound(ctx context.Context, info GameInfo) (uint32, error) {
	info.setDefaults()
	topic, err := encodeAndEncrypt(&info)
	if err != nil {
		return 0, err
	}
	query, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	read, err := g.requestGameRoster(query)
	if err != nil {
		return 0, err
	}
	defer read.Close()
	roster, err := readGameRoster(query, read, g.channel, g.c.login)
	if err != nil {
		return 0, err
	}
	err = g.c.writeCommands(query, "TOPIC "+g.channel+" "+string(topic)+"\r",
		"STARTG "+g.channel+" "+strings.Join(roster, ",")+"\r")
	cancel()
	if err != nil {
		return 0, err
	}
	for {
		reply, err := read.WaitFor(ctx, "STARTG")
		if err != nil {
			return 0, err
		}
		if id, ok := startGameReplyID(reply, g.channel); ok {
			return id, nil
		}
	}
}

func (g *Game) requestGameRoster(ctx context.Context) (*readStream, error) {
	c := g.c
	if err := c.lockWhenAvailable(ctx); err != nil {
		return nil, err
	}
	defer c.mu.Unlock()
	if err := c.writeCommandsLocked(ctx, "NAMES "+g.channel+"\r"); err != nil {
		return nil, err
	}
	return c.newStreamUnsafe(), nil
}

type gameRosterMember struct {
	nickname string
	rank     int
}

func readGameRoster(ctx context.Context, read *readStream, channel, host string) ([]string, error) {
	var members []gameRosterMember
	for {
		msg, err := read.WaitFor(ctx, "353", "366")
		if err != nil {
			return nil, err
		}
		if len(msg.Params) < 2 || !strings.EqualFold(ircChannel(msg.Params[:len(msg.Params)-1]), channel) {
			continue
		}
		if msg.Command == "366" {
			break
		}
		for _, user := range strings.Fields(msg.Params[len(msg.Params)-1]) {
			nickname := ircRosterNickname(user)
			if !ValidLoginName(nickname) {
				continue
			}
			member := gameRosterMember{nickname: nickname}
			switch user[0] {
			case '@':
				member.rank = 2
			case '+':
				member.rank = 1
			}
			members = append(members, member)
		}
	}
	// WOLAPI.dll 2101298E orders operators before voiced users and then
	// compares names. GAME.EXE 0041D650 passes the list from the host onward.
	slices.SortStableFunc(members, func(a, b gameRosterMember) int {
		if a.rank != b.rank {
			return b.rank - a.rank
		}
		return strings.Compare(strings.ToLower(a.nickname), strings.ToLower(b.nickname))
	})
	roster := make([]string, 0, len(members))
	for _, member := range members {
		if len(roster) != 0 || strings.EqualFold(member.nickname, host) {
			roster = append(roster, member.nickname)
		}
	}
	if len(roster) == 0 {
		return nil, errors.New("xwis: host absent from the game channel roster")
	}
	return roster, nil
}

func ircRosterNickname(user string) string {
	nickname := strings.TrimLeft(user, "~&@%+")
	// WOL names carry comma-separated fields after the nickname.
	if end := strings.IndexAny(nickname, ",!"); end >= 0 {
		nickname = nickname[:end]
	}
	return nickname
}

func startGameReplyID(msg *irc.Message, channel string) (uint32, bool) {
	if len(msg.Params) != 2 || !strings.EqualFold(msg.Params[0], channel) {
		return 0, false
	}
	reply := msg.Params[1]
	separator := strings.LastIndexByte(reply, ':')
	if separator < 0 {
		return 0, false
	}
	id := strings.TrimSpace(reply[separator+1:])
	if v, err := strconv.ParseUint(id, 10, 32); err == nil {
		return uint32(v), true
	}
	v, err := strconv.ParseInt(id, 10, 32)
	return uint32(v), err == nil
}
