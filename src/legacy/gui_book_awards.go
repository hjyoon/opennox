package legacy

import (
	"image"
	"math"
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
			notifyBookReward(2, id, extra)
		}
	}
}

func setBookRewardPage(kind uintptr, id int32, position image.Point) uintptr {
	Nox_xxx_bookShowMB_45AD70(1)
	bookWindowStorage.list.SetPos(position)
	count := 0
	switch kind {
	case 2, 4:
		count = 137
	case 3:
		count = 6
	default:
		return kind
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
				notifyBookReward(3, id, extra)
			}
		}
	}
}

func removeClientBookSpell(id int32) int32 {
	player := LocalClientPlayer_853BB0()
	result := int32(Nox_xxx_bookHideMB_45ACA0(1))
	if player != nil {
		player.SpellLvl[int(id)] = 0
		removeQuickbarSpell(id)
		if mask := game2BookRewardMask(id); mask != 0 {
			for spell := int32(1); spell < 137; spell++ {
				if bookSpellHasFlags(spell, mask) && GetServer().S().Spells.DefByInd(spelllib.ID(spell)).IsValid() {
					player.SpellLvl[int(spell)] = 0
					removeQuickbarSpell(spell)
				}
			}
		}
		return sortBookEntries(int32(player.PlayerClass()))
	}
	return result
}

func removeClientBookGuide(id int32) int32 {
	player := LocalClientPlayer_853BB0()
	result := int32(Nox_xxx_bookHideMB_45ACA0(1))
	if player != nil {
		player.BeastScrollLvl[int(id)] = 0
		removeQuickbarSpell(id + 74)
		for groupIndex := uintptr(0); groupIndex < 41; groupIndex++ {
			group := *memmap.PtrPtr(0x587000, 132124+4*groupIndex)
			if group == nil {
				break
			}
			if *(*uint32)(group) == uint32(id) {
				for member := unsafe.Add(group, 4); *(*uint32)(member) != 0; member = unsafe.Add(member, 4) {
					spell := *(*uint32)(member)
					player.BeastScrollLvl[int(spell)] = 0
					removeQuickbarSpell(int32(spell) + 74)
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
	removeQuickbarSpell(id)
	player := lookupPlayerByNetCode417040(clientPlayerNetCode)
	if player == nil {
		return 0
	}
	return sortBookEntries(int32(player.PlayerClass()))
}

func startBookQuickbarReward(kind, id int32) {
	state := clientBookStateStorage
	if state.rewardActive == 1 {
		return
	}
	closeQuickbar()
	*game2BookU(bookRewardSavedQuickbarRowOffset_6D3DE8) = uint32(quickbarRow())
	if kind == 2 && bookSpellHasFlags(id, 0x15000) {
		return
	}
	if quickbarHasSpell(id) == 1 {
		return
	}
	var slot int32
	switch kind {
	case 2, 4:
		slot = findFirstQuickbarSlot()
	case 3:
		slot = findEmptyCurrentQuickbarSlot()
	default:
		return
	}
	state.rewardSlot = uint32(slot)
	if slot == -1 {
		return
	}
	state.rewardActive = 1
	state.pageMode = 1
	state.guideMode = 1
	if kind == 2 || kind == 3 {
		state.pageMode = 0
		state.guideMode = 0
	}
	coordinates := memmap.PtrT[[2]uint32](0x5D4594, bookRewardOriginOffset_6D3ED0)
	if icon := bookDetailStorage.pageIcon; icon != nil {
		pos := icon.GlobalPos()
		coordinates[0], coordinates[1] = uint32(pos.X), uint32(pos.Y)
	}
	x, y := int32(coordinates[0]), int32(coordinates[1])
	state.rewardXBits, state.rewardYBits = math.Float32bits(float32(x)), math.Float32bits(float32(y))
	bookDetailStorage.reward.SetPos(image.Pt(int(x), int(y)))
	writeQuickbarButtonPosition(slot, memmap.PtrT[[2]uint32](0x5D4594, bookRewardTargetXOffset_6D3E20))
	first := rayPoint{x: 400, y: -500}
	second := rayPoint{x: 350, y: 400}
	state.rewardID = uint32(id)
	state.rewardAbility = 0
	if kind == 3 {
		state.rewardAbility = 1
	}
	*game2BookU(bookRewardKindOffset_6D3E28) = uint32(kind)
	Nox_client_setRenderGUI(1)
	*game2BookU(bookRewardPathLengthOffset_6D3E2C) = 0
	samplePlasmaSpline_4BEDE0(*memmap.PtrT[rayPoint](0x5D4594, bookRewardOriginOffset_6D3ED0), *memmap.PtrT[rayPoint](0x5D4594, bookRewardTargetXOffset_6D3E20), first, second, 19, 0,
		func(from, to *rayPoint) { storeBookRewardPathSegment(from, to) })
	*game2BookU(bookRewardPathSegmentOffset_6D3DF8) = 0
	state.rewardVelocity[0] = float32(*memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30+8) - *memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30))
	state.rewardVelocity[1] = float32(*memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30+12) - *memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30+4))
	server.NormalizeVector509F20((*types.Pointf)(unsafe.Pointer(&state.rewardVelocity)))
	scale := float64(10)
	if clientDisplayStorageNative.width < 1000 {
		scale = 8
		if clientDisplayStorageNative.width < 750 {
			scale = 6
		}
	}
	state.rewardVelocity[0] = float32(float64(state.rewardVelocity[0]) * scale)
	state.rewardVelocity[1] = float32(float64(state.rewardVelocity[1]) * scale)
	bookDetailStorage.reward.Show()
	bookDetailStorage.reward.ShowModal()
	if noxflags.HasGame(noxflags.GameFlag(2048)) {
		pauseFXStartCall57AF30(nil, kind)
	}
	state.rewardStartTick_6D3E0C = uint32(GetClient().GetInputSeq())
	if !noxflags.HasGame(noxflags.GameFlag(2048)) || EscapeMenuVisible_446360() == 1 || CoopSaveRequested_4DB1B0() {
		FinishBookRewardAnimation_45D870()
	}
}

func storeBookRewardPathSegment(a, b *rayPoint) int32 {
	result := *game2BookU(bookRewardPathLengthOffset_6D3E2C)
	if int32(result) < 20 {
		result++
		// GAME.EXE stores two endpoints eight bytes apart using the new count.
		// Index 1 starts at 006D3E30, just after the kind and length words.
		*memmap.PtrFloat32(0x5D4594, bookRewardKindOffset_6D3E28+8*uintptr(result)) = float32(a.x)
		*memmap.PtrFloat32(0x5D4594, bookRewardPathLengthOffset_6D3E2C+8*uintptr(result)) = float32(a.y)
		*memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30+8*uintptr(result)) = float32(b.x)
		last := float32(b.y)
		*game2BookU(bookRewardPathLengthOffset_6D3E2C) = result
		*memmap.PtrFloat32(0x5D4594, bookRewardPathPointsOffset_6D3E30+4+8*uintptr(result)) = last
	}
	return int32(result)
}

const lastBookRewardInputTickOffset_6FD974 = 1217504 // GAME.EXE 00499D2A stores the effect's input tick.

func notifyBookReward(kind uintptr, id, extra int32) {
	last := memmap.PtrUint32(0x5D4594, lastBookRewardInputTickOffset_6FD974)
	if noxflags.HasGame(noxflags.GameModeCoop) && uint32(GetClient().GetInputSeq())-*last < 2 {
		return
	}
	*last = uint32(GetClient().GetInputSeq())
	color := int32(2)
	switch kind {
	case 2:
		color = 0
	case 3:
		color = 3
	}
	x, y := int32(5), clientDisplayStorageNative.height/3
	setBookRewardPage(kind, id, image.Pt(int(x), int(y)))
	emitBookRewardEdge(color, x, y, 271, 166, 1, 1)
	emitBookRewardEdge(color, x, y, 135, 166, 2, 1)
	emitBookRewardEdge(color, x, y+166, 135, 166, 2, 1)
	emitBookRewardEdge(color, x+271, y, 271, 166, 1, 2)
	emitBookRewardEdge(color, x+135, y, 135, 166, 2, 2)
	emitBookRewardEdge(color, x+135, y+166, 135, 166, 2, 2)
	if kind != 4 && extra == 1 {
		startBookQuickbarReward(int32(kind), id)
	}
}

func emitBookRewardEdge(color, x, y, width, height, edge, motion int32) int32 {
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
				notifyBookReward(4, int32(guide), 0)
			},
		},
	)
}
