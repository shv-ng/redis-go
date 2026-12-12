package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Ping(_ *store.Store, _ ...resp.Value) []byte {
	return resp.ToSimpleString([]byte("PONG"))
}

func Echo(_ *store.Store, args ...resp.Value) []byte {
	v := args[0]
	if v.Kind == resp.StrKind {
		return resp.ToBulkString(v.Str)
	}
	if v.Kind == resp.IntKind {
		return resp.ToBulkString([]byte(strconv.Itoa(int(v.Int))))
	}
	return resp.NullBulkString()
}
