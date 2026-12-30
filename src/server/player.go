package server

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"slices"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	HostPlayerIndex = common.MaxPlayers - 1
	PlayerWeaponCnt = 27
	PlayerArmorCnt  = 26
	PlayerAnimCnt   = 55
)

type ClassStats struct {
	Health   float32
	Mana     float32
	Speed    float32
	Strength float32
}

type classStatMultipliers struct {
	Warrior  ClassStats // GAME.EXE live values start at 005D35D0.
	Wizard   ClassStats // GAME.EXE live values start at 005D35F0.
	Conjurer ClassStats // GAME.EXE live values start at 005D35E0.
}

type serverPlayers struct {
	list       []Player
	freeNative func()
	Stats      struct {
		Base     ClassStats
		Warrior  ClassStats
		Wizard   ClassStats
		Conjurer ClassStats
	}
	Mult                 classStatMultipliers
	savedStatMultipliers classStatMultipliers
	Control              serverControlQueues
	hostPlayer           *Player
	hostUnit             *Object

	latencyReportPlayer *Player

	playerSaveLoadingMask_6552F4 uint32 // GAME.EXE 006552F4. One bit per player during save restoration.
	Camper                       playerCamper
}

func (s *serverPlayers) BaseStats() *ClassStats {
	return s.BasePlayerStats_57B350()
}

func (s *serverPlayers) BasePlayerStats_57B350() *ClassStats {
	return &s.Stats.Base
}

func (s *serverPlayers) ClassStats(c player.Class) *ClassStats {
	switch c {
	case player.Warrior:
		return &s.Stats.Warrior
	case player.Wizard:
		return &s.Stats.Wizard
	case player.Conjurer:
		return &s.Stats.Conjurer
	default:
		return s.BasePlayerStats_57B350()
	}
}

func (s *serverPlayers) ClassStatsMult(c player.Class) *ClassStats {
	switch c {
	case player.Warrior:
		return &s.Mult.Warrior
	case player.Wizard:
		return &s.Mult.Wizard
	case player.Conjurer:
		return &s.Mult.Conjurer
	default:
		return nil
	}
}

// SaveStatMultipliers backs up the live values as at GAME.EXE 004D6BE0.
func (s *serverPlayers) SaveStatMultipliers() {
	s.savedStatMultipliers = s.Mult
}

// RestoreStatMultipliers copies the saved values read by GAME.EXE 004D6B10.
func (s *serverPlayers) RestoreStatMultipliers() {
	s.Mult = s.savedStatMultipliers
}

func (s *serverPlayers) ResetStatMultipliers() {
	s.Mult.Warrior = ClassStats{
		Health:   3,
		Mana:     1,
		Strength: 1,
		Speed:    1,
	}
	s.Mult.Wizard = ClassStats{
		Health:   3,
		Mana:     3,
		Strength: 1,
		Speed:    1,
	}
	s.Mult.Conjurer = ClassStats{
		Health:   3,
		Mana:     3,
		Strength: 1,
		Speed:    1,
	}
}

func (s *Server) CalcClassStats() {
	// Two binary32 operands have an exact binary64 product. The original
	// FSTPS stores that product toward zero under its startup control word.
	scaled := func(key string, mult float32) float32 {
		return experienceSpill32TowardZero(float64(s.Balance.Float32(key)) * float64(mult))
	}
	s.Players.Stats.Base = ClassStats{
		Health:   s.Balance.Float32("BaseHealth"),
		Mana:     s.Balance.Float32("BaseMana"),
		Speed:    s.Balance.Float32("BaseSpeed"),
		Strength: s.Balance.Float32("BaseStrength"),
	}

	_ = player.Warrior
	s.Players.Stats.Warrior = ClassStats{
		Health:   scaled("WarriorMaxHealth", s.Players.Mult.Warrior.Health),
		Mana:     scaled("WarriorMaxMana", s.Players.Mult.Warrior.Mana),
		Speed:    scaled("WarriorMaxSpeed", s.Players.Mult.Warrior.Speed),
		Strength: scaled("WarriorMaxStrength", s.Players.Mult.Warrior.Strength),
	}

	_ = player.Wizard
	s.Players.Stats.Wizard = ClassStats{
		Health:   scaled("WizardMaxHealth", s.Players.Mult.Wizard.Health),
		Mana:     scaled("WizardMaxMana", s.Players.Mult.Wizard.Mana),
		Speed:    scaled("WizardMaxSpeed", s.Players.Mult.Wizard.Speed),
		Strength: scaled("WizardMaxStrength", s.Players.Mult.Wizard.Strength),
	}

	_ = player.Conjurer
	s.Players.Stats.Conjurer = ClassStats{
		Health:   scaled("ConjurerMaxHealth", s.Players.Mult.Conjurer.Health),
		Mana:     scaled("ConjurerMaxMana", s.Players.Mult.Conjurer.Mana),
		Speed:    scaled("ConjurerMaxSpeed", s.Players.Mult.Conjurer.Speed),
		Strength: scaled("ConjurerMaxStrength", s.Players.Mult.Conjurer.Strength),
	}
}

func (s *Server) OnClassStats(cl player.Class, stats ClassStats) {
	switch cl {
	case player.Warrior:
		s.Players.Mult.Warrior = stats
	case player.Wizard:
		s.Players.Mult.Wizard = stats
	case player.Conjurer:
		s.Players.Mult.Conjurer = stats
	}
	s.CalcClassStats()
}

func (s *serverPlayers) init(srv *Server) {
	s.list, s.freeNative = serverNativeMake(srv.highAddresses, []Player{}, common.MaxPlayers)
	s.Mult.Warrior = ClassStats{
		Health:   1,
		Mana:     1,
		Strength: 1,
		Speed:    1,
	}
	s.Mult.Wizard = ClassStats{
		Health:   1,
		Mana:     1,
		Strength: 1,
		Speed:    1,
	}
	s.Mult.Conjurer = ClassStats{
		Health:   1,
		Mana:     1,
		Strength: 1,
		Speed:    1,
	}
	s.Camper.init(srv)
}

func (s *serverPlayers) free() {
	s.latencyReportPlayer = nil
	if s.freeNative != nil {
		s.freeNative()
		s.freeNative = nil
	}
	s.list = nil
	s.hostPlayer, s.hostUnit = nil, nil
}

func (s *serverPlayers) ResetAll() {
	// Cached host references belong to the player session and must be
	// invalidated before its objects can be released during teardown.
	s.SetHost(nil, nil)
	for i := range s.list {
		s.list[i] = Player{}
	}
}

// First returns the first nonzero active slot. GAME.EXE 00416EA0, PE32 file offset 0x16EA0.
func (s *serverPlayers) First() *Player {
	for i := range s.list {
		p := &s.list[i]
		if p.IsActive() {
			return p
		}
	}
	return nil
}

// Next resumes after the slot byte in the current record. GAME.EXE 00416EE0, PE32 file offset 0x16EE0.
func (s *serverPlayers) Next(currentPlayer *Player) *Player {
	if currentPlayer == nil {
		return nil
	}
	for i := currentPlayer.Index() + 1; i < len(s.list); i++ {
		p := &s.list[i]
		if p.IsActive() {
			return p
		}
	}
	return nil
}

// FirstUnit finds the first active player's unit at GAME.EXE 004DA7C0 (PE32 offset 0xDA7C0).
func (s *serverPlayers) FirstUnit() *Object {
	for pl := s.First(); pl != nil; pl = s.Next(pl) {
		if pl.PlayerUnit != nil {
			return pl.PlayerUnit
		}
	}
	return nil
}

// NextUnit advances to another active player unit at GAME.EXE 004DA7F0 (PE32 offset 0xDA7F0).
func (s *serverPlayers) NextUnit(currentUnit *Object) *Object {
	if currentUnit == nil || !currentUnit.Class().Has(object.ClassPlayer) {
		return nil
	}
	playerUpdate := currentUnit.UpdateDataPlayer()
	if playerUpdate == nil {
		return nil
	}
	for nextPlayer := s.Next(playerUpdate.Player); nextPlayer != nil; nextPlayer = s.Next(nextPlayer) {
		if nextPlayer.PlayerUnit != nil {
			return nextPlayer.PlayerUnit
		}
	}
	return nil
}

func (s *serverPlayers) Each(fnc func(it *Player) bool) {
	for it := s.First(); it != nil; it = s.Next(it) {
		if !fnc(it) {
			return
		}
	}
}

// RefreshSpriteColors_461520 rebuilds the sprite material palette for each
// active player. GAME.EXE PE32 file offset 0x061520.
func (s *serverPlayers) RefreshSpriteColors_461520() {
	for player := s.First(); player != nil; player = s.Next(player) {
		player.InitSpriteMaterialColors_461460()
	}
}

// FirstReplaceableObserver follows the slot order of GAME.EXE 00425C40.
// Advance past unavailable slots instead of revisiting them as at 00425C70.
func (s *serverPlayers) FirstReplaceableObserver(hasAcceptedPeer func(ntype.PlayerInd) bool) *Player {
	for player := s.First(); player != nil; player = s.Next(player) {
		if player.StatusFlags&PlayerStatusObserver != 0 && player.PlayerInd != 0xff && hasAcceptedPeer(player.PlayerIndex()) {
			return player
		}
	}
	return nil
}

// ResetInd initializes a roster record and assigns its physical slot.
// GAME.EXE 00417000 calls the record initializer at 00416FD0.
func (s *serverPlayers) ResetInd(ind ntype.PlayerInd) *Player {
	player := &s.list[ind]
	*player = Player{
		PlayerInd:      byte(ind),
		Active:         1,
		SummonOrderAll: 4,
	}
	return player
}

// ByID accepts either Go integer representation of the original DWORD.
func (s *serverPlayers) ByID(netCode int) *Player {
	word := uint32(netCode)
	if netCode != int(word) && netCode != int(int32(word)) {
		return nil
	}
	return s.ByNetCode_417040(word)
}

// ByNetCode_417040 finds the first active match and records its physical slot.
// GAME.EXE PE32 file offset 0x017040.
func (s *serverPlayers) ByNetCode_417040(netCode uint32) *Player {
	for i := range s.list {
		p := &s.list[i]
		if p.IsActive() && p.NetCodeVal == netCode {
			p.PlayerInd = byte(i)
			return p
		}
	}
	return nil
}

// ByInd resolves an active slot and refreshes its index. GAME.EXE 00417090, PE32 file offset 0x17090.
func (s *serverPlayers) ByInd(i ntype.PlayerInd) *Player {
	if i < 0 || int(i) >= len(s.list) {
		return nil
	}
	p := &s.list[i]
	if !p.IsActive() {
		return nil
	}
	p.PlayerInd = byte(i)
	return p
}

func (s *serverPlayers) ByIndRaw(i ntype.PlayerInd) *Player {
	if i < 0 || int(i) >= len(s.list) {
		return nil
	}
	return &s.list[i]
}

func (s *serverPlayers) HasUnits() bool {
	for i := range s.list {
		p := &s.list[i]
		if p.PlayerUnit != nil {
			return true
		}
	}
	return false
}

func (s *serverPlayers) List() (out []*Player) {
	for i := range s.list {
		p := &s.list[i]
		if p.IsActive() {
			out = append(out, p)
		}
	}
	return out
}

func (s *serverPlayers) ListUnits() (out []*Object) {
	for i := range s.list {
		p := &s.list[i]
		if p.IsActive() && p.PlayerUnit != nil {
			out = append(out, p.PlayerUnit)
		}
	}
	return out
}

// Count returns the number of active slots. GAME.EXE 00416F40, PE32 file offset 0x16F40.
func (s *serverPlayers) Count() (n int) {
	for i := range s.list {
		p := &s.list[i]
		if p.IsActive() {
			n++
		}
	}
	return n
}

// AdvertisedPlayerCounts reserves the headless host slot as in GAME.EXE
// 00554089. OpenNox dedicated servers can leave that slot inactive.
func AdvertisedPlayerCounts(players, limit int, headless, hostSlotActive bool) (int, int) {
	if headless {
		limit--
		if hostSlotActive {
			players--
		}
	}
	return players, limit
}

func (s *serverPlayers) ListSlots() (out []*Player) {
	for i := range s.list {
		p := &s.list[i]
		out = append(out, p)
	}
	return out
}

// NewRaw accepts either Go integer representation of the original DWORD.
func (s *serverPlayers) NewRaw(netCode int) *Player {
	word := uint32(netCode)
	if netCode != int(word) && netCode != int(int32(word)) {
		return nil
	}
	return s.FindOrAllocateByNetCode_416F60(word)
}

// FindOrAllocateByNetCode_416F60 reuses the first active match or initializes
// the first free slot. GAME.EXE PE32 file offset 0x016F60.
func (s *serverPlayers) FindOrAllocateByNetCode_416F60(netCode uint32) *Player {
	if player := s.ByNetCode_417040(netCode); player != nil {
		return player
	}
	for i := range s.list {
		if !s.list[i].IsActive() {
			player := s.ResetInd(ntype.PlayerInd(i))
			player.NetCodeVal = netCode
			return player
		}
	}
	return nil
}

func (s *serverPlayers) Host() *Player {
	return s.hostPlayer
}

func (s *serverPlayers) HostUnit() *Object {
	return s.hostUnit
}

func (s *serverPlayers) SetHost(pl *Player, u *Object) {
	s.hostPlayer, s.hostUnit = pl, u
}

func (s *serverPlayers) IsHost(p *Player) bool {
	if p == nil {
		return false
	}
	return p == s.hostPlayer
}

// CheckName assigns the first available numeric suffix when a name is already
// in use. GAME.EXE 004DDA00, PE32 file offset 0x0DDA00.
func (s *serverPlayers) CheckName(player *Player) {
	for number := 2; ; number++ {
		duplicate := false
		for i := range s.list {
			other := &s.list[i]
			if other.IsActive() && other.PlayerInd != player.PlayerInd && other.NameMatches(player.NameFinal[:]) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			return
		}
		player.Info().SetNameSuff(fmt.Sprintf(" %d", number))
		player.SetNameFromInfo()
	}
}

// SetPlayerSaveLoading_419E10 records the loading state. GAME.EXE 0041A374
// sets it before reading the player's save sections.
func (s *serverPlayers) SetPlayerSaveLoading_419E10(unit *Object, loading int32) {
	if unit != nil && !unit.Flags().Has(object.FlagDestroyed) {
		// 00419E1E reads the player update record without testing class bits.
		update := updateDataAs[PlayerUpdateData](unit)
		// 00419E35 uses the low five bits of the index for SHL.
		playerBit := uint32(1) << (update.Player.PlayerInd & 31)
		if loading != 0 {
			s.playerSaveLoadingMask_6552F4 |= playerBit
		} else {
			s.playerSaveLoadingMask_6552F4 &^= playerBit
		}
	}
}

func (s *serverPlayers) IsPlayerSaveLoading_419E60(obj *Object) bool {
	if obj == nil {
		return false
	}
	if !obj.Class().Has(object.ClassPlayer) {
		return false
	}
	// 00419E85 uses the same shift count as the setter.
	playerBit := uint32(1) << (obj.UpdateDataPlayer().Player.PlayerInd & 31)
	return s.playerSaveLoadingMask_6552F4&playerBit != 0
}

func (s *serverPlayers) MarkMinimapObject_417190(playerIndex ntype.PlayerInd, obj *Object, reasons uint32) int32 {
	if playerIndex < 0 || playerIndex >= common.MaxPlayers || obj == nil {
		return 0
	}
	recipient := s.ByIndRaw(playerIndex)
	if recipient.MinimapTrackHead != nil {
		if recipient.MinimapTrackHead.Object == obj {
			recipient.MinimapTrackHead.Reasons |= reasons
			return 1
		}
		for entry := recipient.MinimapTrackHead.Next; entry != nil && entry != recipient.MinimapTrackHead; entry = entry.Next {
			if entry.Object == obj {
				entry.Reasons |= reasons
				return 1
			}
		}
	}
	track, _ := alloc.New(MinimapItem{})
	if track == nil {
		return 0
	}
	track.Object = obj
	track.Reasons = reasons
	if recipient.MinimapTrackHead != nil {
		track.Next = recipient.MinimapTrackHead
		track.Prev = recipient.MinimapTrackHead.Prev
		recipient.MinimapTrackHead.Prev = track
		track.Prev.Next = track
		recipient.MinimapTrackHead = track
	} else {
		recipient.MinimapTrackHead = track
		track.Prev = track
		track.Next = track
	}
	obj.SetXStatus(objectXStatusMinimap)
	return 1
}

func (s *serverPlayers) UnmarkMinimapReasonsForAll_417470(obj *Object, flags uint32) {
	for it := s.First(); it != nil; it = s.Next(it) {
		s.UnmarkMinimapObject_417300(it.PlayerIndex(), obj, flags)
	}
}

func (s *serverPlayers) UnmarkMinimapObject_417300(playerIndex ntype.PlayerInd, obj *Object, reasons uint32) int32 {
	if playerIndex < 0 || playerIndex >= common.MaxPlayers {
		return 0
	}
	if obj == nil {
		return 0
	}
	recipient := s.ByIndRaw(playerIndex)
	track := recipient.MinimapTrackHead
	if track == nil {
		return 0
	}
	for {
		next := track.Next
		if track.Object == obj {
			break
		}
		if next == recipient.MinimapTrackHead {
			return 0
		}
		track = track.Next
		if next == nil {
			return 0
		}
	}
	track.Reasons &^= reasons
	if track.Reasons != 0 {
		return 0
	}
	head := recipient.MinimapTrackHead
	if head.Next == head {
		recipient.MinimapTrackHead = nil
	} else {
		if head == track {
			recipient.MinimapTrackHead = track.Next
		}
		track.Next.Prev = track.Prev
		track.Prev.Next = track.Next
	}
	alloc.Free(track)
	obj.XStatusFlags &^= objectXStatusMinimap // GAME.EXE 004173BB clears the bit directly.
	return 1
}

func (s *serverPlayers) UnmarkMinimapObjectForAll_417430(obj *Object) {
	for pl := s.First(); pl != nil; pl = s.Next(pl) {
		s.UnmarkMinimapObject_417300(pl.PlayerIndex(), obj, 3)
	}
}

// MinimapTrackedObjectCount_417270 counts the list in the indexed player slot.
func (s *serverPlayers) MinimapTrackedObjectCount_417270(recipientIndex int32) int32 {
	return int32(s.ByIndRaw(ntype.PlayerInd(recipientIndex)).MinimapTrackCount())
}

// PlayerMinimapTracksObject_4173D0 looks up the target in the indexed slot.
func (s *serverPlayers) PlayerMinimapTracksObject_4173D0(recipientIndex ntype.PlayerInd, obj *Object) bool {
	return s.ByIndRaw(recipientIndex).MinimapTracks(obj)
}

// NextMinimapObject_4172C0 advances the circular tracking head after reading
// its object. GAME.EXE at PE32 file offset 0x172C0 accepts indices 0 through 31.
func (s *serverPlayers) NextMinimapObject_4172C0(recipientIndex ntype.PlayerInd) *Object {
	if recipientIndex < 0 || recipientIndex >= common.MaxPlayers {
		return nil
	}
	recipient := s.ByIndRaw(recipientIndex)
	current := recipient.MinimapTrackHead
	if current == nil {
		return nil
	}
	trackedObject := current.Object
	recipient.MinimapTrackHead = current.Next
	return trackedObject
}

func (s *serverPlayers) AnyPlayerSaveLoading_419EA0() bool {
	return s.playerSaveLoadingMask_6552F4 != 0
}

var _ = [1]struct{}{}[8-unsafe.Sizeof(PlayerObjectAlias{})]

type PlayerObjectAlias struct {
	NetCode           uint16 // PE32 offset 0x00.
	TypeID            uint16 // PE32 offset 0x02.
	ValidThroughFrame uint32 // PE32 offset 0x04. Inclusive deadline in 0057B98A.
}

type PlayerJournal struct {
	MessageKeyBuf    [64]byte       // PE32 +0x00. GAME.EXE 004274B7 copies the localization key.
	Next             *PlayerJournal // PE32 +0x40. GAME.EXE 004274DD links the previous head.
	Prev             *PlayerJournal // PE32 +0x44. GAME.EXE 004274EB sets the next entry's back link.
	EntryType        uint16         // PE32 +0x48. GAME.EXE 004274C5 stores the type used for labels and filtering.
	EntryTypePadding uint16         // PE32 +0x4A. Padding cleared by the record initialization at 004274AD.
}

type MinimapItem struct {
	Reasons uint32       // PE32 offset 0. Tracking reason mask stored at 0041721A.
	Object  *Object      // PE32 offset 4. Tracked object stored at 00417217.
	Next    *MinimapItem // PE32 offset 8. Circular successor linked at 00417226.
	Prev    *MinimapItem // PE32 offset 12. Circular predecessor linked at 00417235.
}

// MinimapTracks reports whether obj is present in the player's circular
// minimap list. The list nodes contain native pointers, so keep traversal in
// Go instead of exposing their host-dependent layout to legacy C code.
func (p *Player) MinimapTracks(obj *Object) bool {
	if p == nil || obj == nil || p.MinimapTrackHead == nil {
		return false
	}
	first := p.MinimapTrackHead
	for it := first; it != nil; it = it.Next {
		if it.Object == obj {
			return true
		}
		if it.Next == first {
			break
		}
	}
	return false
}

// MinimapTrackCount returns the number of nodes in the player's circular
// minimap list. A malformed list that terminates at nil is counted only up to
// that point rather than dereferencing a stale link.
func (p *Player) MinimapTrackCount() int {
	if p == nil || p.MinimapTrackHead == nil {
		return 0
	}
	first := p.MinimapTrackHead
	count := 0
	for it := first; it != nil; it = it.Next {
		count++
		if it.Next == first {
			break
		}
	}
	return count
}

type EquipmentData struct {
	AppearanceBit   uint32            // PE32 offset 0x00. Zero marks a free appearance record.
	ModifierEffects [4]unsafe.Pointer // PE32 offset 0x04. Four modifier effect pointers for material overrides.
	TrailingWord    uint32            // PE32 +0x14. 00417B12–00417B78 writes the four preceding modifier slots.
}

type EquipWeaponData = [PlayerWeaponCnt]EquipmentData
type EquipArmorData = [PlayerArmorCnt]EquipmentData

type ArmorAndWeaponHolder interface {
	ArmorHolder
	WeaponHolder
}

type ArmorHolder interface {
	ArmorData() (equip uint32, arr *EquipArmorData)
}

type WeaponHolder interface {
	WeaponData() (equip uint32, arr *EquipWeaponData)
}

var (
	_ Obj                  = (*Player)(nil) // proxies Unit
	_ ArmorAndWeaponHolder = (*Player)(nil)
)

const (
	PlayerJoinPending = 2 // GAME.EXE 004DD56D sets the initial phase; 004D23FE sets it again at round reset.
	PlayerJoinReady   = 3 // GAME.EXE 004DE01B completes incoming initialization; 0051C59F accepts MSG_RECEIVED_MAP.
)

const (
	PlayerStatusObserver             = 0x01  // GAME.EXE 00533257 excludes observers from enemy targeting.
	PlayerStatusObservingCreature    = 0x02  // GAME.EXE 004DDEC5 enables the creature camera. 004DDF0D clears it.
	PlayerStatusServerMuted          = 0x04  // GAME.EXE 0057A190 checks this before relaying chat.
	PlayerStatusClientMuted          = 0x08  // GAME.EXE 0057A160 checks this for the local client.
	PlayerStatusMapReady             = 0x10  // GAME.EXE 004DD180 sets this after the client loads the map. 004DECB3 selects the playing timeout.
	PlayerStatusEliminated           = 0x20  // GAME.EXE 004F90BE marks a player who reached the elimination death limit.
	PlayerStatusFullTimestampPending = 0x40  // GAME.EXE 00518F66 selects MSG_FULL_TIMESTAMP.
	PlayerStatusKickPending          = 0x80  // GAME.EXE 004DED19 checks this before disconnecting a player with reason 4.
	PlayerStatusRoundEntryRestricted = 0x100 // GAME.EXE 004D301E restricts entry for observers after the elimination grace period.
)

const (
	PlayerDisconnectNormal   = 2 // GAME.EXE 0051C523 passes this for MSG_OUTGOING_CLIENT.
	PlayerDisconnectTimedOut = 3 // GAME.EXE 004DED02 passes this after a timeout notification.
	PlayerDisconnectKicked   = 4 // GAME.EXE 004DE6E9 sends the kick notification for this reason.
)

type Player struct {
	ArmorEquip                 uint32                 // PE32 +0x00. GAME.EXE 004DDAC0 reads the armor mask for MSG_NEW_PLAYER.
	WeaponEquip                uint32                 // PE32 +0x04. GAME.EXE 004DDAC5 reads the weapon mask for MSG_NEW_PLAYER.
	UnarmedAttackAnimationWord uint16                 // PE32 offset 0x08. 00538996 reads the low byte for the unarmed attack animation.
	ViewportHalfWidth          uint16                 // PE32 offset 0x0A. Set from the negotiated screen width in 004DD466–004DD48C.
	ViewportHalfHeight         uint16                 // PE32 offset 0x0C. Set from the negotiated screen height in 004DD481–004DD495.
	viewportPadding            uint16                 // PE32 +0x0E. Alignment between ViewportHalfHeight and ObjectAliases.
	ObjectAliases              [255]PlayerObjectAlias // PE32 offset 0x10. Table selected for the outgoing stream at 004DF652.
	PlayerUnit                 *Object                // PE32 +0x808. 004D22C4 loads the unit for map cleanup, and 004DDE15 loads it to find the inventory.
	NetCodeVal                 uint32                 // PE32 +0x80C. GAME.EXE 004DDA9E reads the low word as the player net code.
	PlayerInd                  byte                   // PE32 +0x810. 00416EEA reads the slot to advance the iterator, and 00419E2F uses it for the save-load mask.
	_                          [3]byte                // 516, 2065
	PrivateTeamID              uint32                 // PE32 offset 0x814. 004DD517 stores the affiliation ID used to find the private team record.
	PrivateTeamName            [10]uint16             // PE32 offset 0x818. 004DD4C0 selects the UTF-16 destination for the private team name.
	Active                     byte                   // PE32 +0x82C. Low byte of the active slot DWORD read at 00416EA7 and 004170A7.
	activeWordUpperBytes       [3]byte                // PE32 +0x82D. 004DE85E clears these with Active.
	WOLLoginNameBuf            [12]byte               // PE32 +0x830. GAME.EXE 004DDAE5 selects the WOL login name for MSG_NEW_PLAYER.
	WOLLadderRankWord          uint32                 // PE32 offset 0x83C. 0046E264 and 0046E27A set the observer and unranked markers.
	SerialBuf                  [22]byte               // PE32 +0x840. 004DD4A1 selects the serial buffer.
	serialTerminator           byte                   // PE32 +0x856. Last byte of the 23-byte serial buffer.
	JoinFlags                  byte                   // PE32 offset 0x857. 004DD4D8 stores the flags after the Quest save bit was used for admission. Bit 0 signals missing solo maps.
	Score                      int32                  // PE32 +0x858. 004D8EAC adds points, 004D8F17 reads the full score, 00491D80 sign-extends the join score, and 004D2413 clears it.
	DeathCount                 uint32                 // PE32 +0x85C. Incremented at 004D8D62, reported at 004D8F2B, and cleared at 004D240D.
	LastScoreReportFrame       uint32                 // PE32 +0x860. Client frame stored at 00490A3F after applying the score and death count.
	clientLatency              uint32                 // PE32 offset 2148. Low word receives the reported ping at 004933E5.
	TreasureCount              uint32                 // PE32 +0x868. Carried treasure count incremented at 004F35DD and received at 00490D5C.
	TreasureGoal               uint32                 // PE32 +0x86C. Scavenger target stored at 004F35EF and received at 00490D66.
	LastTreasureReportFrame    uint32                 // PE32 +0x870. Read at 00490D4A and advanced at 00490D71 for newer reports.
	GoldVal                    uint32                 // PE32 +0x874. Gold loaded at 004FA6EA and stored at 004FA685.
	ReportedGold               uint32                 // PE32 offset 2168. Most recently reported gold cached at 004D99A1.
	EquipmentEnchantCache      byte                   // PE32 offset 2172. Equipment modifier flags cached after the report at 004D99DB.
	_                          [3]byte
	HealthReportFrame          uint32 // 544, 2176
	ManaReportFrame            uint32 // 545, 2180
	StatsReportPending         byte
	info                       PlayerInfo       // PE32 +0x889. GAME.EXE 004DDB1F selects the packed player info for MSG_NEW_PLAYER.
	TeamHealthReportWord       uint16           // PE32 offset 0x8EA. 004932E7 stores the reported team health percentage in the low byte.
	CursorVec                  image.Point      // PE32 +0x8EC. 004E66CE and 004E66DA read signed cursor coordinates for camera panning.
	Colors                     PlayerUnitColors // 573, 2292
	ReservedAfterColorsWord1   uint32           // PE32 +0x90C. After the last 0046150D material color store.
	ReservedAfterColorsWord2   uint32           // PE32 +0x910. Last word before the weapon appearance record.
	Weapon                     EquipWeaponData  // 581, 2324
	Armor                      EquipArmorData   // 743, 2972
	LastPacketFrame            uint32           // PE32 offset 0xE0C. 0051BAFB and 0051CE56 record the receive frame for the timeout at 004DECAD.
	LastAggressorPending       uint32           // PE32 offset 0xE10. 004E75A1 marks a pending attacker; 0054D674 clears it on death.
	LastAggressorPlayerIndex   uint32           // PE32 offset 0xE14. 004E7583 stores the source player's slot.
	lastAggressorFrame         uint32           // PE32 offset 0xE18. 004E7595 stores the frame; 0054D32A reads it for the ten-second assist window.
	reservedBeforeCameraWord1  uint32           // PE32 +0xE1C. After the last aggressor frame stored at 004E7595.
	reservedBeforeCameraWord2  uint32           // PE32 +0xE20.
	reservedBeforeCameraWord3  uint32           // PE32 +0xE24.
	reservedBeforeCameraWord4  uint32           // PE32 +0xE28. Before the 004E608A camera target store.
	CameraFollowTarget         *Object          // PE32 +0xE2C. 004E608A stores the target and 004E6050 clears it.
	ViewCenterPos              types.Pointf     // PE32 offset 3632. Camera center copied at 004E6367 and read for visibility at 005194DC.
	SpellTarget                *Object          // PE32 offset 3640.
	Journal                    *PlayerJournal   // 911, 3644, pointer to journal
	SummonOrderAll             uint32           // 912, 3648
	carryCapacity              uint32           // PE32 offset 3652. Low word holds the capacity stored at 004EF029.
	InventoryOverweight        uint32           // PE32 offset 3656. Inventory weight flag stored at 004ED26A and 004ED279.
	localPolygonID             uint32           // PE32 offset 0xE4C. 00421C41 stores the polygon selected by the local client's camera.
	currentPolygonID           uint32           // PE32 offset 0xE50. 00421E69 stores the polygon processed by the server.
	audioZoneWord              uint32           // PE32 offset 0xE54. 00421E75 stores the zone byte; 00501C22 reads it for positional audio.
	ObserverFreeCamera         uint32           // PE32 offset 3672. Mode 1 pans with the cursor, as selected at 004E6696.
	JoinPhase                  byte             // PE32 +0xE5C. 004D23FE resets the phase to 2, and 004DED37 checks it before world updates.
	_                          [3]byte
	StatusFlags                uint32 // PE32 offset 3680. Player status word updated at 004174F0 and 00417530.
	Level                      uint8  // PE32 +0xE64. GAME.EXE 00467223 reads it as a signed byte for the inventory title.
	_                          [3]byte
	ObserverMovePressed        uint32      // PE32 offset 3688. Forward input in the current follow-camera batch, set at 004E66A6.
	ObserverMoveWasPressed     uint32      // PE32 offset 3692. Forward input from the previous processed batch, stored at 004E67EA.
	SpellLvl                   [137]uint32 // PE32 +0xE70. GAME.EXE 005132B2 reads the player's spell level before a group award.
	BeastScrollLvl             [41]uint32  // 4244
	chapterLossSeen            [11]uint32
	PeerUpdateFrames           [32]uint32   `json:"-"` // PE32 +0x1164. 00518CDB stores the frame by reported player slot.
	MinimapTrackHead           *MinimapItem // PE32 offset 4580. Circular tracking list head stored at 00417241.
	ProtUnitHPCur              uint32       // 1146, 4584
	ProtPlayerGold             uint32       // PE32 +0x11EC. Gold protection token read at 004FA665 and 004FA691.
	ProtUnitHPMax              uint32       // 1148, 4592
	ProtUnitManaCur            uint32       // 1149, 4596
	ProtUnitManaMax            uint32       // 1150, 4600
	ProtUnitExperience         uint32       // 1151, 4604
	ProtUnitMass               uint32       // 1152, 4608
	ProtUnitBuffs              uint32       // 1153, 4612
	ProtPlayerClass            uint32       // 1154, 4616
	ProtPlayerSpeedStat        uint32       // PE32 +0x120C. GAME.EXE 004DD67C stores the speed stat's protection token.
	ProtPlayerStrength         uint32       // PE32 +0x1210. GAME.EXE 004DD68E stores the strength protection token.
	ProtPlayerOrigName         uint32       // 1157, 4628
	ProtInventoryItems         uint32       // PE32 offset 0x1218. 004F3109 reads the protection token when an item enters the inventory.
	ProtSpellLevels            uint32       // PE32 offset 0x121C. 004EFC89 reads the token for the spell and warrior ability level table.
	ProtBeastGuides            uint32       // PE32 offset 0x1220. 004EFD89 reads the token for the beast guide level table.
	ProtPlayerLevel            uint32       // 1161, 4644
	StatsRecordIndex           int32        // PE32 offset 0x1228. 0042604F saves the report record index; 004DD6FB initializes it to -1.

	questStagesCleared       uint32 // PE32 offset 4652. Incremented at 004D6110 on a stage exit or the timed exit.
	questReportReservedWord  uint32 // PE32 +0x1230. Cleared at 004D6027 and read as a word at 004D62CD for the full Quest report.
	questAnkhsUsed           uint32 // PE32 offset 4660. Incremented at 004D6156 when death consumes a life. Report tag ANKS.
	questMonsterKills        uint32 // PE32 offset 4664. Incremented at 004D6196. Report tag MKLS.
	questGeneratorsDestroyed uint32 // PE32 offset 4668. Incremented at 004D61D6. Report tag GNDS.
	questSecretsFound        uint32 // PE32 offset 4672. Incremented at 004D6216. Report tag SECS.
	questStageSecrets        uint32 // PE32 +0x1244. Incremented at 004D6229 and cleared at 004D2316.
	questScoreboardSecrets   uint32 // PE32 +0x1248. Saved at 004D231C and read by the scoreboard at 004D6818.
	questBonusPoints         uint32 // PE32 offset 4684. Adjusted by 004D6240. Report tag BPTS.
	questScoreStage          uint32 // PE32 offset 4688. Captured by 004D608C. Used by the score formula at 004D6540.
	questStatsChanged        uint32 // PE32 offset 4692. Per-statistic bits set at 004D611C through 004D6279.

	QuestStage              uint32     // 1174, 4696; highest Quest stage reached for warp eligibility
	DefaultItemsInitialized uint32     // PE32 +0x125C. 004D2348 clears the marker. 004EF8F6 checks it, and 004EFC1C sets it after creating default items.
	NameFinal               [28]uint16 // PE32 +0x1260..+0x1297. GAME.EXE 00491E03 formats the name and suffix here.
	SaveNameBuf             [32]byte   // PE32 +0x1298. GAME.EXE 0041C10B selects the map-name save buffer.
	QuestParticipation      uint32     // PE32 offset 4792. Cleared at 004D6CE4 and assigned at 004D6D4D.
	QuestAnkhs              [5]*Object // 1199, 4796; active Quest Ankh sources
	QuestClientRank         uint32     // first tail word, low byte is a rank value
	QuestClientDetails      uint32     // second tail word, Quest details packet
	QuestClientKeys         uint32     // third tail word, low bytes are silver and gold key state
}

func (p *Player) ArmorData() (uint32, *EquipArmorData) {
	return p.ArmorEquip, &p.Armor
}

func (p *Player) WeaponData() (uint32, *EquipWeaponData) {
	return p.WeaponEquip, &p.Weapon
}

func (p *Player) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *Player) String() string {
	return fmt.Sprintf("Player(%q)", p.Name())
}

// IsActive tests the full PE32 DWORD at Player +0x82C.
func (p *Player) IsActive() bool {
	return p != nil && (p.Active != 0 || p.activeWordUpperBytes != [3]byte{})
}

// ClearActiveSlot_4DE85E clears the active DWORD at Player +0x82C.
// GAME.EXE writes it on server departure at 004DE85E and in the client at 00491F39.
func (p *Player) ClearActiveSlot_4DE85E() {
	p.Active = 0
	p.activeWordUpperBytes = [3]byte{}
}

func (p *Player) Index() int {
	if p == nil {
		return -1
	}
	return int(p.PlayerInd)
}

func (p *Player) PlayerIndex() ntype.PlayerInd {
	if p == nil {
		return -1
	}
	return ntype.PlayerInd(p.PlayerInd)
}

func (p *Player) NetCode() int {
	if p == nil {
		return -1
	}
	return int(p.NetCodeVal)
}

func (p *Player) Gold() int {
	if p == nil {
		return 0
	}
	return int(p.GoldVal)
}

func (p *Player) Pos() types.Pointf {
	if p == nil || p.PlayerUnit == nil {
		return types.Pointf{}
	}
	return p.PlayerUnit.Pos()
}

func (p *Player) CursorPos() types.Pointf {
	if p == nil {
		return types.Pointf{}
	}
	return types.Pointf{
		X: float32(p.CursorVec.X),
		Y: float32(p.CursorVec.Y),
	}
}

// CursorPositionTowardZero converts signed DWORD coordinates as in GAME.EXE
// 0054AF57, 0053F586, and 0053EDBA, where FILD is followed by a binary32 store.
func CursorPositionTowardZero(cursor image.Point) types.Pointf {
	return types.Ptf(
		legacycrt.Float32TowardZero(float64(int32(cursor.X))),
		legacycrt.Float32TowardZero(float64(int32(cursor.Y))),
	)
}

func (p *Player) SetCursorPos(pos image.Point) {
	p.CursorVec = pos
}

func (p *Player) ViewCenter() types.Pointf {
	if p == nil {
		return types.Pointf{}
	}
	return p.ViewCenterPos
}

// LocalPolygonID is the polygon selected by the local host client. The
// original executable stores it at Player+3660 and uses it only for the host
// player's server-side polygon/audio-zone update.
func (p *Player) LocalPolygonID() uint32 {
	if p == nil {
		return 0
	}
	return p.localPolygonID
}

func (p *Player) SetLocalPolygonID(id uint32) {
	if p != nil {
		p.localPolygonID = id
	}
}

// CurrentPolygonID is the last polygon processed by the server for this
// player (Player+3664 in GAME.EXE).
func (p *Player) CurrentPolygonID() uint32 {
	if p == nil {
		return 0
	}
	return p.currentPolygonID
}

func (p *Player) SetCurrentPolygonID(id uint32) {
	if p != nil {
		p.currentPolygonID = id
	}
}

// AudioZone is the low byte at Player+3668 used to isolate positional audio
// events between map polygons.
func (p *Player) AudioZone() byte {
	if p == nil {
		return 0
	}
	return byte(p.audioZoneWord)
}

func (p *Player) SetAudioZone(zone byte) {
	if p != nil {
		p.audioZoneWord = p.audioZoneWord&^0xff | uint32(zone)
	}
}

// StatsCapacity is the client-visible carry-capacity word stored at the
// original Player+3652 location. The upper word is unrelated state and must
// survive stat updates.
func (p *Player) StatsCapacity() uint16 {
	if p == nil {
		return 0
	}
	return uint16(p.carryCapacity)
}

func (p *Player) SetStatsCapacity(value uint16) {
	if p != nil {
		p.carryCapacity = p.carryCapacity&0xffff0000 | uint32(value)
	}
}

func (p *Player) SetViewCenter(pos types.Pointf) {
	p.ViewCenterPos = pos
}

func (p *Player) SObj() *Object {
	if p == nil {
		return nil
	}
	return p.PlayerUnit
}

func (p *Player) Info() *PlayerInfo {
	if p == nil {
		return nil
	}
	return &p.info
}

func (p *Player) OrigName() string {
	return p.Info().Name()
}

func (p *Player) PlayerClass() player.Class {
	if p == nil {
		return 0
	}
	return p.Info().PlayerClass()
}

func (p *Player) SetName(v string) {
	alloc.StrCopy16(p.NameFinal[:], v)
}

// SetNameFromInfo combines the packed base name and suffix as UTF-16 units.
// GAME.EXE 00491E10 and 004DDA78 format the two wide strings together.
func (p *Player) SetNameFromInfo() {
	name := p.NameFinal[:]
	nameLen := copyPackedPlayerNameUnits(name, p.info.nameUTF16[:])
	nameLen += copyPackedPlayerNameUnits(name[nameLen:], p.info.nameSuffixUTF16[:])
	if nameLen < len(name) {
		name[nameLen] = 0
	}
}

// NameMatches compares the bounded fields using the case-sensitive wide string
// equality of GAME.EXE 005670EA.
func (p *Player) NameMatches(name []uint16) bool {
	current := p.NameFinal[:]
	current = current[:alloc.StrLenS(current)]
	name = name[:alloc.StrLenS(name)]
	return slices.Equal(current, name)
}

func (p *Player) Name() string {
	return alloc.GoString16S(p.NameFinal[:])
}

func (p *Player) SaveName() string {
	return alloc.GoStringS(p.SaveNameBuf[:])
}

func (p *Player) Serial() string {
	return alloc.GoStringS(p.SerialBuf[:])
}

func (p *Player) SetSerial(v string) {
	alloc.StrCopy(p.SerialBuf[:], v)
}

func (p *Player) WOLLoginName() string {
	return alloc.GoStringS(p.WOLLoginNameBuf[:])
}

func (p *Player) SetWOLLoginName(name string) {
	alloc.StrCopy(p.WOLLoginNameBuf[:], name)
}

func (p *Player) CameraUnlock() { // nox_xxx_playerCameraUnlock_4E6040
	if p == nil {
		return
	}
	p.CameraFollowTarget = nil
}

func (p *Player) CameraFollow(obj Obj) {
	if p == nil {
		return
	}
	p.CameraFollowTarget = ToObject(obj)
}

func (p *Player) CameraToggle(obj Obj) { // nox_xxx_playerCameraFollow_4E6060
	if p == nil {
		return
	}
	if p.CameraFollowTarget == ToObject(obj) {
		p.CameraUnlock()
	} else {
		p.CameraFollow(obj)
	}
}

func (p *Player) CameraTarget() *Object {
	if p == nil {
		return nil
	}
	return p.CameraFollowTarget
}

func (p *Player) ObserveTarget() *Object { // nox_xxx_playerGetPossess_4DDF30
	if p == nil {
		return nil
	}
	if p.StatusFlags&PlayerStatusObservingCreature == 0 {
		return nil
	}
	return p.CameraFollowTarget
}

// ResetPolygonTracking_422140 sets both polygon IDs to the sentinel stored at 0042214D and 00422153.
func (p *Player) ResetPolygonTracking_422140() {
	if p != nil {
		p.localPolygonID = 0xDEADFACE
		p.currentPolygonID = 0xDEADFACE
	}
}

func (p *Player) InitSpriteMaterialColors_461460() {
	p.Colors.Set(&p.Info().Colors)
}

// setMaterialColor indexes the six player sprite materials in draw order,
// matching the zero-based NPC script API. The third material is runtime-only.
// Packed profile colors are used by both player saves and the join packet.
func (p *Player) setMaterialColor(ind int, cl color.Color) {
	info := &p.Info().Colors
	var stored *types.RGB
	var material *uint32
	switch ind {
	case 0:
		stored, material = &info.Hair, &p.Colors.Hair
	case 1:
		stored, material = &info.Goatee, &p.Colors.Goatee
	case 2:
		material = &p.Colors.ThirdMaterial
	case 3:
		stored, material = &info.Beard, &p.Colors.Beard
	case 4:
		stored, material = &info.Mustache, &p.Colors.Mustache
	case 5:
		stored, material = &info.Skin, &p.Colors.Skin
	default:
		return
	}
	rgb := AsColor3(cl)
	if stored != nil {
		*stored = types.RGB(rgb)
	}
	*material = noxcolor.RGB5551Color(rgb.R, rgb.G, rgb.B).Color32()
}

type PlayerUnitColors struct {
	Skin          uint32 // 573, 2292
	Hair          uint32 // 574, 2296
	Mustache      uint32 // 575, 2300
	Goatee        uint32 // 576, 2304
	Beard         uint32 // 577, 2308
	ThirdMaterial uint32 // PE32 +0x908. 0046150D initializes sprite material 2 to white.
}

// SpriteMaterialPalette returns the packed words for sprite material slots 1
// through 6 in the order read by GAME.EXE 004B84A4 and 004BF833.
func (p *PlayerUnitColors) SpriteMaterialPalette() [6]uint32 {
	return [6]uint32{p.Hair, p.Goatee, p.ThirdMaterial, p.Beard, p.Mustache, p.Skin}
}

func (p *PlayerUnitColors) Set(c *PlayerColors) {
	p.Skin = noxcolor.RGB5551Color(c.Skin.R, c.Skin.G, c.Skin.B).Color32()
	p.Hair = noxcolor.RGB5551Color(c.Hair.R, c.Hair.G, c.Hair.B).Color32()
	p.Mustache = noxcolor.RGB5551Color(c.Mustache.R, c.Mustache.G, c.Mustache.B).Color32()
	p.Goatee = noxcolor.RGB5551Color(c.Goatee.R, c.Goatee.G, c.Goatee.B).Color32()
	p.Beard = noxcolor.RGB5551Color(c.Beard.R, c.Beard.G, c.Beard.B).Color32()
	p.ThirdMaterial = nox_color_white_2523948.Color32()
}

var (
	_ = [1]struct{}{}[PlayerInfoWireSize-unsafe.Sizeof(PlayerInfo{})]
	_ = [1]struct{}{}[1-unsafe.Alignof(PlayerInfo{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(PlayerInfo{}.nameUTF16)]
	_ = [1]struct{}{}[66-unsafe.Offsetof(PlayerInfo{}.playerClass)]
	_ = [1]struct{}{}[89-unsafe.Offsetof(PlayerInfo{}.nameSuffixUTF16)]
)

type PlayerColors struct {
	Hair     types.RGB // 2253 (+68, +0), hair color
	Skin     types.RGB // 2256 (+71, +3), skin color
	Mustache types.RGB // 2259 (+74, +6), mustache color
	Goatee   types.RGB // 2262 (+77, +9), goatee color
	Beard    types.RGB // 2265 (+80, +12), beard color
	Pants    byte      // 2268 (+83, +15), pants color
	Shirt1   byte      // 2269 (+84, +16), shirt color 1
	Shirt2   byte      // 2270 (+85, +17), shirt color 2
	Shoes1   byte      // 2271 (+86, +18), shoes color 1
	Shoes2   byte      // 2272 (+87, +19), shoes color 2
}

const packedPlayerNameUnits = 25

type PlayerInfo struct {
	nameUTF16              [2 * packedPlayerNameUnits]byte // PlayerInfo +0x00, PE32 Player +0x889. GAME.EXE 00491E02 passes this name to the wide formatter.
	speedStat              [4]byte                         // PlayerInfo +0x32, PE32 Player +0x8BB. GAME.EXE 004EEE83 stores the speed stat.
	strength               [4]byte                         // PlayerInfo +0x36, PE32 Player +0x8BF. GAME.EXE 004EEE5E stores strength.
	maxMana                [4]byte                         // PlayerInfo +0x3A, PE32 Player +0x8C3. GAME.EXE 004903E8 stores the reported mana limit.
	maxHealth              [4]byte                         // PlayerInfo +0x3E, PE32 Player +0x8C7. GAME.EXE 004903DE stores the reported health limit.
	playerClass            byte                            // PlayerInfo +0x42, PE32 Player +0x8CB. 004D9C42 selects stat multipliers and 004E5AE7 selects spawn cleanup.
	femaleFlag             byte                            // PlayerInfo +0x43, PE32 Player +0x8CC. GAME.EXE 0051400F reads the raw byte.
	Colors                 PlayerColors                    // 2253 (+68)
	AppearanceReservedByte byte                            // PE32 Player +0x8E1, or +0x58 in the packed PlayerInfo record.
	nameSuffixUTF16        [8]byte                         // PlayerInfo +0x59, PE32 Player +0x8E2. GAME.EXE 004DDA5F formats the duplicate-name suffix here.
}

// PlayerInfoWireSize is the packed nox_playerInfo2 size used by the original
// network protocol and player-options records. It is deliberately independent
// of the native Go or C alignment rules.
const PlayerInfoWireSize = 97

const playerInfoFemaleFlagOffset_51400F = 0x43

// MarshalBinaryTo encodes the original packed nox_playerInfo2 layout without
// treating untrusted wire bytes as a native Go structure.
func (p *PlayerInfo) MarshalBinaryTo(data []byte) error {
	if p == nil {
		return fmt.Errorf("cannot marshal nil player info")
	}
	if len(data) < PlayerInfoWireSize {
		return fmt.Errorf("cannot marshal player info: buffer too short: %d < %d", len(data), PlayerInfoWireSize)
	}
	copy(data[0:50], p.nameUTF16[:])
	binary.LittleEndian.PutUint32(data[50:54], p.SpeedStat())
	binary.LittleEndian.PutUint32(data[54:58], p.Strength())
	binary.LittleEndian.PutUint32(data[58:62], p.MaxMana())
	binary.LittleEndian.PutUint32(data[62:66], p.MaxHealth())
	data[66] = p.playerClass
	data[playerInfoFemaleFlagOffset_51400F] = p.femaleFlag
	data[68], data[69], data[70] = p.Colors.Hair.R, p.Colors.Hair.G, p.Colors.Hair.B
	data[71], data[72], data[73] = p.Colors.Skin.R, p.Colors.Skin.G, p.Colors.Skin.B
	data[74], data[75], data[76] = p.Colors.Mustache.R, p.Colors.Mustache.G, p.Colors.Mustache.B
	data[77], data[78], data[79] = p.Colors.Goatee.R, p.Colors.Goatee.G, p.Colors.Goatee.B
	data[80], data[81], data[82] = p.Colors.Beard.R, p.Colors.Beard.G, p.Colors.Beard.B
	data[83] = p.Colors.Pants
	data[84] = p.Colors.Shirt1
	data[85] = p.Colors.Shirt2
	data[86] = p.Colors.Shoes1
	data[87] = p.Colors.Shoes2
	data[88] = p.AppearanceReservedByte
	copy(data[89:97], p.nameSuffixUTF16[:])
	return nil
}

func (p *PlayerInfo) MarshalBinary() ([]byte, error) {
	data := make([]byte, PlayerInfoWireSize)
	if err := p.MarshalBinaryTo(data); err != nil {
		return nil, err
	}
	return data, nil
}

// UnmarshalBinary decodes the packed nox_playerInfo2 layout field by field so
// packet bytes never inherit host pointer width, alignment, or endianness.
func (p *PlayerInfo) UnmarshalBinary(data []byte) error {
	if p == nil {
		return fmt.Errorf("cannot unmarshal nil player info")
	}
	if len(data) < PlayerInfoWireSize {
		return fmt.Errorf("cannot unmarshal player info: message too short: %d < %d", len(data), PlayerInfoWireSize)
	}
	copy(p.nameUTF16[:], data[0:50])
	p.SetSpeedStat(binary.LittleEndian.Uint32(data[50:54]))
	p.SetStrength(binary.LittleEndian.Uint32(data[54:58]))
	p.SetMaxMana(binary.LittleEndian.Uint32(data[58:62]))
	p.SetMaxHealth(binary.LittleEndian.Uint32(data[62:66]))
	p.playerClass = data[66]
	p.femaleFlag = data[playerInfoFemaleFlagOffset_51400F]
	p.Colors.Hair = types.RGB{R: data[68], G: data[69], B: data[70]}
	p.Colors.Skin = types.RGB{R: data[71], G: data[72], B: data[73]}
	p.Colors.Mustache = types.RGB{R: data[74], G: data[75], B: data[76]}
	p.Colors.Goatee = types.RGB{R: data[77], G: data[78], B: data[79]}
	p.Colors.Beard = types.RGB{R: data[80], G: data[81], B: data[82]}
	p.Colors.Pants = data[83]
	p.Colors.Shirt1 = data[84]
	p.Colors.Shirt2 = data[85]
	p.Colors.Shoes1 = data[86]
	p.Colors.Shoes2 = data[87]
	p.AppearanceReservedByte = data[88]
	copy(p.nameSuffixUTF16[:], data[89:97])
	return nil
}

func (p *PlayerInfo) C() unsafe.Pointer {
	return unsafe.Pointer(p)
}

func (p *PlayerInfo) PlayerClass() player.Class {
	if p == nil {
		return 0
	}
	return player.Class(p.playerClass)
}

func (p *PlayerInfo) SetPlayerClass(v player.Class) {
	p.playerClass = byte(v)
}

func (p *PlayerInfo) IsFemale() bool {
	return p.FemaleFlag() != 0
}

func (p *PlayerInfo) FemaleFlag() byte {
	if p == nil {
		return 0
	}
	return p.femaleFlag
}

func (p *PlayerInfo) SetIsFemale(v byte) {
	p.femaleFlag = v
}

func (p *PlayerInfo) Name() string {
	return readPackedPlayerName(p.nameUTF16[:])
}

func (p *PlayerInfo) SetName(v string) {
	writePackedPlayerName(p.nameUTF16[:], v)
}

// NameBuffer returns the original UTF-16 field, including units after the NUL.
func (p *PlayerInfo) NameBuffer() (name [packedPlayerNameUnits]uint16) {
	for i := range name {
		name[i] = binary.LittleEndian.Uint16(p.nameUTF16[2*i:])
	}
	return name
}

func (p *PlayerInfo) SetNameBuffer(name [packedPlayerNameUnits]uint16) {
	for i, unit := range name {
		binary.LittleEndian.PutUint16(p.nameUTF16[2*i:], unit)
	}
}

func (p *PlayerInfo) NameSuff() string {
	return readPackedPlayerName(p.nameSuffixUTF16[:])
}

func (p *PlayerInfo) SetNameSuff(v string) {
	writePackedPlayerName(p.nameSuffixUTF16[:], v)
}

func readPackedPlayerName(data []byte) string {
	var buffer [packedPlayerNameUnits]uint16
	units := buffer[:len(data)/2]
	copyPackedPlayerNameUnits(units, data)
	return alloc.GoString16S(units)
}

func copyPackedPlayerNameUnits(dst []uint16, packed []byte) int {
	count := min(len(dst), len(packed)/2)
	for i := 0; i < count; i++ {
		unit := binary.LittleEndian.Uint16(packed[2*i:])
		if unit == 0 {
			return i
		}
		dst[i] = unit
	}
	return count
}

func writePackedPlayerName(data []byte, name string) {
	var buffer [packedPlayerNameUnits]uint16
	units := buffer[:len(data)/2]
	count := alloc.StrCopy16(units, name)
	// Include the terminator when there is room and leave any later bytes intact.
	for i, unit := range units[:min(count+1, len(units))] {
		binary.LittleEndian.PutUint16(data[2*i:], unit)
	}
}

func (p *PlayerInfo) SpeedStat() uint32 {
	return binary.LittleEndian.Uint32(p.speedStat[:])
}

func (p *PlayerInfo) Strength() uint32 {
	return binary.LittleEndian.Uint32(p.strength[:])
}

func (p *PlayerInfo) MaxMana() uint32 {
	return binary.LittleEndian.Uint32(p.maxMana[:])
}

func (p *PlayerInfo) MaxHealth() uint32 {
	return binary.LittleEndian.Uint32(p.maxHealth[:])
}

func (p *PlayerInfo) SetSpeedStat(value uint32) {
	binary.LittleEndian.PutUint32(p.speedStat[:], value)
}

func (p *PlayerInfo) SetStrength(value uint32) {
	binary.LittleEndian.PutUint32(p.strength[:], value)
}

func (p *PlayerInfo) SetMaxMana(value uint32) {
	binary.LittleEndian.PutUint32(p.maxMana[:], value)
}

func (p *PlayerInfo) SetMaxHealth(value uint32) {
	binary.LittleEndian.PutUint32(p.maxHealth[:], value)
}

type debugPlayerInfo struct {
	Ind      int            `json:"ind"`
	NetCode  int            `json:"net_code"`
	Name     string         `json:"name"`
	OrigName string         `json:"orig_name"`
	Serial   string         `json:"serial"`
	Active   bool           `json:"active"`
	Class    player.Class   `json:"class"`
	Team     *debugTeamInfo `json:"team"`
	Unit     *debugObject   `json:"unit"`
}

var _ json.Marshaler = &Player{}

func (p *Player) dump() *debugPlayerInfo {
	if p == nil {
		return nil
	}
	return &debugPlayerInfo{
		Ind:      p.Index(),
		NetCode:  p.NetCode(),
		Name:     p.Name(),
		OrigName: p.OrigName(),
		Serial:   p.Serial(),
		Active:   p.IsActive(),
		Class:    p.PlayerClass(),
		Unit:     p.PlayerUnit.dump(),
		Team:     p.PlayerUnit.Team().dump(),
	}
}

func (p *Player) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.dump())
}

// Player animation indices are used in the draw table and animation packets.
// GAME.EXE 0044BB2A loads the name table at 005A33E8 (PE32 offset 0x1A33E8).
const (
	PlayerAnimIdle                 = 0
	PlayerAnimDie                  = 1
	PlayerAnimDead                 = 2
	PlayerAnimJump                 = 3
	PlayerAnimWalk                 = 4
	PlayerAnimWalkAndDrag          = 5
	PlayerAnimRun                  = 6
	PlayerAnimRunningJump          = 7
	PlayerAnimPickup               = 8
	PlayerAnimDodgeLeft            = 9
	PlayerAnimDodgeRight           = 10
	PlayerAnimElectrocuted         = 11
	PlayerAnimFall                 = 12
	PlayerAnimTrip                 = 13
	PlayerAnimGetUp                = 14
	PlayerAnimLaugh                = 15
	PlayerAnimPoint                = 16
	PlayerAnimSit                  = 17
	PlayerAnimSleep                = 18
	PlayerAnimTalk                 = 19
	PlayerAnimTaunt                = 20
	PlayerAnimCastSpell            = 21
	PlayerAnimConcentrate          = 22
	PlayerAnimPunchLeft            = 23
	PlayerAnimPunchRight           = 24
	PlayerAnimPunchRightHook       = 25
	PlayerAnimMaceStrike           = 26
	PlayerAnimSwordStrike          = 27
	PlayerAnimLongSwordStrike      = 28
	PlayerAnimStaffStrike          = 29
	PlayerAnimStaffBlock           = 30
	PlayerAnimStaffSpellBlast      = 31
	PlayerAnimStaffThrust          = 32
	PlayerAnimShootBow             = 33
	PlayerAnimShootCrossbow        = 34
	PlayerAnimAxeStrike            = 35
	PlayerAnimGreatSwordParry      = 36
	PlayerAnimGreatSwordStrike     = 37
	PlayerAnimGreatSwordIdle       = 38
	PlayerAnimHammerStrike         = 39
	PlayerAnimRaiseShield          = 40
	PlayerAnimRecoilForward        = 41
	PlayerAnimRecoilBackward       = 42
	PlayerAnimRecoilShield         = 43
	PlayerAnimChakramStrike        = 44
	PlayerAnimBerserkerCharge      = 45
	PlayerAnimWarcry               = 46
	PlayerAnimGreatSwordBlockLeft  = 47
	PlayerAnimGreatSwordBlockRight = 48
	PlayerAnimGreatSwordBlockDown  = 49
	PlayerAnimElectricZap          = 50
	PlayerAnimDust                 = 51
	PlayerAnimRecoil               = 52
	PlayerAnimSneak                = 53
	PlayerAnimHarpoonThrow         = 54
)

var PlayerAnimNames = [PlayerAnimCnt]string{
	PlayerAnimIdle:                 "IDLE",
	PlayerAnimDie:                  "DIE",
	PlayerAnimDead:                 "DEAD",
	PlayerAnimJump:                 "JUMP",
	PlayerAnimWalk:                 "WALK",
	PlayerAnimWalkAndDrag:          "WALK_AND_DRAG",
	PlayerAnimRun:                  "RUN",
	PlayerAnimRunningJump:          "RUNNING_JUMP",
	PlayerAnimPickup:               "PICKUP",
	PlayerAnimDodgeLeft:            "DODGE_LEFT",
	PlayerAnimDodgeRight:           "DODGE_RIGHT",
	PlayerAnimElectrocuted:         "ELECTROCUTED",
	PlayerAnimFall:                 "FALL",
	PlayerAnimTrip:                 "TRIP",
	PlayerAnimGetUp:                "GET_UP",
	PlayerAnimLaugh:                "LAUGH",
	PlayerAnimPoint:                "POINT",
	PlayerAnimSit:                  "SIT",
	PlayerAnimSleep:                "SLEEP",
	PlayerAnimTalk:                 "TALK",
	PlayerAnimTaunt:                "TAUNT",
	PlayerAnimCastSpell:            "CAST_SPELL",
	PlayerAnimConcentrate:          "CONCENTRATE",
	PlayerAnimPunchLeft:            "PUNCH_LEFT",
	PlayerAnimPunchRight:           "PUNCH_RIGHT",
	PlayerAnimPunchRightHook:       "PUNCH_RIGHT_HOOK",
	PlayerAnimMaceStrike:           "MACE_STRIKE",
	PlayerAnimSwordStrike:          "SWORD_STRIKE",
	PlayerAnimLongSwordStrike:      "LONG_SWORD_STRIKE",
	PlayerAnimStaffStrike:          "STAFF_STRIKE",
	PlayerAnimStaffBlock:           "STAFF_BLOCK",
	PlayerAnimStaffSpellBlast:      "STAFF_SPELL_BLAST",
	PlayerAnimStaffThrust:          "STAFF_THRUST",
	PlayerAnimShootBow:             "SHOOT_BOW",
	PlayerAnimShootCrossbow:        "SHOOT_CROSSBOW",
	PlayerAnimAxeStrike:            "AXE_STRIKE",
	PlayerAnimGreatSwordParry:      "GREAT_SWORD_PARRY",
	PlayerAnimGreatSwordStrike:     "GREAT_SWORD_STRIKE",
	PlayerAnimGreatSwordIdle:       "GREAT_SWORD_IDLE",
	PlayerAnimHammerStrike:         "HAMMER_STRIKE",
	PlayerAnimRaiseShield:          "RAISE_SHIELD",
	PlayerAnimRecoilForward:        "RECOIL_FORWARD",
	PlayerAnimRecoilBackward:       "RECOIL_BACKWARD",
	PlayerAnimRecoilShield:         "RECOIL_SHIELD",
	PlayerAnimChakramStrike:        "CHAKRAM_STRIKE",
	PlayerAnimBerserkerCharge:      "BERSERKER_CHARGE",
	PlayerAnimWarcry:               "WARCRY",
	PlayerAnimGreatSwordBlockLeft:  "GREAT_SWORD_BLOCK_LEFT",
	PlayerAnimGreatSwordBlockRight: "GREAT_SWORD_BLOCK_RIGHT",
	PlayerAnimGreatSwordBlockDown:  "GREAT_SWORD_BLOCK_DOWN",
	PlayerAnimElectricZap:          "ELECTRIC_ZAP",
	PlayerAnimDust:                 "DUST",
	PlayerAnimRecoil:               "RECOIL",
	PlayerAnimSneak:                "SNEAK",
	PlayerAnimHarpoonThrow:         "HARPOONTHROW",
}

var PlayerArmorNames = [PlayerArmorCnt]string{
	0:  "STREET_SNEAKERS",
	1:  "MEDIEVAL_CLOAK",
	2:  "STREET_PANTS",
	3:  "MEDIEVAL_PANTS",
	4:  "LEATHER_LEGGINGS",
	5:  "CHAIN_LEGGINGS",
	6:  "LEATHER_BOOTS",
	7:  "LEATHER_ARMORED_BOOTS",
	8:  "PLATE_BOOTS",
	9:  "PLATE_LEGGINGS",
	10: "STREET_SHIRT",
	11: "MEDIEVAL_SHIRT",
	12: "LEATHER_ARMBANDS",
	13: "PLATE_ARMS",
	14: "WIZARD_ROBE",
	15: "LEATHER_TUNIC",
	16: "CHAIN_TUNIC",
	17: "PLATE_BREAST",
	18: "CHAIN_COIF",
	19: "WIZARD_HELM",
	20: "CONJURER_HELM",
	21: "LEATHER_HELM",
	22: "PLATE_HELM",
	23: "ORNATE_HELM",
	24: "ROUND_SHIELD",
	25: "KITE_SHIELD",
}

var PlayerWeaponNames = [PlayerWeaponCnt]string{
	"FLAG",
	"QUIVER",
	"BOW",
	"CROSSBOW",
	"ARROW",
	"BOLT",
	"CHAKRAM",
	"SHURIKEN",
	"SWORD",
	"LONG_SWORD",
	"GREAT_SWORD",
	"MACE",
	"AXE",
	"OGRE_AXE",
	"HAMMER",
	"STAFF",
	"STAFF_SULPHOROUS_FLARE",
	"STAFF_SULPHOROUS_SHOWER",
	"STAFF_LIGHTNING",
	"STAFF_FIREBALL",
	"STAFF_TRIPLE_FIREBALL",
	"STAFF_FORCE_OF_NATURE",
	"STAFF_DEATH_RAY",
	"STAFF_OBLIVION_HALBERD",
	"STAFF_OBLIVION_HEART",
	"STAFF_OBLIVION_WIERDLING",
	"STAFF_OBLIVION_ORB",
}

func (p *Player) ClientLatency() uint16 {
	return uint16(p.clientLatency)
}

func (p *Player) SetClientLatency(latency uint16) {
	p.clientLatency = p.clientLatency&0xffff0000 | uint32(latency)
}

// ChapterLossSeen addresses the original 43-word client briefing record.
// The recipient update frames reuse the last 32 words in the server role.
func (p *Player) ChapterLossSeen(index int) *uint32 {
	if index < len(p.chapterLossSeen) {
		return &p.chapterLossSeen[index]
	}
	return &p.PeerUpdateFrames[index-len(p.chapterLossSeen)]
}
