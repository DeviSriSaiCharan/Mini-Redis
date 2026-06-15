package store

import (
	"sync"
)

type Store struct {
	mu   sync.RWMutex
	Data map[string]string
}

func CreateStore() *Store {
	return &Store{
		Data: make(map[string]string),
	}
}

func (s *Store) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Data[key] = value
}

func (s *Store) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.Data[key]

	return val, ok
}
