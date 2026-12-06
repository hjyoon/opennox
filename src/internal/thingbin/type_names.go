package thingbin

import (
	"strings"
	"sync/atomic"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// TypeNameKey folds the ASCII letters compared at GAME.EXE 00407B00.
func TypeNameKey(name string) string {
	name, _, _ = strings.Cut(name, "\x00")
	const uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	first := strings.IndexAny(name, uppercase)
	if first < 0 {
		return name
	}
	key := []byte(name)
	for i := first; i < len(key); i++ {
		if key[i]-'A' < 26 {
			key[i] += 'a' - 'A'
		}
	}
	return string(key)
}

// DuplicateTypeNames selects between records with the same normalized name.
// Name buckets are populated in reverse archive order and sorted at
// GAME.EXE 0044CDB0 on the client and 004E29D0 on the server.
type DuplicateTypeNames[T any] struct {
	duplicates map[string]struct{}
	resolved   atomic.Pointer[map[string]*T]
}

func (d *DuplicateTypeNames[T]) Reset() {
	d.duplicates = nil
	d.resolved.Store(nil)
}

func (d *DuplicateTypeNames[T]) RecordInsertion(key string, duplicate bool) {
	if duplicate {
		if d.duplicates == nil {
			d.duplicates = make(map[string]struct{})
		}
		d.duplicates[key] = struct{}{}
	}
	if len(d.duplicates) != 0 {
		d.resolved.Store(nil)
	}
}

func (d *DuplicateTypeNames[T]) Has(key string) bool {
	_, duplicate := d.duplicates[key]
	return duplicate
}

// Match selects the duplicate reached by the original lookup. The caller
// supplies all definitions in newest-first order.
func (d *DuplicateTypeNames[T]) Match(key string, each func(func(name string, typ *T))) *T {
	if resolved := d.resolved.Load(); resolved != nil {
		return (*resolved)[key]
	}
	var needed [27]bool
	for name := range d.duplicates {
		needed[archiveNameBucket(name)] = true
	}
	var buckets [27][]typeNameEntry[T]
	each(func(name string, typ *T) {
		name = TypeNameKey(name)
		bucket := archiveNameBucket(name)
		if needed[bucket] {
			buckets[bucket] = append(buckets[bucket], typeNameEntry[T]{key: name, typ: typ})
		}
	})
	for _, entries := range buckets {
		legacycrt.Sort_56624F(entries, func(left, right *typeNameEntry[T]) int {
			return strings.Compare(left.key, right.key)
		})
	}
	resolved := make(map[string]*T, len(d.duplicates))
	for name := range d.duplicates {
		resolved[name] = findTypeName_56641D(buckets[archiveNameBucket(name)], name)
	}
	d.resolved.Store(&resolved)
	return resolved[key]
}

// archiveNameBucket follows GAME.EXE 0044CD30 and 004E30A0. Names
// beginning with a nonletter use the final bucket.
func archiveNameBucket(key string) int {
	if len(key) != 0 && key[0]-'a' < 26 {
		return int(key[0] - 'a')
	}
	return 26
}

type typeNameEntry[T any] struct {
	key string
	typ *T
}

// GAME.EXE 0056641D starts at the lower middle entry for an even count
// and returns immediately when the probe compares equal.
func findTypeName_56641D[T any](entries []typeNameEntry[T], key string) *T {
	for len(entries) != 0 {
		middle := (len(entries) - 1) / 2
		switch strings.Compare(key, entries[middle].key) {
		case -1:
			entries = entries[:middle]
		case 1:
			entries = entries[middle+1:]
		default:
			return entries[middle].typ
		}
	}
	return nil
}
