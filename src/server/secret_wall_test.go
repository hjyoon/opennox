package server

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/wall"
)

func TestSecretWallNativeLayout(t *testing.T) {
	ptrSize := unsafe.Sizeof(uintptr(0))
	wantSize := uintptr(32)
	wantGridX := uintptr(4)
	wantGridY := uintptr(8)
	wantWall := uintptr(12)
	wantDwellSeconds := uintptr(16)
	wantFlags := uintptr(20)
	wantState := uintptr(21)
	wantSlideProgress := uintptr(22)
	wantDwellFramesRemaining := uintptr(24)
	wantOpenStateRecipientMask := uintptr(28)
	if ptrSize == 8 {
		wantSize = 40
		wantGridX = 8
		wantGridY = 12
		wantWall = 16
		wantDwellSeconds = 24
		wantFlags = 28
		wantState = 29
		wantSlideProgress = 30
		wantDwellFramesRemaining = 32
		wantOpenStateRecipientMask = 36
	}
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"size", unsafe.Sizeof(SecretWall{}), wantSize},
		{"next", unsafe.Offsetof(SecretWall{}.Next), 0},
		{"grid x", unsafe.Offsetof(SecretWall{}.GridX), wantGridX},
		{"grid y", unsafe.Offsetof(SecretWall{}.GridY), wantGridY},
		{"wall", unsafe.Offsetof(SecretWall{}.Wall), wantWall},
		{"dwell seconds", unsafe.Offsetof(SecretWall{}.DwellSeconds), wantDwellSeconds},
		{"flags", unsafe.Offsetof(SecretWall{}.Flags), wantFlags},
		{"state", unsafe.Offsetof(SecretWall{}.State), wantState},
		{"slide progress", unsafe.Offsetof(SecretWall{}.SlideProgress), wantSlideProgress},
		{"dwell frames remaining", unsafe.Offsetof(SecretWall{}.DwellFramesRemaining), wantDwellFramesRemaining},
		{"open state recipient mask", unsafe.Offsetof(SecretWall{}.OpenStateRecipientMask), wantOpenStateRecipientMask},
	}
	for _, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("%s offset/size = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestWallAttachSecretNativePointer(t *testing.T) {
	secret := &SecretWall{GridX: 7, GridY: 11, State: 3}
	wl := &Wall{}
	wl.AttachSecret(secret, 0x1234)
	if !wl.WallFlags.Has(wall.FlagSecret) {
		t.Fatal("secret-wall flag was not set")
	}
	if wl.ReplicationID != 0x1234 {
		t.Fatalf("wall ID = %#x, want 0x1234", wl.ReplicationID)
	}
	if got := wl.Secret(); got != secret {
		t.Fatalf("secret pointer = %p, want %p", got, secret)
	}
}
