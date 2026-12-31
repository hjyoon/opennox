package xwis

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/irc.v3"
)

var (
	dialer     net.Dialer
	lobbyNames = []string{
		"Brin",
		"Ix",
		"Dun Mir",
	}
)

var (
	ErrClientClosed = errors.New("client closed")
)

const (
	pkg            = "xwis"
	maxLogin       = 9
	NoxProductSKU  = 9472
	DefaultAddress = "xwis.net:4000"
	defaultTimeout = time.Minute / 2
)

type LobbyServer struct {
	Addr         string
	Name         string
	LadderAddr   string
	GameServices WestwoodGameServices
}

// WestwoodGameServices describes the classic game services announced by WHERETO.
type WestwoodGameServices struct {
	Gameres      string
	QuestGameres string
}

func (s WestwoodGameServices) HasGameres() bool { return s.Gameres != "" || s.QuestGameres != "" }

// NewGuestLogin generates a temporary XWIS login name.
func NewGuestLogin() string {
	return fmt.Sprintf("probe%04x", rand.IntN(0x10000))
}

func ListLobbyServers(ctx context.Context) ([]LobbyServer, error) {
	conn, err := dialer.DialContext(ctx, "tcp", DefaultAddress)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(getDeadline(ctx)); err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	name := NewGuestLogin()
	servers, err := listLobbyServers(ctx, conn, name)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return servers, err
}

func listLobbyServers(ctx context.Context, conn net.Conn, name string) ([]LobbyServer, error) {
	w := newWriter(conn)
	if err := w.WriteLine("verchk 32512 65551"); err != nil {
		return nil, err
	}
	if err := w.WriteLinef("verchk %d 65540", NoxProductSKU); err != nil {
		return nil, err
	}
	if err := w.WriteLinef("lobcount %d", NoxProductSKU); err != nil {
		return nil, err
	}
	if err := w.WriteLinef("whereto %s %s %d 65540 2227973051451322323085", name, name, NoxProductSKU); err != nil {
		return nil, err
	}
	if err := w.WriteLine("QUIT"); err != nil {
		return nil, err
	}
	if err := w.Flush(); err != nil {
		return nil, err
	}
	done := ctx.Done()

	var out []LobbyServer
	var ladderAddr string
	var gameServices WestwoodGameServices
	r := newReader(conn)
	for {
		select {
		case <-done:
			return nil, ctx.Err()
		default:
		}
		m, err := r.ReadMessage()
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return nil, fmt.Errorf(pkg+": %w", err)
		}
		switch m.Command {
		case "610":
			// ignore
		case "607":
			for i := range out {
				out[i].LadderAddr = ladderAddr
				out[i].GameServices = gameServices
			}
			return out, nil
		case "605":
			if len(m.Params) < 2 {
				return nil, fmt.Errorf(pkg+": unexpected line: %q", m.String())
			}
			kind, server := parseDirectoryService(m.Params[1])
			switch kind {
			case "IRC":
				out = append(out, server)
			case "LAD":
				if ladderAddr == "" {
					ladderAddr = server.Addr
				}
			case "GAM":
				switch {
				case gameServices.Gameres == "" && strings.EqualFold(server.Name, "Gameres server"):
					gameServices.Gameres = server.Addr
				case gameServices.QuestGameres == "" && strings.EqualFold(server.Name, "Quest gameres server"):
					gameServices.QuestGameres = server.Addr
				}
			}
		}
	}
}

// GAME.EXE 004200F0 selects the low nibble of the SKU for the IRC list.
// XWIS puts the comma-separated product numbers before the lobby name.
func supportsNoxLobby(products string) bool {
	if products == "" || products[0] < '0' || products[0] > '9' {
		return false
	}
	for number := range strings.SplitSeq(products, ",") {
		if id, err := strconv.ParseUint(number, 10, 32); err == nil && id == NoxProductSKU&0xf {
			return true
		}
	}
	return false
}

func parseDirectoryService(line string) (string, LobbyServer) {
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 || parts[0] == "" {
		return "", LobbyServer{}
	}
	port, err := strconv.ParseUint(parts[1], 10, 16)
	if err != nil || port == 0 {
		return "", LobbyServer{}
	}
	label, quoted := strings.CutPrefix(parts[2], "'")
	if quoted {
		label, _, _ = strings.Cut(label, "'")
	} else {
		label, _, _ = strings.Cut(label, " ")
	}
	kind := "IRC"
	if prefix, name, ok := strings.Cut(label, ":"); ok {
		if !supportsNoxLobby(prefix) {
			kind = strings.ToUpper(prefix)
		}
		if kind != "IRC" && kind != "LAD" && kind != "GAM" {
			return "", LobbyServer{}
		}
		label = name
	}
	host := strings.Trim(parts[0], "[]")
	if host == "" {
		return "", LobbyServer{}
	}
	addr := net.JoinHostPort(host, strconv.FormatUint(port, 10))
	if label == "" {
		label = addr
	}
	return kind, LobbyServer{Addr: addr, Name: label}
}

func NewClient(ctx context.Context, login, pass string) (*Client, error) {
	return NewClientWithAddress(ctx, DefaultAddress, login, pass)
}

func NewClientWithAddress(ctx context.Context, addr, login, pass string) (*Client, error) {
	if login == "" {
		login = NewGuestLogin()
	}
	if pass == "" {
		pass = login
	}
	if len(login) > maxLogin {
		login = login[:maxLogin]
	}
	return newClient(ctx, addr, login, pass, false)
}

func newClient(ctx context.Context, addr, login, pass string, lobby bool) (*Client, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	c := &Client{
		addr:  addr,
		c:     conn,
		w:     newWriter(conn),
		r:     newReader(conn),
		login: login,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
	}
	if lobby {
		c.chat = &Chat{client: c}
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	err = c.handshake(ctx, host, pass, lobby)
	stop()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	go c.readLoop()
	return c, nil
}

type readStream struct {
	c       *Client
	stop    chan struct{}
	results chan readResult
}

type readResult struct {
	message *irc.Message
	err     error
}

func (s *readStream) WaitFor(ctx context.Context, cmds ...string) (*irc.Message, error) {
	for {
		message, err := s.next(ctx)
		if err != nil {
			return nil, fmt.Errorf(pkg+": wait(%s): %w", strings.Join(cmds, "|"), err)
		}
		for _, c := range cmds {
			if c == message.Command {
				return message, nil
			}
		}
	}
}

func (s *readStream) next(ctx context.Context) (*irc.Message, error) {
	select {
	case <-s.c.stop:
		return nil, ErrClientClosed
	case <-ctx.Done():
		return nil, ctx.Err()
	case result := <-s.results:
		return result.message, result.err
	}
}

func (s *readStream) Close() error {
	s.c.mu.Lock()
	defer s.c.mu.Unlock()
	if s.c.read == s {
		s.c.read = nil
	}
	close(s.stop)
	return nil
}

type Client struct {
	addr       string
	login      string
	motd       []string // set during lobby login
	mu         sync.Mutex
	c          net.Conn
	w          *writer
	r          *reader // owned by readLoop
	stop       chan struct{}
	done       chan struct{}
	read       *readStream
	chat       *Chat
	joinedGame *JoinedGame       // protected by mu
	squadTags  map[uint32]string // protected by mu
}

// Address returns the endpoint used to open this connection.
func (c *Client) Address() string { return c.addr }

func (c *Client) curStream() *readStream {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.read
}

func (c *Client) readLoop() {
	if c.done != nil {
		defer close(c.done)
	}
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		m, err := c.r.ReadMessage()
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			err = fmt.Errorf(pkg+": %w", err)
			if DebugLog != nil {
				DebugLog.Println(err)
			}
		} else if DebugLog != nil {
			DebugLog.Println(m)
		}
		if err == nil && m.Command == "PING" {
			if pong := pingReply(m); pong != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				err = c.writeCommands(ctx, pong)
				cancel()
			}
			if err == nil {
				continue
			}
		}
		if err == nil && m.Command == "ERROR" {
			err = ErrClientClosed
		}
		if err == nil && m.Command == "STARTG" {
			c.receiveJoinedGameStart(m)
		}
		if err == nil && c.chat != nil {
			c.chat.receive(m)
		}
		if s := c.curStream(); s != nil {
			select {
			case <-c.stop:
			case <-s.stop:
			case s.results <- readResult{message: m, err: err}:
			}
		}
		if err != nil {
			return
		}
	}
}

// Done closes when the server connection's reader exits.
func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) writeCommands(ctx context.Context, lines ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.writeCommandsLocked(ctx, lines...)
}

func (c *Client) writeCommandsLocked(ctx context.Context, lines ...string) error {
	select {
	case <-c.stop:
		return ErrClientClosed
	case <-c.done:
		return ErrClientClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if err := c.c.SetWriteDeadline(getDeadline(ctx)); err != nil {
		return err
	}
	defer c.c.SetWriteDeadline(time.Time{})
	for _, line := range lines {
		if err := c.w.WriteLine(line); err != nil {
			return err
		}
	}
	return c.w.Flush()
}

func pingReply(m *irc.Message) string {
	if len(m.Params) == 0 {
		return ""
	}
	token := m.Params[len(m.Params)-1]
	if token == "" || len(token) > 400 || strings.ContainsAny(token, "\r\n\x00") {
		return ""
	}
	return "PONG :" + token
}

func (c *Client) Close() error {
	return c.close(true)
}

func (c *Client) close(quit bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-c.stop:
		return nil
	default:
	}
	defer close(c.stop)
	if quit {
		_ = c.c.SetWriteDeadline(time.Now().Add(time.Second))
		_ = c.w.WriteLine("QUIT")
		_ = c.w.Flush()
	}
	return c.c.Close()
}

func getDeadline(ctx context.Context) time.Time {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(defaultTimeout)
	}
	return deadline
}

func (c *Client) handshake(ctx context.Context, host, pass string, lobby bool) error {
	const (
		versCheck = false
		setCP     = false
		setOpt    = false
	)
	c.mu.Lock()
	defer c.mu.Unlock()
	deadline := getDeadline(ctx)
	if err := c.c.SetWriteDeadline(deadline); err != nil {
		return err
	}
	defer c.c.SetWriteDeadline(time.Time{})
	if err := c.w.WriteLine("CVERS 11015 9472"); err != nil {
		return err
	}
	if err := c.w.WriteLine("PASS supersecret"); err != nil {
		return err
	}
	if err := c.w.WriteLinef("NICK %s", c.login); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(c.w.bw, "apgar %s 0%s", pass, eol); err != nil {
		return err
	}
	if err := c.w.WriteLinef("USER UserName HostName %s :RealName", host); err != nil {
		return err
	}
	if versCheck {
		if err := c.w.WriteLine("verchk 32512 720911"); err != nil {
			return err
		}
	}
	if setOpt {
		if err := c.w.WriteLine("SETOPT 17,33"); err != nil {
			return err
		}
	}
	if setCP {
		if err := c.w.WriteLine("SETCODEPAGE 1252"); err != nil {
			return err
		}
	}
	if err := c.w.Flush(); err != nil {
		return err
	}

	if err := c.c.SetReadDeadline(deadline); err != nil {
		return err
	}
	defer c.c.SetReadDeadline(time.Time{})

	// login itself
	if lobby {
		return c.waitForLogin()
	}
	if _, err := c.r.WaitFor(ctx, "376"); err != nil {
		return err
	}

	if versCheck {
		if _, err := c.r.WaitFor(ctx, "379"); err != nil {
			return err
		}
	}
	if setCP {
		if _, err := c.r.WaitFor(ctx, "329"); err != nil {
			return err
		}
	}
	return nil
}

type Room struct {
	ID              string
	Name            string
	Users           int
	Game            *GameInfo
	MapX, MapY      int16
	ProtocolVersion *uint32
	gameListed      bool
}

// IsChat also excludes game entries whose metadata could not be decoded.
func (r Room) IsChat() bool { return !r.gameListed && r.Game == nil && validChatChannel(r.ID) }

func parseChatRoom(m *irc.Message) (Room, error) {
	if len(m.Params) != 5 {
		return Room{}, fmt.Errorf(pkg+": unexpected line: %q", m.String())
	}
	id := m.Params[1]
	name := strings.TrimPrefix(id, "#")
	if suffix, ok := strings.CutPrefix(name, "Lob_37_"); ok {
		if ind, err := strconv.ParseUint(suffix, 10, 8); err == nil && int(ind) < len(lobbyNames) {
			name = lobbyNames[ind]
		}
	}
	users, err := strconv.ParseUint(m.Params[2], 10, 16)
	if err != nil {
		return Room{}, fmt.Errorf(pkg+": %w", err)
	}
	return Room{ID: id, Name: name, Users: int(users)}, nil
}

// WOLAPI.dll 2100BFF3 reads the packed map position with the 32-bit CRT atoi.
func parseGameMapPosition(field string) (x, y int16) {
	digits, negative := strings.CutPrefix(field, "-")
	if !negative {
		digits, _ = strings.CutPrefix(digits, "+")
	}
	var packed uint32
	for i := 0; i < len(digits) && '0' <= digits[i] && digits[i] <= '9'; i++ {
		packed = 10*packed + uint32(digits[i]-'0')
	}
	if negative {
		packed = -packed
	}
	return int16(packed), int16(packed >> 16)
}

func (c *Client) newStreamUnsafe() *readStream {
	c.read = &readStream{
		c:    c,
		stop: make(chan struct{}),
		// Deliver the final read error after any queued replies.
		results: make(chan readResult, 5),
	}
	return c.read
}

func (c *Client) lockWhenAvailable(ctx context.Context) error {
	for {
		c.mu.Lock()
		s := c.read
		if s == nil {
			return nil // still holding mutex
		}
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stop:
			return ErrClientClosed
		case <-s.stop:
		}
	}
}

func (c *Client) writeListRoomsReq(ctx context.Context) (*readStream, error) {
	if err := c.lockWhenAvailable(ctx); err != nil {
		return nil, err
	}
	defer c.mu.Unlock()
	deadline := getDeadline(ctx)
	if err := c.c.SetDeadline(deadline); err != nil {
		return nil, err
	}
	defer c.c.SetDeadline(time.Time{})
	// TODO: 37 is probably a game ID (Nox)
	if err := c.w.WriteLine("LIST -1 37"); err != nil {
		return nil, err
	}
	if err := c.w.Flush(); err != nil {
		return nil, err
	}
	return c.newStreamUnsafe(), nil
}

// ListRooms lists all available rooms on XWIS. Cancellation while reading a
// reply closes the client because remaining replies have no request identifier.
func (c *Client) ListRooms(ctx context.Context) ([]Room, error) {
	read, err := c.writeListRoomsReq(ctx)
	if err != nil {
		return nil, err
	}
	defer read.Close()
	var out []Room
	for {
		var result readResult
		select {
		case <-c.stop:
			return nil, ErrClientClosed
		case <-ctx.Done():
			_ = c.close(false)
			return nil, ctx.Err()
		case result = <-read.results:
		}
		if result.err != nil {
			return nil, result.err
		}
		m := result.message
		switch m.Command {
		case "326": // game
			// Classic WOL has an additional channel field between the IPv4
			// address and the topic. XWIS also serves a shorter form.
			if len(m.Params) != 9 && len(m.Params) != 10 {
				return nil, fmt.Errorf(pkg+": unexpected line: %q", m.String())
			}
			id := m.Params[1]
			name := strings.TrimPrefix(id, "#")
			info, protocol, err := decodeGameTopic(m.Params[len(m.Params)-1])
			if err != nil {
				log.Printf("cannot parse game info: %v", err)
			} else {
				if v, err := strconv.ParseUint(m.Params[7], 10, 32); err != nil {
					log.Printf("cannot parse game addr: %v", err)
				} else {
					ip := net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v>>0))
					info.Addr = ip.String()
				}
			}
			r := Room{
				ID:              id,
				Name:            name,
				Game:            info,
				ProtocolVersion: protocol,
				gameListed:      true,
			}
			r.MapX, r.MapY = parseGameMapPosition(m.Params[6])
			if info != nil {
				r.Name = info.Name
				r.Users = info.Players
			}
			out = append(out, r)
		case "327": // chat
			room, err := parseChatRoom(m)
			if err != nil {
				return nil, err
			}
			out = append(out, room)
		case "323":
			return out, nil
		}
	}
}

func (c *Client) gameChannel() string {
	return "#" + c.login + "'s_game"
}

func (c *Client) writeNewChannelReq(ctx context.Context, info *GameInfo, ending string) (string, *readStream, error) {
	if err := c.lockWhenAvailable(ctx); err != nil {
		return "", nil, err
	}
	defer c.mu.Unlock()
	channel := c.gameChannel()
	command := fmt.Sprintf("JOINGAME %s 1 %d 37 3 1 1 13893824", channel, info.MaxPlayers)
	if err := c.writeCommandsLocked(ctx, command+ending); err != nil {
		return "", nil, err
	}
	return channel, c.newStreamUnsafe(), nil
}

func (g *Game) waitForGameChannel(ctx context.Context, read *readStream) error {
	commands := []string{"366"}
	if g.classic {
		// WOLAPI.dll 2100B7B3 handles 366 for the roster after a channel
		// has been joined. Hosting is confirmed separately at 2100B386.
		commands = []string{"JOIN", "JOINGAME"}
	}
	for {
		reply, err := read.WaitFor(ctx, commands...)
		if err != nil {
			return err
		}
		if !strings.EqualFold(ircChannel(reply.Params), g.channel) {
			continue
		}
		if reply.Command == "366" {
			return nil
		}
		if reply.Prefix == nil || !strings.EqualFold(reply.Name, g.c.login) {
			continue
		}
		// WOLAPI.dll 2100B386 accepts the host's own JOIN/JOINGAME. The
		// JOINGAME reply can supply the channel counts stored in the topic.
		if reply.Command == "JOINGAME" && len(reply.Params) >= 8 {
			minPlayers, minErr := strconv.ParseUint(reply.Params[0], 10, 8)
			maxPlayers, maxErr := strconv.ParseUint(reply.Params[1], 10, 8)
			if minErr == nil && maxErr == nil {
				g.channelMinimum, g.channelMaximum = byte(minPlayers), byte(maxPlayers)
			}
		}
		return nil
	}
}

// HostGame registers a game and keeps it online until the context is cancelled.
// This call blocks for the whole duration of the game.
func (c *Client) HostGame(ctx context.Context, info GameInfo) error {
	g, err := c.RegisterGame(ctx, info)
	if err != nil {
		return err
	}
	defer g.Close()
	select {
	case <-c.stop:
		return ErrClientClosed
	case <-ctx.Done():
	}
	return nil
}

type Game struct {
	c              *Client
	channel        string
	classic        bool
	channelMinimum byte
	channelMaximum byte
	started        bool // protected by c.mu with topic writes
	closed         bool
}

// Update info for this game.
func (g *Game) Update(ctx context.Context, info GameInfo) error {
	return g.publishTopic(ctx, info, nil)
}

func (g *Game) commandEnding() string {
	if g.classic {
		return "\r" // The writer appends LF.
	}
	return ""
}

func (g *Game) publishTopic(ctx context.Context, info GameInfo, roster []string) error {
	info.setDefaults()
	payload, err := encodeAndEncrypt(&info)
	if err != nil {
		return err
	}
	c := g.c
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(roster) != 0 {
		g.started = true
	}
	ending := g.commandEnding()
	if g.classic {
		// WOLAPI.dll 2100C7F4 uses the channel's creation limits in the
		// prefix and advertises a lowercase g until the first STARTG.
		payload[2] = g.channelMinimum + '0'
		payload[3] = g.channelMaximum + '0'
		if !g.started {
			payload[1] = 'g'
		}
	}
	topic := "TOPIC " + g.channel + " " + string(payload)
	if len(roster) != 0 {
		start := "STARTG " + g.channel + " " + strings.Join(roster, ",")
		return c.writeCommandsLocked(ctx, topic+"\r", start+"\r")
	}
	return c.writeCommandsLocked(ctx, topic+ending)
}

// Close the game and remove it from XWIS.
func (g *Game) Close() error {
	if g.closed {
		return nil
	}
	g.closed = true
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return g.c.writeCommands(ctx, "PART "+g.channel+g.commandEnding())
}

// RegisterGame register the game online and allows to control it asynchronously.
func (c *Client) RegisterGame(ctx context.Context, info GameInfo) (*Game, error) {
	return c.registerGame(ctx, info, false)
}

// RegisterWestwoodGame publishes a game on a classic Westwood chat server.
func (c *Client) RegisterWestwoodGame(ctx context.Context, info GameInfo) (*Game, error) {
	return c.registerGame(ctx, info, true)
}

func (c *Client) registerGame(ctx context.Context, info GameInfo, classic bool) (*Game, error) {
	info.setDefaults()
	game := &Game{c: c, classic: classic, channelMinimum: 1, channelMaximum: byte(info.MaxPlayers)}
	channel, read, err := c.writeNewChannelReq(ctx, &info, game.commandEnding())
	if err != nil {
		return nil, err
	}
	game.channel = channel
	err = game.waitForGameChannel(ctx, read)
	read.Close()
	if err == nil {
		err = game.Update(ctx, info)
	}
	if err != nil {
		_ = game.Close()
		return nil, err
	}
	return game, nil
}
