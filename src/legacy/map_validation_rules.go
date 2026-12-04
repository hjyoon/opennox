package legacy

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func fsAccess(path string) int32 {
	_, err := ifs.Stat(path)
	if os.IsNotExist(err) {
		return int32(-1)
	} else if err != nil {
		return int32(-2)
	}
	return int32(0)
}

func validateMapFile4CF470(name string, expected uint32) uint32 {
	if expected == 0 {
		return 6
	}
	if end := strings.IndexByte(name, 0); end >= 0 {
		name = name[:end]
	}
	path := name
	if !strings.ContainsAny(name, "/\\") {
		prefix := "maps\\" + name[:min(len(name), 1018)]
		separator := memmap.Slice(0x587000, 191672)[:2]
		path = prefix[:len(prefix)-4] + alloc.GoStringS(separator) + name
	}
	if fsAccess(path) == -1 {
		return 0
	}
	var status uint32
	if fsAccess(path) == -1 {
		status = 1
	}
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return status
	}
	defer cryptfile.Close()
	status |= 2
	if magic, err := cryptfile.Global().ReadU32(); err == nil && magic == maps.Magic {
		if crc, err := cryptfile.Global().ReadAlignedU32(); err == nil && crc == expected {
			status |= 4
		}
	}
	return status
}

func readMapRuleFile4D0670(path string) bool {
	in, err := ifs.Open(path)
	if err != nil {
		return false
	}
	file := binfile.NewTextFile(in)
	defer file.Close()
	mode := noxflags.GameModeMask
	ctx := context.Background()
	for {
		line, readErr := file.ReadString()
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return true
		}
		line = line[:min(len(line), 254)]
		if end := bytes.IndexAny(line, "\x00\n"); end >= 0 {
			line = line[:end]
		}
		if len(line) != 0 {
			if section := mapRuleModeByName(string(line)); section != 0 {
				mode = section
			} else if noxflags.HasGame(mode) {
				// Legacy wide printf %S widens each byte before passing the
				// command to the Go console.
				command := make([]rune, len(line))
				for i, v := range line {
					command[i] = rune(v)
				}
				ExecConsoleCmd(ctx, string(command))
			}
		}
		if readErr != nil {
			return true
		}
	}
}

func Nox_xxx_mapValidateMB_4CF470(name string, expectedCRC uint32) int {
	return int(validateMapFile4CF470(name, expectedCRC))
}

func loadMapRules4D0550(filename string, readRules func(string) bool) bool {
	if nul := strings.IndexByte(filename, 0); nul >= 0 {
		filename = filename[:nul]
	}
	if len(filename) < 4 {
		return false
	}
	stem := filename[:len(filename)-4]
	userPrefix := stem
	if slash := strings.LastIndexByte(stem, '\\'); slash > 0 {
		userPrefix = stem[:slash+1]
	}
	if !readRules(userPrefix + "user.rul") {
		readRules(stem + ".rul")
	}
	return true
}

func LoadMapRules_4D0550(filename string) {
	loadMapRules4D0550(filename, readMapRuleFile4D0670)
}

var mapRuleModes = [...]struct {
	mode  noxflags.GameFlag
	token string
}{
	{noxflags.GameModeElimination, "[ELIMINATION]"},
	{noxflags.GameModeArena, "[DEATHMATCH]"},
	{noxflags.GameModeCTF, "[CAPTURE_THE_FLAG]"},
	{noxflags.GameModeKOTR, "[KING_OF_THE_REALM]"},
	{noxflags.GameModeFlagBall, "[FLAGBALL]"},
	{noxflags.GameModeMask, "[COMMON]"},
	{noxflags.GameModeQuest, "[QUEST]"},
}

func mapRuleModeName57A1B0(mode noxflags.GameFlag) string {
	mode &= noxflags.GameModeMask
	for _, row := range mapRuleModes {
		if row.mode == mode {
			return row.token
		}
	}
	return ""
}

func mapRuleModeByName(token string) noxflags.GameFlag {
	for _, row := range mapRuleModes {
		if token == row.token {
			return row.mode
		}
	}
	return 0
}
