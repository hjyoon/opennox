//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestObjectDispatchOriginalNative519410(t *testing.T) {
	dispatchRunOriginal519410(t, func(fixture *dispatchFixture519410, recipient, unit *server.Object) byte {
		previousRuntime := objectDispatchRuntimeNative519410
		objectDispatchRuntimeNative519410 = func() server.ObjectDispatchNativeRuntime519410 {
			return fixture.runtime
		}
		defer func() { objectDispatchRuntimeNative519410 = previousRuntime }()
		return objectDispatchPublicC519410(recipient, unit)
	})
}
