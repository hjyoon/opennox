package opennox

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

func TestAdvancedVideoOptionsKeepOriginalDWORDToggle(t *testing.T) {
	type click struct {
		ID            uint
		Initial, Next uint32
		ChangedID     bool `json:"changed_id"`
	}
	reference := struct {
		Order []uint
		Cases []click
	}{
		Order: []uint{2010, 2012, 2020, 2021, 2022, 2031, 2032, 2014, 2015, 2040, 2016, 2017, 2041, 2033},
		Cases: []click{
			{ID: 2016, Initial: 2, Next: 0xffffffff},
			{ID: 2021, Initial: 0, Next: 1, ChangedID: true},
			{ID: 2022, Initial: 0x80000000, Next: 0x80000001, ChangedID: true},
			{ID: 2031, Initial: 0xffff, Next: 0xffff0002},
			{ID: renderBubblesCheckboxID, Initial: 0xffffffff, Next: 2},
		},
	}
	if path := os.Getenv("NOX_ORIGINAL_ADVANCED_VIDEO_OPTIONS"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &reference); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d original checkbox reads and %d activation cases", len(reference.Order), len(reference.Cases))
	}
	bubbles := uint32(legacy.Get_nox_client_renderBubbles_80844())
	t.Cleanup(func() { legacy.Set_nox_client_renderBubbles_80844(int(bubbles)) })
	words := map[uint]*uint32{
		2016: legacy.FadeObjectsPtr_59ABC4(),
		2021: legacy.Get_nox_client_translucentFrontWalls_805844_ptr(),
		2022: legacy.Get_nox_client_highResFrontWalls_80820_ptr(),
		2031: legacy.Get_nox_client_highResFloors_154952_ptr(),
	}
	for _, word := range words {
		previous := *word
		t.Cleanup(func() { *word = previous })
	}
	set := func(id uint, value uint32) {
		if word := words[id]; word != nil {
			*word = value
		} else {
			legacy.Set_nox_client_renderBubbles_80844(int(value))
		}
	}
	get := func(id uint) uint32 {
		if word := words[id]; word != nil {
			return *word
		}
		return uint32(legacy.Get_nox_client_renderBubbles_80844())
	}

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 320, 200, nil)
	controls := make(map[uint]*gui.Window, len(reference.Order))
	for _, id := range reference.Order {
		w := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
		w.SetID(id)
		controls[id] = w
	}
	c := &Client{r: &NoxRender{NoxRender: new(noxrender.NoxRender)}}
	c.guiAdv.Init(c)
	var order []uint
	for _, opt := range c.guiAdv.videoOptions[:len(reference.Order)] {
		order = append(order, opt.ID)
	}
	if !slices.Equal(order, reference.Order) {
		t.Fatalf("stock checkbox order = %v, want %v", order, reference.Order)
	}
	oldSound := legacy.ClientPlaySoundSpecial
	t.Cleanup(func() { legacy.ClientPlaySoundSpecial = oldSound })

	for _, tc := range reference.Cases {
		control := controls[tc.ID]
		set(tc.ID, tc.Initial)
		if tc.ID != 2016 {
			set(2016, 0x12345)
		}
		c.guiAdv.syncAdvancedVideoOptions_4CB330(root)
		if selected := control.DrawData().StateFlags&4 != 0; selected != (tc.Initial != 0) {
			t.Errorf("control %d, word %#x: displayed selection = %t", tc.ID, tc.Initial, selected)
		}
		var sounds int
		legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
			sounds++
			if id != sound.SoundButtonPress || volume != 100 {
				t.Errorf("control %d: click sound = %d at %d", tc.ID, id, volume)
			}
			if tc.ChangedID {
				control.SetID(2016)
			}
		}
		result := c.guiAdv.handleAdvancedVideoOptions_4CB5D0(root, &WindowControlActivated{Control: control})
		control.SetID(tc.ID)
		if word := get(tc.ID); word != tc.Next {
			t.Fatalf("control %d, word %#x, reassigned sender %t: new word = %#x, want %#x", tc.ID, tc.Initial, tc.ChangedID, word, tc.Next)
		}
		if result != nil || sounds != 1 || tc.ID != 2016 && get(2016) != 0x12345 {
			t.Fatalf("control %d: result=%v sound count=%d fade word=%#x", tc.ID, result, sounds, get(2016))
		}
	}
}
