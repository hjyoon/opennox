package legacy

import (
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestRemoteConsoleGrants4D1210(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	flag := memmap.PtrUint32(0x5D4594, remoteConsoleGrantsInitializedOffset_74E66C)
	previous, grants, initialized := GetServer, remoteConsoleGrants, *flag
	t.Cleanup(func() {
		ClearRemoteConsoleGrants_4D11D0()
		GetServer, remoteConsoleGrants, *flag = previous, grants, initialized
	})
	GetServer = func() Server { return &netClientSendTestServer{srv: world} }
	remoteConsoleGrants, *flag = nil, 0
	InitRemoteConsoleGrants_4D11A0()
	for _, slot := range []int{-1, 0, 32} {
		GrantRemoteConsoleAccess_4D1210(slot)
	}
	if len(remoteConsoleGrants) != 0 || *flag != 1 {
		t.Fatal("inactive or invalid player received a grant")
	}

	world.Players.ResetInd(0)
	world.Players.ResetInd(31)
	for _, slot := range []int{0, 31, 0} {
		GrantRemoteConsoleAccess_4D1210(slot)
	}
	InitRemoteConsoleGrants_4D11A0()
	if len(remoteConsoleGrants) != 2 || HasRemoteConsoleAccess_4D12A0(0) != 1 || HasRemoteConsoleAccess_4D12A0(31) != 1 {
		t.Fatal("duplicate or repeated initialization changed the grants")
	}
	first := remoteConsoleGrants[0].token
	if first == nil || revokeRemoteConsoleAccess_4D1250(0) != first || revokeRemoteConsoleAccess_4D1250(0) != nil ||
		HasRemoteConsoleAccess_4D12A0(0) != 0 || HasRemoteConsoleAccess_4D12A0(31) != 1 {
		t.Fatal("revocation did not remove just the first grant")
	}
	ClearRemoteConsoleGrants_4D11D0()
	if len(remoteConsoleGrants) != 0 || HasRemoteConsoleAccess_4D12A0(31) != 0 || *flag != 1 {
		t.Fatal("grant cleanup changed initialization or retained players")
	}
}
