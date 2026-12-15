package store

import (
	"bytes"
	"strconv"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/core"
)

type Stream struct {
	Ts  int64
	Seq int64
	Map map[string][]byte
}

func NewStream(id []byte, prevTs, seq int64) (*Stream, error) {
	t, s, err := getId(id, prevTs, seq)
	if err != nil {
		return nil, err
	}
	return &Stream{
		Ts:  t,
		Seq: s,
		Map: map[string][]byte{},
	}, nil
}

func (s *Stream) Id() []byte {
	id := strconv.Itoa(int(s.Ts)) + "-" + strconv.Itoa(int(s.Seq))
	return []byte(id)
}

func (s *Store) XAdd(streamKey string, id []byte, keys []string, values [][]byte) ([]byte, error) {
	if len(keys) != len(values) {
		return nil, core.ErrWrongArgC
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()

	_, _, err := getId(id, 0, 0)
	if err != nil {
		return nil, err
	}

	val := s.lookup(streamKey)
	if val != nil && val.Type != StreamType {
		return nil, core.ErrWrongType
	}

	var st *Stream

	if val == nil {
		val = &Entity{
			Type:      StreamType,
			Stream:    []*Stream{},
			ExpiredAt: 0,
		}
		s.Map[streamKey] = val

		st, err = NewStream(id, 0, 0)
		if err != nil {
			return nil, err
		}
	}

	if st == nil {
		last := val.Stream[len(val.Stream)-1]
		st, err = NewStream(id, last.Ts, last.Seq)
		if err != nil {
			return nil, err
		}
	}

	for i := range keys {
		st.Map[keys[i]] = values[i]
	}

	val.Stream = append(val.Stream, st)
	s.Map[streamKey] = val

	return st.Id(), nil
}

func getId(id []byte, prevTs, prevSeq int64) (int64, int64, error) {
	if bytes.Equal(id, []byte("*")) {
		ts := time.Now().UnixMilli()
		if prevTs > ts {
			return 0, 0, core.ErrInvalidId
		}
		if prevTs == ts {
			return ts, prevSeq + 1, nil
		}
		return ts, 0, nil
	}

	if !bytes.Contains(id, []byte("-")) {
		ts, err := strconv.Atoi(string(id))
		if err != nil || ts < 0 {
			return 0, 0, core.ErrInvalidId
		}
		if ts == 0 {
			return 0, 0, core.ErrIdZeroZero
		}

		if ts == int(prevTs) {
			return int64(ts), prevSeq + 1, nil
		}
		return int64(ts), 0, nil
	}

	data := bytes.Split(id, []byte("-"))
	if len(data) != 2 {
		return 0, 0, core.ErrInvalidId
	}

	t, err := strconv.Atoi(string(data[0]))
	if err != nil {
		return 0, 0, core.ErrInvalidId
	}

	sq, err := strconv.Atoi(string(data[1]))
	if err != nil {
		return 0, 0, core.ErrInvalidId
	}

	if t == 0 && sq == 0 {
		return 0, 0, core.ErrIdZeroZero
	}

	if t < int(prevTs) {
		return 0, 0, core.ErrIdEqSmall
	}
	if t == int(prevTs) && sq <= int(prevSeq) {
		return 0, 0, core.ErrIdEqSmall
	}

	return int64(t), int64(sq), nil

}
