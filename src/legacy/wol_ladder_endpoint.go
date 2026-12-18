package legacy

import (
	"context"
	"net"
	"strconv"
	"strings"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// ActiveWestwoodLadderServer supplies the LAD service from a signed-in lobby
// session that uses the Go XWIS client.
var ActiveWestwoodLadderServer func() (address string, sku uint32)

type wolLadderDestination struct {
	address string
	sku     uint32
	xwis    bool
}

func currentWOLLadderDestination_420230() wolLadderDestination {
	var address [128]byte
	var port uint16
	if wolLadderEndpoint(&address[0], &port) != 0 {
		endpoint := net.JoinHostPort(alloc.GoStringS(address[:]), strconv.Itoa(int(port)))
		return wolLadderDestination{address: endpoint, sku: wolProductSKU_4200E0()}
	}
	if ActiveWestwoodLadderServer != nil {
		if endpoint, sku := ActiveWestwoodLadderServer(); endpoint != "" {
			return wolLadderDestination{address: endpoint, sku: sku, xwis: true}
		}
	}
	return wolLadderDestination{}
}

var wolLadderRequests struct {
	destination wolLadderDestination
	world       *server.Server
	pending     []string
	result      <-chan []wolLadderRank
	cancel      context.CancelFunc
}

func RequestWOLPlayerLadder_41D670(login string) bool { return requestWOLLadder(login) != 0 }

func requestWOLLadder(login string) int32 {
	destination := currentWOLLadderDestination_420230()
	if destination.address == "" {
		return 0
	}
	enqueueWOLLadderLookup(destination, GetServer().S(), login)
	return 1
}

func RequestWOLPlayerLadders_41D6C0() { requestWOLLadderList_41D6C0() }

func requestWOLLadderList_41D6C0() int32 {
	destination := currentWOLLadderDestination_420230()
	if destination.address == "" {
		return 0
	}
	world := GetServer().S()
	players := &world.Players
	const firstBatchSize = 25
	split := players.Count() > firstBatchSize
	var keys []string
	for player, i := players.First(), 0; player != nil; player, i = players.Next(player), i+1 {
		// GAME.EXE 0041D7FF advances once past the player after the first 25.
		if split && i == firstBatchSize {
			if len(keys) != 0 {
				enqueueWOLLadderLookup(destination, world, strings.Join(keys, ":"))
			}
			keys = keys[:0]
			continue
		}
		if login := player.WOLLoginName(); login != "" {
			keys = append(keys, login)
		}
	}
	if len(keys) != 0 {
		enqueueWOLLadderLookup(destination, world, strings.Join(keys, ":"))
	}
	return 1
}

func enqueueWOLLadderLookup(destination wolLadderDestination, world *server.Server, keys string) {
	if wolLadderRequests.world != world || wolLadderRequests.destination != destination {
		CancelWOLLadderRequests()
		wolLadderRequests.world = world
		wolLadderRequests.destination = destination
	}
	wolLadderRequests.pending = append(wolLadderRequests.pending, keys)
}

func startWOLLadderLookup() {
	keys := wolLadderRequests.pending[0]
	wolLadderRequests.pending[0] = ""
	wolLadderRequests.pending = wolLadderRequests.pending[1:]
	destination := wolLadderRequests.destination
	ctx, cancel := context.WithTimeout(context.Background(), wolLadderTimeout)
	result := make(chan []wolLadderRank, 1)
	wolLadderRequests.result, wolLadderRequests.cancel = result, cancel
	go func() {
		ranks, _ := queryWOLLadder(ctx, destination.address, destination.sku, keys)
		result <- ranks
	}()
}

// PumpWOLLadder_40DF90 starts one queued request or delivers the active
// request's result on the game thread. WOLAPI.dll 2100FC45 only dequeues
// when the active socket is empty at the start of the ladder update.
func PumpWOLLadder_40DF90() {
	if wolLadderRequests.result == nil && len(wolLadderRequests.pending) == 0 {
		return
	}
	world, destination := wolLadderRequests.world, wolLadderRequests.destination
	if GetServer().S() != world || currentWOLLadderDestination_420230() != destination {
		CancelWOLLadderRequests()
		return
	}
	if wolLadderRequests.result == nil {
		startWOLLadderLookup()
		return
	}
	select {
	case ranks := <-wolLadderRequests.result:
		wolLadderRequests.cancel()
		wolLadderRequests.result, wolLadderRequests.cancel = nil, nil
		if destination.xwis || WOLState_41E2F0() == 8 {
			applyWOLLadderRanks_40DD10(world, ranks)
		}
	default:
	}
}

func applyWOLLadderRanks_40DD10(world *server.Server, ranks []wolLadderRank) {
	for _, entry := range ranks {
		if entry.login == "" {
			continue
		}
		for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
			if wolEqualFoldASCII(player.WOLLoginName(), entry.login) {
				player.WOLLadderRankWord = entry.rank
			}
		}
	}
}

func CancelWOLLadderRequests() {
	if cancel := wolLadderRequests.cancel; cancel != nil {
		cancel()
	}
	wolLadderRequests.world = nil
	wolLadderRequests.destination = wolLadderDestination{}
	wolLadderRequests.pending, wolLadderRequests.result, wolLadderRequests.cancel = nil, nil, nil
}

func wolLadderEndpoint(address *byte, port *uint16) int32 {
	if address == nil || port == nil {
		return 0
	}
	for endpoint := *wolServiceListHead(); endpoint != nil; endpoint = endpoint.Next {
		if wolEqualFoldASCII(alloc.GoStringS(endpoint.Kind[:]), "LAD") && wolReadNativeEndpoint(endpoint, address, port) {
			return 1
		}
	}
	return 0
}

// GAME.EXE 004200AE stores the DWORD registry value named SKU here.
const wolProductSKUOffset_595AA8 = 60072

func wolProductSKU_4200E0() uint32 {
	return memmap.Uint32(0x587000, wolProductSKUOffset_595AA8)
}

// GAME.EXE uses the signed upper bits when constructing the Lob_<id>_ prefix.
func wolLobbyProductID_420100() int32 {
	return int32(wolProductSKU_4200E0()) >> 8
}
