package server

import (
	"sync"

	"github.com/opennox/libs/player"
)

type questPlayerIdentity struct {
	name  string
	class player.Class
	id    uint32
}

// QuestPlayerIdentityStore holds the values from GAME.EXE's 32-byte PE32
// identity records at 00509C30. It owns the copied name, class and uint32 ID.
type QuestPlayerIdentityStore struct {
	mu          sync.Mutex
	initialized bool
	entries     []questPlayerIdentity
}

func (s *QuestPlayerIdentityStore) Remember(name string, class player.Class, id uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.initialized {
		s.entries = nil
		s.initialized = true
	}

	// All original keys are zero. The sorted insert puts a new record first.
	s.entries = append(s.entries, questPlayerIdentity{})
	copy(s.entries[1:], s.entries[:len(s.entries)-1])
	s.entries[0] = questPlayerIdentity{name: name, class: class, id: id}
}

func (s *QuestPlayerIdentityStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.initialized {
		s.entries = nil
	}
}

func (s *QuestPlayerIdentityStore) Allows(name string, class player.Class, id uint32) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range s.entries {
		if entry.name == name && (entry.class != class || entry.id != id) {
			return false
		}
	}
	return true
}

func (s *QuestPlayerIdentityStore) Contains(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range s.entries {
		if entry.name == name {
			return true
		}
	}
	return false
}
