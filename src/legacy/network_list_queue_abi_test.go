//go:build cgo

package legacy

import "testing"

func TestNetworkQueueABIEmptyLengths40EBC0(t *testing.T) {
	// GAME.EXE 0040EBE0 and 0040ECC0 treat nonpositive lengths as empty.
	for _, size := range []int32{-1, 0} {
		if result := nox_netlist_addToMsgListCli_40EBC0(7, 1, nil, size); result != 1 {
			t.Errorf("ordinary queue with length %d returned %d, want 1", size, result)
		}
		if result := nox_netlist_clientSendWrap_40ECA0(7, 1, nil, size); result != 1 {
			t.Errorf("post-update queue with length %d returned %d, want 1", size, result)
		}
	}
}
