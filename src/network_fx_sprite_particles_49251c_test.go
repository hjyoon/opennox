//go:build !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"reflect"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func spriteParticleFXPacket49251C(kind byte, code, count, palette, limit uint16) []byte {
	data := []byte{byte(netmsg.MSG_FX_PARTICLEFX), kind, 0, 0, 0, 0, 0, 0, 0, 0, 0x13, 0x24, 0x35, 0x46}
	binary.LittleEndian.PutUint16(data[2:], count)
	binary.LittleEndian.PutUint16(data[4:], palette)
	binary.LittleEndian.PutUint16(data[6:], limit)
	binary.LittleEndian.PutUint16(data[8:], code)
	return data
}

func TestSpriteParticlePacketOriginal49251C(t *testing.T) {
	type lookup struct {
		Namespace string
		ID        uint16
	}
	type emitted struct {
		Kind         byte
		Target       string
		Count, Limit int
		Palette      uint16
	}
	var fixture struct {
		GameExeSHA256, Dispatcher string
		Rows                      []struct {
			Input struct {
				Name                      string
				Kind                      byte
				Connected, EditAtLookup   bool
				Code, CodeWhileConnecting uint16
				Count, Palette, Limit     uint16
			}
			ConnectionChecks, Consumed int
			Lookup                     *lookup
			Effect                     *emitted
		}
	}
	raw, err := os.ReadFile("testdata/sprite_particle_fx_original_49251c.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || fixture.Dispatcher != "0x0049251C" || len(fixture.Rows) != 12 {
		t.Fatal("unexpected GAME.EXE sprite particle capture")
	}
	var drawables = [...]client.Drawable{{NetCode32: 0x1234}, {NetCode32: 0x1234, ObjClass: 0x400000}, {NetCode32: 0x894}, {NetCode32: 0x894, ObjClass: 0x400000}}
	for i := 0; i < len(drawables)-1; i++ {
		drawables[i].NextDrawable = &drawables[i+1]
	}
	front := &client.Client{}
	front.Objs.DrawableHead_6D3DC0 = &drawables[0]
	drawableNames := map[*client.Drawable]string{
		&drawables[0]: "first dynamic", &drawables[1]: "first static",
		&drawables[2]: "second dynamic", &drawables[3]: "second static",
	}

	for _, row := range fixture.Rows {
		t.Run(row.Input.Name, func(t *testing.T) {
			in := row.Input
			packet := append(spriteParticleFXPacket49251C(in.Kind, in.Code, in.Count, in.Palette, in.Limit), byte(netmsg.MSG_SERVER_CLOSE_ACK))
			var checks int
			var gotLookup *lookup
			var gotEffect *emitted
			got := handleSpriteParticleFX_49251C(packet, spriteParticleFXHooks49251C{
				connected: func() bool {
					checks++
					if in.CodeWhileConnecting != 0 {
						binary.LittleEndian.PutUint16(packet[8:], in.CodeWhileConnecting)
					}
					return in.Connected
				},
				byCode: func(code uint16) *client.Drawable {
					namespace := "dynamic"
					if code&0x8000 != 0 {
						namespace = "static"
					}
					gotLookup = &lookup{Namespace: namespace, ID: code & 0x7fff}
					selected := front.Objs.ByNetCode(code)
					if in.EditAtLookup {
						packet[1] = 3
						binary.LittleEndian.PutUint16(packet[2:], 0x2a)
						binary.LittleEndian.PutUint16(packet[4:], 1)
						binary.LittleEndian.PutUint16(packet[6:], 0x702)
					}
					return selected
				},
				spawn: func(kind byte, fx spriteParticleEffect) {
					gotEffect = &emitted{Kind: kind, Target: drawableNames[fx.drawable], Count: fx.count, Palette: fx.paletteIndex, Limit: fx.limit}
				},
			})
			if got != row.Consumed || checks != row.ConnectionChecks || packet[14] != byte(netmsg.MSG_SERVER_CLOSE_ACK) {
				t.Fatalf("consumed/checks/next = %d/%d/%d, want %d/%d/%d", got, checks, packet[14], row.Consumed, row.ConnectionChecks, netmsg.MSG_SERVER_CLOSE_ACK)
			}
			if !reflect.DeepEqual(gotLookup, row.Lookup) || !reflect.DeepEqual(gotEffect, row.Effect) {
				t.Errorf("lookup=%+v effect=%+v, want lookup=%+v effect=%+v", gotLookup, gotEffect, row.Lookup, row.Effect)
			}
		})
	}
}

func TestSpriteParticleDatagramRoutes49251C(t *testing.T) {
	const spriteID = 0x1234
	oldFlag, oldClient, oldServer := legacy.ClientConnectionWord_43C700(), noxClient, noxServer
	t.Cleanup(func() {
		legacy.SwapClientConnectionWord_69B828(oldFlag)
		noxClient, noxServer = oldClient, oldServer
	})
	noxServer = &Server{Server: &server.Server{NetStr: &netstr.Streams{}}}

	for _, legacyRoute := range []bool{false, true} {
		name := "datagram"
		if legacyRoute {
			name = "legacy packet entry"
		}
		t.Run(name, func(t *testing.T) {
			pfx, _, _, _ := newParticleRegistrationHeadless4B01B0(t)
			c := &Client{Client: &client.Client{}, r: pfx.r}
			noxClient = c
			dynamic := &client.Drawable{NetCode32: spriteID, WorldPosition: image.Pt(80, 71)}
			static := &client.Drawable{NetCode32: spriteID, ObjClass: 0x400000, WorldPosition: image.Pt(180, 123), NextDrawable: dynamic}
			c.Objs.DrawableHead_6D3DC0 = static
			first := spriteParticleFXPacket49251C(1, spriteID, 2, 0, 30)
			second := spriteParticleFXPacket49251C(1, spriteID|0x8000, 3, 0, 30)
			datagram := append(first, second...)
			before := bytes.Clone(datagram)
			receive := func() {
				if legacyRoute {
					for _, off := range []int{0, 14} {
						if got := legacy.Nox_xxx_netOnPacketRecvCli_48EA70_switch(server.HostPlayerIndex, netmsg.MSG_FX_PARTICLEFX, datagram[off:]); got != 14 {
							t.Fatalf("legacy packet at byte %d consumed %d bytes, want 14", off, got)
						}
					}
				} else if got := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, datagram); got != 1 {
					t.Fatalf("normal receiver returned %d, want 1", got)
				}
			}
			legacy.SwapClientConnectionWord_69B828(0)
			receive()
			if len(pfx.byHandle) != 0 {
				t.Fatal("disconnected receiver created particles")
			}
			legacy.SwapClientConnectionWord_69B828(1)
			receive()
			counts := map[*client.Drawable]int{}
			for _, p := range pfx.byHandle {
				if p.followDrawable != dynamic && p.followDrawable != static {
					t.Fatal("particle followed an unrelated drawable")
				}
				if p.pos != p.followDrawable.Pos() || p.pointSize != 2 {
					t.Fatalf("wrong rising white particle: position=%v size=%d", p.pos, p.pointSize)
				}
				counts[p.followDrawable]++
			}
			if counts[dynamic] != 2 || counts[static] != 3 || !bytes.Equal(datagram, before) {
				t.Fatalf("dynamic/static counts = %d/%d, want 2/3 with original packet bytes", counts[dynamic], counts[static])
			}
		})
	}
}
