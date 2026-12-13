package cmd

import (
	"context"
	"strconv"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func LRange(st *store.Store, args ...resp.Value) []byte {
	key := string(args[0].Str) // def be string
	start, err := strconv.Atoi(string(args[1].Str))
	if err != nil {
		return resp.ToError(core.ErrNonInt)
	}

	stop, err := strconv.Atoi(string(args[2].Str))
	if err != nil {
		return resp.ToError(core.ErrNonInt)
	}

	b, err := st.LRange(key, start, stop)
	if err != nil {
		return resp.ToError(err)
	}
	return resp.ToArray(b)
}

func RPush(st *store.Store, args ...resp.Value) []byte {
	key := string(args[0].Str) // def be string

	buf := make([][]byte, 0, len(args)-1)
	for i := range len(args) - 1 {
		buf = append(buf, args[i+1].Str)

	}
	n, err := st.RPush(key, buf...)
	if err != nil {
		return resp.ToError(err)
	}

	return resp.ToInt(n)
}

func LPush(st *store.Store, args ...resp.Value) []byte {
	key := string(args[0].Str) // def be string

	buf := make([][]byte, 0, len(args)-1)
	for i := range len(args) - 1 {
		buf = append(buf, args[i+1].Str)

	}
	n, err := st.LPush(key, buf...)
	if err != nil {
		return resp.ToError(err)
	}

	return resp.ToInt(n)
}

func LLen(st *store.Store, args ...resp.Value) []byte {
	key := string(args[0].Str)
	n, err := st.LLen(key)
	if err != nil {
		return resp.ToError(err)
	}

	return resp.ToInt(n)
}

func LPop(st *store.Store, args ...resp.Value) []byte {
	var err error

	key := string(args[0].Str)

	n := 1
	if len(args) > 1 {
		n, err = strconv.Atoi(string(args[1].Str))
		if err != nil {
			return resp.ToError(core.ErrSyntaxError)
		}
	}

	b, err := st.LPop(key, n)
	if err != nil {
		return resp.ToError(err)
	}
	if b == nil {
		return resp.NullBulkString()
	}

	if len(b) == 1 {
		return resp.ToBulkString(b[0])
	}
	return resp.ToArray(b)
}

func BLPop(st *store.Store, args ...resp.Value) []byte {
	l := len(args)
	timeout, err := strconv.ParseFloat(string(args[l-1].Str), 64)
	if err != nil {
		return resp.ToError(core.ErrSyntaxError)
	}
	keys := make([]string, 0, len(args)-1)
	for _, arg := range args[:len(args)-1] {
		keys = append(keys, string(arg.Str))
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if timeout > 0 {
		dur := time.Duration(timeout * float64(time.Second))
		ctx, cancel = context.WithTimeout(context.Background(), dur)
		defer cancel()
	}

	res := st.BLPop(ctx, keys...)
	if res.Err != nil {
		return resp.ToError(res.Err)
	}
	if res.Data == nil {
		return resp.NullBulkString()
	}
	return resp.ToArray([][]byte{[]byte(res.Key), res.Data})
}
