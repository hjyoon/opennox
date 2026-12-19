package keybind

import (
	"math/rand"
	"strings"

	"github.com/opennox/libs/strman"
)

type Event uint32

type BindEvent struct {
	Name  string
	Event Event
	Title string
}

// KeyCaption is the displayed title and its original localization entry.
// Captions compare equal when they use the same variant or the same literal key.
type KeyCaption struct {
	Text    string
	variant *strman.Variant
	literal Key
}

type Binding struct {
	keysByTitle map[string]Key
	keyCaptions map[Key]KeyCaption
	events      struct {
		list    []BindEvent
		byKey   map[Event]*BindEvent
		byName  map[string]*BindEvent
		byTitle map[string]*BindEvent
	}
}

func New(sm *strman.StringManager) *Binding {
	kb := &Binding{
		keysByTitle: make(map[string]Key, len(keys.list)),
		keyCaptions: make(map[Key]KeyCaption, len(keys.list)),
	}
	for _, key := range keys.list {
		caption := key.loadCaption(sm)
		kb.keyCaptions[key.Code] = caption
		title := bindingTitleKey(caption.Text)
		if _, exists := kb.keysByTitle[title]; !exists {
			kb.keysByTitle[title] = key.Code
		}
	}
	kb.events.list = make([]BindEvent, len(defBindEvents))
	copy(kb.events.list, defBindEvents)
	kb.loadStrings(sm)
	kb.index()
	return kb
}

func (key *keyDesc) loadCaption(sm *strman.StringManager) KeyCaption {
	id := key.titleStringID()
	if id == "" {
		text, _, _ := strings.Cut(key.Title, "\x00")
		return KeyCaption{Text: text, literal: key.Code}
	}
	entry, ok := sm.Get(id)
	if !ok || len(entry.Vals) == 0 {
		return KeyCaption{Text: sm.GetString(id), literal: key.Code}
	}
	index := 0
	if len(entry.Vals) > 1 {
		index = rand.Intn(len(entry.Vals))
	}
	variant := &entry.Vals[index]
	text, _, _ := strings.Cut(variant.Str, "\x00")
	return KeyCaption{Text: text, variant: variant}
}

// CaptionForKey returns the title loaded for the current catalog.
func (kb *Binding) CaptionForKey(key Key) KeyCaption {
	return kb.keyCaptions[key]
}

func (kb *Binding) loadStrings(sm *strman.StringManager) {
	for i := range kb.events.list {
		b := &kb.events.list[i]
		if i == 0 {
			b.Title = sm.GetString("bindevent:NullEvent")
		} else if b.Title == "" {
			b.Title = sm.GetString(strman.ID("bindevent:" + b.Name))
		}
	}
}

func (kb *Binding) index() {
	kb.events.byKey = make(map[Event]*BindEvent)
	kb.events.byName = make(map[string]*BindEvent)
	kb.events.byTitle = make(map[string]*BindEvent)
	for i := range kb.events.list {
		b := &kb.events.list[i]
		if b.Event != 0 {
			kb.events.byKey[b.Event] = b
		}
		if b.Name != "" {
			kb.events.byName[b.Name] = b
		}
		if defBindEvents[i].Title == "" {
			kb.indexEventTitle(b)
		}
	}
	// Keep additional actions available without shadowing a GAME.EXE action.
	for i := range kb.events.list {
		if defBindEvents[i].Title != "" {
			kb.indexEventTitle(&kb.events.list[i])
		}
	}
}

func (kb *Binding) indexEventTitle(event *BindEvent) {
	title := bindingTitleKey(event.Title)
	if _, exists := kb.events.byTitle[title]; !exists {
		kb.events.byTitle[title] = event
	}
}

// GAME.EXE 005684F0 compares NUL-terminated titles with ASCII case folding in the C locale.
func bindingTitleKey(title string) string {
	title, _, _ = strings.Cut(title, "\x00")
	return strings.Map(func(c rune) rune {
		if c >= 'A' && c <= 'Z' {
			return c + 'a' - 'A'
		}
		return c
	}, title)
}

// KeyByTitle returns the first registered key with the given localized title.
func (kb *Binding) KeyByTitle(title string) Key {
	return kb.keysByTitle[bindingTitleKey(title)]
}

func (kb *Binding) Events() []BindEvent {
	return kb.events.list[1:]
}

func (kb *Binding) EventByCode(key Event) *BindEvent {
	return kb.events.byKey[key]
}

func (kb *Binding) EventByName(name string) *BindEvent {
	return kb.events.byName[name]
}

func (kb *Binding) EventByTitle(title string) *BindEvent {
	return kb.events.byTitle[bindingTitleKey(title)]
}
