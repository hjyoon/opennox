package xwis

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gopkg.in/irc.v3"
)

var (
	ErrChatUserUnavailable  = errors.New("Westwood Online user unavailable")
	ErrChatQueryUnavailable = errors.New("Westwood Online user request unavailable")
)

// SetFindPage sets the incoming Find and Page permissions on the chat server.
func (ch *Chat) SetFindPage(ctx context.Context, find, page bool) error {
	return ch.client.writeCommands(ctx, findPageCommand(find, page))
}

// UpdateFindPage applies the two checkbox setters in GAME.EXE 004494A0 order.
func (ch *Chat) UpdateFindPage(ctx context.Context, find, page, previousPage bool) error {
	return ch.client.writeCommands(ctx, findPageCommand(find, previousPage), findPageCommand(find, page))
}

func findPageCommand(find, page bool) string {
	a, b := 16, 32
	if find {
		a++
	}
	if page {
		b++
	}
	return fmt.Sprintf("SETOPT %d,%d", a, b)
}

// FindUser returns the WOL channel ID reported for a nickname.
func (ch *Chat) FindUser(ctx context.Context, name string) (string, error) {
	if !ValidLoginName(name) {
		return "", ErrChatUserUnavailable
	}
	params, err := ch.query(ctx, "FINDUSEREX", "398", strings.ToLower(name)+" 0")
	if err != nil {
		return "", err
	}
	if len(params) >= 3 {
		room, _, _ := strings.Cut(params[2], ",")
		if room != "" && room[0] != '#' {
			room = "#" + room
		}
		if validChatChannel(room) {
			return room, nil
		}
	}
	return "", ErrChatUserUnavailable
}

// Page sends a private WOL page and waits for delivery status.
// WOLAPI.dll 210091F4 passes the message to PAGE without trimming spaces.
func (ch *Chat) Page(ctx context.Context, name, text string) error {
	if !ValidLoginName(name) || name == "0" || !validChatText(text) {
		return ErrChatUserUnavailable
	}
	_, err := ch.query(ctx, "PAGE", "389", strings.ToLower(name)+" :"+text)
	return err
}

func (ch *Chat) query(ctx context.Context, command, code, args string) ([]string, error) {
	reply := make(chan *irc.Message, 1)
	ch.mu.Lock()
	if ch.queries[code] != nil {
		ch.mu.Unlock()
		return nil, ErrChatQueryUnavailable
	}
	if ch.queries == nil {
		ch.queries = make(map[string]chan *irc.Message)
	}
	ch.queries[code] = reply
	ch.mu.Unlock()
	if err := ch.client.writeCommands(ctx, command+" "+args); err != nil {
		ch.mu.Lock()
		if ch.queries[code] == reply {
			delete(ch.queries, code)
		}
		ch.mu.Unlock()
		return nil, err
	}
	// Keep a canceled request registered until its reply arrives. Neither
	// reply includes a request ID or nickname that can identify a later query.
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-ch.client.Done():
		return nil, ErrClientClosed
	case msg := <-reply:
		if msg.Command != code || len(msg.Params) < 2 {
			return nil, ErrChatQueryUnavailable
		}
		if msg.Params[1] != "0" {
			return nil, ErrChatUserUnavailable
		}
		return msg.Params, nil
	}
}

// receiveQuery is called under the chat lock by the connection reader.
func (ch *Chat) receiveQuery(msg *irc.Message) {
	code := msg.Command
	if code == "421" || code == "461" {
		if len(msg.Params) < 2 {
			return
		}
		switch strings.ToUpper(msg.Params[1]) {
		case "FINDUSEREX":
			code = "398"
		case "PAGE":
			code = "389"
		}
	}
	if reply := ch.queries[code]; reply != nil {
		delete(ch.queries, code)
		reply <- msg
	}
}
