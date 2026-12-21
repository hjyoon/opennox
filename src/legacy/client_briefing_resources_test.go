package legacy

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type clientStringsTestServer struct {
	Server
	game *server.Server
}

func (s *clientStringsTestServer) S() *server.Server { return s.game }

func TestBriefingResources44E410ReadClassNameForEachVariant(t *testing.T) {
	const recordBase = 0x69F4D8 - 0x5D4594
	const creditsImage = 0x69F4B4 - 0x5D4594
	const dataBase = 0x587000
	const stateBase = 0x5D4594
	strings := strman.New()
	path := filepath.Join(t.TempDir(), "briefing.csf.json")
	if err := os.WriteFile(path, []byte(`{"entries":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := strings.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, strings)
	t.Cleanup(world.Close)
	markers, free := alloc.NewHigh([67]byte{})
	t.Cleanup(free)
	oldServer, oldHooks := GetServer, game2BriefingTestHooks
	t.Cleanup(func() { GetServer, game2BriefingTestHooks = oldServer, oldHooks })
	GetServer = func() Server { return &clientStringsTestServer{game: world} }
	rememberPointer := func(base, offset uintptr) *unsafe.Pointer {
		field := memmap.PtrPtr(base, offset)
		old := *field
		t.Cleanup(func() { *field = old })
		return field
	}
	for index := range 66 {
		offset := recordBase + 16*uintptr(index)
		for _, field := range [...]uintptr{0, 4, 8} {
			rememberPointer(stateBase, offset+field)
		}
		track := memmap.PtrUint32(stateBase, offset+12)
		oldTrack := *track
		t.Cleanup(func() { *track = oldTrack })
	}
	for _, field := range [...]uintptr{0, 4, 8} {
		rememberPointer(stateBase, creditsImage+field)
	}
	names := [...]string{"Alpha", "Beta", "Gamma"}
	firstName := rememberPointer(dataBase, 0x5A5040-dataBase)
	for index, name := range names {
		slot := firstName
		if index != 0 {
			slot = rememberPointer(dataBase, 0x5A5040-dataBase+4*uintptr(index))
		}
		*slot = unsafe.Pointer(alloc.InternCString(name))
	}
	var images []string
	game2BriefingTestHooks = &game2BriefingHooks{Image: func(name string) unsafe.Pointer {
		images = append(images, name)
		if len(images) == 1 {
			*firstName = unsafe.Pointer(alloc.InternCString("Delta"))
		}
		return unsafe.Pointer(&markers[len(images)-1])
	}}

	loadBriefingResources_44E410(true)
	if len(images) != 67 {
		t.Fatalf("briefing image count = %d, want 67", len(images))
	}
	if images[0] != "AlphaChapterBegin1" || images[1] != "DeltaChapterLoss1" || images[66] != "CreditsImage" {
		t.Fatalf("loaded images %q, %q and %q for first chapter and credits", images[0], images[1], images[66])
	}
	readText := func(offset uintptr) string {
		return alloc.GoString16((*uint16)(*memmap.PtrPtr(stateBase, offset)))
	}
	for chapter := 1; chapter <= 11; chapter++ {
		for class := range names {
			wantTrack := uint32(chapter + 2)
			if chapter == 1 {
				wantTrack = 1
			} else if chapter == 2 {
				wantTrack = [...]uint32{4, 2, 3}[class]
			}
			for variant := range 2 {
				index := 6*(chapter-1) + 2*class + variant
				offset := recordBase + uintptr(32*(11*class+chapter-1)+16*variant)
				wantText := "Briefing:" + images[index]
				if got := readText(offset + 4); got != wantText {
					t.Errorf("briefing record %#x text = %q, want %q", offset, got, wantText)
				}
				if got := *memmap.PtrPtr(stateBase, offset); got != unsafe.Pointer(&markers[index]) {
					t.Errorf("briefing record %#x image = %p, want %p", offset, got, &markers[index])
				}
				if got := memmap.Uint32(stateBase, offset+12); got != wantTrack {
					t.Errorf("briefing record %#x track = %d, want %d", offset, got, wantTrack)
				}
			}
		}
	}
	if got := readText(creditsImage + 4); got != "Nox:Credits" {
		t.Errorf("credits text = %q", got)
	}
	*firstName = unsafe.Pointer(alloc.InternCString("Epsilon"))
	loadBriefingResources_44E410(false)
	if len(images) != 67 || readText(recordBase+4) != "Briefing:EpsilonChapterBegin1" ||
		*memmap.PtrPtr(stateBase, recordBase) != unsafe.Pointer(&markers[0]) || memmap.Uint32(stateBase, recordBase+12) != 1 {
		t.Error("refreshing the briefing text must retain cached art and music")
	}
}
