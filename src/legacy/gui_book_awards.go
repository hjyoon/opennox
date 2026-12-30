package legacy

import (
	"image"
	"unsafe"

	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func game2BookRewardMask(id int32) int32 {
	if bookSpellHasFlags(id, 0x1000) {
		return 0x2000
	}
	if bookSpellHasFlags(id, 0x4000) {
		return 0x8000
	}
	if bookSpellHasFlags(id, 0x10000) {
		return 0x20000
	}
	return 0
}

func game2BookFind(id int32, count int) int {
	for i := 0; i < count; i++ {
		if game2BookID(uint32(i)) == uint32(id) {
			return i
		}
	}
	return count
}

func game2BookNotify(id int32, page int) {
	Nox_xxx_bookHideMB_45ACA0(0)
	moveBookToPage(int32(page))
	openBook(0)
}

func applyClientSpellReward(id, level, notify, extra int32) {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return
	}
	if playerCheckSpellClass57AEA0(int32(player.PlayerClass()), id) == 9 {
		return
	}
	player.SpellLvl[int(id)] = uint32(level)
	if mask := game2BookRewardMask(id); mask != 0 {
		for spell := int32(1); spell < 137; spell++ {
			if bookSpellHasFlags(spell, mask) && GetServer().S().Spells.DefByInd(spelllib.ID(spell)).IsValid() {
				player.SpellLvl[int(spell)] = uint32(level)
			}
		}
	}
	clientBookStateStorage.pageMode = 0
	clientBookStateStorage.guideMode = 0
	sortBookEntries(int32(player.PlayerClass()))
	if id == 34 {
		show := int32(0)
		if player.SpellLvl[34] == 1 && notify != 0 {
			show = 1
		}
		addQuickbarTrapControls(show)
	} else if notify != 0 {
		if page := game2BookFind(id, 137); page != 137 {
			game2BookNotify(id, page)
			notifyBookReward_499CF0(bookSpellReward, id, extra)
		}
	}
}

func setBookRewardPage_45D200(kind bookRewardKind, id int32, position image.Point) uintptr {
	Nox_xxx_bookShowMB_45AD70(1)
	bookWindowStorage.list.SetPos(position)
	count := 0
	switch kind {
	case bookSpellReward, bookGuideReward:
		count = 137
	case bookAbilityReward:
		count = 6
	default:
		return uintptr(kind)
	}
	page := game2BookFind(id, count)
	if page != count {
		return uintptr(moveBookToPage(int32(page)))
	}
	return uintptr(memmap.PtrOff(0x5D4594, 1046960+4*uintptr(count)))
}

func notifyClientAbilityReward(id int32, notify uintptr, extra int32) {
	player := lookupPlayerByNetCode417040(clientPlayerNetCode)
	if player == nil {
		return
	}
	clientBookStateStorage.pageMode = 0
	clientBookStateStorage.guideMode = 0
	sortBookEntries(int32(player.PlayerClass()))
	if notify != 0 {
		if page := game2BookFind(id, 6); page != 6 {
			game2BookNotify(id, page)
			if extra != 0 {
				notifyBookReward_499CF0(bookAbilityReward, id, extra)
			}
		}
	}
}

func removeClientBookSpell_45D320(id int32) int32 {
	player := LocalClientPlayer_853BB0()
	result := int32(Nox_xxx_bookHideMB_45ACA0(1))
	if player != nil {
		player.SpellLvl[int(id)] = 0
		removeQuickbarSpell_461360(id)
		if mask := game2BookRewardMask(id); mask != 0 {
			for spell := int32(1); spell < 137; spell++ {
				if bookSpellHasFlags(spell, mask) && GetServer().S().Spells.DefByInd(spelllib.ID(spell)).IsValid() {
					player.SpellLvl[int(spell)] = 0
					removeQuickbarSpell_461360(spell)
				}
			}
		}
		return sortBookEntries(int32(player.PlayerClass()))
	}
	return result
}

func removeClientBookGuide_45D400(id int32) int32 {
	player := LocalClientPlayer_853BB0()
	result := int32(Nox_xxx_bookHideMB_45ACA0(1))
	if player != nil {
		player.BeastScrollLvl[int(id)] = 0
		removeQuickbarSpell_461360(id + 74)
		for groupIndex := uintptr(0); groupIndex < 41; groupIndex++ {
			group := *memmap.PtrPtr(0x587000, 132124+4*groupIndex)
			if group == nil {
				break
			}
			if *(*uint32)(group) == uint32(id) {
				for member := unsafe.Add(group, 4); *(*uint32)(member) != 0; member = unsafe.Add(member, 4) {
					spell := *(*uint32)(member)
					player.BeastScrollLvl[int(spell)] = 0
					removeQuickbarSpell_461360(int32(spell) + 74)
				}
			}
		}
		result = sortBookEntries(int32(player.PlayerClass()))
	}
	return result
}

func disableClientBookAbility(id int32) int32 {
	Nox_xxx_bookHideMB_45ACA0(1)
	clientAbilityReward(id, 0, false)
	if player := currentBookPlayer(); player != nil {
		player.SpellLvl[int(id)] = 0
	}
	removeQuickbarSpell_461360(id)
	player := lookupPlayerByNetCode417040(clientPlayerNetCode)
	if player == nil {
		return 0
	}
	return sortBookEntries(int32(player.PlayerClass()))
}

// startBookQuickbarReward_45D570 opens the reward effect once a slot is found.
// GAME.EXE PE32 file offset 0x05D570.
func startBookQuickbarReward_45D570(kind bookRewardKind, id int32) {
	state := clientBookStateStorage
	if state.rewardActive == 1 {
		return
	}
	closeQuickbar()
	*game2BookU(bookRewardSavedQuickbarRowOffset_6D3DE8) = uint32(quickbarRow())
	if kind == bookSpellReward && bookSpellHasFlags(id, 0x15000) {
		return
	}
	if quickbarHasSpell(id) == 1 {
		return
	}
	var slot int32
	switch kind {
	case bookSpellReward, bookGuideReward:
		slot = findFirstQuickbarSlot()
	case bookAbilityReward:
		slot = findEmptyCurrentQuickbarSlot_4612A0()
	default:
		return
	}
	state.rewardSlot = uint32(slot)
	if slot == -1 {
		return
	}
	state.rewardActive = 1
	pageMode := uint32(bool2int(kind == bookGuideReward))
	state.pageMode, state.guideMode = pageMode, pageMode
	origin := memmap.PtrT[rayPoint](0x5D4594, bookRewardOriginOffset_6D3ED0)
	if icon := bookDetailStorage.pageIcon; icon != nil {
		pos := icon.GlobalPos()
		origin.x, origin.y = int32(pos.X), int32(pos.Y)
	}
	start := *origin
	state.rewardPosition = types.Pointf{X: float32(start.x), Y: float32(start.y)}
	bookDetailStorage.reward.SetPos(image.Pt(int(start.x), int(start.y)))
	route := bookRewardRoute_6D3E20()
	writeQuickbarButtonPosition(slot, &route.target)
	startTangent := rayPoint{x: 400, y: -500}
	endTangent := rayPoint{x: 350, y: 400}
	state.rewardID = uint32(id)
	state.rewardAbility = uint32(bool2int(kind == bookAbilityReward))
	route.kind = uint32(kind)
	Nox_client_setRenderGUI(1)
	route.segmentCount = 0
	samplePlasmaSpline_4BEDE0(*origin, route.target, startTangent, endTangent, 19, 0,
		func(from, to *rayPoint) { storeBookRewardPathSegment_45D7D0(from, to) })
	*game2BookU(bookRewardPathSegmentOffset_6D3DF8) = 0
	originPoint, nextPoint := bookRewardPathPoint_6D3E30(0), bookRewardPathPoint_6D3E30(1)
	state.rewardVelocity.X = float32(nextPoint.X - originPoint.X)
	state.rewardVelocity.Y = float32(nextPoint.Y - originPoint.Y)
	server.NormalizeVector509F20(&state.rewardVelocity)
	speed := float64(bookRewardSpeedForWidth(clientDisplayStorageNative.width))
	state.rewardVelocity.X = float32(float64(state.rewardVelocity.X) * speed)
	state.rewardVelocity.Y = float32(float64(state.rewardVelocity.Y) * speed)
	bookDetailStorage.reward.Show()
	bookDetailStorage.reward.ShowModal()
	if noxflags.HasGame(noxflags.GameModeCoop) {
		pauseFXStartCall57AF30(nil, int32(kind))
	}
	state.rewardStartTick_6D3E0C = uint32(GetClient().GetInputSeq())
	if !noxflags.HasGame(noxflags.GameModeCoop) || EscapeMenuVisible_446360() == 1 || CoopSaveRequested_4DB1B0() {
		FinishBookRewardAnimation_45D870()
	}
}

// storeBookRewardPathSegment_45D7D0 appends two overlapping path endpoints.
// GAME.EXE PE32 file offset 0x05D7D0.
func storeBookRewardPathSegment_45D7D0(from, to *rayPoint) int32 {
	route := bookRewardRoute_6D3E20()
	count := route.segmentCount
	if int32(count) < bookRewardMaxSegments {
		count++
		// GAME.EXE indexes from the kind word for the first endpoint and
		// from the point table for the second endpoint.
		start := memmap.PtrT[types.Pointf](0x5D4594, bookRewardKindOffset_6D3E28+bookRewardPointStride*uintptr(count))
		start.X = float32(from.x)
		start.Y = float32(from.y)
		end := bookRewardPathPoint_6D3E30(uintptr(count))
		end.X = float32(to.x)
		endY := float32(to.y)
		route.segmentCount = count
		end.Y = endY
	}
	return int32(count)
}

var lastBookRewardInputTick_6FD974 uint32 // GAME.EXE 00499D2A stores the effect's input tick.

func notifyBookReward_499CF0(kind bookRewardKind, id, extra int32) {
	if noxflags.HasGame(noxflags.GameModeCoop) && uint32(GetClient().GetInputSeq())-lastBookRewardInputTick_6FD974 < 2 {
		return
	}
	lastBookRewardInputTick_6FD974 = uint32(GetClient().GetInputSeq())
	color := int32(2)
	switch kind {
	case bookSpellReward:
		color = 0
	case bookAbilityReward:
		color = 3
	}
	x, y := int32(5), clientDisplayStorageNative.height/3
	setBookRewardPage_45D200(kind, id, image.Pt(int(x), int(y)))
	emitBookRewardEdgeParticles_499E70(color, x, y, 271, 166, 1, 1)
	emitBookRewardEdgeParticles_499E70(color, x, y, 135, 166, 2, 1)
	emitBookRewardEdgeParticles_499E70(color, x, y+166, 135, 166, 2, 1)
	emitBookRewardEdgeParticles_499E70(color, x+271, y, 271, 166, 1, 2)
	emitBookRewardEdgeParticles_499E70(color, x+135, y, 135, 166, 2, 2)
	emitBookRewardEdgeParticles_499E70(color, x+135, y+166, 135, 166, 2, 2)
	if kind != bookGuideReward && extra == 1 {
		startBookQuickbarReward_45D570(bookRewardKind(uint32(kind)), id)
	}
}

func emitBookRewardEdgeParticles_499E70(color, x, y, width, height, edge, motion int32) int32 {
	for range 100 {
		px, py := x, y
		if edge == 2 {
			px += int32(drawFXRandom(0, int32(width), 555))
		} else {
			py += int32(drawFXRandom(0, int32(height), 563))
		}
		size := byte(drawFXRandom(2, 5, 568))
		vy := int32(drawFXRandom(-40, -20, 571))
		var vx int32
		if motion == 1 {
			vx = int32(drawFXRandom(-20, 0, 573))
		} else {
			vx = int32(drawFXRandom(0, 20, 575))
		}
		createScreenParticle_431540(color, px, py, vx, vy, 1, size, 0, 0, 1)
	}
	return 0
}

var clientGuideRewardCall45D140 = func(guide, notify int32) {
	clientGuideRewardNative45D140(
		int(guide),
		notify != 0,
		clientGuideRewardHooks45D140{
			currentPlayer: LocalClientPlayer_853BB0,
			relatedGuides: clientGuideRelationsNative45D140,
			setBookModes: func() {
				setBookPageMode(1)
			},
			sortGuideList: func(class uint8) {
				sortBookEntries(int32(class))
			},
			findGuidePage: clientGuidePageNative45D140,
			hideBook: func(value int) {
				Nox_xxx_bookHideMB_45ACA0(value)
			},
			moveBookToPage: func(page int) {
				moveBookToPage(int32(page))
			},
			openBook: func(value int) {
				openBook(int32(value))
			},
			showGuideReward: func(guide int) {
				notifyBookReward_499CF0(bookGuideReward, int32(guide), 0)
			},
		},
	)
}
