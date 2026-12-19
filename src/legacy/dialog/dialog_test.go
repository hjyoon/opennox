//go:build !server

package dialog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"
	"github.com/shoenig/test/must"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func platformTicks() uint64 {
	return uint64(platform.Ticks() / time.Millisecond)
}

func newTestDialog(t *testing.T) *Dialog {
	oldClock := timer.PlatformTicks
	timer.PlatformTicks = platformTicks
	t.Cleanup(func() { timer.PlatformTicks = oldClock })

	handles.InitHigh()
	t.Cleanup(func() {
		handles.Release()
	})
	// Initialize audio.
	ail.Startup()
	dr := ail.WaveOutOpen()
	t.Cleanup(ail.Shutdown)

	pushMusicPause := func() {}
	popMusicPause := func() {}
	musicStreamActive := func() bool { return false }
	setInitWord_69F3FC := func(v uint32) {
	}
	musicUsingCDInstallPath := func() uint32 {
		return 0
	}

	var (
		playbackPhase_69F324      uint32
		initialized_69F3F8        uint32
		musicPauseHeld_69F400     uint32
		audioDriver_69F408        ail.Driver
		usingCDInstallPath_5A4FE8 uint32
		enabled_5A4FE0            uint32
		playingVolume_69F320      uint32
	)

	sm := strman.New()
	err := sm.ReadJSON("testdata/dialogs.json")
	must.NoError(t, err)
	return NewDialog(
		"testdata",
		&enabled_5A4FE0,
		&playbackPhase_69F324,
		&musicPauseHeld_69F400,
		&usingCDInstallPath_5A4FE8,
		&initialized_69F3F8,
		&audioDriver_69F408,
		&playingVolume_69F320,
		func() *strman.StringManager {
			return sm
		},
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		new(timer.TimerGroup),
		nil,

		func() ail.Driver {
			return dr
		},
		pushMusicPause,
		popMusicPause,
		musicStreamActive,

		setInitWord_69F3FC,
		musicUsingCDInstallPath,
	)
}

func TestDialogIntegration(t *testing.T) {
	// The dialog state machine needs a working stream but no physical device.
	// OpenAL Soft's null backend makes this deterministic on headless hosts.
	t.Setenv("ALSOFT_DRIVERS", "null")
	d := newTestDialog(t)

	must.EqOp(t, false, d.IsInitialized())
	must.EqOp(t, 0, d.State())
	must.EqOp(t, "", d.RequestedFile())
	must.EqOp(t, "", d.CurrentPlayingFile())

	d.InitDialogAudio_44D810() // Part of init, one file being load with volume 0
	must.EqOp(t, 0, d.State())
	must.EqOp(t, "empty", d.RequestedFile())
	must.EqOp(t, "", d.CurrentPlayingFile())
	must.EqOp(t, true, d.IsInitialized())

	d.UpdateDialogAudio_44D3A0()
	must.EqOp(t, 2, d.State())
	d.UpdateDialogAudio_44D3A0()
	must.EqOp(t, 3, d.State())
	must.EqOp(t, "empty", d.RequestedFile())
	must.EqOp(t, "empty", d.CurrentPlayingFile())

	must.EqOp(t, 4, d.GetStream().Status())
	must.EqOp(t, 0, d.GetStream().Position())
}

func TestMissingDialogFileReturnsDirectlyToIdle(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	for _, tc := range []struct {
		name string
		cd   func() string
	}{
		{"without_cd_lookup", nil},
		{"without_cd_path", func() string { return "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := newTestDialog(t)
			d.cdInstallDir = tc.cd
			d.InitDialogAudio_44D810()
			d.QueueDialogFile_44D900("missing-dialog-fixture", 100)
			d.UpdateDialogAudio_44D3A0()
			if d.State() != dialogIdle || d.DialogAudioActive_44D930() {
				t.Fatalf("missing file left phase %d and request %q", d.State(), d.RequestedFile())
			}
		})
	}
}

func TestDialogResolvesBorrowedFilenameAtStreamOpen_44D660(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	d := newTestDialog(t)
	d.InitDialogAudio_44D810()
	filename := []byte("missing-fixture\x00")
	d.QueueDialogFileRef_44D900(&filename[0], 33)
	copy(filename, "empty\x00")
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogReady || d.GetStream() == 0 || d.RequestedFile() != "empty" {
		t.Fatalf("the stream did not open the current filename: %#v", d)
	}
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying || d.CurrentPlayingFile() != "empty" {
		t.Fatalf("the borrowed request did not enter playback: %#v", d)
	}
	for _, tc := range []struct {
		volume int64
		word   uint32
	}{
		{volume: 101, word: 100},
		{volume: 0x100000004, word: 4},
		{volume: 0x80000000, word: 0x80000000},
		{volume: -1, word: 0xffffffff},
	} {
		d.QueueDialogFileRef_44D900(&filename[0], int(tc.volume))
		if got := d.requestedVolume_69F328; got != tc.word {
			t.Errorf("request volume %#x encoded as %#x, want %#x", tc.volume, got, tc.word)
		}
	}
}

func TestDialogReplacesEqualFilenamesFromDistinctReferences(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	d := newTestDialog(t)
	d.dir = filepath.Join(t.TempDir(), "release.v1")
	if err := os.Mkdir(d.dir, 0700); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/empty.wav")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d.dir, "empty.wav"), data, 0600); err != nil {
		t.Fatal(err)
	}
	first, next := []byte("empty\x00"), []byte("empty\x00")
	d.InitDialogAudio_44D810()
	d.QueueDialogFileRef_44D900(&first[0], 100)
	d.UpdateDialogAudio_44D3A0()
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying {
		t.Fatalf("first request phase = %d, want playing", d.State())
	}
	d.QueueDialogFileRef_44D900(&first[0], 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying {
		t.Fatalf("same reference changed playing phase to %d", d.State())
	}
	d.QueueDialogFileRef_44D900(&next[0], 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogFadingOut {
		t.Fatalf("different reference kept phase %d, want fading out", d.State())
	}
	d.fadeTimers_69F330.Timers[0].Current = 0
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogIdle || !d.DialogAudioActive_44D930() {
		t.Fatalf("old dialogue closed in phase %d with request %q", d.State(), d.RequestedFile())
	}
}

func TestDialogLocalizedVoiceRecordIdentity(t *testing.T) {
	t.Setenv("ALSOFT_DRIVERS", "null")
	path := filepath.Join(t.TempDir(), "voices.json")
	data := []byte(`{
		"entries": [
			{"id":"dlg:First", "vals":[{"str":"First", "str2":"empty"}, {"str":"Second variant", "str2":"empty"}]},
			{"id":"dlg:Second", "vals":[{"str":"Second", "str2":"empty"}]},
			{"id":"dlg:Silent", "vals":[{"str":"Silent"}]}
		]
	}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	localized := strman.New()
	if err := localized.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	firstEntry, _ := localized.GetInFile("First", "dlg")
	firstAgain, _ := localized.Get("DLG:FIRST")
	second, _ := localized.GetVariant("dlg:Second")
	silent, _ := localized.GetVariant("dlg:Silent")
	first, variation := firstEntry.Vals[0], firstEntry.Vals[1]
	firstRef := VoiceFileRef_40F2A9(first)
	if firstRef == nil || firstRef != VoiceFileRef_40F2A9(firstAgain.Vals[0]) || VoiceFileRef_40F2A9(silent) != nil {
		t.Fatal("a localized record lost its stable reference or a text-only record acquired one")
	}
	for _, other := range []strman.Variant{second, variation} {
		if ref := VoiceFileRef_40F2A9(other); ref == nil || ref == firstRef {
			t.Fatalf("distinct record %q reused the first voice reference", other.Str)
		}
	}
	d := newTestDialog(t)
	d.InitDialogAudio_44D810()
	d.QueueLocalizedDialog_44D900(first, 100)
	d.UpdateDialogAudio_44D3A0()
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying || d.playingFile_69F390.ref != firstRef {
		t.Fatalf("initial dialog request did not start: %#v", d)
	}
	d.QueueLocalizedDialog_44D900(firstAgain.Vals[0], 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogPlaying {
		t.Fatalf("repeat of the same localized record changed the playback phase: %#v", d)
	}
	d.QueueLocalizedDialog_44D900(second, 100)
	d.UpdateDialogAudio_44D3A0()
	if d.State() != dialogFadingOut || d.requestedFile_69F32C.ref != VoiceFileRef_40F2A9(second) {
		t.Fatalf("a second record with the same WAV did not replace the request: %#v", d)
	}
}

func TestStockDialogVoiceRecords_40F2A9(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_VOICE_RECORDS")
	if path == "" {
		t.Skip("stock CSF and original voice-record trace are required")
	}
	var records []struct {
		Filename string
		Variants []struct {
			Label strman.ID
			Index int
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	localized := strman.New()
	if err := localized.ReadCSF(os.Getenv("NOX_STOCK_CSF")); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, record := range records {
		refs := make(map[*byte]bool, len(record.Variants))
		for _, row := range record.Variants {
			entry, ok := localized.Get(row.Label)
			if !ok || row.Index >= len(entry.Vals) {
				t.Fatalf("missing voice record %s[%d]", row.Label, row.Index)
			}
			variant := entry.Vals[row.Index]
			ref := VoiceFileRef_40F2A9(variant)
			if name := alloc.GoString(ref); name != record.Filename || refs[ref] || ref != VoiceFileRef_40F2A9(variant) {
				t.Fatalf("%s[%d] returned %q or reused another record's reference, want %q", row.Label, row.Index, name, record.Filename)
			}
			refs[ref] = true
			count++
		}
	}
	t.Logf("checked %d voice records across %d shared filenames", count, len(records))
}
