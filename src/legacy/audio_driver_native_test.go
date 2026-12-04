package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

func TestAudioDriverSlotsPreserveNativeWidth(t *testing.T) {
	oldMusic := musicAudioDriver
	oldDialog := dialogAudioDriver_69F408
	t.Cleanup(func() {
		setMusicAudioDriver(oldMusic)
		setDialogAudioDriver_69F408(oldDialog)
	})

	// Keep the source value nonconstant so this test also compiles on 32-bit
	// targets. The conversion intentionally narrows there and must not narrow on
	// 64-bit targets.
	raw := uint64(0x6c94902d800006)
	drv := ail.Driver(uintptr(raw))
	setMusicAudioDriver(drv)
	setDialogAudioDriver_69F408(drv)

	if got := MusicDriver_69BA8C(); got != drv {
		t.Fatalf("music driver = %#x, want %#x", got, drv)
	}
	if got := dialogAudioDriver_69F408; got != drv {
		t.Fatalf("dialog driver = %#x, want %#x", got, drv)
	}

	wantMirror := uint32(drv)
	if unsafe.Sizeof(uintptr(0)) > unsafe.Sizeof(uint32(0)) {
		wantMirror = 1
	}
	if got := musicAudioDriverLegacyMirror(); got != wantMirror {
		t.Fatalf("music C mirror = %#x, want %#x", got, wantMirror)
	}
	if got := dialogAudioDriverLegacyMirror_69F408(); got != wantMirror {
		t.Fatalf("dialog C mirror = %#x, want %#x", got, wantMirror)
	}

	setMusicAudioDriver(0)
	setDialogAudioDriver_69F408(0)
	if got := musicAudioDriverLegacyMirror(); got != 0 {
		t.Fatalf("disabled music C mirror = %#x, want 0", got)
	}
	if got := dialogAudioDriverLegacyMirror_69F408(); got != 0 {
		t.Fatalf("disabled dialog C mirror = %#x, want 0", got)
	}
}
