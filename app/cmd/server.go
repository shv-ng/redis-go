package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func Ping(_ *core.AppCtx, _ ...resp.Value) ([]byte, error) {
	return resp.ToSimpleString([]byte("PONG")), nil
}

func Echo(_ *core.AppCtx, args ...resp.Value) ([]byte, error) {
	v := args[0]
	if v.Kind == resp.StrKind {
		return resp.ToBulkString(v.Str), nil
	}
	if v.Kind == resp.IntKind {
		return resp.ToBulkString([]byte(strconv.Itoa(int(v.Int)))), nil
	}
	return resp.NullBulkString(), nil
}

func Type(c *core.AppCtx, args ...resp.Value) ([]byte, error) {
	key := string(args[0].Str) // def be string

	ty := []byte(c.Store.Type(key))
	return resp.ToSimpleString(ty), nil
}
