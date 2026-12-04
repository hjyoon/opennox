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

func validateMapCRC_4CF470(mapFilename string, expectedCRC uint32) uint32 {
	if expectedCRC == 0 {
		return 6
	}
	if end := strings.IndexByte(mapFilename, 0); end >= 0 {
		mapFilename = mapFilename[:end]
	}
	mapPath := mapFilename
	if !strings.ContainsAny(mapFilename, "/\\") {
		prefix := "maps\\" + mapFilename[:min(len(mapFilename), 1018)]
		separator := memmap.Slice(0x587000, 191672)[:2]
		mapPath = prefix[:len(prefix)-4] + alloc.GoStringS(separator) + mapFilename
	}
	if fsAccess(mapPath) == -1 {
		return 0
	}
	var status uint32
	if fsAccess(mapPath) == -1 {
		status = 1
	}
	if err := cryptfile.OpenGlobal(mapPath, cryptfile.ReadOnly, crypt.MapKey); err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return status
	}
	defer cryptfile.Close()
	status |= 2
	if magic, err := cryptfile.Global().ReadU32(); err == nil && magic == maps.Magic {
		if crc, err := cryptfile.Global().ReadAlignedU32(); err == nil && crc == expectedCRC {
			status |= 4
		}
	}
	return status
}

func applyMapRuleConsoleFile_4D0670(rulePath string) bool {
	in, err := ifs.Open(rulePath)
	if err != nil {
		return false
	}
	file := binfile.NewTextFile(in)
	defer file.Close()
	ruleMode := noxflags.GameModeMask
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
			if section := mapRuleModeFromHeader_57AE30(string(line)); section != 0 {
				ruleMode = section
			} else if noxflags.HasGame(ruleMode) {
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

func ValidateMapCRC_4CF470(mapFilename string, expectedCRC uint32) int {
	return int(validateMapCRC_4CF470(mapFilename, expectedCRC))
}

func applyMapRuleFiles_4D0550(mapFilename string, readRules func(string) bool) bool {
	if nul := strings.IndexByte(mapFilename, 0); nul >= 0 {
		mapFilename = mapFilename[:nul]
	}
	if len(mapFilename) < 4 {
		return false
	}
	mapPathWithoutExtension := mapFilename[:len(mapFilename)-4]
	userRulePrefix := mapPathWithoutExtension
	if slash := strings.LastIndexByte(mapPathWithoutExtension, '\\'); slash > 0 {
		userRulePrefix = mapPathWithoutExtension[:slash+1]
	}
	if !readRules(userRulePrefix + "user.rul") {
		readRules(mapPathWithoutExtension + ".rul")
	}
	return true
}

func LoadMapRules_4D0550(mapFilename string) {
	applyMapRuleFiles_4D0550(mapFilename, applyMapRuleConsoleFile_4D0670)
}

// GAME.EXE 0057AE30 scans the seven PE32 header records at 005D3390.
var mapRuleHeaders_5D3390 = [...]struct {
	mode   noxflags.GameFlag // PE32 +0x04.
	header string            // PE32 +0x00, a narrow string pointer.
}{
	{noxflags.GameModeElimination, "[ELIMINATION]"},
	{noxflags.GameModeArena, "[DEATHMATCH]"},
	{noxflags.GameModeCTF, "[CAPTURE_THE_FLAG]"},
	{noxflags.GameModeKOTR, "[KING_OF_THE_REALM]"},
	{noxflags.GameModeFlagBall, "[FLAGBALL]"},
	{noxflags.GameModeMask, "[COMMON]"},
	{noxflags.GameModeQuest, "[QUEST]"},
}

func mapRuleHeaderForMode_57A1B0(mode noxflags.GameFlag) string {
	mode &= noxflags.GameModeMask
	for _, row := range mapRuleHeaders_5D3390 {
		if row.mode == mode {
			return row.header
		}
	}
	return ""
}

func mapRuleModeFromHeader_57AE30(header string) noxflags.GameFlag {
	for _, row := range mapRuleHeaders_5D3390 {
		if header == row.header {
			return row.mode
		}
	}
	return 0
}
