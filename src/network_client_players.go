package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const playerRosterStringsFile = "cdecode.c"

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
		player.SetNameFromInfo()
		if hasWestwoodPlayerLadder() {
			player.WOLLadderRankWord = 0
			legacy.RequestWOLPlayerLadder_41D670(player.WOLLoginName())
		}
		player.InitSpriteMaterialColors_461460()
	}
	legacy.AddServerRosterPlayer_457140(int(playerNetCode), &player.NameFinal[0])
	legacy.AddServerAccessUser_455920(&player.NameFinal[0])
	// 00491E6F selects and formats the notice even while loading. Only
	// publishing the text depends on the play state.
	format := c.srv.OriginalLocalizedText_40F1D0("PlayerJoined", playerRosterStringsFile)
	var notice [512]uint16
	legacy.FormatPlayerRosterNotice_40202F(notice[:], format, player.NameFinal[:])
	if gameGetPlayState() == 3 {
		legacy.PrintCenteredMessageUTF16_445490(&notice[0], "")
	}
	if uint32(playerNetCode) == uint32(legacy.ClientPlayerNetCode()) && !player.NameMatches(clientPlayerInfo().NameBuf[:]) {
		legacy.SetClientNameChangeNoticePending_6F9854(1)
	}
	return server.NewPlayerPacketSize
}

// receivePlayerQuit_491ED1 handles MSG_PLAYER_QUIT at PE32 file offset 0x91ED1.
func (c *Client) receivePlayerQuit_491ED1(data []byte) int {
	if len(data) < 3 {
		return -1
	}
	if !nox_client_isConnected() {
		return 3
	}

	playerNetCode := netCodeWithoutHighBit_578B30(binary.LittleEndian.Uint16(data[1:]))
	player := c.srv.Players.ByNetCode_417040(uint32(playerNetCode))
	key := "UnknownLeft"
	var names [][]uint16
	if player != nil {
		legacy.RemoveServerRosterPlayer_456DF0(int(playerNetCode))
		legacy.RemoveServerAccessUser_455950(&player.NameFinal[0])
		key = "PlayerLeft"
		names = [][]uint16{player.NameFinal[:]}
	}
	format := c.srv.OriginalLocalizedText_40F1D0(key, playerRosterStringsFile)
	var notice [512]uint16
	legacy.FormatPlayerRosterNotice_40202F(notice[:], format, names...)

	if player != nil {
		player.ClearActiveSlot_4DE85E() // GAME.EXE 00491F39 clears the same DWORD.
		member := teamMembershipByNetCode_418C80(int(playerNetCode))
		if member != nil && member.Has() {
			legacy.RemoveObjectTeamMembership_419570(member, uint32(playerNetCode))
		}
	}
	if gameGetPlayState() == 3 {
		legacy.PrintCenteredMessageUTF16_445490(&notice[0], "")
	}
	return 3
}
