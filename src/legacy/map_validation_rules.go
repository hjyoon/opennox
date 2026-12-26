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
	"github.com/opennox/opennox/v1/server"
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

const (
	MapFileReadOnly   = 0x01 // GAME.EXE 004CF574 sets it after the write-access check.
	MapFileOpened     = 0x02 // GAME.EXE 004CF595 sets it after opening the encrypted map.
	MapFileCRCMatches = 0x04 // GAME.EXE 004CF5D0 sets it after comparing the aligned CRC.

	mapDirectorySeparatorOffset_5B5CB8 = 0x5B5CB8 - 0x587000 // GAME.EXE 004CF4ED appends it.
)

// validateMapCRC_4CF470 checks the local map and reports its file status.
// GAME.EXE PE32 file offset 0xCF470.
func validateMapCRC_4CF470(mapFilename string, expectedCRC uint32, legacyStream bool) uint32 {
	if expectedCRC == 0 {
		return MapFileOpened | MapFileCRCMatches
	}
	if end := strings.IndexByte(mapFilename, 0); end >= 0 {
		mapFilename = mapFilename[:end]
	}
	mapPath := mapFilename
	if !strings.ContainsAny(mapFilename, "/\\") {
		prefix := "maps\\" + mapFilename[:min(len(mapFilename), 1018)]
		separator := memmap.Slice(0x587000, mapDirectorySeparatorOffset_5B5CB8)[:2]
		mapPath = prefix[:len(prefix)-4] + alloc.GoStringS(separator) + mapFilename
	}
	mapInfo, err := ifs.Stat(mapPath)
	if err != nil {
		return 0
	}
	var status uint32
	// The Windows CRT used at 004CF567 tests the read-only file attribute.
	if mapInfo.Mode().Perm()&0o222 == 0 {
		status = MapFileReadOnly
	}
	var (
		mapFile   *cryptfile.CryptFile
		closeFile func() error
	)
	if legacyStream {
		err = cryptfile.OpenGlobal_426910(mapPath, cryptfile.ReadOnly, crypt.MapKey)
		mapFile, closeFile = cryptfile.Global(), cryptfile.CloseGlobal_4269F0
	} else {
		mapFile, err = cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, crypt.MapKey)
		closeFile = mapFile.Close
	}
	if err != nil {
		if !os.IsNotExist(err) {
			binfile.Log.Println(err)
		}
		return status
	}
	defer closeFile()
	status |= MapFileOpened
	if magic, err := mapFile.ReadU32(); err == nil && magic == maps.Magic {
		if crc, err := mapFile.ReadAlignedU32(); err == nil && crc == expectedCRC {
			status |= MapFileCRCMatches
		}
	}
	return status
}

func applyMapRuleConsoleFile_4D0670(rulePath string) bool {
	return applyMapRuleConsoleFileInWorld_4D0670(context.Background(), nil, rulePath)
}

func applyMapRuleConsoleFileInWorld_4D0670(ctx context.Context, world *server.Server, rulePath string) bool {
	const mapRuleConsoleTextLimit_4D06BA = 254 // GAME.EXE passes 255 bytes including the terminator.
	in, err := ifs.Open(rulePath)
	if err != nil {
		return false
	}
	file := binfile.NewTextFile(in)
	defer file.Close()
	ruleMode := noxflags.GameModeMask
	for {
		line, readErr := file.ReadLinePrefix(mapRuleConsoleTextLimit_4D06BA)
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return true
		}
		if end := bytes.IndexAny(line, "\x00\n"); end >= 0 {
			line = line[:end]
		}
		if len(line) != 0 {
			if section := mapRuleModeFromHeader_57AE30(string(line)); section != 0 {
				ruleMode = section
			} else if GameFlagsInWorld_40A5B0(world).Has(ruleMode) {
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
	return int(validateMapCRC_4CF470(mapFilename, expectedCRC, false))
}

func applyMapRuleFiles_4D0550(mapFilename string, readRules func(string) bool) bool {
	return applyMapRuleFilesInWorld_4D0550(nil, mapFilename, readRules)
}

func applyMapRuleFilesInWorld_4D0550(world *server.Server, mapFilename string, readRules func(string) bool) bool {
	if nul := strings.IndexByte(mapFilename, 0); nul >= 0 {
		mapFilename = mapFilename[:nul]
	}
	if len(mapFilename) < 4 {
		return false
	}
	mapPathWithoutExtension := mapFilename[:len(mapFilename)-4]
	userRulePrefix := mapFilename
	if slash := strings.LastIndexByte(mapFilename, '\\'); slash > 0 {
		userRulePrefix = mapFilename[:slash+1]
	}
	if !readRules(userRulePrefix + "user.rul") {
		readRules(mapPathWithoutExtension + ".rul")
	}
	// GAME.EXE 004D063F checks the connection mode after applying the local rules.
	if ConnectionModeInWorld_43AF70(world) == 1 {
		readRules(internetRuleFilename)
	}
	return true
}

func LoadMapRules_4D0550(mapFilename string) {
	applyMapRuleFiles_4D0550(mapFilename, applyMapRuleConsoleFile_4D0670)
}

type mapRuleConsoleServerKey struct{}

// MapRuleConsoleServer returns the server whose map invoked the command.
func MapRuleConsoleServer(ctx context.Context) Server {
	s, _ := ctx.Value(mapRuleConsoleServerKey{}).(Server)
	return s
}

// LoadMapRulesInWorld_4D0550 applies the map settings to the server loading it.
func LoadMapRulesInWorld_4D0550(s Server, mapFilename string) {
	world := s.S()
	ctx := context.WithValue(context.Background(), mapRuleConsoleServerKey{}, s)
	applyMapRuleFilesInWorld_4D0550(world, mapFilename, func(path string) bool {
		return applyMapRuleConsoleFileInWorld_4D0670(ctx, world, path)
	})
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
