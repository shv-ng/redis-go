package store

import (
	"context"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/core"
)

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
		count := old.List.Count
		s.serveWaiter(key)
		return count, nil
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

	count := e.List.Count
	s.serveWaiter(key)
	return count, nil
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
		count := old.List.Count
		s.serveWaiter(key)
		return count, nil
	}

	e := &Entity{Type: ListType, Data: nil, List: NewList(), ExpiredAt: 0}

	for _, v := range val {
		e.List.LPush(v)
	}
	s.Map[key] = e

	count := e.List.Count
	s.serveWaiter(key)

	return count, nil
}

func (s *Store) LRange(key string, st, end []byte) ([][]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	start, err := strconv.Atoi(string(st))
	if err != nil {
		return nil, core.ErrNonInt
	}

	stop, err := strconv.Atoi(string(end))
	if err != nil {
		return nil, core.ErrNonInt
	}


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

func (s *Store) BLPop(ctx context.Context, keys ...string) Result {
	s.Mu.Lock()

	for _, k := range keys {
		v := s.lookup(k)
		if v != nil && v.Type != ListType {
			s.Mu.Unlock()
			return Result{Key: k, Data: nil, Err: core.ErrWrongType}
		}

		if v != nil && v.List.Count > 0 {
			b := v.List.lpopOne()
			s.Mu.Unlock()
			return Result{Key: k, Data: b, Err: nil}
		}
	}

	ch := make(chan Result, 1)
	for _, k := range keys {
		s.Waiters[k] = append(s.Waiters[k], ch)
	}
	s.Mu.Unlock()

	select {
	case res := <-ch:
		s.Mu.Lock()
		s.removeWaiters(keys, ch)
		s.Mu.Unlock()

		res.Ctx = ctx
		return res

	case <-ctx.Done():
		s.Mu.Lock()
		s.removeWaiters(keys, ch)
		s.Mu.Unlock()

		return Result{
			Ctx: ctx,
			Err: nil,
		}
	}

}
