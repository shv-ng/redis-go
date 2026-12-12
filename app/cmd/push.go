package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func RPush(st *store.Store, args ...parser.Value) []byte {
	key := string(args[0].Str) // def be string

	l := 0
	for i := range len(args) - 1 {
		data := args[i+1].Str

		n, err := st.RPush(key, data)
		if err != nil {
			return encode.ToError(err.Error(), encode.WrongType)
		}

		l = n
	}

	return encode.ToInt(l)
}

func LPush(st *store.Store, args ...parser.Value) []byte {
	key := string(args[0].Str) // def be string

	l := 0
	for i := range len(args) - 1 {
		data := args[i+1].Str

		n, err := st.LPush(key, data)
		if err != nil {
			return encode.ToError(err.Error(), encode.WrongType)
		}

		l = n
	}

	return encode.ToInt(l)
}
