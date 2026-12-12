package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Echo(_ *store.Store, vals ...parser.Value) []byte {
	v := vals[0]
	if v.Kind == parser.StrKind {
		return encode.ToBulkString(v.Str)
	}
	if v.Kind == parser.IntKind {
		return encode.ToBulkString([]byte(strconv.Itoa(int(v.Int))))
	}
	return encode.NullBulkString()
}
