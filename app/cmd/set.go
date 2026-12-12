package cmd

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

type setOpts struct {
	Ex int
	Px int
}

func Set(st *store.Store, args ...parser.Value) []byte {
	ok := encode.ToSimpleString([]byte("OK"))

	key := string(args[0].Str) // def be string

	if args[1].Kind != parser.StrKind {
		return encode.ToError("protocal error", encode.Err)
	}

	value := args[1].Str

	if len(args) == 2 {
		st.Set(key, value, 0)
		return ok
	}

	ops, err := makeOpt(args[2:])
	if err != nil {
		return encode.ToError(err.Error(), encode.Err)
	}

	if ops.Ex > 0 {
		st.Set(key, value, time.Duration(ops.Ex)*time.Second)
		return ok
	}
	if ops.Px > 0 {
		st.Set(key, value, time.Duration(ops.Px)*time.Millisecond)
		return ok
	}

	st.Set(key, value, 0)
	return ok
}

func extTime(t []byte) (int, error) {
	invalidtime := errors.New("invalid expire time")

	tt, err := strconv.Atoi(string(t))
	if err != nil || tt <= 0 {
		return 0, invalidtime
	}

	return tt, nil
}

func makeOpt(args []parser.Value) (setOpts, error) {
	op := setOpts{}
	se := errors.New("syntax error")

	for i := 0; i < len(args); i++ {
		// sub command always in string
		if args[i].Kind != parser.StrKind {
			return setOpts{}, se
		}

		s := string(args[i].Str)
		s = strings.ToUpper(s)

		switch s {
		case "EX":
			if i+1 >= len(args) || op.Px != 0 {
				return setOpts{}, se
			}
			i++
			t, err := extTime(args[i].Str)
			if err != nil {
				return setOpts{}, err
			}
			op.Ex = t

		case "PX":
			if i+1 >= len(args) || op.Ex != 0 {
				return setOpts{}, se
			}
			i++
			t, err := extTime(args[i].Str)
			if err != nil {
				return setOpts{}, err
			}
			op.Px = t

		default:
			return setOpts{}, se
		}
	}
	return op, nil
}
