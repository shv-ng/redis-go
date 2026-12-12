package cmd

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func LRange(st *store.Store, args ...parser.Value) []byte {
	key := string(args[0].Str) // def be string
	start, err := strconv.Atoi(string(args[1].Str))
	if err != nil {
		return encode.ToError("value is not integer", encode.Err)
	}

	stop, err := strconv.Atoi(string(args[2].Str))
	if err != nil {
		return encode.ToError("value is not integer", encode.Err)
	}

	b, err := st.LRange(key, start, stop)
	if err != nil {
		return encode.ToError(err.Error(), encode.WrongType)
	}
	return encode.ToArray(b)
}
