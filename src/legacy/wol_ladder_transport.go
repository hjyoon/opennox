package legacy

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const wolLadderTimeout = 30 * time.Second

type wolLadderRank struct {
	login string
	rank  uint32
}

// queryWOLLadder sends the LISTSEARCH request from WOLAPI.dll 2100DED6 and
// reads the line records that 2100DFCC turns into an OnLadderList callback.
func queryWOLLadder(ctx context.Context, address string, sku uint32, keys string) ([]wolLadderRank, error) {
	if strings.ContainsAny(keys, "\r\n") {
		return nil, errors.New("Westwood ladder login contains a line separator")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp4", address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return nil, err
		}
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	if _, err := fmt.Fprintf(conn, "LISTSEARCH %d -1 0 0 0 :%s:\n\n", int32(sku), legacycrt.ASCIINameKey_407B00(keys)); err != nil {
		return nil, err
	}
	return readWOLLadderRanks(conn)
}

func readWOLLadderRanks(input io.Reader) ([]wolLadderRank, error) {
	// WOLAPI.dll 2100E308 accepts at most 254 bytes before the newline.
	const maxLine = 255
	lines := bufio.NewReaderSize(input, maxLine)
	// GAME.EXE uses the records and ignores the timestamp and total.
	for range 2 {
		if _, err := lines.ReadSlice('\n'); err != nil {
			return nil, err
		}
	}
	var ranks []wolLadderRank
	var listEnded, partialLine bool
	for {
		line, err := lines.ReadSlice('\n')
		if err == io.EOF {
			if len(line) != 0 || partialLine {
				return nil, io.ErrUnexpectedEOF
			}
			return ranks, nil
		}
		if err == bufio.ErrBufferFull {
			// The DLL stops decoding the list at an oversized row, then
			// still delivers the previous rows if the reply ends with a newline.
			listEnded, partialLine = true, true
			continue
		}
		if err != nil {
			return nil, err
		}
		partialLine = false
		if listEnded {
			continue
		}
		fields := strings.FieldsFunc(string(line), func(ch rune) bool {
			return ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n'
		})
		if len(fields) == 0 || fields[0] == "NOTFOUND" {
			continue
		}
		if len(fields) < 7 {
			return nil, errors.New("incomplete Westwood ladder record")
		}
		ranks = append(ranks, wolLadderRank{login: fields[1], rank: wolParseDecimal(fields[0])})
	}
}
