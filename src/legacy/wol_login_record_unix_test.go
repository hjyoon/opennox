//go:build darwin || linux

package legacy

import (
	"os"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

func TestWOLOfficialSessionTitleStopsAtGuardPage(t *testing.T) {
	page := os.Getpagesize()
	region, err := unix.Mmap(-1, 0, 2*page, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_PRIVATE|unix.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := unix.Munmap(region); err != nil {
			t.Error(err)
		}
	})
	if err := unix.Mprotect(region[page:], unix.PROT_NONE); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		title string
		want  bool
	}{
		{"World:X", false},
		{"World\x00x", false},
		{"World:Offic\x00", false},
		{":Official", true},
		{"\x00Official", true},
		{"World:Officiax", false},
		{"World:O\x00", false},
	} {
		end := region[page-len(test.title) : page]
		copy(end, test.title)
		if got := wolSessionTitleIsOfficial_41FE82(unsafe.Pointer(&end[0])); got != test.want {
			t.Errorf("title %q: got %t, want %t", test.title, got, test.want)
		}
	}
}

func TestWOLGameNameLookupStopsAtFirstMismatch(t *testing.T) {
	page := os.Getpagesize()
	region, err := unix.Mmap(-1, 0, 2*page, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_PRIVATE|unix.MAP_ANON)
	if err != nil {
		t.Fatal(err)
	}
	previous := wolGameRecords_656254
	t.Cleanup(func() {
		wolGameRecords_656254 = previous
		if err := unix.Munmap(region); err != nil {
			t.Error(err)
		}
	})
	if err := unix.Mprotect(region[page:], unix.PROT_NONE); err != nil {
		t.Fatal(err)
	}

	var regularRecord [wolGameRecordNameOffsetPE32 + 3]byte
	copy(regularRecord[wolGameRecordNameOffsetPE32:], "AZ")
	regular := wolGameListNode{Record: unsafe.Pointer(&regularRecord[0])}
	guardName := region[page-2 : page]
	copy(guardName, "AX")
	guard := wolGameListNode{Record: unsafe.Pointer(&region[page-2-wolGameRecordNameOffsetPE32]), Next: &regular}
	wolGameRecords_656254 = &guard

	query := [3]byte{'A', 'Z', 0}
	if got := wolGameRecordByName_41F800(&query[0]); got != regular.Record {
		t.Fatal("lookup must stop at the first mismatch and continue with the next record")
	}
	wolGameRecords_656254 = &regular
	if got := wolGameRecordByName_41F800(&guardName[0]); got != nil {
		t.Fatal("a differing protected input matched")
	}
	wolGameRecords_656254 = nil
	if got := wolGameRecordByName_41F800(&region[page]); got != nil {
		t.Fatal("an empty list matched")
	}
}
