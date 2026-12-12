package store

import (
	"errors"
	"fmt"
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

func (s *Store) Get(key string) ([]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val, ok := s.Map[key]
	if !ok || expired(val.ExpiredAt) {
		fmt.Println("exp", val.ExpiredAt)
		delete(s.Map, key)
		return nil, nil
	}

	if val.Type != StrType {
		return nil, errors.New("wrong operation against a key holding different kind")
	}

	return val.Data, nil
}

func (s *Store) Set(key string, val []byte, ttl time.Duration) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	old, ok := s.Map[key]

	if ok {
		if ttl != 0 {
			old.ExpiredAt = time.Now().Add(ttl).UnixMilli()
		}
		old.Data = val
	} else {
		t := time.Now().Add(ttl).UnixMilli()
		if ttl == 0 {
			t = 0
		}

		s.Map[key] = &Entity{
			Type:      StrType,
			Data:      val,
			ExpiredAt: t,
		}
	}
}

func (s *Store) RPush(key string, val []byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	old, ok := s.Map[key]
	if ok && old.Type != ListType {
		return 0, errors.New("wrong operation against a key holding different kind")
	}

	if ok {
		old.List.RPush(val)
		return old.List.Count, nil
	}

	e := &Entity{
		Type:      ListType,
		Data:      nil,
		List:      NewList(),
		ExpiredAt: 0,
	}

	e.List.RPush(val)
	s.Map[key] = e

	return e.List.Count, nil
}

func (s *Store) LPush(key string, val []byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	old, ok := s.Map[key]
	if ok && old.Type != ListType {
		return 0, errors.New("wrong operation against a key holding different kind")
	}

	if ok {
		old.List.LPush(val)
		return old.List.Count, nil
	}

	e := &Entity{
		Type:      ListType,
		Data:      nil,
		List:      NewList(),
		ExpiredAt: 0,
	}

	e.List.LPush(val)
	s.Map[key] = e

	return e.List.Count, nil
}

func (s *Store) LRange(key string, start, stop int) ([][]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val, ok := s.Map[key]
	if !ok {
		return [][]byte{}, nil
	}

	if val.Type != ListType {
		return nil, errors.New("wrong operation against a key holding different kind")
	}
	return val.List.LRange(start, stop), nil
}

func expired(t int64) bool {
	now := time.Now().UnixMilli()
	return t != 0 && t < now
}
