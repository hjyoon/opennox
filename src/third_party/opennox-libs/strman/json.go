package strman

import (
	"encoding/json"
	"os"
)

type jsonFile struct {
	Lang    int     `json:"lang,omitempty"`
	Entries []Entry `json:"entries"`
}

func (sm *StringManager) ReadJSON(path string) error {
	var file jsonFile
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = json.NewDecoder(f).Decode(&file); err != nil {
		return err
	}
	// TODO: pack values in memory?
	tab := &stringTable{lang: file.Lang, entries: file.Entries}
	tab.indexEntries()
	sm.table.Store(tab)
	return nil
}

func (sm *StringManager) WriteJSON(path string, pretty bool) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	if pretty {
		enc.SetIndent("", "\t")
	}
	var file jsonFile
	if tab := sm.table.Load(); tab != nil {
		file = jsonFile{Lang: tab.lang, Entries: tab.entries}
	}
	if err = enc.Encode(file); err != nil {
		return err
	}
	return f.Close()
}
