package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Ping(_ *store.Store, _ ...resp.Value) ([]byte, error) {
	return resp.ToSimpleString([]byte("PONG")), nil
}

func Echo(_ *store.Store, args ...resp.Value) ([]byte, error) {
	v := args[0]
	if v.Kind == resp.StrKind {
		return resp.ToBulkString(v.Str), nil
	}
	if v.Kind == resp.IntKind {
		return resp.ToBulkString([]byte(strconv.Itoa(int(v.Int)))), nil
	}
	return resp.NullBulkString(), nil
}

func Type(st *store.Store, args ...resp.Value) ([]byte, error) {
	key := string(args[0].Str) // def be string

	ty := []byte(st.Type(key))
	return resp.ToSimpleString(ty), nil
}
