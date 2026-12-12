package store

import (
	"sync"
	"time"
)

type Type int

const (
	StrType  Type = iota
	ListType Type = iota
)


type Entity struct {
	Type      Type
	Data      []byte
	List      *List
	ExpiredAt int64
}

type Store struct {
	Mu  sync.Mutex
	Map map[string]*Entity
}

func New() *Store {
	return &Store{
		Mu:  sync.Mutex{},
		Map: map[string]*Entity{},
	}
}

func (s *Store) lookup(key string) *Entity {
	val, ok := s.Map[key]
	if !ok {
		return nil
	}

	if val.ExpiredAt == 0 {
		return val
	}
	now := time.Now().UnixMilli()
	if val.ExpiredAt < now {
		delete(s.Map, key)
		return nil
	}
	return val
}
