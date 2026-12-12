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
			ex, err := strconv.Atoi(string(args[i].Str))
			if err != nil {
				return setOpts{}, se
			}
			op.Ex = ex

		case "PX":
			if i+1 >= len(args) || op.Ex != 0 {
				return setOpts{}, se
			}
			i++
			px, err := strconv.Atoi(string(args[i].Str))
			if err != nil {
				return setOpts{}, se
			}
			op.Px = px

		default:
			return setOpts{}, se
		}
	}
	return op, nil
}

func Set(st *store.Store, args ...parser.Value) []byte {

	ok := encode.ToSimpleString([]byte("OK"))
	invalidtime := encode.ToError("invalid expire time", encode.Err)

	key := string(args[0].Str) // def be string

	if args[1].Kind != parser.StrKind && args[1].Kind != parser.IntKind {
		return encode.ToError("protocal error", encode.Err)
	}

	value := args[1]
	if len(args) == 2 {
		st.Set(key, value)
		return ok
	}
	ops, err := makeOpt(args[2:])
	if err != nil {
		return encode.ToError(err.Error(), encode.Err)
	}

	if ops.Ex != 0 && ops.Ex < 0 {
		return invalidtime
	}

	if ops.Px != 0 && ops.Px < 0 {
		return invalidtime
	}

	if ops.Ex > 0 {
		st.AddExpKey(key, time.Duration(ops.Ex)*time.Second)
	}
	if ops.Px > 0 {
		st.AddExpKey(key, time.Duration(ops.Px)*time.Millisecond)
	}

	st.Set(key, value)
	return ok
}
