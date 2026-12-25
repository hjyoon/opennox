package opennox

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const playerRosterStringsFile = "cdecode.c"

func (c *Client) playerNetCode_85319C() int {
	if c == noxClient {
		return legacy.ClientPlayerNetCode()
	}
	return int(c.joinedPlayerNetCode_85319C)
}

func (c *Client) setPlayerNetCode_85319C(code int) {
	c.joinedPlayerNetCode_85319C = uint32(code)
	if c == noxClient {
		legacy.ClientSetPlayerNetCode(code)
	}
}

func (c *Client) currentPlayer_853BB0() *server.Player {
	if c == noxClient {
		return getCurPlayer()
	}
	return c.joinedPlayer_853BB0
}

func (c *Client) setCurrentPlayer_853BB0(player *server.Player) {
	c.joinedPlayer_853BB0 = player
	if c == noxClient {
		setCurPlayer(player)
	}
}

// receiveLocalPlayerJoinIdentity_48F664 handles MSG_JOIN_DATA at PE32 file offset 0x8F664.
func (c *Client) receiveLocalPlayerJoinIdentity_48F664(packet []byte) int {
	var joinIdentity noxnet.MsgJoinData
	read, err := joinIdentity.Decode(packet[1:])
	if err != nil {
		return -1
	}
	playerNetCode := netCodeWithoutHighBit_578B30(uint16(joinIdentity.NetCode))
	c.setPlayerNetCode_85319C(int(playerNetCode))
	if player := c.srv.Players.FindOrAllocateByNetCode_416F60(uint32(playerNetCode)); player != nil {
		c.Log.Info("setting player", "netcode", playerNetCode)
		// GAME.EXE 0048F687 stores packet +0x03 in Player +0x814.
		player.PrivateTeamID = joinIdentity.Unk2
		c.setCurrentPlayer_853BB0(player)
	} else {
		c.Log.Error("cannot set player", "netcode", playerNetCode)
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		clear(c.objectAliases_6F8D58[:]) // GAME.EXE 0048F6A5 resets remote aliases.
	}
	c.setMapChangeFrame_6F9838(0)
	c.networkDiagnostics.serverFrameGapCount_853BA8 = 0
	c.networkDiagnostics.rejectedServerTimestamps_85B474 = 0
	c.networkDiagnostics.clientRoundTripTime_85298C = 0
	if c == noxClient {
		legacy.SetClientNameChangeNoticePending_6F9854(0)
		legacy.SetClientGameSettingsAcquired_4169D0(0)
	}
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
	legacy.FormatWideStringNotice_40202F(notice[:], format, player.NameFinal[:])
	if gameGetPlayState() == 3 {
		legacy.PrintCenteredMessageUTF16_445490(&notice[0], "")
	}
	if c == noxClient && int(playerNetCode) == c.playerNetCode_85319C() && !player.NameMatches(clientPlayerInfo().NameBuf[:]) {
		legacy.SetClientNameChangeNoticePending_6F9854(1)
	}
	return server.NewPlayerPacketSize
}

// receivePlayerQuit_491ED1 handles MSG_PLAYER_QUIT at PE32 file offset 0x91ED1.
func (c *Client) receivePlayerQuit_491ED1(data []byte) int {
	if len(data) < 3 {
		return -1
	}
	if !c.isConnected_43C700() {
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
	legacy.FormatWideStringNotice_40202F(notice[:], format, names...)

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
