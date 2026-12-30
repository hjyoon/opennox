package legacy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const playerInfoPayloadSize41A590 = 97

// playerAttribWriteNative41A590 preserves version 5 of GAME.EXE's fixed-width
// player attribute stream. PlayerInfo itself has no native pointers, while the
// PlayerUpdateData.Player link used for the trailing fields is resolved at the
// host pointer width.
func playerAttribWriteNative41A590(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || info == nil {
		return fmt.Errorf("missing crypt file or player info")
	}
	raw := unsafe.Slice((*byte)(info.C()), playerInfoPayloadSize41A590)
	nameLen := 0
	for nameLen < 25 && binary.LittleEndian.Uint16(raw[2*nameLen:]) != 0 {
		nameLen++
	}
	if nameLen >= 25 {
		return fmt.Errorf("player name is not terminated within 24 UTF-16 code units")
	}

	mode := uint32(2)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		mode = 4
	} else if noxflags.HasGame(noxflags.GameModeCoop) {
		mode--
	}
	if err := cf.WriteU16(5); err != nil {
		return err
	}
	if err := cf.WriteU32(mode); err != nil {
		return err
	}
	if err := cf.WriteU8(byte(nameLen)); err != nil {
		return err
	}
	if _, err := cf.Write(raw[:2*nameLen]); err != nil {
		return err
	}
	// GAME.EXE 0041A590 writes the bytes from the speed stat up to the name
	// suffix. Its separate color writes span the same bytes.
	if _, err := cf.Write(raw[50:89]); err != nil {
		return err
	}

	var extraLives uint32
	var pl *server.Player
	if unit != nil && unit.UpdateData != nil {
		ud := (*server.PlayerUpdateData)(unit.UpdateData)
		extraLives = ud.ExtraLives
		pl = ud.Player
	}
	if err := cf.WriteU32(extraLives); err != nil {
		return err
	}
	var questStage uint32
	if pl != nil {
		questStage = pl.QuestStage
	}
	return cf.WriteU32(questStage)
}

type playerAttribReadHooks41A590 struct {
	questMode      func() bool
	disconnect     func(byte)
	protectName    func(uint32, []byte)
	protectInt     func(uint32, uint32)
	protectClass   func(uint32, byte)
	initColors     func(uint32)
	maxExtraLives  func() int32
	resetQuest     func(*server.Object)
	sendQuestStage func(*server.Player)
}

func playerAttribReadExact41A590(cf *cryptfile.CryptFile, dst []byte) error {
	if len(dst) == 0 {
		return nil
	}
	n, err := cf.Read(dst)
	if err != nil {
		return err
	}
	if n != len(dst) {
		return io.ErrUnexpectedEOF
	}
	return nil
}

// playerAttribReadNative41A590 preserves the fixed-width file representation
// while resolving Object, PlayerUpdateData, and Player at the host pointer
// width. The entry Player is cached for mode validation and quest-stage
// storage; the name/protection/report paths deliberately reload ud.Player.
func playerAttribReadNative41A590(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo, h playerAttribReadHooks41A590) error {
	if cf == nil || !cf.ReadOnly() || info == nil {
		return fmt.Errorf("missing read-only crypt file or player info")
	}
	var update *server.PlayerUpdateData
	var cachedPlayer *server.Player
	if unit != nil && unit.UpdateData != nil {
		update = (*server.PlayerUpdateData)(unit.UpdateData)
		cachedPlayer = update.Player
	}

	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 5 {
		return fmt.Errorf("unsupported attribute version %d", version)
	}
	if version >= 5 {
		mode, err := cf.ReadU32()
		if err != nil {
			return err
		}
		if cachedPlayer != nil && cachedPlayer.PlayerInd != byte(server.HostPlayerIndex) {
			quest := h.questMode()
			if (quest && mode != 4) || (!quest && mode == 4) {
				h.disconnect(cachedPlayer.PlayerInd)
				return fmt.Errorf("player mode %d does not match quest=%t", mode, quest)
			}
		}
	}

	nameLen, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if nameLen >= 25 {
		return fmt.Errorf("player name has %d UTF-16 code units", nameLen)
	}
	raw := unsafe.Slice((*byte)(info.C()), playerInfoPayloadSize41A590)
	nameBytes := int(nameLen) * 2
	if err := playerAttribReadExact41A590(cf, raw[:nameBytes]); err != nil {
		return err
	}
	binary.LittleEndian.PutUint16(raw[nameBytes:], 0)
	if update != nil {
		player := update.Player
		if player == nil {
			return fmt.Errorf("player update has no live Player link")
		}
		player.SetName(info.Name())
		h.protectName(player.ProtPlayerOrigName, raw[:nameBytes])
	}

	if err := playerAttribReadExact41A590(cf, raw[50:54]); err != nil {
		return err
	}
	if err := playerAttribReadExact41A590(cf, raw[54:58]); err != nil {
		return err
	}
	if update != nil {
		player := update.Player
		if player == nil {
			return fmt.Errorf("player update lost its Player link")
		}
		h.protectInt(player.ProtPlayerStrength, info.Strength())
		h.protectInt(player.ProtPlayerSpeedStat, info.SpeedStat())
	}
	if err := playerAttribReadExact41A590(cf, raw[58:62]); err != nil {
		return err
	}
	if err := playerAttribReadExact41A590(cf, raw[62:66]); err != nil {
		return err
	}
	if err := playerAttribReadExact41A590(cf, raw[66:67]); err != nil {
		return err
	}
	if update != nil {
		player := update.Player
		if player == nil {
			return fmt.Errorf("player update lost its Player link")
		}
		h.protectClass(player.ProtPlayerClass, raw[66])
	}
	if err := playerAttribReadExact41A590(cf, raw[67:68]); err != nil {
		return err
	}
	for off := 68; off < 83; off += 3 {
		if err := playerAttribReadExact41A590(cf, raw[off:off+3]); err != nil {
			return err
		}
	}
	if version >= 2 {
		for off := 83; off < 88; off++ {
			if err := playerAttribReadExact41A590(cf, raw[off:off+1]); err != nil {
				return err
			}
		}
	}
	if unit != nil {
		h.initColors(unit.NetCode)
	}
	if err := playerAttribReadExact41A590(cf, raw[88:89]); err != nil {
		return err
	}
	if version >= 3 {
		extraLives, err := cf.ReadU32()
		if err != nil {
			return err
		}
		if update != nil {
			update.ExtraLives = extraLives
		}
		if update != nil && int32(update.ExtraLives) > h.maxExtraLives() {
			return fmt.Errorf("extra lives %d exceed maximum", update.ExtraLives)
		}
		if rawVersion == 3 {
			for range 9 {
				if _, err := cf.ReadU32(); err != nil {
					return err
				}
			}
		}
	}
	h.resetQuest(unit)
	if version >= 4 {
		stage, err := cf.ReadU32()
		if err != nil {
			return err
		}
		if cachedPlayer != nil {
			cachedPlayer.QuestStage = stage
		}
		if update != nil {
			player := update.Player
			if player == nil {
				return fmt.Errorf("player update lost its Player link")
			}
			h.sendQuestStage(player)
		}
	}
	return nil
}

func playerAttribReadRuntime41A590(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	return playerAttribReadNative41A590(cf, unit, info, playerAttribReadHooks41A590{
		questMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		disconnect: func(ind byte) {
			Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(ind), 1)
		},
		protectName: func(token uint32, name []byte) {
			crc := PlayerProtectionChecksum(name)
			setPlayerProtectedStat(token, crc)
		},
		protectInt: func(token, value uint32) {
			setPlayerProtectedStat(uint32(token), uint32(value))
		},
		protectClass: func(token uint32, class byte) {
			setPlayerProtectedStat(token, uint32(class))
		},
		initColors: func(netCode uint32) {
			if player := GetServer().S().Players.ByID(int(netCode)); player != nil {
				player.InitSpriteMaterialColors_461460()
			}
		},
		maxExtraLives: func() int32 {
			value := GetServer().S().Balance.Float32("MaxExtraLives")
			return server.X87TruncateSignedDWORD419A70(value)
		},
		resetQuest: ResetQuestPlayerStats_4D6000,
		sendQuestStage: func(player *server.Player) {
			sendQuestStage4D7450(int32(player.PlayerInd), uint16(player.QuestStage))
		},
	})
}

// playerStatusWriteNative41AA30 preserves version 2 of the server status
// section without indexing a native Object as a PE32 uint32 array.
func playerStatusWriteNative41AA30(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing status save state")
	}
	if err := cf.WriteU16(2); err != nil {
		return err
	}
	coop := noxflags.HasGame(noxflags.GameModeCoop)
	if err := cf.WriteU8(byte(bool2int(coop))); err != nil || !coop {
		return err
	}
	ud := (*server.PlayerUpdateData)(unit.UpdateData)
	if unit.HealthData == nil {
		return fmt.Errorf("player has no health data")
	}
	for _, value := range []uint16{
		Nox_xxx_unitGetMaxHP_4EE7A0(unit),
		Nox_xxx_playerGetMaxMana_4EECB0(unit),
		unit.HealthData.Cur,
		ud.ManaCur,
	} {
		if err := cf.WriteU16(value); err != nil {
			return err
		}
	}
	if err := cf.WriteU8(unit.PoisonLevel); err != nil {
		return err
	}
	if err := cf.WriteU8(unit.SlowStacks); err != nil {
		return err
	}
	if err := cf.WriteU16(unit.StatusTimer); err != nil {
		return err
	}
	if err := cf.WriteU32(math.Float32bits(unit.Experience)); err != nil {
		return err
	}
	return cf.WriteU16(uint16(unit.FacingDirection))
}

type playerStatusReadHooks41AA30 struct {
	playerExists      func(uint32) bool
	coopMode          func() bool
	setMaxHP          func(*server.Object, uint16)
	setHP             func(*server.Object, uint16)
	setMaxMana        func(*server.Object, uint16)
	refreshMana       func(*server.Object)
	storeCurrentHP    func(uint16)
	storeCurrentMana  func(uint16)
	setPoison         func(*server.Object, byte)
	protectExperience func(uint32, float32)
	reportExperience  func(*server.Object)
}

// playerStatusReadNative41AA30 retains the version-2 stream widths and the
// entry-cached PlayerUpdateData while keeping Object, HealthData, and Player
// links at native width. Current HP and mana remain deferred in the two
// loader globals until the outer 0041A2E0 completion path restores them.
func playerStatusReadNative41AA30(cf *cryptfile.CryptFile, unit *server.Object, h playerStatusReadHooks41AA30) error {
	if cf == nil || !cf.ReadOnly() || unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing status load state")
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	if !h.playerExists(unit.NetCode) {
		return fmt.Errorf("player %d is not registered", unit.NetCode)
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 2 {
		return fmt.Errorf("unsupported status version %d", version)
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present == 0 {
		return nil
	}
	if !h.coopMode() {
		return fmt.Errorf("cooperative status payload outside cooperative mode")
	}
	if err := h.restorePlayerVitals_41AAE2(cf, unit); err != nil {
		return err
	}
	return h.restorePlayerEffectsAndDirection_41AB83(cf, unit, update, version)
}

// GAME.EXE 0041AAE2 (PE32 0x01AAE2) through 0041AB6E restores the maxima and
// stages current HP and mana. Keep each value's effects before the next read.
func (h *playerStatusReadHooks41AA30) restorePlayerVitals_41AAE2(cf *cryptfile.CryptFile, unit *server.Object) error {
	maximumHP, err := cf.ReadU16()
	if err != nil {
		return err
	}
	h.setMaxHP(unit, maximumHP)
	h.setHP(unit, maximumHP)

	maximumMana, err := cf.ReadU16()
	if err != nil {
		return err
	}
	h.setMaxMana(unit, maximumMana)
	h.refreshMana(unit)
	if unit.HealthData == nil {
		return fmt.Errorf("player has no live HealthData")
	}
	currentHP, err := cf.ReadU16()
	if err != nil {
		return err
	}
	h.storeCurrentHP(currentHP)
	currentMana, err := cf.ReadU16()
	if err != nil {
		return err
	}
	h.storeCurrentMana(currentMana)
	return nil
}

// GAME.EXE 0041AB83 (PE32 0x01AB83) reads poison before the remaining
// state. Version 2 adds the facing WORD after the experience report.
func (h *playerStatusReadHooks41AA30) restorePlayerEffectsAndDirection_41AB83(
	cf *cryptfile.CryptFile, unit *server.Object, update *server.PlayerUpdateData, version int16,
) error {
	poison, err := cf.ReadU8()
	if err != nil {
		return err
	}
	h.setPoison(unit, poison)
	if err := playerAttribReadExact41A590(cf, unsafe.Slice(&unit.SlowStacks, 1)); err != nil {
		return err
	}
	statusTimerBytes := unsafe.Slice((*byte)(unsafe.Pointer(&unit.StatusTimer)), 2)
	if err := playerAttribReadExact41A590(cf, statusTimerBytes); err != nil {
		return err
	}
	experience := unsafe.Slice((*byte)(unsafe.Pointer(&unit.Experience)), 4)
	if err := playerAttribReadExact41A590(cf, experience); err != nil {
		return err
	}
	player := update.Player
	if player == nil {
		return fmt.Errorf("player update has no live Player link")
	}
	h.protectExperience(player.ProtUnitExperience, unit.Experience)
	h.reportExperience(unit)
	if version >= 2 {
		direction, err := cf.ReadU16()
		if err != nil {
			return err
		}
		unit.FacingDirection = server.Dir16(direction)
		unit.NextFacingDirection = server.Dir16(direction)
	}
	return nil
}

func playerStatusReadRuntime41AA30(cf *cryptfile.CryptFile, unit *server.Object) error {
	return playerStatusReadNative41AA30(cf, unit, playerStatusReadHooks41AA30{
		playerExists: func(netCode uint32) bool {
			return GetServer().S().Players.ByID(int(netCode)) != nil
		},
		coopMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeCoop)
		},
		setMaxHP: func(unit *server.Object, maximum uint16) {
			Nox_xxx_unitSetMaxHP_4EE7C0(unit, maximum)
		},
		setHP: Nox_xxx_unitSetHP_4E4560,
		setMaxMana: func(unit *server.Object, maximum uint16) {
			Nox_xxx_playerSetMaxMana_4EECD0(unit, maximum)
		},
		refreshMana: func(unit *server.Object) {
			Nox_xxx_playerManaRefresh_4EECF0(unit)
		},
		storeCurrentHP: func(current uint16) {
			*memmap.PtrUint32(0x5D4594, playerSaveHealthOffset_6552E4) = uint32(current)
		},
		storeCurrentMana: func(current uint16) {
			*memmap.PtrUint32(0x5D4594, playerSaveManaOffset_6552E8) = uint32(current)
		},
		setPoison: func(unit *server.Object, poison byte) {
			setSomePoisonDataCall4EEA90(unit, int32(poison))
		},
		protectExperience: func(token uint32, experience float32) {
			setPlayerProtectedStat(token, uint32(x87TruncQwordLow(float64(experience))))
		},
		reportExperience: func(unit *server.Object) {
			GetServer().S().ReportPlayerExperience_4D81A0(unit)
		},
	})
}

func playerInventoryQuestSaveable41AC30(item *server.Object, glyph uint16) bool {
	return !item.Class().Has(object.ClassKey) && item.TypeInd != glyph
}

func playerInventoryFindNetCode41AC30(unit *server.Object, code uint32) *server.Object {
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.NetCode == code {
			return item
		}
	}
	return nil
}

func playerInventoryWriteItem41AC30(cf *cryptfile.CryptFile, item *server.Object) error {
	typ := GetServer().S().Types.ByInd(int(item.TypeInd))
	if typ == nil {
		return fmt.Errorf("inventory object has unknown type %d", item.TypeInd)
	}
	name := typ.ID()
	if len(name) > 0xff {
		return fmt.Errorf("inventory type name is too long: %q", name)
	}
	if err := cf.WriteU8(byte(len(name))); err != nil {
		return err
	}
	if _, err := cf.Write([]byte(name)); err != nil {
		return err
	}
	if err := item.CallXferOnFile(cf, nil); err != nil {
		return fmt.Errorf("inventory %s: %w", name, err)
	}
	return nil
}

// playerInventoryWriteNative41AC30 follows the version 3 write branch of
// GAME.EXE. The GUI-grid branch remains significant in cooperative play: it
// defines item serialization order when every server item has a client cell.
func playerInventoryWriteNative41AC30(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing inventory save state")
	}
	ud := (*server.PlayerUpdateData)(unit.UpdateData)
	pl := ud.Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if err := cf.WriteU16(3); err != nil {
		return err
	}
	present := !(noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest))
	if err := cf.WriteU8(byte(bool2int(present))); err != nil {
		return err
	}
	if !present {
		return finishPlayerInventoryWrite_41B34E(unit, ud)
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) && !noxflags.HasGame(noxflags.GameModeQuest) {
		return fmt.Errorf("inventory section requires cooperative or quest mode")
	}
	if err := cf.WriteU32(pl.GoldVal); err != nil {
		return err
	}

	quest := noxflags.HasGame(noxflags.GameModeQuest)
	glyph := uint16(GetServer().S().Types.IndByID("Glyph"))
	count := 0
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if !quest || playerInventoryQuestSaveable41AC30(item, glyph) {
			count++
		}
	}
	if err := cf.WriteU32(uint32(count)); err != nil {
		return err
	}

	gridCount := 0
	if noxflags.HasGame(noxflags.GameModeCoop) {
		gridCount = countInventoryGridItems_41B3B0()
	}
	if count == gridCount && noxflags.HasGame(noxflags.GameModeCoop) {
		for row := 0; row < 20; row++ {
			for column := 0; column < 4; column++ {
				for _, code := range playerInventoryGridCodes41AC30(column, row) {
					item := playerInventoryFindNetCode41AC30(unit, code)
					if item == nil {
						return fmt.Errorf("inventory grid refers to missing net code %d", code)
					}
					if err := playerInventoryWriteItem41AC30(cf, item); err != nil {
						return err
					}
				}
			}
		}
	} else {
		for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
			if quest && !playerInventoryQuestSaveable41AC30(item, glyph) {
				continue
			}
			if err := playerInventoryWriteItem41AC30(cf, item); err != nil {
				return err
			}
		}
	}

	equipped := byte(0)
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) {
			equipped++
		}
	}
	if err := cf.WriteU8(equipped); err != nil {
		return err
	}
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) {
			if err := cf.WriteU32(uint32(item.ScriptIDVal)); err != nil {
				return err
			}
		}
	}

	secondary, quiver := playerInventorySelectedCodes41AC30()
	for _, code := range []uint32{secondary, quiver} {
		var scriptID uint32
		if item := playerInventoryFindNetCode41AC30(unit, code); item != nil && code != 0 {
			scriptID = uint32(item.ScriptIDVal)
		}
		if err := cf.WriteU32(scriptID); err != nil {
			return err
		}
	}
	if err := cf.WriteU8(byte(ud.ActiveGlyphCount)); err != nil {
		return err
	}
	return finishPlayerInventoryWrite_41B34E(unit, ud)
}

// Both the omitted and populated inventory sections finish at GAME.EXE
// 0041B34E, which reads live game flags and the entry update's player link.
func finishPlayerInventoryWrite_41B34E(unit *server.Object, entryUpdate *server.PlayerUpdateData) error {
	if noxflags.HasGame(noxflags.GameModeQuest) && GetServer().S().QuestInventoryLimits4F2C30(unit) == 0 {
		return fmt.Errorf("quest inventory exceeds GAME.EXE item limits")
	}
	player := entryUpdate.Player
	if player == nil {
		return fmt.Errorf("player update has no live Player link for inventory notification")
	}
	playerInventoryNotifyLoaded41AC30(player.PlayerInd)
	return nil
}

type playerInventoryReadHooks41AC30 struct {
	coopMode             func() bool
	questMode            func() bool
	syncLevel            func(*server.Object)
	protectGold          func(uint32, int32)
	delayedDelete        func(*server.Object)
	newObject            func(string) *server.Object
	transferItem         func(*server.Object) error
	questItemAllowed     func(*server.Object) bool
	placeWorld           func(item, owner *server.Object)
	addPending           func()
	placeInventory       func(owner, item *server.Object) bool
	tryDequip            func(owner, item *server.Object) bool
	tryEquip             func(owner, item *server.Object) bool
	clearClientSelection func()
	reportSecondary      func(byte, *server.Object)
	reportQuiver         func(byte, *server.Object)
	nextScriptID         func() uint32
	questLimits          func(*server.Object) bool
	notifyLoaded         func(byte)
}

func playerInventoryFindScriptID41AC30(unit *server.Object, id uint32, each func(*server.Object) bool) {
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if uint32(item.ScriptIDVal) == id && !each(item) {
			return
		}
	}
}

// playerInventoryReadNative41AC30 follows the GAME.EXE version-3 read
// branch. Stream integers keep their PE32 widths, while the cached
// PlayerUpdateData and every inventory Object link retain the host pointer
// width. The entry-cached update record is intentionally reused for traps and
// the final notification; gold helpers reload unit.UpdateData as the original
// 004FA5D0/004FA590 callees do.
func playerInventoryReadNative41AC30(cf *cryptfile.CryptFile, unit *server.Object, h playerInventoryReadHooks41AC30) error {
	if cf == nil || !cf.ReadOnly() || unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing inventory load state")
	}
	entryUpdate := (*server.PlayerUpdateData)(unit.UpdateData)
	h.syncLevel(unit)

	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 3 {
		return fmt.Errorf("unsupported inventory version %d", version)
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present != 0 {
		if !h.coopMode() && !h.questMode() {
			return fmt.Errorf("inventory section requires cooperative or quest mode")
		}

		gold, err := cf.ReadU32()
		if err != nil {
			return err
		}
		if entryUpdate.Player == nil {
			return fmt.Errorf("player update has no live Player link")
		}
		if err := playerInventorySubGoldNative41AC30(unit, entryUpdate.Player.GoldVal, h.protectGold); err != nil {
			return err
		}
		if err := playerInventoryAddGoldNative41AC30(unit, gold, h.protectGold); err != nil {
			return err
		}

		for item := unit.InvFirstItem; item != nil; {
			next := item.InvNextItem
			h.delayedDelete(item)
			item = next
		}
		if err := h.restoreInventoryItems_41B06C(cf, unit); err != nil {
			return err
		}
		if err := h.restoreInventoryEquipment_41B194(cf, unit, entryUpdate, version); err != nil {
			return err
		}
		if h.questMode() { // GAME.EXE 0041B2C2 after equipment callbacks.
			for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
				item.ScriptIDVal = int32(h.nextScriptID())
				item.Extent = item.NetCode
			}
		}

		traps := byte(0)
		if version >= 3 {
			traps, err = cf.ReadU8()
			if err != nil {
				return err
			}
		}
		if h.questMode() { // GAME.EXE 0041B33F after reading the trap count.
			traps = 0
		}
		entryUpdate.ActiveGlyphCount = entryUpdate.ActiveGlyphCount&^uint32(0xff) | uint32(traps)
	}

	if h.questMode() && !h.questLimits(unit) {
		return fmt.Errorf("quest inventory exceeds GAME.EXE item limits")
	}
	player := entryUpdate.Player
	if player == nil {
		return fmt.Errorf("player update has no live Player link for inventory notification")
	}
	h.notifyLoaded(player.PlayerInd)
	return nil
}

// GAME.EXE 0041B06C, PE32 file offset 0x01B06C. Each item is placed
// as its record is read, so a later error keeps the earlier placements.
func (h *playerInventoryReadHooks41AC30) restoreInventoryItems_41B06C(cf *cryptfile.CryptFile, unit *server.Object) error {
	rawCount, err := cf.ReadU32()
	if err != nil {
		return err
	}
	count := int32(rawCount)
	if h.questMode() && count > 2560 {
		return fmt.Errorf("quest inventory count %d exceeds 2560", count)
	}
	for index := int32(0); index < count; index++ {
		nameLen, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("inventory[%d] name length: %w", index, err)
		}
		name := make([]byte, int(nameLen))
		if err := playerAttribReadExact41A590(cf, name); err != nil {
			return fmt.Errorf("inventory[%d] name: %w", index, err)
		}
		item := h.newObject(string(name))
		if item == nil {
			return fmt.Errorf("inventory[%d] has unknown type %q", index, name)
		}
		if err := h.transferItem(item); err != nil {
			return fmt.Errorf("inventory[%d] %q: %w", index, name, err)
		}
		item.WorldPosition = types.Pointf{X: 2944, Y: 2944}
		if h.questMode() && !h.questItemAllowed(item) {
			return fmt.Errorf("inventory[%d] %q is not valid in quest mode", index, name)
		}
		h.placeWorld(item, unit)
		h.addPending()
		if !h.placeInventory(unit, item) {
			if !h.questMode() {
				return fmt.Errorf("inventory[%d] %q could not be placed", index, name)
			}
			h.delayedDelete(item)
		}
		if !item.Flags().Has(object.FlagPending) && item.Flags().Has(object.FlagEquipped) {
			h.tryDequip(unit, item)
		}
	}
	return nil
}

// GAME.EXE 0041B194, PE32 file offset 0x01B194. Replay equipped items
// before notifying the client about its secondary weapon and quiver.
func (h *playerInventoryReadHooks41AC30) restoreInventoryEquipment_41B194(cf *cryptfile.CryptFile, unit *server.Object, entryUpdate *server.PlayerUpdateData, version int16) error {
	equippedCount, err := cf.ReadU8()
	if err != nil {
		return err
	}
	for index := 0; index < int(equippedCount); index++ {
		scriptID, err := cf.ReadU32()
		if err != nil {
			return err
		}
		playerInventoryFindScriptID41AC30(unit, scriptID, func(item *server.Object) bool {
			h.tryEquip(unit, item)
			return true
		})
	}
	if h.coopMode() { // GAME.EXE 0041B1F8 after all equip callbacks.
		h.clearClientSelection()
	}

	secondaryID, err := cf.ReadU32()
	if err != nil {
		return err
	}
	if secondaryID != 0 {
		playerInventoryFindScriptID41AC30(unit, secondaryID, func(item *server.Object) bool {
			player := entryUpdate.Player
			if player != nil {
				h.reportSecondary(player.PlayerInd, item)
			}
			return false
		})
	}
	if version >= 2 {
		quiverID, err := cf.ReadU32()
		if err != nil {
			return err
		}
		if quiverID != 0 {
			playerInventoryFindScriptID41AC30(unit, quiverID, func(item *server.Object) bool {
				player := entryUpdate.Player
				if player != nil {
					h.reportQuiver(player.PlayerInd, item)
				}
				return false
			})
		}
	}
	return nil
}

func playerInventoryReadRuntime41AC30(cf *cryptfile.CryptFile, unit *server.Object) error {
	outer := GetServer()
	srv := outer.S()
	return playerInventoryReadNative41AC30(cf, unit, playerInventoryReadHooks41AC30{
		coopMode:  func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		questMode: func() bool { return noxflags.HasGame(noxflags.GameModeQuest) },
		syncLevel: func(unit *server.Object) {
			_ = playerSyncLevelCall4EF140(unit)
		},
		protectGold:   Nox_xxx_protectGoldDelta_56F920,
		delayedDelete: outer.DelayedDelete,
		newObject:     srv.NewObjectByTypeID,
		transferItem: func(item *server.Object) error {
			return item.CallXferOnFile(cf, nil)
		},
		questItemAllowed: func(item *server.Object) bool {
			return srv.QuestItemEligible4F2590(item) != 0
		},
		placeWorld: func(item, owner *server.Object) {
			outer.CreateObjectAt(item, owner, types.Pointf{X: 2944, Y: 2944})
		},
		addPending: outer.ObjectsAddPending,
		placeInventory: func(owner, item *server.Object) bool {
			return PlaceInventoryItem_4F36F0(owner, item, 1, 1)
		},
		tryDequip: Nox_xxx_playerTryDequip_4F2FB0,
		tryEquip:  Nox_xxx_playerTryEquip_4F2F70,
		clearClientSelection: func() {
			clearInventoryAlternateCell()
			clearInventoryAlternateShield()
			inventoryAlternateHands.pending = nil
			clientItemStorageNative.secondaryPrevious = 0
			clientItemStorageNative.equippedItemCode = 0
		},
		reportSecondary: func(ind byte, item *server.Object) {
			sendSavedSecondaryWeapon(int32(ind), item, 0)
		},
		reportQuiver: func(ind byte, item *server.Object) {
			sendSavedQuiver(int32(ind), item)
		},
		nextScriptID: func() uint32 {
			return uint32(srv.Objs.NextObjectScriptID())
		},
		questLimits: func(unit *server.Object) bool {
			return srv.QuestInventoryLimits4F2C30(unit) != 0
		},
		notifyLoaded: playerInventoryNotifyLoaded41AC30,
	})
}

func playerSavePresentExceptQuest41B420() bool {
	return !(noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest))
}

func playerSaveWriteName41B420(cf *cryptfile.CryptFile, name string) error {
	if len(name) > 0xff {
		return fmt.Errorf("save entry name is too long: %q", name)
	}
	if err := cf.WriteU8(byte(len(name))); err != nil {
		return err
	}
	_, err := cf.Write([]byte(name))
	return err
}

func playerGuideName41B420(ind int) string {
	return server.RewardFieldGuideName4F0D20(int(int32(ind)))
}

func playerFieldbookWriteNative41B420(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing field-guide save state")
	}
	pl := (*server.PlayerUpdateData)(unit.UpdateData).Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if err := cf.WriteU16(1); err != nil {
		return err
	}
	present := playerSavePresentExceptQuest41B420()
	if err := cf.WriteU8(byte(bool2int(present))); err != nil || !present {
		return err
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) && !noxflags.HasGame(noxflags.GameModeQuest) {
		return fmt.Errorf("field-guide section requires cooperative or quest mode")
	}
	count := byte(0)
	for ind := 1; ind < len(pl.BeastScrollLvl); ind++ {
		if pl.BeastScrollLvl[ind] != 0 {
			count++
		}
	}
	if err := cf.WriteU8(count); err != nil {
		return err
	}
	for ind := 1; ind < len(pl.BeastScrollLvl); ind++ {
		if pl.BeastScrollLvl[ind] == 0 {
			continue
		}
		if err := playerSaveWriteName41B420(cf, playerGuideName41B420(ind)); err != nil {
			return err
		}
	}
	return nil
}

type playerFieldbookReadHooks41B420 struct {
	playerExists      func(uint32) bool
	coopMode          func() bool
	questMode         func() bool
	guideByName       func(string) int
	questGuideAllowed func(int) bool
	awardGuide        func(*server.Object, int)
}

// playerFieldbookReadNative41B420 preserves GAME.EXE's version-1 byte stream
// while keeping Object, PlayerUpdateData, and Player links at the host pointer
// width. Unknown guide names retain the original index-zero award attempt;
// that attempt is ignored by the award routine outside Quest validation.
func playerFieldbookReadNative41B420(cf *cryptfile.CryptFile, unit *server.Object, h playerFieldbookReadHooks41B420) error {
	if cf == nil || !cf.ReadOnly() || unit == nil {
		return fmt.Errorf("missing field-guide load state")
	}
	if !h.playerExists(unit.NetCode) {
		return fmt.Errorf("player %d is not registered", unit.NetCode)
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 1 {
		return fmt.Errorf("unsupported field-guide version %d", version)
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present == 0 {
		return nil
	}
	coop, quest := h.coopMode(), h.questMode()
	if !coop && !quest {
		return fmt.Errorf("field-guide section requires cooperative or quest mode")
	}
	count, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if count > 41 {
		return fmt.Errorf("field-guide count %d exceeds 41", count)
	}
	for index := 0; index < int(count); index++ {
		nameLen, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("field-guide[%d] name length: %w", index, err)
		}
		name := make([]byte, int(nameLen))
		if err := playerAttribReadExact41A590(cf, name); err != nil {
			return fmt.Errorf("field-guide[%d] name: %w", index, err)
		}
		guide := h.guideByName(string(name))
		if quest && !h.questGuideAllowed(guide) {
			return fmt.Errorf("field-guide[%d] %q is not valid in quest mode", index, name)
		}
		h.awardGuide(unit, guide)
	}
	return nil
}

func playerGuideByName41B420(name string) int {
	for guide := 0; guide < 41; guide++ {
		if playerGuideName41B420(guide) == name {
			return guide
		}
	}
	return 0
}

func playerQuestGuideAllowedNative4F2EF0(guide int) bool {
	return server.QuestFieldGuideAllowed4F2EF0(int32(guide)) != 0
}

func playerGuideRelationsNative4FAE80(guide int) []int {
	const (
		blob       = uintptr(0x587000)
		groupTable = uintptr(216292)
	)
	var related []int
	for groupIndex := uintptr(0); groupIndex < 41; groupIndex++ {
		group := *memmap.PtrPtr(blob, groupTable+4*groupIndex)
		if group == nil {
			break
		}
		groupBlob, groupOff := memmap.BlobByPtr(group)
		if groupBlob == nil || int(memmap.Uint32(groupBlob.Addr, groupOff)) != guide {
			continue
		}
		for memberIndex := uintptr(1); memberIndex < 41; memberIndex++ {
			member := int(memmap.Uint32(groupBlob.Addr, groupOff+4*memberIndex))
			if member == 0 {
				break
			}
			related = append(related, member)
		}
	}
	return related
}

// PlayerGuideRelationsNative4FAE80 exposes the original relation-table walk
// to the root runtime without changing the table's fixed 32-bit guide IDs.
func PlayerGuideRelationsNative4FAE80(guide int32) []int32 {
	related := playerGuideRelationsNative4FAE80(int(guide))
	result := make([]int32, len(related))
	for i, value := range related {
		result[i] = int32(value)
	}
	return result
}

type playerFieldbookAwardHooks41B420 struct {
	awardProtection func(uint32, int, int)
	relatedGuides   func(int) []int
	reportAward     func(*server.Object, *server.Player, int)
}

// playerFieldbookAwardLoadNative41B420 is the a3 == 0 path of GAME.EXE
// 004FAE80 used by save loading. Audio and reward broadcasts belong only to
// the live-award path and therefore cannot occur here.
func playerFieldbookAwardLoadNative41B420(unit *server.Object, guide int, h playerFieldbookAwardHooks41B420) bool {
	if unit == nil || !unit.Class().Has(object.ClassPlayer) || guide <= 0 || guide >= 41 || unit.UpdateData == nil {
		return false
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	player := update.Player
	if player == nil || player.BeastScrollLvl[guide] != 0 {
		return false
	}
	player.BeastScrollLvl[guide] = 1
	h.awardProtection(player.ProtBeastGuides, guide, int(player.BeastScrollLvl[guide]))
	for _, related := range h.relatedGuides(guide) {
		if related <= 0 || related >= len(player.BeastScrollLvl) {
			continue
		}
		player.BeastScrollLvl[related] = 1
		h.awardProtection(player.ProtBeastGuides, related, int(player.BeastScrollLvl[related]))
	}
	h.reportAward(unit, player, guide)
	return true
}

func playerFieldbookReadRuntime41B420(cf *cryptfile.CryptFile, unit *server.Object) error {
	srv := GetServer().S()
	return playerFieldbookReadNative41B420(cf, unit, playerFieldbookReadHooks41B420{
		playerExists: func(netCode uint32) bool {
			return srv.Players.ByID(int(netCode)) != nil
		},
		coopMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeCoop)
		},
		questMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		guideByName:       playerGuideByName41B420,
		questGuideAllowed: playerQuestGuideAllowedNative4F2EF0,
		awardGuide: func(unit *server.Object, guide int) {
			playerFieldbookAwardLoadNative41B420(unit, guide, playerFieldbookAwardHooks41B420{
				awardProtection: Nox_xxx_playerAwardSpellProtectionCRC_56FCE0,
				relatedGuides:   playerGuideRelationsNative4FAE80,
				reportAward: func(unit *server.Object, player *server.Player, guide int) {
					packet := [3]byte{byte(netmsg.MSG_REPORT_GUIDE_AWARD), byte(guide), 0}
					srv.QueueSequencedImportantPacket_4E5390(int(player.PlayerInd), packet[:], nil, 1)
				},
			})
		},
	})
}

func playerSpellName41B660(ind int) string {
	return spell.ID(int32(ind)).String()
}

func playerAbilityName41B660(ind int) string {
	return server.Ability(int32(ind)).String()
}

func playerSpellbookWriteNative41B660(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing spellbook save state")
	}
	pl := (*server.PlayerUpdateData)(unit.UpdateData).Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if err := cf.WriteU16(3); err != nil {
		return err
	}
	present := playerSavePresentExceptQuest41B420()
	if err := cf.WriteU8(byte(bool2int(present))); err != nil || !present {
		return err
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) && !noxflags.HasGame(noxflags.GameModeQuest) {
		return fmt.Errorf("spellbook section requires cooperative or quest mode")
	}
	limit := 6
	spellbook := info.PlayerClass() != 0
	if spellbook {
		limit = len(pl.SpellLvl)
	}
	count := byte(0)
	for ind := 1; ind < limit; ind++ {
		if pl.SpellLvl[ind] != 0 {
			count++
		}
	}
	if err := cf.WriteU8(count); err != nil {
		return err
	}
	for ind := 1; ind < limit; ind++ {
		level := pl.SpellLvl[ind]
		if level == 0 {
			continue
		}
		name := playerAbilityName41B660(ind)
		if spellbook {
			name = playerSpellName41B660(ind)
		}
		if err := playerSaveWriteName41B420(cf, name); err != nil {
			return err
		}
		if err := cf.WriteU32(level); err != nil {
			return err
		}
	}
	return nil
}

type playerSpellbookReadHooks41B660 struct {
	playerByID        func(uint32) *server.Player
	coopMode          func() bool
	questMode         func() bool
	spellByName       func(string) int
	abilityByName     func(string) int
	questSpellAllowed func(int) bool
	grantSpell        func(*server.Object, int, int32)
	awardAbility      func(*server.Object, int)
}

// playerSpellbookReadNative41B660 keeps the version-3 stream scalar widths
// while resolving the entry-cached Player and the unit passed to award paths
// at native pointer width. PlayerClass remains a live field of that cached
// Player, matching each original branch read rather than freezing the class.
func playerSpellbookReadNative41B660(cf *cryptfile.CryptFile, unit *server.Object, h playerSpellbookReadHooks41B660) error {
	if cf == nil || !cf.ReadOnly() || unit == nil {
		return fmt.Errorf("missing spellbook load state")
	}
	player := h.playerByID(unit.NetCode)
	if player == nil {
		return fmt.Errorf("player %d is not registered", unit.NetCode)
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 3 {
		return fmt.Errorf("unsupported spellbook version %d", version)
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present == 0 {
		return nil
	}
	if !h.coopMode() && !h.questMode() {
		return fmt.Errorf("spellbook section requires cooperative or quest mode")
	}
	count, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if count > 137 {
		return fmt.Errorf("spellbook count %d exceeds 137", count)
	}
	for index := 0; index < int(count); index++ {
		name, level, err := readPlayerSpellbookEntry_41B89C(cf, version, index)
		if err != nil {
			return err
		}
		// GAME.EXE 0041B8F8 and 0041B91D query Quest separately for
		// each record, including after earlier spell or ability callbacks.
		if h.questMode() && level > 3 && byte(player.PlayerClass()) != 0 {
			return fmt.Errorf("spellbook[%d] %q level %d exceeds Quest level 3", index, name, level)
		}
		if h.questMode() && byte(player.PlayerClass()) != 0 {
			spellID := h.spellByName(name)
			if !h.questSpellAllowed(spellID) {
				return fmt.Errorf("spellbook[%d] %q is not valid in quest mode", index, name)
			}
		}
		if version < 3 || byte(player.PlayerClass()) != 0 {
			h.grantSpell(unit, h.spellByName(name), level)
		} else {
			h.awardAbility(unit, h.abilityByName(name))
		}
	}
	return nil
}

// GAME.EXE 0041B89C (PE32 0x01B89C) reads the name and the versioned
// level. Versions before 2 use the original default level of three.
func readPlayerSpellbookEntry_41B89C(cf *cryptfile.CryptFile, version int16, index int) (string, int32, error) {
	nameLen, err := cf.ReadU8()
	if err != nil {
		return "", 0, fmt.Errorf("spellbook[%d] name length: %w", index, err)
	}
	name := make([]byte, int(nameLen))
	if err := playerAttribReadExact41A590(cf, name); err != nil {
		return "", 0, fmt.Errorf("spellbook[%d] name: %w", index, err)
	}
	level := int32(3)
	if version >= 2 {
		rawLevel, err := cf.ReadU32()
		if err != nil {
			return "", 0, fmt.Errorf("spellbook[%d] level: %w", index, err)
		}
		level = int32(rawLevel)
	}
	return string(name), level, nil
}

func playerSpellByName41B660(name string) int {
	return int(spell.ParseID(name))
}

func playerAbilityByName41B660(name string) int {
	for ability := server.AbilityInvalid; ability < server.AbilityMax; ability++ {
		if ability.String() == name {
			return int(ability)
		}
	}
	return 0
}

func playerQuestSpellAllowedNative4F2E70(spellID int) bool {
	return server.QuestSpellAllowed4F2E70(int32(spellID)) != 0
}

func playerSpellbookReadRuntime41B660(cf *cryptfile.CryptFile, unit *server.Object) error {
	srv := GetServer().S()
	return playerSpellbookReadNative41B660(cf, unit, playerSpellbookReadHooks41B660{
		playerByID: func(netCode uint32) *server.Player {
			return srv.Players.ByID(int(netCode))
		},
		coopMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeCoop)
		},
		questMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeQuest)
		},
		spellByName:       playerSpellByName41B660,
		abilityByName:     playerAbilityByName41B660,
		questSpellAllowed: playerQuestSpellAllowedNative4F2E70,
		grantSpell: func(unit *server.Object, spellID int, level int32) {
			_ = GrantPlayerSpell_4FB550(unit, spell.ID(spellID), 0, 0, int(level))
		},
		awardAbility: func(unit *server.Object, ability int) {
			_ = GetServer().AbilityRewardServ4FB9C0(unit, int32(ability), 0)
		},
	})
}

type playerEnchantmentReadHooks41B9C0 struct {
	coopMode            func() bool
	clearPlayerSpells   func()
	clearDurationSpells func()
	parseEnchant        func(string) (server.EnchantID, bool)
	applyEnchant        func(*server.Object, server.EnchantID, byte)
	gameFPS             func() uint32
	setShieldHealth     func(*server.Object, uint32)
	stopBerserker       func()
	executeAbility      func(*server.Object, server.Ability)
	setAbilityDuration  func(*server.Object, server.Ability, int32)
	setCooldown         func(*server.Object, server.Ability, int)
	reportCooldown      func(*server.Object, server.Ability)
}

func playerEnchantmentReadAbilityState41B9C0(cf *cryptfile.CryptFile, unit *server.Object, h playerEnchantmentReadHooks41B9C0) error {
	activeBerserker, err := cf.ReadU8()
	if err != nil {
		return fmt.Errorf("Berserker state: %w", err)
	}
	if activeBerserker == 1 {
		h.stopBerserker()
	}
	activeHarpoon, err := cf.ReadU8()
	if err != nil {
		return fmt.Errorf("Harpoon state: %w", err)
	}
	rawDuration, err := cf.ReadU32()
	if err != nil {
		return fmt.Errorf("Harpoon duration: %w", err)
	}
	if activeHarpoon == 1 {
		h.executeAbility(unit, server.Ability(4))
		h.setAbilityDuration(unit, server.Ability(4), int32(rawDuration))
	}
	for ind := playerAbilityCooldownStart41B9C0(activeBerserker == 1); ind < 6; ind++ {
		rawCooldown, err := cf.ReadU32()
		if err != nil {
			return fmt.Errorf("ability %d cooldown: %w", ind, err)
		}
		ability := server.Ability(ind)
		cooldown := int(int32(rawCooldown))
		h.setCooldown(unit, ability, cooldown)
		if cooldown != 0 {
			h.reportCooldown(unit, ability)
		}
	}
	return nil
}

// playerEnchantmentReadNative41B9C0 preserves GAME.EXE's version-5 scalar
// stream while resolving Object.UpdateData and Player at the host pointer
// width. The update-data pointer is cached at entry; its live Player link is
// read only at the original Warrior ability gates.
func playerEnchantmentReadNative41B9C0(cf *cryptfile.CryptFile, unit *server.Object, h playerEnchantmentReadHooks41B9C0) error {
	if cf == nil || !cf.ReadOnly() || unit == nil {
		return fmt.Errorf("missing enchantment load state")
	}
	var update *server.PlayerUpdateData
	if unit.UpdateData != nil {
		update = (*server.PlayerUpdateData)(unit.UpdateData)
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 5 {
		return fmt.Errorf("unsupported enchantment version %d", version)
	}
	if h.coopMode() {
		h.clearPlayerSpells()
		h.clearDurationSpells()
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present != 0 {
		if !h.coopMode() {
			return fmt.Errorf("enchantment section requires cooperative mode")
		}
		if err := h.restorePlayerEnchantments_41BB7B(cf, unit, version); err != nil {
			return err
		}
		if version >= 5 {
			if update == nil || update.Player == nil {
				return fmt.Errorf("player update has no live Player link")
			}
			if update.Player.PlayerClass() == 0 {
				if err := playerEnchantmentReadAbilityState41B9C0(cf, unit, h); err != nil {
					return err
				}
			}
		}
	}
	if rawVersion == 4 {
		if update == nil || update.Player == nil {
			return fmt.Errorf("player update has no live Player link")
		}
		if update.Player.PlayerClass() == 0 {
			return playerEnchantmentReadAbilityState41B9C0(cf, unit, h)
		}
	}
	return nil
}

// GAME.EXE 0041BB7B (PE32 0x01BB7B) reads and applies one enchantment
// at a time. The version-3 Shield health DWORD follows the buff and duration.
func (h *playerEnchantmentReadHooks41B9C0) restorePlayerEnchantments_41BB7B(cf *cryptfile.CryptFile, unit *server.Object, version int16) error {
	count, err := cf.ReadU8()
	if err != nil {
		return err
	}
	for index := 0; index < int(count); index++ {
		nameLen, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("enchantment[%d] name length: %w", index, err)
		}
		name := make([]byte, int(nameLen))
		if err := playerAttribReadExact41A590(cf, name); err != nil {
			return fmt.Errorf("enchantment[%d] name: %w", index, err)
		}
		enchant, ok := h.parseEnchant(string(name))
		if !ok || enchant >= 32 {
			return fmt.Errorf("enchantment[%d] %q is unknown", index, name)
		}
		duration, err := cf.ReadU16()
		if err != nil {
			return fmt.Errorf("enchantment[%d] duration: %w", index, err)
		}
		power := byte(2)
		if version >= 2 {
			power, err = cf.ReadU8()
			if err != nil {
				return fmt.Errorf("enchantment[%d] power: %w", index, err)
			}
		}
		h.applyEnchant(unit, enchant, power)
		if duration == 0 {
			// 0041BC3B reads FPS once after applying the buff.
			duration = uint16(h.gameFPS())
		}
		unit.BuffsDur[enchant] = duration
		if enchant == server.ENCHANT_SHIELD && version >= 3 {
			health, err := cf.ReadU32()
			if err != nil {
				return fmt.Errorf("enchantment[%d] shield health: %w", index, err)
			}
			h.setShieldHealth(unit, health)
		}
	}
	return nil
}

func playerEnchantmentReadRuntime41B9C0(cf *cryptfile.CryptFile, unit *server.Object) error {
	srv := GetServer().S()
	return playerEnchantmentReadNative41B9C0(cf, unit, playerEnchantmentReadHooks41B9C0{
		coopMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeCoop)
		},
		clearPlayerSpells: Nox_xxx_spellCastByPlayer_4FEEF0,
		clearDurationSpells: func() {
			srv.Spells.Dur.SpellResetDurations4FE8A0(0)
		},
		parseEnchant: server.ParseEnchant,
		applyEnchant: func(unit *server.Object, enchant server.EnchantID, power byte) {
			arg := server.SpellAcceptArg{Obj: unit, Pos: unit.Pos()}
			GetServer().Nox_xxx_spellAccept4FD400(enchant.Spell(), unit, unit, unit, &arg, int(power))
		},
		gameFPS: gameFPS,
		setShieldHealth: func(unit *server.Object, health uint32) {
			if record := srv.Spells.Dur.SpellDurationFindActiveTarget4FF2D0(51, unit); record != nil {
				record.EffectData0 = int32(health)
			}
		},
		stopBerserker: func() {
			QueueCoopAbility_4FC670(1)
		},
		executeAbility: func(unit *server.Object, ability server.Ability) {
			ExecutePlayerAbility_4FBB70(unit, int(ability))
		},
		setAbilityDuration: func(unit *server.Object, ability server.Ability, duration int32) {
			srv.Abils.SetRemainingAbilityFrames_4FC070(unit, ability, duration)
		},
		setCooldown: func(unit *server.Object, ability server.Ability, cooldown int) {
			srv.Abils.SetCooldownForUnit(unit, ability, cooldown)
		},
		reportCooldown: func(unit *server.Object, ability server.Ability) {
			ReportAbilityCooldownState_4D8100(unit, ability, 0)
		},
	})
}

func playerEnchantIDs41B9C0() []server.EnchantID {
	var out []server.EnchantID
	for ind := buffIterationFirstNative424D00(); ind != -1; ind = buffIterationNextNative424D20(ind) {
		if ind >= 0 && ind < 32 {
			out = append(out, server.EnchantID(ind))
		}
	}
	return out
}

func playerEnchantName41B9C0(ind server.EnchantID) string {
	return server.EnchantID(int32(ind)).String()
}

func playerShieldHealth41B9C0(unit *server.Object) uint32 {
	if record := unit.Server().Spells.Dur.SpellDurationFindActiveTarget4FF2D0(51, unit); record != nil {
		return uint32(record.EffectData0)
	}
	return 100
}

func playerAbilityCooldownStart41B9C0(activeBerserker bool) int {
	if activeBerserker {
		return 2
	}
	return 1
}

func playerEnchantmentWriteNative41B9C0(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing enchantment save state")
	}
	if err := cf.WriteU16(5); err != nil {
		return err
	}
	present := !noxflags.HasGame(noxflags.GameOnline)
	if err := cf.WriteU8(byte(bool2int(present))); err != nil || !present {
		return err
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		return fmt.Errorf("enchantment section requires cooperative mode")
	}
	ids := playerEnchantIDs41B9C0()
	count := byte(0)
	for _, ind := range ids {
		if unit.HasEnchant(ind) {
			count++
		}
	}
	if err := cf.WriteU8(count); err != nil {
		return err
	}
	for _, ind := range ids {
		if !unit.HasEnchant(ind) {
			continue
		}
		if err := playerSaveWriteName41B420(cf, playerEnchantName41B9C0(ind)); err != nil {
			return err
		}
		if err := cf.WriteU16(unit.BuffsDur[ind]); err != nil {
			return err
		}
		if err := cf.WriteU8(unit.BuffsPower[ind]); err != nil {
			return err
		}
		if ind == server.ENCHANT_SHIELD {
			if err := cf.WriteU32(playerShieldHealth41B9C0(unit)); err != nil {
				return err
			}
		}
	}

	pl := (*server.PlayerUpdateData)(unit.UpdateData).Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if pl.PlayerClass() == 0 {
		abilities := &GetServer().S().Abils
		berserkExecuting := abilities.HasAbilityExecution_4FC250(unit, server.AbilityBerserk)
		if err := cf.WriteU8(byte(bool2int(berserkExecuting))); err != nil {
			return err
		}
		if err := cf.WriteU8(byte(bool2int(abilities.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly)))); err != nil {
			return err
		}
		if err := cf.WriteU32(uint32(abilities.RemainingAbilityFrames_4FC030(unit, server.AbilityTreadLightly))); err != nil {
			return err
		}
		first := playerAbilityCooldownStart41B9C0(berserkExecuting)
		for abilityID := first; abilityID < int(server.AbilityMax); abilityID++ {
			cooldown := abilities.GetCooldownForUnit(unit, server.Ability(abilityID))
			if err := cf.WriteU32(uint32(cooldown)); err != nil {
				return err
			}
		}
	}
	return nil
}

type playerJournalReadHooks41BEC0 struct {
	coopMode      func() bool
	removeEntries func(*server.Object, uint16)
	addEntry      func(*server.Object, string, uint16)
}

// playerJournalReadNative41BEC0 keeps the version-1 journal stream fixed-width
// while caching Object.UpdateData.Player at native pointer width at entry. Save
// order is oldest-first; prepending each restored entry rebuilds the original
// newest-first Player.Journal list.
func playerJournalReadNative41BEC0(cf *cryptfile.CryptFile, unit *server.Object, h playerJournalReadHooks41BEC0) error {
	if cf == nil || !cf.ReadOnly() || unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing journal load state")
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	player := update.Player
	if player == nil {
		return fmt.Errorf("player update has no Player link")
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	if version := int16(rawVersion); version > 1 {
		return fmt.Errorf("unsupported journal version %d", version)
	}
	present, err := cf.ReadU8()
	if err != nil {
		return err
	}
	if present == 0 {
		return nil
	}
	if !h.coopMode() {
		return fmt.Errorf("journal section requires cooperative mode")
	}
	// GAME.EXE traverses the cached list to initialize the writer count before
	// the read overwrites its low word. Keep the traversal and native links.
	existingCount := uint32(0)
	for entry := player.Journal; entry != nil; entry = entry.Next {
		existingCount++
	}
	_ = existingCount
	count, err := cf.ReadU16()
	if err != nil {
		return err
	}
	h.removeEntries(unit, 0xffff)
	for index := 0; index < int(count); index++ {
		nameLen, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("journal[%d] name length: %w", index, err)
		}
		if nameLen >= 64 {
			return fmt.Errorf("journal[%d] name length %d exceeds 63", index, nameLen)
		}
		name := make([]byte, int(nameLen))
		if err := playerAttribReadExact41A590(cf, name); err != nil {
			return fmt.Errorf("journal[%d] name: %w", index, err)
		}
		entryType, err := cf.ReadU16()
		if err != nil {
			return fmt.Errorf("journal[%d] type: %w", index, err)
		}
		h.addEntry(unit, string(name), entryType)
	}
	return nil
}

func playerJournalReadRuntime41BEC0(cf *cryptfile.CryptFile, unit *server.Object) error {
	srv := GetServer().S()
	return playerJournalReadNative41BEC0(cf, unit, playerJournalReadHooks41BEC0{
		coopMode: func() bool {
			return noxflags.HasGame(noxflags.GameModeCoop)
		},
		removeEntries: func(unit *server.Object, mask uint16) {
			server.JournalEntriesRemoveByMask4277B0(unit, mask)
		},
		addEntry: func(unit *server.Object, name string, entryType uint16) {
			srv.JournalEntryAdd427500(unit, name, entryType)
		},
	})
}

func playerJournalWriteNative41BEC0(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing journal save state")
	}
	pl := (*server.PlayerUpdateData)(unit.UpdateData).Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if err := cf.WriteU16(1); err != nil {
		return err
	}
	present := !noxflags.HasGame(noxflags.GameOnline)
	if err := cf.WriteU8(byte(bool2int(present))); err != nil || !present {
		return err
	}
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		return fmt.Errorf("journal section requires cooperative mode")
	}
	count := uint16(0)
	var oldest *server.PlayerJournal
	for it := pl.Journal; it != nil; it = it.Next {
		count++
		oldest = it
	}
	if err := cf.WriteU16(count); err != nil {
		return err
	}
	for it := oldest; it != nil; it = it.Prev {
		name := it.MessageKeyBuf[:]
		if ind := bytes.IndexByte(name, 0); ind >= 0 {
			name = name[:ind]
		}
		if len(name) > 0xff {
			return fmt.Errorf("journal entry is too long")
		}
		if err := cf.WriteU8(byte(len(name))); err != nil {
			return err
		}
		if _, err := cf.Write(name); err != nil {
			return err
		}
		if err := cf.WriteU16(it.EntryType); err != nil {
			return err
		}
	}
	return nil
}

func playerMapNamePayload41C080(pl *server.Player, mapName string) ([]byte, error) {
	if pl == nil {
		return nil, fmt.Errorf("missing player")
	}
	if len(mapName)*2 > len(pl.SaveNameBuf) {
		return nil, fmt.Errorf("map name is too long for GAME.EXE save buffer: %q", mapName)
	}
	copy(pl.SaveNameBuf[:], mapName)
	pl.SaveNameBuf[len(mapName)] = 0
	return pl.SaveNameBuf[:2*len(mapName)], nil
}

type playerGameReadHooks41C080 struct {
	onlineMode       func() bool
	readQuestJournal func(*cryptfile.CryptFile) error
	transferWalls    func(*cryptfile.CryptFile, *server.Object) bool
	setStage         func(byte)
}

// playerGameReadNative41C080 preserves the version-5 game-state stream while
// caching Object.UpdateData.Player at native pointer width. The map-name field
// deliberately remains GAME.EXE's 32-byte buffer and its unusual 2*length
// payload followed by a terminator at the undoubled length.
func playerGameReadNative41C080(cf *cryptfile.CryptFile, unit *server.Object, h playerGameReadHooks41C080) error {
	if cf == nil || !cf.ReadOnly() || unit == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing game-state load state")
	}
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	player := update.Player
	if player == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if h.onlineMode() {
		return nil
	}
	rawVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(rawVersion)
	if version > 5 {
		return fmt.Errorf("unsupported game-state version %d", version)
	}
	if version >= 5 {
		if _, err := cf.ReadU32(); err != nil {
			return fmt.Errorf("last object script ID: %w", err)
		}
	}
	nameLen, err := cf.ReadU16()
	if err != nil {
		return fmt.Errorf("map name length: %w", err)
	}
	payloadLen := 2 * int(nameLen)
	if payloadLen > len(player.SaveNameBuf) {
		return fmt.Errorf("map name length %d exceeds GAME.EXE save buffer", nameLen)
	}
	if err := playerAttribReadExact41A590(cf, player.SaveNameBuf[:payloadLen]); err != nil {
		return fmt.Errorf("map name payload: %w", err)
	}
	player.SaveNameBuf[int(nameLen)] = 0
	if version >= 2 {
		if err := h.readQuestJournal(cf); err != nil {
			return fmt.Errorf("quest journal transfer: %w", err)
		}
	}
	if version >= 3 && !h.transferWalls(cf, unit) {
		return fmt.Errorf("wall transfer failed")
	}
	if version >= 4 {
		stage, err := cf.ReadU8()
		if err != nil {
			return fmt.Errorf("stage: %w", err)
		}
		h.setStage(stage)
	} else {
		h.setStage(0)
	}
	return nil
}

func playerGameReadRuntime41C080(cf *cryptfile.CryptFile, unit *server.Object) error {
	world := unit.Server()
	return playerGameReadNative41C080(cf, unit, playerGameReadHooks41C080{
		onlineMode: func() bool {
			return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline)
		},
		readQuestJournal: func(cf *cryptfile.CryptFile) error {
			return questJournalReadInWorld_500B70(world, cf)
		},
		transferWalls: func(_ *cryptfile.CryptFile, unit *server.Object) bool {
			return TransferMagicWallSave_5000B0(unit) != 0
		},
		setStage: func(stage byte) {
			*memmap.PtrUint8(0x5D4594, CampaignSaveStageOffset_69F4A8) = stage
		},
	})
}

func playerGameWriteNative41C080(cf *cryptfile.CryptFile, unit *server.Object, info *server.PlayerInfo) error {
	if cf == nil || unit == nil || info == nil || unit.UpdateData == nil {
		return fmt.Errorf("missing game save state")
	}
	world := unit.Server()
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline) {
		return nil
	}
	pl := (*server.PlayerUpdateData)(unit.UpdateData).Player
	if pl == nil {
		return fmt.Errorf("player update has no Player link")
	}
	if err := cf.WriteU16(5); err != nil {
		return err
	}
	game := world
	if game == nil {
		game = GetServer().S()
	}
	nextScriptID := uint32(game.Objs.LastObjectScriptID())
	if err := cf.WriteU32(nextScriptID); err != nil {
		return err
	}
	game.Objs.SetLastObjectScriptID(server.ObjectScriptID(nextScriptID))

	mapName := SelectedMapNameInWorld_409B40(world)
	mapPayload, err := playerMapNamePayload41C080(pl, mapName)
	if err != nil {
		return err
	}
	if err := cf.WriteU16(uint16(len(mapName))); err != nil {
		return err
	}
	if _, err := cf.Write(mapPayload); err != nil {
		return err
	}
	if err := questJournalWriteInWorld_500A60(world, cf); err != nil {
		return fmt.Errorf("quest journal transfer: %w", err)
	}
	if TransferMagicWallSave_5000B0(unit) == 0 {
		return fmt.Errorf("wall transfer failed")
	}
	stage := memmap.Uint8(0x5D4594, CampaignSaveStageOffset_69F4A8)
	if err := cf.WriteU8(stage); err != nil {
		return err
	}
	*memmap.PtrUint8(0x5D4594, CampaignSaveStageOffset_69F4A8) = stage
	return nil
}
