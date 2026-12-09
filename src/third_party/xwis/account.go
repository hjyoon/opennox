package xwis

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var ErrLoginRejected = errors.New("XWIS rejected the login")

// ErrNicknameInUse is the IRC 433 response. It also matches ErrLoginRejected.
var ErrNicknameInUse = fmt.Errorf("%w: nickname in use", ErrLoginRejected)

const passwordAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789./"

func ValidLoginName(name string) bool {
	if len(name) == 0 || len(name) > maxLogin {
		return false
	}
	for _, b := range []byte(name) {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '-') {
			return false
		}
	}
	return true
}

// PasswordToken encodes an eight-character password using the APGAR routine
// in the stock WOLAPI.dll (21001391). The token is a reusable credential.
func PasswordToken(password string) (string, bool) {
	if len(password) != 8 {
		return "", false
	}
	var token [8]byte
	for i, ch := range []byte(password) {
		if ch < 32 || ch > 126 {
			return "", false
		}
		var right byte
		if i > 0 {
			right = password[len(password)-i]
		}
		v := ch ^ right
		if ch&1 != 0 {
			v = ch << 1 & right
		}
		token[i] = passwordAlphabet[v&63]
	}
	return string(token[:]), true
}

func ValidPasswordToken(token string) bool {
	return len(token) == 8 && strings.Trim(token, passwordAlphabet) == ""
}

// NewAccountClient signs in with a Westwood Online password token. The legacy
// protocol sends the token over TCP to the XWIS game server.
func NewAccountClient(ctx context.Context, login, token string) (*Client, error) {
	return NewAccountClientWithAddress(ctx, DefaultAddress, login, token)
}

// NewAccountClientWithAddress signs in to a selected Westwood Online server.
func NewAccountClientWithAddress(ctx context.Context, addr, login, token string) (*Client, error) {
	if !ValidLoginName(login) || !ValidPasswordToken(token) {
		return nil, ErrLoginRejected
	}
	return newClient(ctx, addr, login, token, true)
}

// NewGuestLobbyClient opens a chat session using a name from NewGuestLogin.
func NewGuestLobbyClient(ctx context.Context, addr, login string) (*Client, error) {
	suffix, ok := strings.CutPrefix(login, "probe")
	if !ok || len(suffix) != 4 {
		return nil, ErrLoginRejected
	}
	if _, err := strconv.ParseUint(suffix, 16, 16); err != nil {
		return nil, ErrLoginRejected
	}
	return newClient(ctx, addr, login, login, true)
}

// MessageOfTheDay returns the server notice received during lobby login.
func (c *Client) MessageOfTheDay() []string {
	return slices.Clone(c.motd)
}

func (c *Client) waitForLogin() error {
	// WOLAPI.dll 2100AE80 collects the marked lines in an 8 KiB buffer.
	remaining := 8 * 1024
	var motd []string
	for {
		reply, err := c.r.ReadMessage()
		if err != nil {
			return err
		}
		switch reply.Command {
		case "PING":
			if pong := pingReply(reply); pong != "" {
				if err := c.w.WriteLine(pong); err != nil {
					return err
				}
				if err := c.w.Flush(); err != nil {
					return err
				}
			}
		case "376":
			c.motd = motd
			return nil
		case "422":
			return nil
		case "433":
			return ErrNicknameInUse
		case "431", "432", "436", "451", "464", "465", "ERROR":
			return ErrLoginRejected
		case "372", "375", "377", "NOTICE":
			if reply.Command == "372" || reply.Command == "NOTICE" {
				msg := strings.ToLower(strings.Join(reply.Params, " "))
				for _, rejection := range []string{"login failed", "incorrect password", "invalid password", "wrong password", "banned", "not registered"} {
					if strings.Contains(msg, rejection) {
						return ErrLoginRejected
					}
				}
			}
			if reply.Command != "NOTICE" && len(reply.Params) >= 2 {
				line, marked := strings.CutPrefix(reply.Params[len(reply.Params)-1], "- ")
				if marked && len(line)+1 <= remaining {
					motd = append(motd, strings.ToValidUTF8(line, "\uFFFD"))
					remaining -= len(line) + 1
				}
			}
		}
	}
}
