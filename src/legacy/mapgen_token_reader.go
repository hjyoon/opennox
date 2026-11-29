package legacy

import (
	"strings"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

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

func mapGenTokenReadByte(file unsafe.Pointer, value *byte) int32 {
	binfileRead408E40(unsafe.Pointer(value), 1, 1, file)
	return binfileLastErr409370(file)
}

func mapGenTokenNextLine() {
	ptr := memmap.PtrUint32(0x5D4594, 2487520)
	*ptr++
}

func mapgenTokenScratch() *byte {
	return (*byte)(memmap.PtrOff(0x5D4594, 2487264))
}

func mapgenReadPlain(file unsafe.Pointer, put func(int, byte)) int32 {
	return mapGenPlainToken51E570(func(value *byte) int32 {
		return mapGenTokenReadByte(file, value)
	}, put, mapGenTokenNextLine)
}

func mapgenReadPlainInto(file unsafe.Pointer, dest *byte) int32 {
	return mapgenReadPlain(file, func(index int, value byte) {
		*(*byte)(unsafe.Add(unsafe.Pointer(dest), index)) = value
	})
}

func mapgenReadToken(file unsafe.Pointer, dest *byte) int32 {
	return mapGenDirectiveToken51E540(
		func() int32 { return mapgenReadPlainInto(file, dest) },
		func() int32 { return mapgenReadDirective(file) },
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

func mapgenSkipConditional(file unsafe.Pointer, stopAtElse bool) int32 {
	scratch := mapgenTokenScratch()
	depth := 0
	for mapgenReadPlainInto(file, scratch) != 0 {
		word := alloc.GoString(scratch)
		switch mapgenUppercaseToken(word) {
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

func mapgenReadDirective(file unsafe.Pointer) int32 {
	scratch := mapgenTokenScratch()
	switch mapgenUppercaseToken(alloc.GoString(scratch)) {
	case "IF":
		var passed uint32
		if mapgenReadCondition(file, &passed) == 0 {
			return 0
		}
		if passed == 0 && mapgenSkipConditional(file, true) == 0 {
			return 0
		}
	case "ELSE":
		if mapgenSkipConditional(file, false) == 0 {
			return 0
		}
	case "ENDIF":
	default:
		return 1
	}
	return mapgenReadToken(file, scratch)
}

func mapgenHasPlayerClass(class player.Class) bool {
	players := &GetServer().S().Players
	for p := players.First(); p != nil; p = players.Next(p) {
		if p.PlayerClass() == class {
			return true
		}
	}
	return false
}

func mapgenReadThreshold(file unsafe.Pointer, left int32, output *uint32) int32 {
	var op uint32
	scratch := mapgenTokenScratch()
	if mapgenReadComparison(file, &op) == 0 || mapgenReadToken(file, scratch) == 0 {
		return 0
	}
	right := mapgenParseDecimal(alloc.GoString(scratch))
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

func mapgenReadCondition(file unsafe.Pointer, output *uint32) int32 {
	scratch := mapgenTokenScratch()
	if mapgenReadToken(file, scratch) == 0 {
		return 0
	}
	token := alloc.GoString(scratch)
	var passed bool
	switch mapgenUppercaseToken(token) {
	case "WARRIOR":
		passed = mapgenHasPlayerClass(player.Warrior)
	case "WIZARD":
		passed = mapgenHasPlayerClass(player.Wizard)
	case "CONJURER":
		passed = mapgenHasPlayerClass(player.Conjurer)
	case "EXPERIENCE_LEVEL":
		return mapgenReadThreshold(file, 3, output)
	case "NUMPLAYERS":
		return mapgenReadThreshold(file, int32(GetServer().S().Players.Count()), output)
	default:
		if !strings.ContainsRune(token, '%') {
			return 0
		}
		chance := mapgenParseDecimal(alloc.GoString(scratch))
		passed = mapgenRandomRange(1, 100) <= chance
	}
	*output = uint32(bool2int(passed))
	return 1
}

func mapgenReadComparison(file unsafe.Pointer, output *uint32) int32 {
	scratch := mapgenTokenScratch()
	if mapgenReadToken(file, scratch) == 0 {
		return 0
	}
	switch alloc.GoString(scratch) {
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
