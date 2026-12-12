package store

import (
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/parser"
)

type Store struct {
	Map       sync.Map
	ExprireAt sync.Map
}

func New() *Store {
	return &Store{
		Map:       sync.Map{},
		ExprireAt: sync.Map{},
	}
}

func (s *Store) AddExpKey(key string, t time.Duration) {
	ex := time.Now().Add(time.Duration(t)).UnixMilli()
	s.ExprireAt.Store(key, ex)
}

func (s *Store) DelExpKey(key string) {
	now := time.Now().UnixMilli()

	ts, ok := s.ExprireAt.Load(key)
	if !ok {
		return
	}

	t := ts.(int64)
	if t >= now {
		return
	}

	s.Map.Delete(key)
	s.ExprireAt.Delete(key)
}

func (s *Store) Get(key string) (parser.Value, bool) {
	s.DelExpKey(key)

	v, ok := s.Map.Load(key)
	if !ok {
		return parser.Value{}, ok
	}
	return v.(parser.Value), ok
}

func (s *Store) Set(key string, value parser.Value) {
	s.Map.Store(key, value)
}
