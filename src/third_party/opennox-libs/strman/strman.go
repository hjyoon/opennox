// Package strman implements localized string manager that supports Nox CSF files.
package strman

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/opennox/libs/legacycrt"
	"github.com/opennox/libs/log"
)

type ID string

type Entry struct {
	ID   ID        `json:"id"`
	Vals []Variant `json:"vals"`
}

func (e Entry) Value() Variant {
	return e.selectVariant(rand.Intn)
}

func (e Entry) selectVariant(chooseIndex func(count int) int) Variant {
	if len(e.Vals) == 1 {
		return e.Vals[0]
	}
	return e.Vals[chooseIndex(len(e.Vals))]
}

type Variant struct {
	Str  string `json:"str"`
	Str2 string `json:"str2,omitempty"`

	voiceKey VoiceKey
}

// VoiceKey identifies a voice-bearing variant within a localized catalog.
type VoiceKey struct {
	label    ID
	variant  int
	language int
	present  bool
}

func (v Variant) VoiceKey() VoiceKey { return v.voiceKey }

func New() *StringManager {
	return new(StringManager)
}

type StringManager struct {
	table atomic.Pointer[stringTable]
}

type stringTable struct {
	lang    int
	entries []Entry
	byID    map[ID]*Entry
}

// CatalogSnapshot refers to one published string table. Snapshots can be
// compared to detect a catalog change even when the language ID is the same.
type CatalogSnapshot struct {
	table *stringTable
}

func (sm *StringManager) Snapshot() CatalogSnapshot {
	return CatalogSnapshot{table: sm.table.Load()}
}

func (c CatalogSnapshot) Loaded() bool { return c.table != nil }

// ReplaceWith shares the other manager's loaded table with existing readers.
func (sm *StringManager) ReplaceWith(other *StringManager) {
	sm.table.Store(other.table.Load())
}

// Loaded reports whether the manager has published a string table.
func (sm *StringManager) Loaded() bool {
	return sm.table.Load() != nil
}

func (sm *StringManager) Lang() int {
	if tab := sm.table.Load(); tab != nil {
		return tab.lang
	}
	return 0
}

func (sm *StringManager) Get(id ID) (Entry, bool) {
	return sm.table.Load().get(id)
}

func (tab *stringTable) get(id ID) (Entry, bool) {
	if tab == nil {
		return Entry{}, false
	}
	id = ID(legacycrt.ASCIINameKey_407B00(string(id)))
	ent := tab.byID[id]
	if ent == nil {
		return Entry{}, false
	}
	return *ent, true
}

func fileID(file string, id ID) ID {
	label, _, _ := strings.Cut(string(id), "\x00")
	if strings.ContainsRune(label, ':') {
		return ID(label)
	}
	file, _, _ = strings.Cut(file, "\x00")
	separator := strings.LastIndexByte(file, '\\')
	if separator < 0 {
		separator = strings.LastIndexByte(file, '/')
	}
	return ID(file[separator+1:] + ":" + label)
}

func (sm *StringManager) GetInFile(id ID, file string) (Entry, bool) {
	return sm.Get(fileID(file, id))
}

func (sm *StringManager) GetVariant(id ID) (Variant, bool) {
	return sm.table.Load().selectVariant(id, rand.Intn)
}

func (tab *stringTable) selectVariant(id ID, chooseIndex func(count int) int) (Variant, bool) {
	e, ok := tab.get(id)
	if !ok || len(e.Vals) == 0 {
		return Variant{Str: fmt.Sprintf("MISSING:'%s'", id)}, false
	}
	return e.selectVariant(chooseIndex), true
}

func (sm *StringManager) GetString(id ID) string {
	s, _ := sm.GetVariant(id)
	return s.Str
}

func (sm *StringManager) GetVariantInFile(id ID, file string) (Variant, bool) {
	return sm.GetVariant(fileID(file, id))
}

// SelectVariantInFile calls chooseIndex once only when the entry has multiple
// variants. The caller supplies an index below the given variant count.
func (sm *StringManager) SelectVariantInFile(id ID, file string, chooseIndex func(count int) int) (Variant, bool) {
	return sm.Snapshot().SelectVariantInFile(id, file, chooseIndex)
}

// SelectVariantInFile uses the snapshot even after the active catalog changes.
func (c CatalogSnapshot) SelectVariantInFile(id ID, file string, chooseIndex func(count int) int) (Variant, bool) {
	return c.table.selectVariant(fileID(file, id), chooseIndex)
}

func (sm *StringManager) GetStringInFile(id ID, file string) string {
	s, _ := sm.GetVariant(fileID(file, id))
	return s.Str
}

func (tab *stringTable) indexEntries() {
	tab.byID = make(map[ID]*Entry, len(tab.entries))
	var duplicates map[ID]struct{}
	for i := range tab.entries {
		e := &tab.entries[i]
		id := ID(legacycrt.ASCIINameKey_407B00(string(e.ID)))
		if e2, ok := tab.byID[id]; ok {
			log.Printf("duplicate string labels %q and %q", e2.ID, e.ID)
			if duplicates == nil {
				duplicates = make(map[ID]struct{})
			}
			duplicates[id] = struct{}{}
		} else {
			tab.byID[id] = e
		}
		for j := range e.Vals {
			variant := &e.Vals[j]
			if variant.Str2 != "" || variant.voiceKey.present {
				variant.voiceKey = VoiceKey{label: id, variant: j, language: tab.lang, present: true}
			}
		}
	}
	if len(duplicates) != 0 {
		tab.indexDuplicateLabels_40F4C1(duplicates)
	}
}

func (sm *StringManager) ReadFile(path string) error {
	if len(path) == 0 {
		return errors.New("empty path")
	}
	ext := filepath.Ext(path)
	name := strings.TrimRight(path, ext)

	if err := sm.ReadJSON(name + ".csf.json"); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := sm.ReadCSF(name + ".csf"); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}

	switch ext {
	case ".json":
		return sm.ReadJSON(path)
	case ".csf":
		return sm.ReadCSF(path)
	default:
		if err := sm.readSTRFile(path); err == nil {
			return nil
		} else if !os.IsNotExist(err) {
			return err
		}
		return sm.ReadCSF(name + ".csf")
	}
}

func (sm *StringManager) readSTRFile(path string) error {
	return os.ErrNotExist // TODO: support this legacy format if we ever find a need for that
}
