package store

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/errs"
)

func (s *Store) Incr(key string) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	val := s.lookup(key)
	if val != nil && val.Type != StrType {
		return 0, errs.ErrWrongType
	}

	if val == nil {
		val = &Entity{
			Type:      StrType,
			Data:      []byte("1"),
			ExpiredAt: 0,
		}
		s.Map[key] = val
		return 1, nil
	}

	n, err := strconv.Atoi(string(val.Data))
	if err != nil {
		return 0, errs.ErrNonInt
	}

	val.Data = []byte(strconv.Itoa(n + 1))
	s.Map[key] = val

	return n + 1, nil
}
