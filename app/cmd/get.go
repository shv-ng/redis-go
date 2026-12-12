package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Get(st *store.Store, vals ...parser.Value) []byte {
	key := string(vals[0].Str) // def be string
	val, ok := st.Get(key)
	if !ok {
		return encode.NullBulkString()
	}

	if val.Kind == parser.StrKind {
		return encode.ToBulkString(val.Str)
	}

	if val.Kind == parser.IntKind {
		return encode.ToBulkString([]byte(strconv.Itoa(int(val.Int))))
	}

	return encode.ToError("protocal error", encode.Err)
}
