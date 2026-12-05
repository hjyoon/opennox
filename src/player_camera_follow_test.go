package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestPlayerCameraFollow4E6060TogglesExactTarget(t *testing.T) {
	first := &server.Object{}
	second := &server.Object{}
	pl := &server.Player{
		LastPacketFrame:    0x12345678,
		CameraFollowTarget: first,
		ViewCenterPos:      types.Pointf{X: 12.5, Y: -3.25},
		SpellTarget:        second,
	}
	ud := &server.PlayerUpdateData{Player: pl}
	obj := &server.Object{UpdateData: unsafe.Pointer(ud)}

	togglePlayerCameraTarget_4E6060(obj, second)
	if pl.CameraFollowTarget != second {
		t.Fatalf("camera follow = %p, want %p", pl.CameraFollowTarget, second)
	}
	togglePlayerCameraTarget_4E6060(obj, second)
	if pl.CameraFollowTarget != nil {
		t.Fatalf("second selection camera follow = %p, want nil", pl.CameraFollowTarget)
	}
	if pl.LastPacketFrame != 0x12345678 || pl.ViewCenterPos != (types.Pointf{X: 12.5, Y: -3.25}) || pl.SpellTarget != second {
		t.Fatal("camera toggle changed an adjacent player field")
	}
}

func TestPlayerCameraFollow4E6060AcceptsNilTarget(t *testing.T) {
	pl := &server.Player{CameraFollowTarget: &server.Object{}}
	ud := &server.PlayerUpdateData{Player: pl}
	obj := &server.Object{UpdateData: unsafe.Pointer(ud)}

	togglePlayerCameraTarget_4E6060(obj, nil)
	if pl.CameraFollowTarget != nil {
		t.Fatalf("camera follow = %p, want nil", pl.CameraFollowTarget)
	}
	togglePlayerCameraTarget_4E6060(obj, nil)
	if pl.CameraFollowTarget != nil {
		t.Fatalf("second nil selection camera follow = %p, want nil", pl.CameraFollowTarget)
	}
}

func TestPlayerCameraFollow4E6060DoesNotAddGuards(t *testing.T) {
	for _, tc := range []struct {
		name string
		obj  func() *server.Object
	}{
		{name: "nil object", obj: func() *server.Object { return nil }},
		{name: "nil update data", obj: func() *server.Object { return &server.Object{} }},
		{name: "nil player", obj: func() *server.Object {
			ud := &server.PlayerUpdateData{}
			return &server.Object{UpdateData: unsafe.Pointer(ud)}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("invalid pointer chain returned without a panic")
				}
			}()
			togglePlayerCameraTarget_4E6060(tc.obj(), &server.Object{})
		})
	}
}
