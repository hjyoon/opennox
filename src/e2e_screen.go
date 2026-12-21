package opennox

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy"
)

func imageDiff(pix1, pix2 []byte) []byte {
	out := make([]byte, len(pix1))
	for i := range out {
		if i >= len(pix2) {
			out[i] = pix1[i]
			if i%4 == 3 { // keep unmatched pixels visible
				out[i] = 0xff
			}
			continue
		}
		dp := int16(pix1[i]) - int16(pix2[i])
		if dp < 0 {
			dp = -dp
		}
		dp *= 10
		if dp > 0xff {
			dp = 0xff
		}
		if i%4 == 3 { // alpha
			dp = 0xff - dp
		}
		out[i] = byte(dp)
	}
	return out
}

// Sound selection advances the same cosmetic random stream as flickering lights.
func e2eScreenSoundEffects() string {
	if legacy.EffectsAudioEnabled_453070() == 0 {
		return e2eSoundEffectsInactive
	}
	nativeAudioFX.mu.Lock()
	available := nativeAudioFX.bank != nil && len(nativeAudioFX.voices) != 0
	nativeAudioFX.mu.Unlock()
	if !available {
		return e2eSoundEffectsInactive
	}
	if os.Getenv("NOX_E2E_AUDIO") == "openal" {
		return e2eSoundEffectsOpenAL
	}
	return e2eSoundEffectsMock
}

func (sc *e2eScenario) Screen(name string) {
	sc.add(0, name, func() {
		var serverNetCode uint32
		var playerStatus uint32
		var playerPhase byte
		var serverPos types.Pointf
		var serverHealthCur, serverHealthMax uint16
		var dialogActive bool
		if unit := noxServer.Players.HostUnit(); unit != nil {
			serverNetCode = unit.NetCode
			serverPos = unit.WorldPosition
			if health := unit.HealthData; health != nil {
				serverHealthCur = health.Cur
				serverHealthMax = health.Max
			}
			update := unit.UpdateDataPlayer()
			dialogActive = update.DialogWith != nil
			if player := unit.ControllingPlayer(); player != nil {
				playerStatus = player.StatusFlags
				playerPhase = player.JoinPhase
			}
		}
		itemAmountActive, itemAmount, itemAmountMax := legacy.Nox_gui_itemAmountState()
		e2eLog.Printf("SCREEN: %s connected=%t player_netcode=%d server_netcode=%d player_phase=%d player_status=%#x server_pos=(%.3f,%.3f) server_health=%d/%d dialog_active=%t drawables=%d player_drawable=%t inventory_state=%d inventory_offset=%d inventory_dragged=%t item_amount_active=%t item_amount=%d item_amount_max=%d", name, nox_client_isConnected(), legacy.ClientPlayerNetCode(), serverNetCode, playerPhase, playerStatus, serverPos.X, serverPos.Y, serverHealthCur, serverHealthMax, dialogActive, noxClient.Objs.Count, noxClient.ClientPlayerUnit() != nil, legacy.Nox_client_inventoryAnimationState(), legacy.Nox_client_inventoryAnimationOffset(), legacy.Nox_client_inventoryHasDragged(), itemAmountActive, itemAmount, itemAmountMax)
		screen := strings.ReplaceAll(strings.ToLower(name), " ", "_")
		fname := filepath.Join(e2e.path, "testdata", screen)
		artifact := fname
		if dir := os.Getenv("NOX_E2E_SCREEN_ARTIFACTS"); dir != "" && !e2eOverride {
			artifact = filepath.Join(dir, screen)
		}
		if err := os.MkdirAll(filepath.Dir(artifact), 0755); err != nil {
			panic(err)
		}
		img := noxClient.r.CopyPixBuffer()
		var ibuf bytes.Buffer
		if err := png.Encode(&ibuf, img); err != nil {
			panic(err)
		}
		if e2eOverride {
			if err := os.WriteFile(fname+".png", ibuf.Bytes(), 0644); err != nil {
				panic(err)
			}
			return
		}
		gotName := artifact + "_got.png"
		diffName := artifact + "_diff.png"
		if _, err := os.Stat(gotName); err == nil {
			if err = os.Remove(gotName); err != nil {
				e2eLog.Println(err)
			}
		}
		if _, err := os.Stat(diffName); err == nil {
			if err = os.Remove(diffName); err != nil {
				e2eLog.Println(err)
			}
		}
		environment := e2eScreenEnvironment{
			Map:                 e2eMapBaseName(legacy.CurrentMapFilename_409B30()),
			Width:               img.Rect.Dx(),
			Height:              img.Rect.Dy(),
			Language:            noxServer.Strings().Lang(),
			OriginalEnglishFont: noxClient.language.originalEnglishFontLoaded,
			SoundEffects:        e2eScreenSoundEffects(),
		}
		hash := e2eScreenDigest(img)
		e2eLog.Printf("SCREEN CAPTURE: name=%q sha256=%s map=%q frame=%d size=%dx%d language=%d original-english-font=%t sound-effects=%s",
			name, hash, environment.Map, noxServer.Frame(), environment.Width, environment.Height, environment.Language, environment.OriginalEnglishFont, environment.SoundEffects)
		want, err := sc.screenReferences.expectedFrame(name, noxServer.Strings(), environment)
		if err != nil {
			if writeErr := os.WriteFile(gotName, ibuf.Bytes(), 0644); writeErr != nil {
				panic(writeErr)
			}
			e2eError(fmt.Errorf("%w (%s)", err, gotName))
			return
		}
		if want != "" {
			if hash != want {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q pixel SHA-256 %s differs from reference %s (map %q, frame %d, size %v, language %d, original English font %t, sound effects %s, %s)",
					name, hash, want, legacy.CurrentMapFilename_409B30(), noxServer.Frame(), img.Rect.Size(),
					environment.Language, environment.OriginalEnglishFont, environment.SoundEffects, gotName))
				return
			}
			e2eLog.Printf("SCREEN MATCH: %s", name)
			return
		}
		if data, err := os.ReadFile(fname + ".png"); err == nil {
			exp, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				panic(err)
			}
			if exp.Bounds().Size() != img.Bounds().Size() {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q size %v differs from %v in %s (%s)", name, img.Bounds().Size(), exp.Bounds().Size(), fname+".png", gotName))
				return
			}
			var edata []byte
			switch exp := exp.(type) {
			case *image.RGBA:
				edata = exp.Pix
			case *image.NRGBA:
				edata = exp.Pix
			default:
				panic(exp)
			}
			if !bytes.Equal(img.Pix, edata) {
				if err := os.WriteFile(gotName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}

				diff := imageDiff(img.Pix, edata)
				ibuf.Reset()
				img.Pix = diff
				if err := png.Encode(&ibuf, img); err != nil {
					panic(err)
				}
				if err := os.WriteFile(diffName, ibuf.Bytes(), 0644); err != nil {
					panic(err)
				}
				e2eError(fmt.Errorf("screen %q differs from %s", name, fname+".png"))
			}
		} else if os.IsNotExist(err) {
			if err := os.WriteFile(artifact+".png", ibuf.Bytes(), 0644); err != nil {
				panic(err)
			}
		} else {
			panic(err)
		}
	})
}
