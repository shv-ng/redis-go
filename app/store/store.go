package store

import (
	"context"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/core"
)

type Type string

const (
	StrType    Type = "string"
	ListType   Type = "list"
	StreamType Type = "stream"
	NoneType   Type = "none"
)

type Entity struct {
	Type      Type
	Data      []byte
	List      *List
	Stream    []*Stream
	ExpiredAt int64
}

type Result struct {
	Key  string
	Ctx  context.Context
	Data []byte
	Err  error
}

type Store struct {
	Mu      sync.Mutex
	Map     map[string]*Entity
	Waiters map[string][]chan Result
}

func New() *Store {
	return &Store{
		Mu:      sync.Mutex{},
		Map:     map[string]*Entity{},
		Waiters: map[string][]chan Result{},
	}
}
func (s *Store) Type(key string) string {
	val := s.lookup(key)
	if val == nil {
		return string(NoneType)
	}
	return string(val.Type)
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

func (s *Store) serveWaiter(key string) error {
	val := s.lookup(key)
	if val != nil && val.Type != ListType {
		return core.ErrWrongType
	}

	for len(s.Waiters[key]) > 0 && val.List.Count > 0 {
		res, ok := s.Waiters[key]
		if !ok || len(res) == 0 {
			return nil
		}

		ch := res[0]
		item := Result{Key: key, Data: val.List.lpopOne()}
		if val.List.Count == 0 {
			delete(s.Map, key)
		}

		select {

		case ch <- item:
			s.Waiters[key] = s.Waiters[key][1:]
			if len(s.Waiters[key]) == 0 {
				delete(s.Waiters, key)
			}

		default:
			s.Waiters[key] = s.Waiters[key][1:]
			if len(s.Waiters[key]) == 0 {
				delete(s.Waiters, key)
			}

			val.List.LPush(item.Data)
			if _, ok := s.Map[key]; !ok {
				s.Map[key] = val
			}
		}
	}
	return nil
}

func (s *Store) removeWaiters(keys []string, target chan Result) {
	for _, k := range keys {
		list := s.Waiters[k]
		newWaiter := make([]chan Result, 0, len(list))
		for _, ch := range list {
			if ch != target {
				newWaiter = append(newWaiter, ch)
			}
		}

		s.Waiters[k] = newWaiter
		if len(newWaiter) == 0 {
			delete(s.Waiters, k)
		}
	}
}
