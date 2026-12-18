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
