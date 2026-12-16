package store

import (
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/errs"
)

func (s *Store) Get(key string) ([]byte, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val := s.lookup(key)
	if val == nil {
		return nil, nil
	}

	if val.Type != StrType {
		return nil, errs.ErrWrongType
	}

	return val.Data, nil
}

func (s *Store) Set(key string, val []byte, ttl time.Duration) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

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
