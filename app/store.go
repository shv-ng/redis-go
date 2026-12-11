package main

import (
	"sync"
)

type Store struct {
	Map sync.Map
}

func NewStore() *Store {
	return &Store{
		Map: sync.Map{},
	}
}

func (s *Store) Get(key string) (Value, bool) {
	v, ok := s.Map.Load(key)
	if !ok {
		return Value{}, ok
	}
	return v.(Value), ok
}

func (s *Store) Set(key string, value Value) {
	s.Map.Store(key, value)
}

