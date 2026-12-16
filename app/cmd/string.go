package cmd

import (
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/errs"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func Get(c *core.AppCtx, args ...resp.Value) ([]byte, error) {
	key := string(args[0].Str) // def be string

	val, err := c.Store.Get(key)
	if err != nil {
		return nil, err
	}

	if val == nil {
		return resp.NullBulkString(), nil
	}

	return resp.ToBulkString(val), nil
}

type setOpts struct {
	Ex int
	Px int
}

func Set(c *core.AppCtx, args ...resp.Value) ([]byte, error) {
	st := c.Store
	ok := resp.ToSimpleString([]byte("OK"))

	key := string(args[0].Str) // def be string

	if args[1].Kind != resp.StrKind {
		return nil, errs.ErrProtocol
	}

	value := args[1].Str

	if len(args) == 2 {
		st.Set(key, value, 0)
		return ok, nil
	}

	ops, err := makeOpt(args[2:])
	if err != nil {
		return nil, err
	}

	if ops.Ex > 0 {
		st.Set(key, value, time.Duration(ops.Ex)*time.Second)
		return ok, nil
	}
	if ops.Px > 0 {
		st.Set(key, value, time.Duration(ops.Px)*time.Millisecond)
		return ok, nil
	}

	st.Set(key, value, 0)
	return ok, nil
}

func extTime(t []byte) (int, error) {
	tt, err := strconv.Atoi(string(t))
	if err != nil || tt <= 0 {
		return 0, errs.ErrInvalidTime
	}

	return tt, nil
}

func makeOpt(args []resp.Value) (setOpts, error) {
	op := setOpts{}
	for i := 0; i < len(args); i++ {
		// sub command always in string
		if args[i].Kind != resp.StrKind {
			return setOpts{}, errs.ErrSyntaxError
		}

		s := string(args[i].Str)
		s = strings.ToUpper(s)

		switch s {
		case "EX":
			if i+1 >= len(args) || op.Px != 0 {
				return setOpts{}, errs.ErrSyntaxError
			}
			i++
			t, err := extTime(args[i].Str)
			if err != nil {
				return setOpts{}, err
			}
			op.Ex = t

		case "PX":
			if i+1 >= len(args) || op.Ex != 0 {
				return setOpts{}, errs.ErrSyntaxError
			}
			i++
			t, err := extTime(args[i].Str)
			if err != nil {
				return setOpts{}, err
			}
			op.Px = t

		default:
			return setOpts{}, errs.ErrSyntaxError
		}
	}
	return op, nil
}
