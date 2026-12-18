package opennox

import (
	"encoding/binary"
	"fmt"

	"github.com/opennox/libs/noxnet"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// receiveLocalPlayerJoinIdentity_48F664 handles MSG_JOIN_DATA at PE32 file offset 0x8F664.
func (c *Client) receiveLocalPlayerJoinIdentity_48F664(packet []byte) int {
	var joinIdentity noxnet.MsgJoinData
	read, err := joinIdentity.Decode(packet[1:])
	if err != nil {
		return -1
	}
	playerNetCode := netCodeWithoutHighBit_578B30(uint16(joinIdentity.NetCode))
	legacy.ClientSetPlayerNetCode(int(playerNetCode))
	if player := c.srv.Players.FindOrAllocateByNetCode_416F60(uint32(playerNetCode)); player != nil {
		c.Log.Info("setting player", "netcode", playerNetCode)
		// GAME.EXE 0048F687 stores packet +0x03 in Player +0x814.
		player.PrivateTeamID = joinIdentity.Unk2
		setCurPlayer(player)
	} else {
		c.Log.Error("cannot set player", "netcode", playerNetCode)
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		legacy.ClearObjectAliasTable_57B920(memmap.PtrOff(0x5D4594, clientObjectAliasTableOffset_6F8D58))
	}
	legacy.SetMapChangeFrame_6F9838(0)
	noxPerfmon.serverFrameGapCount_853BA8 = 0
	*memmap.PtrUint32(0x85B3FC, rejectedServerTimestampCountOffset_85B474) = 0
	noxPerfmon.clientRoundTripTime_85298C = 0
	legacy.SetClientNameChangeNoticePending_6F9854(0)
	legacy.Nox_xxx_cliSetSettingsAcquired_4169D0(0)
	return 1 + read
}

// receiveNewPlayerAnnouncement_491D3C handles MSG_NEW_PLAYER at PE32 file offset 0x91D3C.
func (c *Client) receiveNewPlayerAnnouncement_491D3C(packet []byte) int {
	if len(packet) < server.NewPlayerPacketSize {
		return -1
	}
	playerNetCode := netCodeWithoutHighBit_578B30(binary.LittleEndian.Uint16(packet[server.NewPlayerNetCodeOffset:]))
	player := c.srv.Players.FindOrAllocateByNetCode_416F60(uint32(playerNetCode))
	if player == nil {
		return server.NewPlayerPacketSize
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		player.NetCodeVal = uint32(playerNetCode)
		// GAME.EXE 00491D80 sign-extends the score. 00491D8A zero-extends deaths.
		player.Score = int32(int16(binary.LittleEndian.Uint16(packet[server.NewPlayerScoreOffset:])))
		player.DeathCount = uint32(binary.LittleEndian.Uint16(packet[server.NewPlayerDeathCountOffset:]))
		player.ArmorEquip = binary.LittleEndian.Uint32(packet[server.NewPlayerArmorMaskOffset:])
		player.WeaponEquip = binary.LittleEndian.Uint32(packet[server.NewPlayerWeaponMaskOffset:])
		player.TreasureCount = uint32(packet[server.NewPlayerTreasureCountOffset])
		player.TreasureGoal = uint32(packet[server.NewPlayerTreasureGoalOffset])
		player.SetWOLLoginName(alloc.GoStringS(packet[server.NewPlayerWOLLoginOffset:server.NewPlayerPacketSize]))
		player.StatusFlags |= binary.LittleEndian.Uint32(packet[server.NewPlayerStatusFlagsOffset:])
		if err := player.Info().UnmarshalBinary(packet[server.NewPlayerInfoOffset:server.NewPlayerScoreOffset]); err != nil {
			return -1
		}
		player.SetName(player.Info().Name() + player.Info().NameSuff())
		if hasWestwoodPlayerLadder() {
			player.WOLLadderRankWord = 0
			legacy.RequestWOLPlayerLadder_41D670(player.WOLLoginName())
		}
		player.InitSpriteMaterialColors_461460()
	}
	legacy.AddServerRosterPlayer_457140(int(playerNetCode), &player.NameFinal[0])
	legacy.AddServerAccessUser_455920(&player.NameFinal[0])
	if gameGetPlayState() == 3 {
		format := c.Strings().GetStringInFile("PlayerJoined", "cdecode.c")
		printCenteredMessage_445490(fmt.Sprintf(format, player.Name()))
	}
	if uint32(playerNetCode) == uint32(legacy.ClientPlayerNetCode()) && alloc.GoString16(&clientPlayerInfo().NameBuf[0]) != player.Name() {
		legacy.SetClientNameChangeNoticePending_6F9854(1)
	}
	return server.NewPlayerPacketSize
}

// receivePlayerQuit_48EA70 applies a departure from the original client
// packet dispatcher (GAME.EXE PE32 offset 0x08EA70).
func (c *Client) receivePlayerQuit_48EA70(data []byte) int {
	if len(data) < 3 {
		return -1
	}
	if !nox_client_isConnected() {
		return 3
	}

	playerID := netCodeWithoutHighBit_578B30(binary.LittleEndian.Uint16(data[1:]))
	pl := c.srv.Players.ByID(int(playerID))
	var msg string
	if pl != nil {
		legacy.RemoveServerRosterPlayer_456DF0(int(playerID))
		legacy.RemoveServerAccessUser_455950(&pl.NameFinal[0])
		format := c.Strings().GetStringInFile("PlayerLeft", "cdecode.c")
		msg = fmt.Sprintf(format, pl.Name())

		pl.ClearActiveSlot_4DE85E() // GAME.EXE 00491F39 clears the same DWORD.
		tobj := teamMembershipByNetCode_418C80(int(playerID))
		if tobj != nil && tobj.Has() {
			legacy.Nox_xxx_netChangeTeamMb_419570(tobj, uint32(playerID))
		}
	} else {
		msg = c.Strings().GetStringInFile("UnknownLeft", "cdecode.c")
	}
	if gameGetPlayState() == 3 {
		printCenteredMessage_445490(msg)
	}
	return 3
}
