package legacy

import (
	"bytes"
	"strings"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// A generated map reads its own theme state. The original entry points share
// the token and line slots at 00833974 and 00833A74.
type mapgenThemeReader struct {
	file            *binfile.File
	world           *server.Server
	scratch         []byte
	line            uint32
	itemSetTemplate uint32
	legacy          bool
}

func legacyMapgenThemeReader(file unsafe.Pointer) *mapgenThemeReader {
	reader := &mapgenThemeReader{legacy: true}
	if file != nil {
		reader.file = nativeFileByHandle(file)
	}
	return reader
}

func mapgenParseDecimal(text string) int32 {
	value, _ := server.ParseCRTDecimal32(text)
	return value
}

func isLegacyTokenSpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

func mapGenCommentLine51E630(read func(*byte) int32, nextLine func()) int32 {
	for {
		var value byte
		status := read(&value)
		if status == -1 {
			return status
		}
		if value == '\n' {
			nextLine()
			return status
		}
	}
}

func mapGenPlainToken51E570(read func(*byte) int32, put func(int, byte), nextLine func()) int32 {
	var value byte
	leading := true
	index := 0
	for {
		previous := value
		if read(&value) == -1 {
			return 0
		}
		if value == '\n' {
			nextLine()
		}
		if isLegacyTokenSpace(value) {
			if !leading {
				put(index, 0)
				return 1
			}
			continue
		}
		if previous == '/' && value == '/' {
			mapGenCommentLine51E630(read, nextLine)
			index, leading = 0, true
			continue
		}
		put(index, value)
		index++
		leading = false
	}
}

func mapGenDirectiveToken51E540(plain func() int32, directive func() int32) int32 {
	if plain() == 0 {
		return 0
	}
	return int32(bool2int(directive() != 0))
}

func (r *mapgenThemeReader) readByte(value *byte) int32 {
	buf := [1]byte{*value}
	readBinfileBytes(r.file, buf[:])
	*value = buf[0]
	if r.file.Err != nil {
		return -1
	}
	return 0
}

func mapGenTokenNextLine() {
	*mapgenThemeLine_833A74()++
}

func mapgenThemeLine_833A74() *uint32 {
	return memmap.PtrUint32(0x5D4594, 0x833A74-0x5D4594)
}

func mapgenTokenScratch() *byte {
	return (*byte)(memmap.PtrOff(0x5D4594, 0x833974-0x5D4594))
}

func (r *mapgenThemeReader) nextLine() {
	if r.legacy {
		mapGenTokenNextLine()
	} else {
		r.line++
	}
}

func (r *mapgenThemeReader) tokenBytes() []byte {
	if r.legacy {
		token := mapgenTokenScratch()
		return unsafe.Slice(token, alloc.StrLen(token))
	}
	if end := bytes.IndexByte(r.scratch, 0); end >= 0 {
		return r.scratch[:end]
	}
	return r.scratch
}

func (r *mapgenThemeReader) text() string {
	return string(r.tokenBytes())
}

func (r *mapgenThemeReader) decimal() int32 {
	return mapgenParseDecimal(r.text())
}

func (r *mapgenThemeReader) readPlain(put func(int, byte)) int32 {
	return mapGenPlainToken51E570(r.readByte, put, r.nextLine)
}

func (r *mapgenThemeReader) readPlainInto(dest *byte) int32 {
	return r.readPlain(func(index int, value byte) {
		*(*byte)(unsafe.Add(unsafe.Pointer(dest), index)) = value
	})
}

func (r *mapgenThemeReader) readScratch() int32 {
	if r.legacy {
		return r.readPlainInto(mapgenTokenScratch())
	}
	return r.readPlain(func(index int, value byte) {
		if index == len(r.scratch) {
			r.scratch = append(r.scratch, value)
		} else {
			r.scratch[index] = value
		}
	})
}

func (r *mapgenThemeReader) readToken() int32 {
	return mapGenDirectiveToken51E540(r.readScratch, r.dispatchMapgenConditionalToken_51E670)
}

func (r *mapgenThemeReader) readTokenInto(dest *byte) int32 {
	return mapGenDirectiveToken51E540(
		func() int32 { return r.readPlainInto(dest) },
		r.dispatchMapgenConditionalToken_51E670,
	)
}

func mapgenUppercaseToken(value string) string {
	buf := []byte(value)
	for i, ch := range buf {
		if ch >= 'a' && ch <= 'z' {
			buf[i] = ch - ('a' - 'A')
		}
	}
	return string(buf)
}

func (r *mapgenThemeReader) skipMapgenConditionalToEnd_51E720() int32 {
	return r.skipConditional(false)
}

func (r *mapgenThemeReader) skipMapgenConditionalToElseOrEnd_51E780() int32 {
	return r.skipConditional(true)
}

func (r *mapgenThemeReader) skipConditional(stopAtElse bool) int32 {
	depth := 0
	for r.readScratch() != 0 {
		switch mapgenUppercaseToken(r.text()) {
		case "IF":
			depth++
		case "ENDIF":
			if depth == 0 {
				return 1
			}
			depth--
		case "ELSE":
			if stopAtElse && depth == 0 {
				return 1
			}
		}
	}
	return 0
}

func (r *mapgenThemeReader) dispatchMapgenConditionalToken_51E670() int32 {
	switch mapgenUppercaseToken(r.text()) {
	case "IF":
		var passed uint32
		if r.readCondition_51E800(&passed) == 0 {
			return 0
		}
		if passed == 0 && r.skipMapgenConditionalToElseOrEnd_51E780() == 0 {
			return 0
		}
	case "ELSE":
		if r.skipMapgenConditionalToEnd_51E720() == 0 {
			return 0
		}
	case "ENDIF":
	default:
		return 1
	}
	return r.readToken()
}

func (r *mapgenThemeReader) hasPlayerClass(class player.Class) bool {
	players := &mapgenServerInWorld(r.world).Players
	for p := players.First(); p != nil; p = players.Next(p) {
		if p.PlayerClass() == class {
			return true
		}
	}
	return false
}

func (r *mapgenThemeReader) readThreshold(left int32, output *uint32) int32 {
	var op uint32
	if r.readComparison(&op) == 0 || r.readToken() == 0 {
		return 0
	}
	right := r.decimal()
	var matches bool
	switch op {
	case 0:
		matches = left < right
	case 1:
		matches = left > right
	case 2:
		matches = left == right
	case 3:
		matches = left != right
	}
	*output = uint32(bool2int(matches))
	return 1
}

func (r *mapgenThemeReader) readCondition_51E800(output *uint32) int32 {
	if r.readToken() == 0 {
		return 0
	}
	token := r.text()
	var passed bool
	switch mapgenUppercaseToken(token) {
	case "WARRIOR":
		passed = r.hasPlayerClass(player.Warrior)
	case "WIZARD":
		passed = r.hasPlayerClass(player.Wizard)
	case "CONJURER":
		passed = r.hasPlayerClass(player.Conjurer)
	case "EXPERIENCE_LEVEL":
		return r.readThreshold(3, output)
	case "NUMPLAYERS":
		return r.readThreshold(int32(mapgenServerInWorld(r.world).Players.Count()), output)
	default:
		if !strings.ContainsRune(token, '%') {
			return 0
		}
		chance := r.decimal()
		passed = mapgenRandomRange_526AC0(1, 100) <= chance
	}
	*output = uint32(bool2int(passed))
	return 1
}

func (r *mapgenThemeReader) readComparison(output *uint32) int32 {
	if r.readToken() == 0 {
		return 0
	}
	switch r.text() {
	case "<":
		*output = 0
	case ">":
		*output = 1
	case "==":
		*output = 2
	case "!=":
		*output = 3
	default:
		return 0
	}
	return 1
}
