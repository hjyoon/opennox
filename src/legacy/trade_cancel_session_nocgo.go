//go:build !cgo

package legacy

import "github.com/opennox/opennox/v1/server"

// Go-only sessions are all owned by the server's native trade allocator.
func cancelPE32TradeSession(*server.TradeSession) {}
