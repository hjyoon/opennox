package xwis

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/irc.v3"
)

var (
	ErrChatNotJoined  = errors.New("not in a Westwood Online chat channel")
	ErrChatJoinDenied = errors.New("Westwood Online rejected the channel join")
)

const chatHistoryLimit = 128

// Chat is the live channel state of an authenticated Westwood Online client.
// It is updated by the connection reader even while a LIST request is pending.
type Chat struct {
	client *Client
	mu     sync.Mutex

	revision            uint64
	rosterResetRevision uint64
	sequence            uint64
	channel             string
	users               map[string]chatMember
	ignored             map[string]bool
	roomUsers           map[string]int
	listedUsers         map[string]int // counts from the in-progress LIST reply
	messages            []ChatMessage
	newNames            bool
	queries             map[string]chan *irc.Message
}

type chatMember struct {
	name     string
	operator bool
}

type ChatMessage struct {
	Sequence uint64
	From     string
	To       string // empty for a public message
	Text     string
	Action   bool
	Page     bool
}

type ChatSnapshot struct {
	Revision            uint64
	RosterResetRevision uint64 // changes when replacing the roster or leaving the channel
	Channel             string
	Users               []string
	Operators           map[string]bool // keyed by lowercase nickname
	Ignored             map[string]bool // keyed by lowercase nickname
	RoomUsers           map[string]int  // keyed by lowercase channel ID
	Messages            []ChatMessage
}

// Chat returns the channel controller for a lobby connection.
func (c *Client) Chat() *Chat { return c.chat }

// SetLocale applies the country chosen in the Westwood Online locale dialog.
func (c *Client) SetLocale(ctx context.Context, country int) error {
	return c.writeCommands(ctx, "SETLOCALE "+strconv.Itoa(country))
}

func (ch *Chat) Snapshot(after uint64) (ChatSnapshot, bool) {
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if ch.revision == after {
		return ChatSnapshot{}, false
	}
	users := make([]string, 0, len(ch.users))
	var operators map[string]bool
	for key, member := range ch.users {
		users = append(users, member.name)
		if member.operator {
			if operators == nil {
				operators = make(map[string]bool)
			}
			operators[key] = true
		}
	}
	slices.SortFunc(users, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	return ChatSnapshot{
		Revision: ch.revision, RosterResetRevision: ch.rosterResetRevision,
		Channel: ch.channel, Users: users, Operators: operators, Ignored: maps.Clone(ch.ignored),
		RoomUsers: maps.Clone(ch.roomUsers), Messages: slices.Clone(ch.messages),
	}, true
}

// ToggleIgnore changes the local chat filter for a nickname, as WOLAPI does
// at 21008B38. The filter belongs to the connection and covers all its rooms.
func (ch *Chat) ToggleIgnore(name string) {
	if !ValidLoginName(name) || strings.EqualFold(name, ch.client.login) {
		return
	}
	key := strings.ToLower(name)
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if ch.ignored[key] {
		delete(ch.ignored, key)
	} else {
		if ch.ignored == nil {
			ch.ignored = make(map[string]bool)
		}
		ch.ignored[key] = true
	}
	ch.revision++
}

func validChatChannel(id string) bool {
	if len(id) < 2 || len(id) > 64 || id[0] != '#' {
		return false
	}
	for i := 1; i < len(id); i++ {
		if b := id[i]; b < 33 || b > 126 || b == ':' || b == ',' {
			return false
		}
	}
	return true
}

func ircChannel(params []string) string {
	for _, param := range params {
		if validChatChannel(param) {
			return param
		}
		// XWIS puts the JOIN flags and the channel in one trailing IRC
		// parameter, for example JOIN :0,0 #Lob_37_0.
		flags, id, ok := strings.Cut(param, " ")
		if ok && strings.ContainsRune(flags, ',') {
			id = strings.TrimSpace(id)
			if validChatChannel(id) {
				return id
			}
		}
	}
	return ""
}

func (ch *Chat) currentChannel() string {
	ch.mu.Lock()
	defer ch.mu.Unlock()
	return ch.channel
}

func (ch *Chat) Join(ctx context.Context, id string) error {
	if !validChatChannel(id) {
		return ErrChatJoinDenied
	}
	c := ch.client
	if err := c.lockWhenAvailable(ctx); err != nil {
		return err
	}
	if c.joinedGame != nil && !c.joinedGame.closed {
		c.mu.Unlock()
		return ErrChatJoinDenied
	}
	if strings.EqualFold(ch.currentChannel(), id) {
		c.mu.Unlock()
		return ch.RefreshUsers(ctx)
	}
	// WOL keeps one current channel. Some servers interpret PART as
	// "leave current", so it must precede JOIN when changing channels.
	if err := ch.leaveLocked(ctx); err != nil {
		c.mu.Unlock()
		return err
	}
	if err := c.writeCommandsLocked(ctx, "JOIN "+id); err != nil {
		c.mu.Unlock()
		return err
	}
	read := c.newStreamUnsafe()
	c.mu.Unlock()
	err := waitForChatJoin(ctx, read, id)
	_ = read.Close()
	if err != nil {
		return err
	}
	return ch.RefreshUsers(ctx)
}

// Leave exits the current chat channel and keeps the account signed in.
func (ch *Chat) Leave(ctx context.Context) error {
	c := ch.client
	if err := c.lockWhenAvailable(ctx); err != nil {
		return err
	}
	defer c.mu.Unlock()
	return ch.leaveLocked(ctx)
}

func (ch *Chat) leaveLocked(ctx context.Context) error {
	id := ch.currentChannel()
	if id == "" {
		return nil
	}
	if err := ch.client.writeCommandsLocked(ctx, "PART "+id); err != nil {
		return err
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if strings.EqualFold(id, ch.channel) {
		ch.setChannel("")
	}
	return nil
}

func waitForChatJoin(ctx context.Context, read *readStream, id string) error {
	for {
		reply, err := read.next(ctx)
		if err != nil {
			return err
		}
		room := ircChannel(reply.Params)
		switch reply.Command {
		case "JOIN":
			if strings.EqualFold(room, id) && reply.Prefix != nil && strings.EqualFold(reply.Name, read.c.login) {
				return nil
			}
		case "403", "405", "471", "473", "474", "475", "476":
			if room == "" || strings.EqualFold(room, id) {
				return ErrChatJoinDenied
			}
		}
	}
}

func (ch *Chat) RefreshUsers(ctx context.Context) error {
	ch.mu.Lock()
	id := ch.channel
	ch.newNames = id != ""
	ch.mu.Unlock()
	if id == "" {
		return nil
	}
	return ch.client.writeCommands(ctx, "NAMES "+id)
}

func validChatText(text string) bool {
	return text != "" && len(text) <= 400 && !strings.ContainsAny(text, "\r\n\x00\x01")
}

// Send sends normal chat or a CTCP ACTION, preserving spaces in the message.
// A nonempty recipient selects a private message to that nickname.
func (ch *Chat) Send(ctx context.Context, recipient, text string, action bool) error {
	if !validChatText(text) {
		return errors.New("invalid Westwood Online chat message")
	}
	target := ch.currentChannel()
	if target == "" {
		return ErrChatNotJoined
	}
	if recipient != "" {
		if !ValidLoginName(recipient) {
			return errors.New("invalid Westwood Online chat recipient")
		}
		target = recipient
	}
	wireText := text
	if action {
		wireText = "\x01ACTION " + text + "\x01"
	}
	if err := ch.client.writeCommands(ctx, "PRIVMSG "+target+" :"+wireText); err != nil {
		return err
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	if !ch.ignored[strings.ToLower(recipient)] {
		ch.appendMessage(ChatMessage{From: ch.client.login, To: recipient, Text: text, Action: action})
	}
	return nil
}

func (ch *Chat) receive(msg *irc.Message) {
	var name string
	if msg.Prefix != nil {
		name = msg.Name
	}
	own := strings.EqualFold(name, ch.client.login)
	var joinRoom string
	if msg.Command == "JOIN" {
		joinRoom = ircChannel(msg.Params)
		// An own game acknowledgement can arrive as JOIN on this connection.
		if joinRoom == "" || own && ch.client.isGameJoin(joinRoom) {
			return
		}
	}
	ch.mu.Lock()
	defer ch.mu.Unlock()
	switch msg.Command {
	case "321":
		ch.listedUsers = nil
	case "327":
		if room, err := parseChatRoom(msg); err == nil && room.IsChat() {
			if ch.listedUsers == nil {
				ch.listedUsers = make(map[string]int)
			}
			ch.listedUsers[strings.ToLower(room.ID)] = room.Users
		}
	case "323":
		if !maps.Equal(ch.roomUsers, ch.listedUsers) {
			ch.roomUsers = ch.listedUsers
			ch.revision++
		}
		ch.listedUsers = nil
	case "JOIN":
		if own && !strings.EqualFold(joinRoom, ch.channel) {
			ch.setChannel(joinRoom)
		}
		if strings.EqualFold(joinRoom, ch.channel) && ch.addUser(name, ch.users[strings.ToLower(name)].operator) && !own {
			ch.adjustRoomUsers(joinRoom, 1)
		}
	case "PART", "KICK":
		room := ircChannel(msg.Params)
		if room == "" || !strings.EqualFold(room, ch.channel) {
			return
		}
		if msg.Command == "KICK" {
			if len(msg.Params) < 2 {
				return
			}
			name = msg.Params[1]
			own = strings.EqualFold(name, ch.client.login)
		}
		if own {
			ch.setChannel("")
		} else if ValidLoginName(name) {
			ch.removeUser(name)
			ch.adjustRoomUsers(room, -1)
		}
	case "QUIT":
		if own {
			ch.setChannel("")
		} else if ch.removeUser(name) {
			ch.adjustRoomUsers(ch.channel, -1)
		}
	case "NICK":
		if member, ok := ch.users[strings.ToLower(name)]; ok && len(msg.Params) > 0 {
			ch.removeUser(name)
			ch.addUser(msg.Params[0], member.operator)
		}
	case "353":
		if ch.channel == "" || len(msg.Params) < 3 || !strings.EqualFold(ircChannel(msg.Params[:len(msg.Params)-1]), ch.channel) {
			return
		}
		ch.resetNames()
		for _, user := range strings.Fields(msg.Params[len(msg.Params)-1]) {
			ch.addUser(ircRosterNickname(user), user[0] == '@')
		}
	case "366":
		if ch.channel != "" && strings.EqualFold(ircChannel(msg.Params), ch.channel) {
			ch.resetNames() // An empty roster may have no preceding 353.
		}
	case "389", "398", "421", "461":
		ch.receiveQuery(msg)
	case "PAGE":
		if own || !ValidLoginName(name) || ch.ignored[strings.ToLower(name)] || len(msg.Params) == 0 {
			return
		}
		text := msg.Params[len(msg.Params)-1]
		if validChatText(text) {
			ch.appendMessage(ChatMessage{From: name, Text: strings.ToValidUTF8(text, "\uFFFD"), Page: true})
		}
	case "PRIVMSG":
		if own || !ValidLoginName(name) || ch.ignored[strings.ToLower(name)] || len(msg.Params) < 2 {
			return
		}
		target, text := msg.Params[0], msg.Params[1]
		private := strings.EqualFold(target, ch.client.login)
		if !private && (ch.channel == "" || !strings.EqualFold(target, ch.channel)) {
			return
		}
		action := strings.HasPrefix(text, "\x01ACTION ") && strings.HasSuffix(text, "\x01")
		if action {
			text = strings.TrimSuffix(strings.TrimPrefix(text, "\x01ACTION "), "\x01")
		}
		if !validChatText(text) {
			return
		}
		line := ChatMessage{From: name, Text: strings.ToValidUTF8(text, "\uFFFD"), Action: action}
		if private {
			line.To = ch.client.login
		}
		ch.appendMessage(line)
	}
}

func (ch *Chat) setChannel(channel string) {
	ch.adjustRoomUsers(ch.channel, -1)
	ch.channel, ch.users = channel, nil
	// Pages belong to the account and can arrive before the channel reply.
	ch.messages = slices.DeleteFunc(ch.messages, func(line ChatMessage) bool { return !line.Page })
	ch.adjustRoomUsers(channel, 1)
	ch.newNames = false
	ch.revision++
	ch.rosterResetRevision = ch.revision
}

func (ch *Chat) adjustRoomUsers(channel string, delta int) {
	key := strings.ToLower(channel)
	if count, ok := ch.roomUsers[key]; ok {
		updated := max(0, count+delta)
		if updated != count {
			ch.roomUsers[key] = updated
			ch.revision++
		}
	}
	// Membership events can arrive after a room was listed and before 323.
	if count, ok := ch.listedUsers[key]; ok {
		ch.listedUsers[key] = max(0, count+delta)
	}
}

func (ch *Chat) resetNames() {
	if ch.newNames {
		ch.users = nil
		ch.newNames = false
		ch.revision++
		ch.rosterResetRevision = ch.revision
		ch.addUser(ch.client.login, false)
	}
}

func (ch *Chat) addUser(name string, operator bool) bool {
	if !ValidLoginName(name) {
		return false
	}
	key := strings.ToLower(name)
	previous, exists := ch.users[key]
	member := chatMember{name: name, operator: operator}
	if previous == member || !exists && len(ch.users) >= 512 {
		return false
	}
	if ch.users == nil {
		ch.users = make(map[string]chatMember)
	}
	ch.users[key] = member
	ch.revision++
	return !exists
}

func (ch *Chat) removeUser(name string) bool {
	key := strings.ToLower(name)
	if _, ok := ch.users[key]; ok {
		delete(ch.users, key)
		ch.revision++
		return true
	}
	return false
}

func (ch *Chat) appendMessage(line ChatMessage) {
	ch.sequence++
	line.Sequence = ch.sequence
	if len(ch.messages) == chatHistoryLimit {
		copy(ch.messages, ch.messages[1:])
		ch.messages[chatHistoryLimit-1] = line
	} else {
		ch.messages = append(ch.messages, line)
	}
	ch.revision++
}
