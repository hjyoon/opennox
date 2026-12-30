package server

import "strings"

// FindByScriptName follows the world and pending lists at GAME.EXE 004DA4F0
// (PE32 file offset 0x0DA4F0). A colon in the query selects full-name matching.
func (objects *serverObjects) FindByScriptName(query string) *Object {
	query, _, _ = strings.Cut(query, "\x00")
	qualified := strings.Contains(query, ":")
	for _, listHead := range [2]*Object{objects.First(), objects.FirstPending()} {
		for root := listHead; root != nil; root = root.Next() {
			if found := root.FindByScriptName(query, qualified); found != nil {
				return found
			}
		}
	}
	return nil
}

// FindByScriptName compares the object and then its immediate inventory.
func (root *Object) FindByScriptName(query string, qualified bool) *Object {
	if qualified {
		return root.FindObjectByQualifiedScriptName_4DA5C0(query)
	}
	return root.FindObjectByUnqualifiedScriptName_4DA660(query)
}

func (root *Object) FindObjectByQualifiedScriptName_4DA5C0(query string) *Object {
	return root.findObjectByScriptName(query, true)
}

func (root *Object) FindObjectByUnqualifiedScriptName_4DA660(query string) *Object {
	return root.findObjectByScriptName(query, false)
}

func (root *Object) findObjectByScriptName(query string, qualified bool) *Object {
	if root.matchesScriptName(query, qualified) {
		return root
	}
	for item := root.FirstItem(); item != nil; item = item.NextItem() {
		if item.matchesScriptName(query, qualified) {
			return item
		}
	}
	return nil
}

func (obj *Object) matchesScriptName(query string, qualified bool) bool {
	if obj.IDPtr == nil {
		return false
	}
	storedName := obj.ID()
	if !qualified {
		if _, unqualifiedName, hasNamespace := strings.Cut(storedName, ":"); hasNamespace {
			storedName = unqualifiedName
		}
	}
	return storedName == query
}
