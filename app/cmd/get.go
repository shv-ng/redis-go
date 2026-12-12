package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Get(st *store.Store, args ...parser.Value) []byte {
	key := string(args[0].Str) // def be string

	val, err := st.Get(key)
	if err != nil {
		return encode.ToError(err.Error(), encode.WrongType)
	}

	if val == nil {
		return encode.NullBulkString()
	}

	return encode.ToBulkString(val)
}
