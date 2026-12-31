package legacy

import (
	"image"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

type questVisualEffectsTestClient struct {
	Client
	game  *client.Client
	spawn func(int, image.Point) *client.Drawable
}

func (c *questVisualEffectsTestClient) Cli() *client.Client { return c.game }

func (c *questVisualEffectsTestClient) LoadAndLinkDrawable_45A360(typeID int, position image.Point) *client.Drawable {
	return c.spawn(typeID, position)
}

func TestLegacyQuestReports493CC1(t *testing.T) {
	old := Nox_client_isConnected
	t.Cleanup(func() { Nox_client_isConnected = old })
	for _, connected := range []bool{false, true} {
		for subtype := byte(5); subtype <= 11; subtype++ {
			size := 4
			if subtype == 11 {
				size = 16
			}
			var reads int
			Nox_client_isConnected = func() bool { reads++; return connected }
			data := make([]byte, size+2)
			data[0], data[1], data[size], data[size+1] = 0xf0, subtype, 0xf0, 0x0c
			for n := 0; n < size; n++ {
				if got := clientQuestPacket(data[:n]); got != -1 || reads != 0 {
					t.Fatalf("subtype %d truncated to %d: consumed %d, reads %d", subtype, n, got, reads)
				}
			}
			if got := clientQuestPacket(data); got != size || reads != 1 {
				t.Fatalf("subtype %d connected %t: consumed %d, reads %d", subtype, connected, got, reads)
			}
		}
	}
}

func TestQuestGameOver493BD3RequiresConnectionWordOne(t *testing.T) {
	oldConnected, oldWindow := ClientConnectionWord_43C700(), questGameOverWindow_712930
	t.Cleanup(func() {
		SwapClientConnectionWord_69B828(oldConnected)
		questGameOverWindow_712930 = oldWindow
	})
	questGameOverWindow_712930 = nil // These packets must never open the window.
	packet := [15]byte{0xf0, 0x02, 14: 0xff}

	SwapClientConnectionWord_69B828(1)
	if used := clientQuestPacket(packet[:13]); used != -1 {
		t.Fatalf("short Quest results consumed %d bytes, want -1", used)
	}
	for _, word := range [...]uint32{0, 2, 0x80000001, 0xffffffff} {
		SwapClientConnectionWord_69B828(word)
		if used := clientQuestPacket(packet[:]); used != 14 {
			t.Fatalf("connection word %#x consumed %d bytes, want 14", word, used)
		}
	}
}

func TestQuestParticipationAndKeyWindowRequireConnectionWordOne(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldServer, oldConnected, oldSound := GetServer, Nox_client_isConnected, ClientPlaySoundSpecial
	oldWord, oldPlayer := ClientConnectionWord_43C700(), ClientPlayerNetCode()
	oldMode, oldWindow := serverKeySharingMode_716624, serverKeySharingWindow_716628
	extraLives := memmap.PtrUint32(0x5D4594, inventoryExtraLivesCountOffset_6D4B30)
	oldLives := *extraLives
	t.Cleanup(func() {
		GetServer, Nox_client_isConnected, ClientPlaySoundSpecial = oldServer, oldConnected, oldSound
		SwapClientConnectionWord_69B828(oldWord)
		ClientSetPlayerNetCode(oldPlayer)
		serverKeySharingMode_716624, serverKeySharingWindow_716628 = oldMode, oldWindow
		*extraLives = oldLives
	})
	GetServer = func() Server { return clientInformTestServer{core: world} }
	Nox_client_isConnected = func() bool { return ClientConnectionWord_43C700() != 0 }
	ClientSetPlayerNetCode(0x042a)
	serverKeySharingWindow_716628 = nil

	var sounds int
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		sounds++
		if id != 1008 || volume != 100 {
			t.Errorf("participation announcement sound = %d at %d, want 1008 at 100", id, volume)
		}
	}
	participation := []byte{0xf0, 1, 0x2a, 0x04}
	closeKeySharing := []byte{0xf0, 24, 0}
	reportLives := []byte{0xf0, 4, 7, 0x2a, 0x04}
	for _, word := range [...]uint32{0, 1, 2, 0x80000001} {
		SwapClientConnectionWord_69B828(word)
		sounds, serverKeySharingMode_716624, *extraLives = 0, 1, 11
		for _, packet := range [][]byte{participation, closeKeySharing, reportLives} {
			if used := clientQuestPacket(packet); used != len(packet) {
				t.Errorf("connection word %#x, subtype %d consumed %d bytes, want %d", word, packet[1], used, len(packet))
			}
		}

		wantSounds, wantMode := 0, uint32(1)
		if word == 1 {
			wantSounds, wantMode = 1, 0
		}
		wantLives := uint32(11)
		if word != 0 {
			wantLives = 7
		}
		if sounds != wantSounds || serverKeySharingMode_716624 != wantMode || *extraLives != wantLives {
			t.Errorf("connection word %#x: sounds %d, key mode %d, lives %d, want %d, %d, %d",
				word, sounds, serverKeySharingMode_716624, *extraLives, wantSounds, wantMode, wantLives)
		}
	}
}

func TestQuestPlayerDetails4D9DB0OriginalPacket(t *testing.T) {
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldServer, oldConnected := GetServer, Nox_client_isConnected
	t.Cleanup(func() {
		GetServer, Nox_client_isConnected = oldServer, oldConnected
	})
	GetServer = func() Server { return clientInformTestServer{core: world} }
	Nox_client_isConnected = func() bool { return true }
	player, other := world.Players.ByIndRaw(1), world.Players.ByIndRaw(2)
	player.Active, player.NetCodeVal = 1, 0x7654
	other.Active, other.NetCodeVal = 1, 0x7655
	other.QuestClientDetails = 7

	// GAME.EXE 004D9DB0 places the details DWORD before the unit netcode.
	packet := [...]byte{0xf0, 0x15, 0x01, 0xef, 0xcd, 0xab, 0x54, 0x76}
	for n := 0; n < len(packet); n++ {
		if got := clientQuestPacket(packet[:n]); got != -1 || player.QuestClientDetails != 0 {
			t.Fatalf("short details packet length %d consumed %d bytes or changed player", n, got)
		}
	}
	if consumed := clientQuestPacket(append(packet[:], 0xf0, 0x0c)); consumed != len(packet) {
		t.Fatalf("Quest player details consumed %d bytes, want %d", consumed, len(packet))
	}
	if player.QuestClientDetails != 0xabcdef01 || other.QuestClientDetails != 7 {
		t.Fatalf("Quest details = %#x for target and %#x for other player", player.QuestClientDetails, other.QuestClientDetails)
	}
	packet[2] = 0xfe
	Nox_client_isConnected = func() bool { return false }
	if consumed := clientQuestPacket(packet[:]); consumed != 8 || player.QuestClientDetails != 0xabcdef01 {
		t.Fatal("disconnected client did not skip exactly one details packet")
	}
	Nox_client_isConnected = func() bool { return true }
	packet[6] = 0x56 // No player with code 0x7656.
	if consumed := clientQuestPacket(packet[:]); consumed != 8 || player.QuestClientDetails != 0xabcdef01 || other.QuestClientDetails != 7 {
		t.Fatal("unknown player changed a roster entry or consumed the wrong length")
	}
}

func TestQuestGreenZap493D68ReadsTypeAfterConnectionCheck(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.SetFrame(123)
	game := client.NewClientHigh(nil, nil, world)
	t.Cleanup(game.Close)
	oldClient, oldConnected := GetClient, Nox_client_isConnected
	typeSlot := memmap.PtrUint32(0x5D4594, 0x6F989C-0x5D4594)
	oldType := *typeSlot
	t.Cleanup(func() {
		GetClient, Nox_client_isConnected = oldClient, oldConnected
		*typeSlot = oldType
	})
	*typeSlot = 106
	Nox_client_isConnected = func() bool {
		*typeSlot = 108
		return true
	}
	drawable := new(client.Drawable)
	payload := drawableEffectBytes(drawable)
	for i := range payload {
		payload[i] = 0xAA
	}
	spawned := 0
	receiver := &questVisualEffectsTestClient{game: game, spawn: func(typeID int, position image.Point) *client.Drawable {
		spawned++
		if typeID != 108 || position != image.Pt(0xF234, 0x8001) {
			t.Errorf("GreenZap spawn = (%d, %v), want reloaded type and unsigned endpoint", typeID, position)
		}
		return drawable
	}}
	GetClient = func() Client { return receiver }
	packet := []byte{0, 16, 0x34, 0x12, 0x87, 1, 0x34, 0xF2, 1, 0x80, 0xFF, 0xFF}
	if got := clientQuestPacket(packet); got != len(packet) || spawned != 1 {
		t.Fatalf("consumed %d bytes, spawned %d drawables", got, spawned)
	}
	wantPayload := [20]byte{0, 0xFF, 0xFF, 0, 0, 0x34, 0x12, 0x87, 1, 0x34, 0xF2, 1, 0x80, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}
	if *payload != wantPayload || game.Objs.ExpiryHead_712940 != drawable || drawable.ExpiryFrame != 123+0xFFFF {
		t.Errorf("GreenZap payload = %x, expiry = %d", payload[:], drawable.ExpiryFrame)
	}
}

func TestQuestFireBurst493E8AReloadsOriginForSparks(t *testing.T) {
	oldClient, oldConnected := GetClient, Nox_client_isConnected
	sparkType := memmap.PtrUint32(0x5D4594, 0x6F98A0-0x5D4594)
	boomType := memmap.PtrUint32(0x5D4594, 0x6F98A4-0x5D4594)
	oldSpark, oldBoom := *sparkType, *boomType
	t.Cleanup(func() {
		GetClient, Nox_client_isConnected = oldClient, oldConnected
		*sparkType, *boomType = oldSpark, oldBoom
	})
	*sparkType, *boomType = 105, 106
	packet := []byte{0, 25, 0x0F, 0xFF, 0x01, 0x7D, 0}
	boom := new(client.Drawable)
	spawned := 0
	Nox_client_isConnected = func() bool {
		if spawned != 1 || !boom.Flags().Has(object.FlagTransient) {
			t.Error("the boom must be linked before the connection check")
		}
		copy(packet[2:6], []byte{3, 0, 0xFA, 0xFF})
		return true
	}
	receiver := &questVisualEffectsTestClient{game: new(client.Client), spawn: func(typeID int, position image.Point) *client.Drawable {
		spawned++
		if spawned == 1 {
			if typeID != 106 || position != image.Pt(-241, 32001) {
				t.Errorf("FireBoom spawn = (%d, %v)", typeID, position)
			}
			return boom
		}
		if typeID != 105 || position != image.Pt(3, -6) {
			t.Errorf("GreenSpark spawn = (%d, %v), want the reloaded signed origin", typeID, position)
		}
		return nil
	}}
	GetClient = func() Client { return receiver }
	if got := clientQuestPacket(packet); got != len(packet) || spawned != 11 {
		t.Fatalf("consumed %d bytes, spawned %d drawables, want 7 and 11", got, spawned)
	}
}
