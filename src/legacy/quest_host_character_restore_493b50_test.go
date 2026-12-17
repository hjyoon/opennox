package legacy

import (
	"path/filepath"
	"testing"

	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestQuestHostCharacterRestoreReadsPathAfterSend_493B50(t *testing.T) {
	InitBlobData()
	info := clientSaveFileInfo()
	previousInfo, previousSend, previousFlags := *info, SendServerPlayerSave_41CC00, noxflags.GetGame()
	t.Cleanup(func() {
		*info, SendServerPlayerSave_41CC00 = previousInfo, previousSend
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | noxflags.GameModeQuest)
	dir := t.TempDir()
	initial, replacement := filepath.Join(dir, "J00.plr"), filepath.Join(dir, "J01.plr")
	writeQuestHostCharacterFixture(t, initial, 2)
	writeQuestHostCharacterFixture(t, replacement, 7)
	if err := copyClientSavePath(info.PathBuf[:], initial); err != nil {
		t.Fatal(err)
	}
	SendServerPlayerSave_41CC00 = func(path string) {
		if path != initial {
			t.Fatalf("sent %q, want %q", path, initial)
		}
		if err := copyClientSavePath(info.PathBuf[:], replacement); err != nil {
			t.Fatal(err)
		}
	}
	restoreQuestHostCharacter_493B50()
	if info.Path() != replacement || info.Stage != 7 {
		t.Fatalf("loaded %q stage %d, want %q stage 7", info.Path(), info.Stage, replacement)
	}
}

func writeQuestHostCharacterFixture(t *testing.T, path string, stage byte) {
	t.Helper()
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	if err := cf.WriteU32(clientSaveInfoSectionID); err != nil {
		t.Fatal(err)
	}
	cf.SectionStart()
	if err := saveFileInfoSection(cf, &server.SaveGameInfo{Stage: stage}); err != nil {
		t.Fatal(err)
	}
	cf.SectionEnd()
	if err := cf.WriteU32(0); err != nil {
		t.Fatal(err)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
}
