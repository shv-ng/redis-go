package store

import "github.com/codecrafters-io/redis-starter-go/app/core"

func (s *Store) RPush(key string, val ...[]byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	old := s.lookup(key)
	if old != nil && old.Type != ListType {
		return 0, core.ErrWrongType
	}

	if old != nil {
		for _, v := range val {
			old.List.RPush(v)
		}
		return old.List.Count, nil
	}

	e := &Entity{
		Type:      ListType,
		Data:      nil,
		List:      NewList(),
		ExpiredAt: 0,
	}

	for _, v := range val {
		e.List.RPush(v)
	}
	s.Map[key] = e

	return e.List.Count, nil
}

func (s *Store) LPush(key string, val ...[]byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	old := s.lookup(key)
	if old != nil && old.Type != ListType {
		return 0, core.ErrWrongType
	}

	if old != nil {
		for _, v := range val {
			old.List.LPush(v)
		}
		return old.List.Count, nil
	}

	e := &Entity{
		Type:      ListType,
		Data:      nil,
		List:      NewList(),
		ExpiredAt: 0,
	}

	for _, v := range val {
		e.List.LPush(v)
	}
	s.Map[key] = e

	return e.List.Count, nil
}

func (s *Store) LRange(key string, start, stop int) ([][]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val := s.lookup(key)
	if val == nil {
		return [][]byte{}, nil
	}

	if val.Type != ListType {
		return nil, core.ErrWrongType
	}

	return val.List.LRange(start, stop), nil
}

func (s *Store) LLen(key string) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val := s.lookup(key)
	if val == nil {
		return 0, nil
	}

	if val.Type != ListType {
		return 0, core.ErrWrongType
	}

	return val.List.Count, nil
}

func (s *Store) LPop(key string, n int) ([][]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val := s.lookup(key)
	if val == nil {
		return nil, nil
	}

	if val.Type != ListType {
		return nil, core.ErrWrongType
	}

	b := val.List.LPop(n)
	if val.List.Count == 0 {
		delete(s.Map, key)
	}

	return b, nil
}
