package opennox

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	playerPoisonStatusBit_4B893F      = 1 << 10
	otherPlayerHealthBarHeight_4B8EF3 = 48
	otherPlayerHealthBarWidth_4B8F26  = 2
	otherPlayerHealthBarOutlineMargin = 1
	teamHealthPercentScale            = 100
)

func init() {
	client.RegisterDraw("PlayerDraw", legacy.Get_nox_thing_player_draw(), 6, parsePlayerDraw)
}

func parsePlayerDraw(obj *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
	high := obj.UsesHighNativeMemory()
	dd, _ := newDrawParserRecord(high, client.PlayerDrawData{})
	dd.Size = uint32(unsafe.Sizeof(client.PlayerDrawData{}))
	tok := f.ReadU32()
	if tok == 0x454E4420 { // "END "
		return fmt.Errorf("unexpected end of player anim")
	}
loop:
	for {
		attr, _ := f.ReadString8()
		aind := slices.Index(server.PlayerAnimNames[:], attr)
		if aind < 0 {
			return fmt.Errorf("unsupported player animation: %q", attr)
		}
		panim := &dd.Anim[aind]
		if err := readAnimationVectorHeader_44B8B0(&panim.Base, f); err != nil {
			return err
		}
		for {
			tok = f.ReadU32()
			if tok == 0x454E4420 { // "END "
				obj.DrawFunc = legacy.Get_nox_thing_player_draw()
				obj.DrawData = unsafe.Pointer(dd)
				return nil
			}
			if tok == 0x53544154 {
				continue loop
			}
			attr, _ = f.ReadString8()
			if attr == "NAKED" {
				p, _ := newDrawParserRecord(high, client.PlayerEquipAnimation{})
				panim.Naked = p
				if err := parsePlayerEquipAnimWithMemoryPolicy(p, int(panim.Base.FrameCount), f, high); err != nil {
					return err
				}
			} else if ind := slices.Index(server.PlayerArmorNames[:], attr); ind >= 0 {
				p, _ := newDrawParserRecord(high, client.PlayerEquipAnimation{})
				panim.Armor[ind] = p
				if err := parsePlayerEquipAnimWithMemoryPolicy(p, int(panim.Base.FrameCount), f, high); err != nil {
					return err
				}
			} else if ind = slices.Index(server.PlayerWeaponNames[:], attr); ind >= 0 {
				p, _ := newDrawParserRecord(high, client.PlayerEquipAnimation{})
				panim.Weapon[ind] = p
				if err := parsePlayerEquipAnimWithMemoryPolicy(p, int(panim.Base.FrameCount), f, high); err != nil {
					return err
				}
			} else {
				return fmt.Errorf("unsupported player animation: %q", attr)
			}
		}
	}
}

func parsePlayerEquipAnim(ani *client.PlayerEquipAnimation, cnt int, f *binfile.MemFile) error {
	return parsePlayerEquipAnimWithMemoryPolicy(ani, cnt, f, false)
}

func parsePlayerEquipAnimWithMemoryPolicy(ani *client.PlayerEquipAnimation, cnt int, f *binfile.MemFile, high bool) error {
	ani.Size = uint32(unsafe.Sizeof(client.PlayerEquipAnimation{}))
	for i := 0; i < 8; i++ {
		k := i
		if i >= 4 {
			k = i + 1
		}
		arr, _ := makeDrawParserFrames(high, cnt)
		ani.Frames[k] = &arr[0]
		for j := 0; j < cnt; j++ {
			ind := int(f.ReadI32())
			var (
				typ   byte
				name2 string
			)
			if ind == -1 {
				typ = f.ReadU8()
				name2, _ = f.ReadString8()
			}
			arr[j] = noxClient.r.Bag.ImageRef(ind, typ, name2).C()
		}
	}
	return nil
}

func (c *Client) preloadLocalPlayerSprites(pl *server.Player) {
	if pl == nil || pl.PlayerUnit == nil {
		return
	}
	typ := c.Things.TypeByInd(int(pl.PlayerUnit.TypeInd))
	if typ == nil || typ.DrawData == nil || typ.DrawFunc != legacy.Get_nox_thing_player_draw() {
		return
	}
	data := (*client.PlayerDrawData)(typ.DrawData)
	// Walking, running, and idle can all select new directions as soon as
	// gameplay starts. The attack state depends on the equipment at load time.
	states := []string{"WALK", "RUN", "IDLE"}
	if attack := server.PlayerWeaponAnimation(pl.WeaponEquip); attack > 0 && attack < server.PlayerAnimCnt {
		states = append(states, server.PlayerAnimNames[attack])
	} else {
		states = append(states, "PUNCH_LEFT", "PUNCH_RIGHT", "PUNCH_RIGHT_HOOK")
	}
	images := func(yield func(noxrender.ImageHandle) bool) {
		for _, name := range states {
			anim := &data.Anim[slices.Index(server.PlayerAnimNames[:], name)]
			if anim.Base.FrameCount == 0 || anim.Naked == nil {
				continue
			}
			layers := make([]*client.PlayerEquipAnimation, 1, 1+server.PlayerArmorCnt+server.PlayerWeaponCnt)
			layers[0] = anim.Naked
			for i, layer := range anim.Armor {
				if layer != nil && pl.ArmorEquip&(1<<i) != 0 {
					layers = append(layers, layer)
				}
			}
			for i, layer := range anim.Weapon {
				if layer != nil && pl.WeaponEquip&(1<<i) != 0 {
					layers = append(layers, layer)
				}
			}
			for dir := range anim.Naked.Frames {
				for _, layer := range layers {
					if layer.Frames[dir] == nil {
						continue
					}
					for _, img := range anim.FramesSlice(layer.Frames[dir]) {
						if !yield(img) {
							return
						}
					}
				}
			}
		}
	}
	const maxPreloadBytes = 2 * 1024 * 1024
	if err := c.r.Bag.PreloadSegments(images, maxPreloadBytes); err != nil {
		c.Log.Debug("preloading local player sprites", "err", err)
	}
}

func (c *Client) DrawPlayer(vp *noxrender.Viewport, dr *client.Drawable) int {
	pl := c.Server.Players.ByID(int(dr.NetCode32))
	if pl == nil {
		return 1
	}
	viewerIsObserver := false
	if viewer := getCurPlayer(); viewer != nil && viewer.StatusFlags&0x1 != 0 {
		viewerIsObserver = true
	}
	var (
		sameTeam = false
		tm       *server.Team
	)
	if legacy.ClientPlayerNetCode() == int(dr.NetCode32) {
		if t := teamMembershipByNetCode_418C80(legacy.ClientPlayerNetCode()); t != nil {
			tm = c.Server.Teams.ByID(t.ID)
		}
	} else {
		if pl.StatusFlags&0x1 != 0 {
			return 1
		}
		// GAME.EXE looks up the viewer at 004B82F2 and the drawn player at 004B8307.
		if viewerMembership := teamMembershipByNetCode_418C80(legacy.ClientPlayerNetCode()); viewerMembership != nil {
			if drawnPlayerMembership := teamMembershipByNetCode_418C80(int(dr.NetCode32)); drawnPlayerMembership != nil {
				sameTeam = viewerMembership.SameAs(drawnPlayerMembership)
				tm = c.Server.Teams.ByID(drawnPlayerMembership.ID)
			}
		}
	}
	if pl.WeaponEquip&0x1 != 0 {
		c.DrawFlagOn(vp, dr, &pl.Weapon)
	}
	var colors [6]noxcolor.RGBA5551
	for i, v := range [6]uint32{
		// The layout of these fields is not sequential!
		pl.Colors.Hair, pl.Colors.Goatee, pl.Colors.ThirdMaterial, pl.Colors.Beard, pl.Colors.Mustache, pl.Colors.Skin,
	} {
		colors[i] = noxcolor.RGBA5551(v)
	}
	c.EnchantColorize(dr, pl.StatusFlags&playerPoisonStatusBit_4B893F != 0, colors[:])
	for i, cl := range colors {
		c.r.Data().SetMaterial(i+1, cl)
	}
	bodyImage, animation, frameIndex := c.selectPlayerBodyFrame_4B8FA0(dr)
	if bodyImage == nil {
		return 0
	}
	legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, bodyImage)
	if trace := c.mouseInputTrace; trace != nil && int(dr.NetCode32) == legacy.ClientPlayerNetCode() {
		trace.animationDrawn(dr.AnimationState, frameIndex, c.srv.Frame())
	}
	c.DrawArmorAndWeapon(vp, dr, pl, animation, frameIndex)
	for i := range colors {
		c.r.Data().SetMaterial(i+1, nox_color_white_2523948)
	}
	if !(viewerIsObserver || !dr.HasEnchant(0) || int(dr.NetCode32) == legacy.ClientPlayerNetCode() || c.ClientPlayerUnit() != nil && (c.ClientPlayerUnit().HasEnchant(server.ENCHANT_INFRAVISION) || sameTeam)) {
		return 1
	}
	c.DrawObjectName(vp, dr, tm, pl.Name())
	c.DrawEnchantsTop(vp, dr)
	if !(dr != c.ClientPlayerUnit() && legacy.Nox_xxx_playerGet_470A90() != 0) {
		return 1
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		healthPercent := int(uint8(pl.TeamHealthReportWord)) // GAME.EXE 004B8937 reads the low byte at Player +0x8EA.
		c.drawOtherPlayerHealthBar_4B8EB0(vp, dr, healthPercent, pl.StatusFlags&playerPoisonStatusBit_4B893F != 0)
	}
	return 1
}

func hasChatBubble(dr *client.Drawable) bool {
	return legacy.Nox_xxx_netCode2ChatBubble_48D850(int(dr.NetCode32)) != 0
}

func (c *Client) selectPlayerBodyFrame_4B8FA0(dr *client.Drawable) (noxrender.ImageHandle, *client.PlayerAnimation, int) {
	data := (*client.PlayerDrawData)(dr.DrawData)
	animationIndex := int32(dr.AnimationState)
	switch animationIndex {
	case server.PlayerAnimIdle:
		if hasChatBubble(dr) {
			animationIndex = server.PlayerAnimTalk
		}
	case server.PlayerAnimWalk:
		if dr.HasEnchant(server.ENCHANT_SNEAK) {
			animationIndex = server.PlayerAnimSneak
		}
	}
	animation := &data.Anim[animationIndex]
	if animation.Base.FrameCount == 0 {
		return nil, nil, -1
	}
	frameIndex := c.selectAnimationFrame_4BC5D0(dr, &animation.Base)
	if frameIndex < 0 {
		return nil, nil, -1
	}
	frames := animation.FramesSlice(animation.Naked.Frames[dr.AnimationDirection])
	if frameIndex >= len(frames) {
		frameIndex = len(frames) - 1
	}
	return frames[frameIndex], animation, frameIndex
}

func (c *Client) DrawObjectName(vp *noxrender.Viewport, dr *client.Drawable, tm *server.Team, name string) {
	if hasChatBubble(dr) {
		return
	}
	ext := dr.GetExt()
	overrideName := false
	if ext != nil && ext.Data != nil && ext.Data.DisplayName != "" {
		name = ext.Data.DisplayName
		overrideName = true
	}
	if name == "" {
		return
	}
	if !overrideName && noxflags.HasGame(noxflags.GameModeCoop) {
		return
	}
	sz := c.r.GetStringSizeWrapped(nil, name, 0)
	pos := dr.WorldPosition
	pos = pos.Add(image.Point{X: -sz.X / 2, Y: -64})
	pos = vp.ToScreenPos(pos)
	c.r.Data().SetTextColor(nox_color_gray1)
	c.r.DrawString(nil, name, pos.Add(image.Point{X: 1, Y: 1}))
	var textCl color.Color = noxcolor.RGB5551Color(155, 155, 155)
	if ext != nil && ext.Data != nil && ext.Data.DisplayNameColor != nil {
		textCl = ext.Data.DisplayNameColor
	} else {
		if c.Server.Teams.Count() != 0 && tm != nil {
			textCl = c.Server.Teams.GetTeamColor(tm)
		}
	}
	c.r.Data().SetTextColor(textCl)
	c.r.DrawString(nil, name, pos)
}

// weaponLayersBeforeArmor_4B925F uses the drawable's facing and wire animation
// state. GAME.EXE sends greatsword strikes through the armor-first path.
func weaponLayersBeforeArmor_4B925F(drawable *client.Drawable) bool {
	switch drawable.AnimationDirection {
	case 0, 1, 2, 3, 6:
		return drawable.AnimationState != server.PlayerAnimGreatSwordStrike
	default:
		return false
	}
}

func (c *Client) DrawArmorAndWeapon(viewport *noxrender.Viewport, drawable *client.Drawable, holder server.ArmorAndWeaponHolder, animation *client.PlayerAnimation, frameIndex int) {
	const quiverEquipBit = 1 << 1
	weaponMask, weaponSlots := holder.WeaponData()
	armorMask, armorSlots := holder.ArmorData()
	if weaponLayersBeforeArmor_4B925F(drawable) {
		c.DrawWeapon(viewport, drawable, weaponMask&^quiverEquipBit, weaponSlots, animation, frameIndex)
		c.DrawArmor(viewport, drawable, armorMask, armorSlots, animation, frameIndex)
		c.DrawWeapon(viewport, drawable, weaponMask&quiverEquipBit, weaponSlots, animation, frameIndex)
	} else {
		c.DrawWeapon(viewport, drawable, weaponMask&quiverEquipBit, weaponSlots, animation, frameIndex)
		c.DrawArmor(viewport, drawable, armorMask, armorSlots, animation, frameIndex)
		c.DrawWeapon(viewport, drawable, weaponMask&^quiverEquipBit, weaponSlots, animation, frameIndex)
	}
}

func (c *Client) DrawArmor(vp *noxrender.Viewport, dr *client.Drawable, equip uint32, earr *server.EquipArmorData, panim *client.PlayerAnimation, fi int) {
	invul := dr.HasEnchant(server.ENCHANT_INVULNERABLE)
	cl := nox_color_blue_2650684
	if c.Server.Frame()%2 != 0 {
		cl = nox_color_white_2523948
	}
	drawCloak := false
	if equip&2 != 0 {
		if (dr.AnimationDirection == 6 || dr.AnimationDirection == 7 || dr.AnimationDirection == 8) &&
			dr.AnimationState != server.PlayerAnimRun && dr.AnimationState != server.PlayerAnimAxeStrike &&
			dr.AnimationState != server.PlayerAnimHammerStrike && dr.AnimationState != server.PlayerAnimRaiseShield {
			for i, eanim := range panim.Armor {
				if ((1 << i) & 2) != 0 {
					if eanim != nil {
						if invul {
							for j := 0; j < 6; j++ {
								c.r.Data().SetMaterial(j+1, cl)
							}
						} else {
							applyArmorMaterials_4B8CA0(earr, 2)
						}
						frames := panim.FramesSlice(eanim.Frames[dr.AnimationDirection])
						legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[fi])
						drawCloak = true
					}
					break
				}
			}
		}
	}
	drawShield := false
	const shieldBits = (1 << 24) | (1 << 25)
	for i, eanim := range panim.Armor {
		if eanim == nil {
			continue
		}
		bit := 1 << i
		if (bit & 2) != 0 {
			continue
		}
		if (bit&shieldBits) == 0 || (dr.AnimationDirection != 3 && dr.AnimationDirection != 0 && dr.AnimationDirection != 6 && dr.AnimationDirection != 7) {
			if bit&int(equip) != 0 && (bit&0xC00 == 0 || equip&0x4000 == 0) {
				if invul {
					for j := 0; j < 6; j++ {
						c.r.Data().SetMaterial(j+1, cl)
					}
				} else {
					applyArmorMaterials_4B8CA0(earr, 1<<i)
				}
				frames := panim.FramesSlice(eanim.Frames[dr.AnimationDirection])
				legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[fi])
				if bit&shieldBits != 0 {
					drawShield = true
				}
			}
		}
	}
	if equip&2 != 0 && !drawCloak {
		for i, eanim := range panim.Armor {
			if ((1 << i) & 2) != 0 {
				if eanim != nil {
					if invul {
						for j := 0; j < 6; j++ {
							c.r.Data().SetMaterial(j+1, cl)
						}
					} else {
						applyArmorMaterials_4B8CA0(earr, 2)
					}
					frames := panim.FramesSlice(eanim.Frames[dr.AnimationDirection])
					legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[fi])
				}
				break
			}
		}
	}
	if !drawShield && equip&shieldBits != 0 {
		bit := 0x2000000
		if (equip & 0x1000000) != 0 {
			bit = 0x1000000
		}
		for i, eanim := range panim.Armor {
			if ((1 << i) & bit) != 0 {
				if eanim != nil {
					if invul {
						for j := 0; j < 6; j++ {
							c.r.Data().SetMaterial(j+1, cl)
						}
					} else {
						applyArmorMaterials_4B8CA0(earr, uint32(bit))
					}
					frames := panim.FramesSlice(eanim.Frames[dr.AnimationDirection])
					legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, frames[fi])
				}
				break
			}
		}
	}
}
func applyArmorMaterials_4B8CA0(equipment *server.EquipArmorData, appearanceBit uint32) {
	client := noxClient
	var entry *server.EquipmentData
	for i := range equipment {
		candidate := &equipment[i]
		if candidate.AppearanceBit == appearanceBit {
			entry = candidate
			break
		}
	}
	if entry == nil {
		return
	}
	typeIndex := client.Server.Armor.ArmorTypeIndexForEquipBit_415CD0(appearanceBit)
	definition := client.Server.Modif.ArmorDefinitionByType_413270(typeIndex)
	if definition == nil {
		return
	}
	for i := 1; i <= 6; i++ {
		color := definition.Colors[i]
		client.r.Data().SetMaterialRGB(i, int(color.R), int(color.G), int(color.B))
	}
	materialSlots := definition.ColorIndexes()
	for i := 0; i < 4; i++ {
		effectPointer := entry.ModifierEffects[i]
		if effectPointer != nil {
			color := (*server.ModifierEff)(effectPointer).Color
			client.r.Data().SetMaterialRGB(int(materialSlots[i]), int(color.R), int(color.G), int(color.B))
		}
	}
}

// DrawWeapon applies the selected material and directional frame for each
// visible weapon layer. GAME.EXE 004B8D4B checks enchantment 25 (freeze).
func (c *Client) DrawWeapon(viewport *noxrender.Viewport, drawable *client.Drawable, weaponMask uint32, weaponSlots *server.EquipWeaponData, animation *client.PlayerAnimation, frameIndex int) {
	frozen := drawable.HasEnchant(server.ENCHANT_FREEZE)
	enchantColor := nox_color_blue_2650684
	if c.Server.Frame()%2 != 0 {
		enchantColor = nox_color_white_2523948
	}
	for layer := 1; layer < len(animation.Weapon); layer++ {
		appearanceBit := uint32(1) << layer
		if weaponMask&appearanceBit == 0 {
			continue
		}
		part := animation.Weapon[layer]
		if part == nil {
			continue
		}
		if frozen {
			for material := 1; material <= 6; material++ {
				c.r.Data().SetMaterial(material, enchantColor)
			}
		} else {
			c.applyWeaponMaterials_4B8E10(weaponSlots, appearanceBit)
		}
		frames := animation.FramesSlice(part.Frames[drawable.AnimationDirection])
		legacy.Nox_xxx_drawObject_4C4770_draw(viewport, drawable, frames[frameIndex])
	}
}
func (c *Client) applyWeaponMaterials_4B8E10(equipment *[server.PlayerWeaponCnt]server.EquipmentData, appearanceBit uint32) {
	legacy.SetWeaponMaterials_4B8E10(c.Server, c.r.Data(), equipment, appearanceBit)
}

// drawOtherPlayerHealthBar_4B8EB0 follows GAME.EXE at PE32 file offset
// 0x0B8EB0. The Quest overlay scales the reported health percentage into
// the bar and draws the poison-dependent outline after the fill.
func (c *Client) drawOtherPlayerHealthBar_4B8EB0(viewport *noxrender.Viewport, drawable *client.Drawable, healthPercent int, poisoned bool) {
	if drawable == nil {
		return
	}
	const barHeight, barWidth = otherPlayerHealthBarHeight_4B8EF3, otherPlayerHealthBarWidth_4B8F26
	projected := viewport.ToScreenPos(drawable.Pos())
	radiusOffset := server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(2 * float64(drawable.Shape.Circle.Radius)))
	barLeft := int32(projected.X) + radiusOffset
	barTop := int32(projected.Y) - int32(drawable.Z()) - barHeight // GAME.EXE 004B8EDE sign-extends +0x68.
	fillHeight := int32(uint16(healthPercent)) * barHeight / teamHealthPercentScale
	backgroundColor := noxcolor.RGBA5551(legacy.Get_nox_color_black_2650656())
	c.r.Data().SetColor2(backgroundColor)
	c.r.DrawRectFilledOpaque(int(barLeft), int(barTop), barWidth, barHeight, backgroundColor)
	fillColor := noxcolor.RGBA5551(memmap.Uint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8))
	if poisoned {
		fillColor = noxcolor.RGBA5551(legacy.ClientHighlightColor_853BAC())
	}
	c.r.Data().SetColor2(fillColor)
	c.r.DrawRectFilledOpaque(int(barLeft), int(barTop+barHeight-fillHeight), barWidth, int(fillHeight), fillColor)
	outlineColor := noxcolor.RGBA5551(legacy.Get_nox_color_violet_2598268())
	if poisoned {
		outlineColor = noxcolor.RGBA5551(memmap.Uint32(0x85B3FC, legacy.DefaultDarkGreenColorOffset_85B7D4))
	}
	const margin = otherPlayerHealthBarOutlineMargin
	c.r.Data().SetColor2(outlineColor)
	c.r.DrawBorder(int(barLeft-margin), int(barTop-margin), barWidth+2*margin, barHeight+2*margin, outlineColor)
}
