package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func RequestWOLPlayerLadder_41D670(_ string) { requestWOLLadder() }

func ReportWOLLadderResults_41D6C0() { reportWOLLadder() }

func requestWOLLadder() int32 {
	var address [128]byte
	var port uint16
	if wolLadderEndpoint(&address[0], &port) != 0 {
		abortWOLLadder()
	}
	return 0
}

func reportWOLLadder() int32 {
	var address [128]byte
	var port uint16
	if wolLadderEndpoint(&address[0], &port) == 0 {
		return 0
	}
	players := &GetServer().S().Players
	split := players.Count() > 25
	for player, i := players.First(), 0; player != nil; player, i = players.Next(player), i+1 {
		// The second batch starts after the first 25 and the intervening player.
		if split && i == 25 {
			continue
		}
		if player.WOLLoginNameBuf[0] != 0 {
			abortWOLLadder()
		}
	}
	return 1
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

func abortWOLLadder() {
	memmap.Uint32(0x587000, 60072)
	abortLegacyProcess()
}
