package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func resetQuestJournal500540(t *testing.T) {
	t.Helper()
	QuestJournalDelete5007E0("*:*")
	t.Cleanup(func() {
		QuestJournalDelete5007E0("*:*")
	})
}

func readQuestJournalTestPayload(t *testing.T, payload []byte) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "quest-journal.bin")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	return questJournalReadNative500B70(cf)
}

func readQuestJournalWriteTestPayload(t *testing.T, payload []byte) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "quest-journal-write.bin")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	return questJournalWriteNative500A60(cf)
}

func TestQuestJournalNativeLayout500540(t *testing.T) {
	resetQuestJournal500540(t)
	entry := questJournalSet500540("War01a:Layout", 0, 0)
	if entry == nil {
		t.Fatal("cannot allocate quest-journal entry")
	}

	wantNext, wantPrev, wantSize := uintptr(140), uintptr(144), uintptr(148)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		wantNext, wantPrev, wantSize = 144, 152, 160
	}
	if got := unsafe.Offsetof(entry.Kind); got != 132 {
		t.Fatalf("kind offset = %d, want 132", got)
	}
	if got := unsafe.Offsetof(entry.Value); got != 136 {
		t.Fatalf("value offset = %d, want 136", got)
	}
	if got := unsafe.Offsetof(entry.Next); got != wantNext {
		t.Fatalf("next offset = %d, want %d", got, wantNext)
	}
	if got := unsafe.Offsetof(entry.Prev); got != wantPrev {
		t.Fatalf("prev offset = %d, want %d", got, wantPrev)
	}
	if got := unsafe.Sizeof(*entry); got != wantSize {
		t.Fatalf("native entry size = %d, want %d", got, wantSize)
	}
}

func TestQuestJournalWriteNative500A60ExactVersion1Payload(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeCoop)
	if questJournalSet500540("War01a:Count", 0, 0x89abcdef) == nil {
		t.Fatal("cannot create numeric entry")
	}
	if questJournalSet500540("War01a:Open", 1, 1) == nil {
		t.Fatal("cannot create boolean entry")
	}

	got := writePlayerSaveTestPayload(t, questJournalWriteNative500A60)
	want, err := hex.DecodeString(
		"0100" +
			"02000000" +
			"0b5761723031613a4f70656e0100000001000000" +
			"0c5761723031613a436f756e7400000000efcdab89",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("quest-journal payload = %x, want %x", got, want)
	}
}

func TestQuestJournalWriteNative500A60ReadModeUsesTransferredFields(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeCoop)
	entry := questJournalSet500540("War01a:Old", 2, 0xaabbccdd)
	if entry == nil {
		t.Fatal("cannot create quest-journal entry")
	}

	payload, err := hex.DecodeString(
		"0100" +
			"78563412" + // The transferred count does not control traversal.
			"034e6577" + // Replace exactly three name bytes; do not append NUL.
			"00000000" + // Reloaded kind 0 enables the value transfer.
			"21436587",
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := readQuestJournalWriteTestPayload(t, payload); err != nil {
		t.Fatal(err)
	}

	if got, want := questJournalEntryName500540(entry), "New01a:Old"; got != want {
		t.Fatalf("read-mode name = %q, want %q", got, want)
	}
	if got, want := uint32(entry.Kind), uint32(0); got != want {
		t.Fatalf("read-mode kind = %d, want %d", got, want)
	}
	if got, want := uint32(entry.Value), uint32(0x87654321); got != want {
		t.Fatalf("read-mode value = %#08x, want %#08x", got, want)
	}
}

func TestQuestJournalWriteNative500A60RejectsOnlySignedNewerVersion(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeCoop)

	if err := readQuestJournalWriteTestPayload(t, []byte{2, 0}); err == nil || !strings.Contains(err.Error(), "unsupported quest-journal version 2") {
		t.Fatalf("version 2 error = %v, want unsupported-version error", err)
	}
	if err := readQuestJournalWriteTestPayload(t, []byte{0xff, 0xff, 0, 0, 0, 0}); err != nil {
		t.Fatalf("signed version -1 was rejected: %v", err)
	}
}

func TestQuestJournalSet500540PreservesEntryKind(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeCoop)
	if questJournalSet500540("War01a:StableKind", 0, 3) == nil {
		t.Fatal("cannot create quest-journal entry")
	}
	if questJournalSet500540("war01A:stablekind", 1, 7) == nil {
		t.Fatal("cannot update quest-journal entry")
	}

	got := writePlayerSaveTestPayload(t, questJournalWriteNative500A60)
	want, err := hex.DecodeString(
		"010001000000" +
			"115761723031613a537461626c654b696e64" +
			"0000000007000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("updated quest-journal payload = %x, want %x", got, want)
	}
}

func TestQuestJournalPublicSettersPreserveValueBitsAndCreationKind(t *testing.T) {
	resetQuestJournal500540(t)
	QuestJournalSetInt500540("War01a:Int", -2147483648)
	QuestJournalSetFloat5006B0("War01a:Float", math.Float32frombits(0xffc12345))

	intEntry := questJournalFind5005E0("war01A:int")
	floatEntry := questJournalFind5005E0("war01A:float")
	if intEntry == nil || floatEntry == nil {
		t.Fatalf("setter entries = %p/%p, want both non-nil", intEntry, floatEntry)
	}
	if got := uint32(intEntry.Kind); got != 0 {
		t.Fatalf("int kind = %d, want 0", got)
	}
	if got := uint32(intEntry.Value); got != 0x80000000 {
		t.Fatalf("int value = %08x, want 80000000", got)
	}
	if got := uint32(floatEntry.Kind); got != 1 {
		t.Fatalf("float kind = %d, want 1", got)
	}
	if got := uint32(floatEntry.Value); got != 0xffc12345 {
		t.Fatalf("float value = %08x, want ffc12345", got)
	}

	QuestJournalSetFloat5006B0("WAR01A:INT", math.Float32frombits(0x3f800000))
	if got := uint32(intEntry.Kind); got != 0 {
		t.Fatalf("updated int kind = %d, want creation kind 0", got)
	}
	if got := uint32(intEntry.Value); got != 0x3f800000 {
		t.Fatalf("updated int value = %08x, want 3f800000", got)
	}
}

func TestQuestJournalSet500540OriginalReturnContract(t *testing.T) {
	resetQuestJournal500540(t)

	first, result := questJournalSetResult500540("War01a:First", 0, 3)
	if first == nil {
		t.Fatal("first insertion did not allocate an entry")
	}
	if result != nil {
		t.Fatalf("first insertion result = %p, want nil previous head", result)
	}
	if questJournalHead_753B74 != first || first.Next != nil || first.Prev != nil {
		t.Fatal("first insertion did not establish a singleton list")
	}

	second, result := questJournalSetResult500540("War01a:Second", 1, 5)
	if second == nil {
		t.Fatal("second insertion did not allocate an entry")
	}
	if result != first {
		t.Fatalf("second insertion result = %p, want previous head %p", result, first)
	}
	if questJournalHead_753B74 != second || second.Next != first || second.Prev != nil || first.Prev != second {
		t.Fatal("second insertion did not prepend the original doubly linked list")
	}

	updated, result := questJournalSetResult500540("war01A:first", 1, 7)
	if updated != first || result != first {
		t.Fatalf("update result = entry %p/raw %p, want existing entry %p", updated, result, first)
	}
	if uint32(first.Kind) != 0 || uint32(first.Value) != 7 {
		t.Fatalf("updated entry = kind %d/value %d, want 0/7", uint32(first.Kind), uint32(first.Value))
	}
	if questJournalHead_753B74 != second {
		t.Fatal("updating an existing entry changed the list head")
	}
}

func TestQuestJournalFind5005E0UsesBytewiseCInsensitiveComparison(t *testing.T) {
	resetQuestJournal500540(t)
	entry := questJournalSet500540("War01a:K", 0, 1)
	if entry == nil {
		t.Fatal("cannot allocate quest-journal entry")
	}
	if got := questJournalFind5005E0("war01A:k"); got != entry {
		t.Fatalf("ASCII case-insensitive lookup = %p, want %p", got, entry)
	}
	if got := questJournalFind5005E0("War01a:\u212a"); got != nil {
		t.Fatalf("Unicode-fold lookup = %p, want nil bytewise C comparison", got)
	}
}

func TestQuestJournalGetInt500750ReturnsExactDwordBits(t *testing.T) {
	resetQuestJournal500540(t)
	if got := QuestJournalGetInt500750("War01a:Missing"); got != 0 {
		t.Fatalf("missing value = %d, want 0", got)
	}

	entry := questJournalSet500540("War01a:Value", 1, 0)
	if entry == nil {
		t.Fatal("cannot allocate quest-journal entry")
	}
	for _, value := range []uint32{0, 1, 0x7fffffff, 0x80000000, 0xffffffff} {
		if got := questJournalSet500540("WAR01A:VALUE", 0, value); got != entry {
			t.Fatalf("update for value %#08x returned %p, want %p", value, got, entry)
		}
		if got, want := QuestJournalGetInt500750("war01A:value"), int32(value); got != want {
			t.Fatalf("value bits %#08x = %d, want %d", value, got, want)
		}
	}
	if uint32(entry.Kind) != 1 {
		t.Fatalf("getter changed or rejected Boolean entry kind %d", uint32(entry.Kind))
	}
}

func TestQuestJournalGetFloat500770MatchesX87FloatRoundTrip(t *testing.T) {
	resetQuestJournal500540(t)
	if got := math.Float32bits(QuestJournalGetFloat500770("War01a:Missing")); got != 0 {
		t.Fatalf("missing value bits = %#08x, want 0", got)
	}

	entry := questJournalSet500540("War01a:Value", 1, 0)
	if entry == nil {
		t.Fatal("cannot allocate quest-journal entry")
	}
	tests := []struct {
		stored uint32
		want   uint32
	}{
		{0x00000000, 0x00000000},
		{0x80000000, 0x80000000},
		{0x00000001, 0x00000001},
		{0x007fffff, 0x007fffff},
		{0x3f800000, 0x3f800000},
		{0x7f7fffff, 0x7f7fffff},
		{0x7f800000, 0x7f800000},
		{0xff800000, 0xff800000},
		{0x7fc12345, 0x7fc12345},
		{0xffc12345, 0xffc12345},
		{0x7f812345, 0x7fc12345},
		{0xff812345, 0xffc12345},
	}
	for _, tc := range tests {
		if got := questJournalSet500540("WAR01A:VALUE", 0, tc.stored); got != entry {
			t.Fatalf("update for bits %#08x returned %p, want %p", tc.stored, got, entry)
		}
		got := math.Float32bits(QuestJournalGetFloat500770("war01A:value"))
		if got != tc.want {
			t.Fatalf("stored bits %#08x = %#08x, want %#08x", tc.stored, got, tc.want)
		}
	}
	if uint32(entry.Kind) != 1 {
		t.Fatalf("getter changed or rejected Boolean entry kind %d", uint32(entry.Kind))
	}
}

func TestQuestJournalSet500540RejectsOnlyUnsafeNameBoundary(t *testing.T) {
	resetQuestJournal500540(t)
	valid := strings.Repeat("v", 130) + ":"
	if len(valid) != 131 {
		t.Fatalf("valid fixture length = %d, want 131", len(valid))
	}
	entry, _ := questJournalSetResult500540(valid, 0, 1)
	if entry == nil {
		t.Fatal("131-byte journal name was rejected")
	}

	invalid := strings.Repeat("x", 131) + ":"
	if len(invalid) != 132 {
		t.Fatalf("invalid fixture length = %d, want 132", len(invalid))
	}
	head := questJournalHead_753B74
	entry, result := questJournalSetResult500540(invalid, 0, 2)
	if entry != nil || result != nil {
		t.Fatalf("132-byte journal name result = entry %p/raw %p, want nil/nil", entry, result)
	}
	if questJournalHead_753B74 != head {
		t.Fatal("rejected journal name changed the list head")
	}
}

func TestQuestJournalReadNative500B70RoundTrip(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeCoop)
	payload, err := hex.DecodeString(
		"0100" +
			"02000000" +
			"0c5761723031613a436f756e74000000002a000000" +
			"0b5761723031613a4f70656e0100000001000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := readQuestJournalTestPayload(t, payload); err != nil {
		t.Fatal(err)
	}
	if questJournalFind5005E0("war01A:COUNT") == nil {
		t.Fatal("numeric entry was not restored case-insensitively")
	}
	if questJournalFind5005E0("WAR01A:open") == nil {
		t.Fatal("boolean entry was not restored case-insensitively")
	}

	// GAME.EXE inserts each restored entry at the list head, so a subsequent
	// write has the same values but the opposite entry order.
	got := writePlayerSaveTestPayload(t, questJournalWriteNative500A60)
	want, err := hex.DecodeString(
		"0100" +
			"02000000" +
			"0b5761723031613a4f70656e0100000001000000" +
			"0c5761723031613a436f756e74000000002a000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("round-trip payload = %x, want %x", got, want)
	}
}

func TestQuestJournalSaveKeepsWorldRecordsSeparate(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, noxflags.GameModeArena)
	const mapName = "MapBeta"
	const count, fraction = "MapBeta:Count", "MapBeta:Fraction"
	world := &server.Server{}
	world.GameFlags.Flags_5D53A4 = noxflags.GameModeCoop
	SetQuestJournalMapNameInWorld_500510(world, mapName)
	QuestJournalSetInt500540(count, 100)
	QuestJournalSetIntInWorld_500540(world, "Count", 47)
	QuestJournalSetFloatInWorld_5006B0(world, "Fraction", -3.5)

	payload := writePlayerSaveTestPayload(t, func(cf *cryptfile.CryptFile) error {
		return questJournalWriteInWorld_500A60(world, cf)
	})
	want := []byte{1, 0, 2, 0, 0, 0}
	appendEntry := func(name string, kind, value uint32) {
		want = append(want, byte(len(name)))
		want = append(want, name...)
		want = binary.LittleEndian.AppendUint32(want, kind)
		want = binary.LittleEndian.AppendUint32(want, value)
	}
	appendEntry(fraction, 1, math.Float32bits(-3.5))
	appendEntry(count, 0, 47)
	if !bytes.Equal(payload, want) {
		t.Fatalf("saved quest journal = %x, want %x", payload, want)
	}

	restored := &server.Server{}
	SetQuestJournalMapNameInWorld_500510(restored, mapName)
	QuestJournalSetIntInWorld_500540(restored, "Stale", 9)
	path := filepath.Join(t.TempDir(), "quest-journal.bin")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := questJournalReadInWorld_500B70(restored, file); err != nil {
		t.Fatal(err)
	}
	if QuestJournalGetIntInWorld_500750(restored, "count") != 47 || QuestJournalGetFloatInWorld_500770(restored, "fraction") != -3.5 ||
		QuestJournalGetIntInWorld_500750(restored, "Stale") != 0 || questJournalEntryName500540(restored.QuestJournal.Head) != count {
		t.Error("loading the save did not restore the entries in the original insertion order")
	}
	if QuestJournalGetInt500750(count) != 100 || QuestJournalGetFloatInWorld_500770(world, fraction) != -3.5 {
		t.Error("loading the save changed another world's quest journal")
	}
}

func TestQuestJournalReadNative500B70DeletesBeforeMissingStream(t *testing.T) {
	resetQuestJournal500540(t)
	if questJournalSet500540("War01a:Old", 0, 7) == nil {
		t.Fatal("cannot create old quest-journal entry")
	}

	err := questJournalReadNative500B70(nil)
	if err == nil || !strings.Contains(err.Error(), "missing quest-journal crypt file") {
		t.Fatalf("missing-stream error = %v, want explicit crypt-file error", err)
	}
	if questJournalHead_753B74 != nil {
		t.Fatal("missing stream was checked before the original destructive clear")
	}
}

func TestQuestJournalReadNative500B70SkipsUnsupportedKindWithoutValue(t *testing.T) {
	resetQuestJournal500540(t)
	payload, err := hex.DecodeString(
		"0100" +
			"02000000" +
			"0b5761723031613a536b697002000000" +
			"0a5761723031613a4e756d000000002a000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := readQuestJournalTestPayload(t, payload); err != nil {
		t.Fatal(err)
	}
	if questJournalFind5005E0("War01a:Skip") != nil {
		t.Fatal("unsupported kind created a quest-journal entry")
	}
	if got := QuestJournalGetInt500750("War01a:Num"); got != 42 {
		t.Fatalf("entry after unsupported kind = %d, want 42 without a skipped value field", got)
	}
}

func TestQuestJournalReadNative500B70UsesFirstNameNUL(t *testing.T) {
	resetQuestJournal500540(t)
	prepareQuestJournalQualifyNative5009B0(t, "War01a", 0x5a)
	name := []byte{'C', 'o', 'u', 'n', 't', 0, ':', 'W', 'r', 'o', 'n', 'g'}
	payload := []byte{1, 0, 1, 0, 0, 0, byte(len(name))}
	payload = append(payload, name...)
	payload = append(payload, 0, 0, 0, 0, 42, 0, 0, 0)

	if err := readQuestJournalTestPayload(t, payload); err != nil {
		t.Fatal(err)
	}
	entry := questJournalFind5005E0("Count")
	if entry == nil {
		t.Fatal("embedded NUL did not terminate the C name before qualification")
	}
	if got, want := questJournalEntryName500540(entry), "War01a:Count"; got != want {
		t.Fatalf("restored name = %q, want %q", got, want)
	}
}

func TestQuestJournalReadNative500B70IgnoresRejectedSetterResult(t *testing.T) {
	resetQuestJournal500540(t)
	name := append(bytes.Repeat([]byte{'Q'}, 131), ':')
	payload := []byte{1, 0, 1, 0, 0, 0, byte(len(name))}
	payload = append(payload, name...)
	payload = append(payload, 0, 0, 0, 0, 7, 0, 0, 0)

	if err := readQuestJournalTestPayload(t, payload); err != nil {
		t.Fatalf("setter rejection changed the original ignored-result contract: %v", err)
	}
	if questJournalHead_753B74 != nil {
		t.Fatal("bounded native setter accepted a 132-byte overflow-domain name")
	}
}

func TestQuestJournalDelete5007E0Wildcards(t *testing.T) {
	resetQuestJournal500540(t)
	add := func(name string) {
		t.Helper()
		if questJournalSet500540(name, 0, 1) == nil {
			t.Fatalf("cannot create %q", name)
		}
	}
	add("War01a:Count")
	add("War01a:Open")
	add("War02a:Count")

	QuestJournalDelete5007E0("War01a:*")
	if questJournalFind5005E0("War01a:Count") != nil || questJournalFind5005E0("War01a:Open") != nil {
		t.Fatal("trailing-star deletion left a War01a entry")
	}
	if questJournalFind5005E0("War02a:Count") == nil {
		t.Fatal("trailing-star deletion removed a different map entry")
	}

	add("War01a:Count")
	add("War01a:Open")
	QuestJournalDelete5007E0("*:Count")
	if questJournalFind5005E0("War01a:Count") != nil || questJournalFind5005E0("War02a:Count") != nil {
		t.Fatal("leading-star deletion left a Count entry")
	}
	if questJournalFind5005E0("War01a:Open") == nil {
		t.Fatal("leading-star deletion removed a different entry")
	}

	// GAME.EXE uses case-insensitive prefix matching but case-sensitive
	// strstr matching for wildcard suffixes.
	add("War01a:UpperTail")
	QuestJournalDelete5007E0("war01A:*Tail")
	if questJournalFind5005E0("War01a:UpperTail") != nil {
		t.Fatal("mixed-case map prefix did not match the original wildcard rule")
	}
	add("War01a:UpperTail")
	QuestJournalDelete5007E0("war01A:*tail")
	if questJournalFind5005E0("War01a:UpperTail") == nil {
		t.Fatal("case-sensitive wildcard suffix matched different casing")
	}

	QuestJournalDelete5007E0("*:*")
	if questJournalHead_753B74 != nil {
		t.Fatal("global wildcard did not clear the journal")
	}
}

func TestQuestJournalDelete5007E0NativeEdgeCases(t *testing.T) {
	resetQuestJournal500540(t)
	add := func(name string) {
		t.Helper()
		if questJournalSet500540(name, 0, 1) == nil {
			t.Fatalf("cannot create %q", name)
		}
	}

	add("War01a:Count")
	add("War01a:Count:Count")
	QuestJournalDelete5007E0("*:Count")
	if questJournalFind5005E0("War01a:Count") != nil {
		t.Fatal("leading wildcard left the single suffix occurrence")
	}
	if questJournalFind5005E0("War01a:Count:Count") == nil {
		t.Fatal("leading wildcard used a later suffix occurrence instead of the first strstr result")
	}

	add("War01a:UpperTail")
	add("War01a:xTailTail")
	QuestJournalDelete5007E0("war01A:*Tail")
	if questJournalFind5005E0("War01a:UpperTail") != nil {
		t.Fatal("interior wildcard left an exact trailing first occurrence")
	}
	if questJournalFind5005E0("War01a:xTailTail") == nil {
		t.Fatal("interior wildcard used a later Tail occurrence")
	}

	add("Σ:Quest")
	QuestJournalDelete5007E0("σ:*")
	if questJournalFind5005E0("Σ:Quest") == nil {
		t.Fatal("wildcard prefix used Unicode rather than C-locale ASCII folding")
	}

	add("Map:xb*cd")
	QuestJournalDelete5007E0("Map:ab*cd")
	if questJournalFind5005E0("Map:xb*cd") != nil {
		t.Fatal("interior wildcard required the star to follow the colon")
	}
}

func TestQuestJournalWriteNative500A60OmitsEntriesOutsideCoop(t *testing.T) {
	resetQuestJournal500540(t)
	setPlayerSaveTestFlags(t, 0)
	if questJournalSet500540("War01a:Count", 0, 1) == nil {
		t.Fatal("cannot create quest-journal entry")
	}
	got := writePlayerSaveTestPayload(t, questJournalWriteNative500A60)
	want, err := hex.DecodeString("010000000000")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("non-coop payload = %x, want %x", got, want)
	}
}
