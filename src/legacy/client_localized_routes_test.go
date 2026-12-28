package legacy

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/dialog"
)

type localizedRouteText struct {
	Key         string
	Text, Voice *string
}

func (want localizedRouteText) check(t *testing.T, text *uint16, voice *byte) {
	t.Helper()
	var wantText, wantVoice string
	if want.Text != nil {
		wantText = *want.Text
	}
	if want.Voice != nil {
		wantVoice = *want.Voice
	}
	if got := alloc.GoString16(text); (text == nil) != (want.Text == nil) || got != wantText {
		t.Errorf("%q text = %q (present %t), want %q (present %t)", want.Key, got, text != nil, wantText, want.Text != nil)
	}
	if got := alloc.GoString(voice); (voice == nil) != (want.Voice == nil) || got != wantVoice {
		t.Errorf("%q voice = %q (present %t), want %q (present %t)", want.Key, got, voice != nil, wantVoice, want.Voice != nil)
	}
}

type localizedRoutesOriginal struct {
	ExecutableSHA256 string
	Catalogs         map[string][]byte
	Shop             []struct {
		localizedRouteText
		Catalog, Request string
		Seed, NextRNG    int
	}
	Briefing []struct {
		Catalog       string
		Seed, NextRNG int
		Records       []localizedRouteText
	}
}

func loadLocalizedRoutesOriginal(t *testing.T) (localizedRoutesOriginal, map[string]*strman.StringManager) {
	t.Helper()
	data, err := os.ReadFile("../testdata/localized_dialog_routes_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original localizedRoutesOriginal
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Shop) != 13 || len(original.Briefing) != 3 {
		t.Fatal("expected original shop openings and briefing resource walks")
	}
	catalogs := map[string]*strman.StringManager{"unloaded": strman.New()}
	catalogFile := filepath.Join(t.TempDir(), "dialog.csf")
	for name, payload := range original.Catalogs {
		if err := os.WriteFile(catalogFile, payload, 0o600); err != nil {
			t.Fatal(err)
		}
		catalogs[name] = strman.New()
		if err := catalogs[name].ReadCSF(catalogFile); err != nil {
			t.Fatal(err)
		}
	}
	return original, catalogs
}

func TestClientLocalizedRoutes478FD0And44E410(t *testing.T) {
	original, catalogs := loadLocalizedRoutesOriginal(t)
	world := useLocalizedVariantTestCatalog(t, strman.New())
	other := world.Rand.Other.Index()
	reset := func(catalog string, seed int) {
		world.Strings().ReplaceWith(catalogs[catalog])
		world.Rand.Logic.Reset(seed)
	}
	checkRNG := func(t *testing.T, next int) {
		t.Helper()
		if index := world.Rand.Logic.Index(); index != next || world.Rand.Other.Index() != other {
			t.Errorf("RNG after lookup = %d, want %d with the other stream unchanged", index, next)
		}
	}
	t.Run("shop packet", func(t *testing.T) {
		setupLocalizedShopRoute478FD0(t)
		for _, tc := range original.Shop {
			t.Run(fmt.Sprintf("%s/%q/%d", tc.Catalog, tc.Key, tc.Seed), func(t *testing.T) {
				reset(tc.Catalog, tc.Seed)
				shopDialogText.buy, shopDialogText.file = alloc.InternCString16("PreviousText"), alloc.InternCString("PreviousVoice")
				Dialogs.QueueDialogFile_44D900("PreviousVoice", 81)
				packet := [86]byte{byte(netmsg.MSG_TRADE), 13}
				binary.LittleEndian.PutUint16(packet[2:4], 17)
				binary.LittleEndian.PutUint16(packet[4:6], 'N')
				copy(packet[54:86], tc.Key)
				if got := receiveClientTradePacket_4937C5(packet[:]); got != len(packet) {
					t.Fatalf("shop packet consumed %d of %d bytes", got, len(packet))
				}
				tc.localizedRouteText.check(t, shopDialogText.buy, shopDialogText.file)
				if request := Dialogs.RequestedFile(); request != tc.Request {
					t.Errorf("queued voice = %q, want %q", request, tc.Request)
				}
				checkRNG(t, tc.NextRNG)
			})
		}
	})
	t.Run("briefing resource walk", func(t *testing.T) {
		const dataBase, stateBase = 0x587000, 0x5D4594
		remember := func(base, offset uintptr) *unsafe.Pointer {
			p := memmap.PtrPtr(base, offset)
			previous := *p
			t.Cleanup(func() { *p = previous })
			return p
		}
		for i, className := range [...]string{"Warrior", "Wizard", "Conjurer"} {
			*remember(dataBase, 0x5A5040-dataBase+4*uintptr(i)) = unsafe.Pointer(alloc.InternCString(className))
		}
		var slots [67][2]*unsafe.Pointer
		for chapter := range 11 {
			for class := range 3 {
				for loss := range 2 {
					address := 0x69F4DC + 32*(11*class+chapter) + 16*loss
					offset := uintptr(address - stateBase)
					slots[6*chapter+2*class+loss] = [2]*unsafe.Pointer{
						remember(stateBase, offset), remember(stateBase, offset+4),
					}
				}
			}
		}
		slots[66] = [2]*unsafe.Pointer{
			remember(stateBase, 0x69F4B8-stateBase), remember(stateBase, 0x69F4BC-stateBase),
		}
		for _, tc := range original.Briefing {
			t.Run(fmt.Sprintf("%s/%d", tc.Catalog, tc.Seed), func(t *testing.T) {
				reset(tc.Catalog, tc.Seed)
				if len(tc.Records) != len(slots) {
					t.Fatalf("original briefing slots = %d, want %d", len(tc.Records), len(slots))
				}
				for _, slot := range slots {
					*slot[1] = unsafe.Pointer(alloc.InternCString("PreviousVoice"))
				}
				if credits := loadBriefingResources_44E410(false); unsafe.Pointer(credits) != *slots[66][0] {
					t.Fatal("credits return does not match the stored text")
				}
				for index, record := range tc.Records {
					slot := slots[index]
					record.check(t, (*uint16)(*slot[0]), (*byte)(*slot[1]))
				}
				checkRNG(t, tc.NextRNG)
			})
		}
	})
}

func setupLocalizedShopRoute478FD0(t *testing.T) {
	t.Helper()
	handles.InitHigh()
	t.Cleanup(handles.Release)
	render := noxrender.NewRender(nil, nil)
	g := gui.NewHigh(render)
	t.Cleanup(g.DestroyAll)

	oldClient, oldImage, oldConnected := GetClient, Nox_xxx_gLoadImg, Nox_client_isConnected
	oldGetHUD, oldSetHUD, oldAudio := Nox_client_getRenderGUI, Nox_client_setRenderGUI, Dialogs
	oldShop, oldSlider, oldText := shopWindow, shopSlider, shopDialogText
	oldActive, oldMode, oldScroll := clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918, clientItemStorageNative.shopScroll
	const stateBase = 0x5D4594
	portraitCache := memmap.PtrUint32(stateBase, 1107040)
	savedHUD := memmap.PtrUint32(stateBase, shopSavedHUDOffset_6E0908)
	title := memmap.Slice(stateBase, 1097300)[:64]
	oldCache, oldSavedHUD, oldTitle := *portraitCache, *savedHUD, slices.Clone(title)
	t.Cleanup(func() {
		GetClient, Nox_xxx_gLoadImg, Nox_client_isConnected = oldClient, oldImage, oldConnected
		Nox_client_getRenderGUI, Nox_client_setRenderGUI, Dialogs = oldGetHUD, oldSetHUD, oldAudio
		shopWindow, shopSlider, shopDialogText = oldShop, oldSlider, oldText
		clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918, clientItemStorageNative.shopScroll = oldActive, oldMode, oldScroll
		*portraitCache, *savedHUD = oldCache, oldSavedHUD
		copy(title, oldTitle)
	})

	front := &clientMeterWindowTestClient{front: &client.Client{GUI: g}}
	GetClient = func() Client { return front }
	Nox_client_isConnected = func() bool { return true }
	Nox_xxx_gLoadImg = func(string) *noxrender.Image { return nil }
	Nox_client_getRenderGUI, Nox_client_setRenderGUI = func() int { return 1 }, func(int) {}
	enabled := uint32(1)
	Dialogs = dialog.NewDialog("dialog", &enabled, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil)

	*portraitCache = 1
	shopWindow = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 160, nil)
	g.NewWindowRaw(shopWindow, gui.StatusEnabled, 0, 0, 100, 20, nil).SetID(3810)
	shopSlider = g.NewWindowRaw(shopWindow, gui.StatusEnabled, 0, 0, 100, 20, nil)
}
