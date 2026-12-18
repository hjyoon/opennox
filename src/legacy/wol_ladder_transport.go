package legacy

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const wolLadderTimeout = 30 * time.Second

type wolLadderRank struct {
	login string
	rank  uint32
}

type wolLadderRequest struct {
	wolNetUtilConnection
	deadline time.Time
	outgoing []byte
	reply    wolLadderReply
	ranks    []wolLadderRank
	buffer   [4096]byte
}

func newWOLLadderRequest(now time.Time, destination wolLadderDestination, keys string) *wolLadderRequest {
	if strings.ContainsAny(keys, "\r\n") {
		return nil
	}
	req := &wolLadderRequest{deadline: now.Add(wolLadderTimeout)}
	if !req.start(destination.address, req.deadline) {
		return nil
	}
	req.outgoing = fmt.Appendf(nil, "LISTSEARCH %d -1 0 0 0 :%s:\n\n", int32(destination.sku), legacycrt.ASCIINameKey_407B00(keys))
	return req
}

// advance follows WOLAPI.dll 2100DFCC. A successful connection check can
// send the query in the same update.
func (req *wolLadderRequest) advance(now time.Time) bool {
	if !now.Before(req.deadline) {
		return true
	}
	if req.lookup != nil {
		if !req.pollLookup() {
			return false
		}
		if !req.address.Addr().Is4() {
			return true
		}
		req.connect()
	}
	if !req.connected {
		req.retry(now)
		if !req.connected {
			return false
		}
	}
	if len(req.outgoing) != 0 {
		n, err := req.socket.write(req.outgoing)
		if err != nil {
			return true
		}
		req.outgoing = req.outgoing[n:]
		if len(req.outgoing) != 0 {
			return false
		}
	}

	// Keep receive work bounded within a game tick even when the relay
	// continues writing. The next NetUtil update can resume the reply.
	const receiveBudget = 64 * 1024
	for remaining := receiveBudget; remaining > 0; {
		n, err := req.socket.read(req.buffer[:min(remaining, len(req.buffer))])
		if n > 0 {
			req.reply.add(req.buffer[:n])
		}
		if err == io.EOF {
			req.ranks, _ = req.reply.finish()
			return true
		}
		if err != nil {
			return true
		}
		if n == 0 {
			return false
		}
		remaining -= n
	}
	return false
}

type wolLadderReply struct {
	line       [255]byte // WOLAPI.dll 2100E308 accepts 254 bytes before the newline.
	lineLength int
	headers    int
	last       byte
	ranks      []wolLadderRank
	listEnded  bool
	failed     bool
}

func (reply *wolLadderReply) add(data []byte) {
	if len(data) == 0 {
		return
	}
	reply.last = data[len(data)-1]
	if reply.listEnded || reply.failed {
		return
	}
	for len(data) != 0 {
		end := bytes.IndexByte(data, '\n')
		length := end
		if length < 0 {
			length = len(data)
		}
		if reply.lineLength+length >= len(reply.line) {
			// An oversized header fails the lookup. An oversized rank
			// row ends the list, preserving earlier rows if EOF is valid.
			reply.failed = reply.headers < 2
			reply.listEnded = true
			return
		}
		reply.lineLength += copy(reply.line[reply.lineLength:], data[:length])
		if end < 0 {
			return
		}

		line := reply.line[:reply.lineLength]
		reply.lineLength = 0
		data = data[end+1:]
		if reply.headers < 2 {
			// GAME.EXE ignores the timestamp and total from the callback.
			reply.headers++
			continue
		}
		if bytes.IndexByte(line, 0) >= 0 {
			// The DLL appends bytes as one-character C strings.
			line = bytes.ReplaceAll(line, []byte{0}, nil)
		}
		fields := bytes.FieldsFunc(line, func(ch rune) bool {
			return ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n'
		})
		if len(fields) == 0 || string(fields[0]) == "NOTFOUND" {
			continue
		}
		if len(fields) < 7 {
			reply.failed = true
			return
		}
		reply.ranks = append(reply.ranks, wolLadderRank{login: string(fields[1]), rank: wolParseDecimal(string(fields[0]))})
	}
}

// finish runs only after EOF. Until then, even complete rows stay unpublished.
func (reply *wolLadderReply) finish() ([]wolLadderRank, bool) {
	if reply.headers != 2 || reply.failed || reply.last != '\n' {
		return nil, false
	}
	return reply.ranks, true
}
