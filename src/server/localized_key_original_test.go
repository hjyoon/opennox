package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
)

func TestLocalizedKeysOpenNoxExtensions40F1D0(t *testing.T) {
	path := filepath.Join(t.TempDir(), "labels.json")
	data := []byte(`{"entries":[{"id":"dialog.c:Hello","vals":[{"str":"Welcome"}]}]}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	catalog := strman.New()
	if err := catalog.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := New(nil, nil, catalog)
	t.Cleanup(world.Close)
	for _, source := range []string{`C:\Nox\dialog.c`, "dialog.c", "/src/dialog.c"} {
		if got := world.OriginalLocalizedText_40F1D0("Hello", source); got != "Welcome" {
			t.Errorf("%q greeting = %q", source, got)
		}
		if got := world.OriginalLocalizedText_40F1D0("Absent", source); got != "Absent" {
			t.Errorf("%q game fallback = %q", source, got)
		}
		if got := world.LocalizedString_40F1D0("Absent", source); got != "MISSING:'dialog.c:Absent'" {
			t.Errorf("%q developer diagnostic = %q", source, got)
		}
	}
}

func TestLocalizedKeysMatchGAMEEXE_40F1D0(t *testing.T) {
	data, err := os.ReadFile("testdata/localized_key_original_40f1d0.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		ExecutableSHA256 string
		Catalogs         map[string][]byte
		Cases            []struct {
			Label, Catalog, EntryID  string
			Key, Source, Name, Voice string
			Found                    bool
			Seed, NextRNG            int
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != 132 {
		t.Fatal("unexpected GAME.EXE string manager reference")
	}

	assets := t.TempDir()
	catalogs := make(map[string]*strman.StringManager, len(original.Catalogs))
	for name, file := range original.Catalogs {
		catalog := strman.New()
		if len(file) != 0 {
			path := filepath.Join(assets, name+".csf")
			if err := os.WriteFile(path, file, 0600); err != nil {
				t.Fatal(err)
			}
			if err := catalog.ReadCSF(path); err != nil {
				t.Fatalf("read %s: %v", name, err)
			}
		}
		catalogs[name] = catalog
	}

	world := New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	for _, tc := range original.Cases {
		t.Run(tc.Label, func(t *testing.T) {
			catalog := catalogs[tc.Catalog]
			if catalog == nil {
				t.Fatalf("unknown catalog %q", tc.Catalog)
			}
			world.Strings().ReplaceWith(catalog)
			world.Rand.Logic.Reset(tc.Seed)
			world.Rand.Other.Reset(291)
			id := strman.ID(tc.Key)
			entry, found := world.Strings().GetInFile(id, tc.Source)
			if found != tc.Found || string(entry.ID) != tc.EntryID {
				t.Errorf("lookup entry = %q, %t, GAME.EXE = %q, %t", entry.ID, found, tc.EntryID, tc.Found)
			}
			variant, ok := world.LocalizedVariant_40F1D0(id, tc.Source)
			if ok != tc.Found || variant.Str2 != tc.Voice || (tc.Found && variant.Str != tc.Name) {
				t.Errorf("variant = %q, %q, %t, GAME.EXE = %q, %q, %t", variant.Str, variant.Str2, ok, tc.Name, tc.Voice, tc.Found)
			}
			if tc.Voice != "" && variant.VoiceKey() == (strman.VoiceKey{}) {
				t.Error("selected voice lacks a catalog identity")
			}
			if got := world.Rand.Logic.Index(); got != tc.NextRNG {
				t.Errorf("variant lookup logic RNG index = %d, GAME.EXE = %d", got, tc.NextRNG)
			}
			world.Rand.Logic.Reset(tc.Seed)
			if got := world.OriginalLocalizedVariant_40F1D0(tc.Key, tc.Source); got.Str != tc.Name || got.Str2 != tc.Voice {
				t.Errorf("original text/voice = %q/%q, GAME.EXE = %q/%q", got.Str, got.Str2, tc.Name, tc.Voice)
			}
			if logic, other := world.Rand.Logic.Index(), world.Rand.Other.Index(); logic != tc.NextRNG || other != 291 {
				t.Errorf("text lookup logic/other indices = %d/%d, GAME.EXE = %d/291", logic, other, tc.NextRNG)
			}
		})
	}
}
